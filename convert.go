// Package tomltojson converts a TOML file to JSON from the subset of TOML 1.1 that docs/language.md states.
package tomltojson

import (
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"strings"
)

// maximumDepth bounds the arrays and inline tables nested inside one another, each of which takes stack.
const maximumDepth = 100

const (
	bareKey      = `[\w-]+`
	quotedString = `"([^"\\\n]*)"|'([^'\n]*)'`
)

// Each pattern but integerPattern matches at the start of the unread text.
var (
	blankPattern   = regexp.MustCompile(`^(?:[ \t\n]|#[^\n]*)*`)
	lineEndPattern = regexp.MustCompile(`^[ \t]*(?:#[^\n]*)?(?:\n|$)`)
	headerPattern  = regexp.MustCompile(`^(\[\[?)(` + bareKey + `(?:\.` + bareKey + `)*)(\]\]?)`)
	keyPattern     = regexp.MustCompile(`^(?:(` + bareKey + `)|` + quotedString + `)[ \t]*=[ \t]*`)
	stringPattern  = regexp.MustCompile(`^(?:` + quotedString + `)`)
	wordPattern    = regexp.MustCompile(`^[^ \t\n,\[\]{}#]+`)
	integerPattern = regexp.MustCompile(`^(?:0|-?[1-9](?:_?[0-9])*|0x[0-9a-fA-F](?:_?[0-9a-fA-F])*)$`)
)

type table = map[string]any

type parser struct {
	text, unread string
	depth        int
}

// Convert returns the JSON object of the file's root table.
func Convert(toml []byte) ([]byte, error) {
	p := &parser{text: string(toml)}
	p.unread = p.text
	// The control character that stands for the first invalid byte has that byte's index.
	if i := strings.IndexFunc(strings.ToValidUTF8(p.text, "\x00"), func(c rune) bool { return c < ' ' && c != '\t' && c != '\n' || c == 0x7f }); i >= 0 {
		p.unread = p.text[i:]
		return nil, p.failure("the byte %#02x must be left out, because the file is UTF-8 whose only control characters are tabs and line feeds", p.text[i])
	}
	root := table{}
	current := root
	// tableByPath holds, by its header's path, each table that a later header can name as its parent. An array of
	// tables stands there as its last table. An inline table is complete at its brace, so it is left out.
	tableByPath := map[string]table{"": root}
	for {
		p.take(blankPattern)
		if p.unread == "" {
			return jsonv2.Marshal(root, jsonv2.Deterministic(true))
		}
		if header := p.take(headerPattern); header != nil {
			path, isArrayHeader := header[2], header[1] == "[["
			if len(header[1]) != len(header[3]) {
				return nil, p.failure("%s must close with as many brackets as it opens with", header[0])
			}
			dot := strings.LastIndexByte(path, '.')
			parentPath, name := path[:max(dot, 0)], path[dot+1:]
			parent, exists := tableByPath[parentPath]
			if !exists {
				return nil, p.failure("%s needs an earlier header for %s", header[0], parentPath)
			}
			earlier, exists := parent[name]
			array, isArray := earlier.([]any)
			if exists && (!isArrayHeader || !isArray || tableByPath[path] == nil) {
				return nil, p.failure("%s is defined twice", path)
			}
			current = table{}
			if !isArrayHeader {
				parent[name] = current
			} else {
				parent[name] = append(array, current)
				maps.DeleteFunc(tableByPath, func(other string, _ table) bool { return strings.HasPrefix(other, path+".") })
			}
			tableByPath[path] = current
		} else if err := p.readPair(current); err != nil {
			return nil, err
		}
		if p.take(lineEndPattern) == nil {
			return nil, p.failure("the line must end after its header or its value")
		}
	}
}

// failure returns an error that names the line at which the unread text starts.
func (p *parser) failure(format string, arguments ...any) error {
	return fmt.Errorf("line %d: %w", 1+strings.Count(p.text[:len(p.text)-len(p.unread)], "\n"), fmt.Errorf(format, arguments...))
}

// take reads the pattern's match and returns it with its groups, or returns nil and reads nothing.
func (p *parser) take(pattern *regexp.Regexp) []string {
	match := pattern.FindStringSubmatch(p.unread)
	if match != nil {
		p.unread = p.unread[len(match[0]):]
	}
	return match
}

func (p *parser) readPair(into table) error {
	pair := p.take(keyPattern)
	if pair == nil {
		return p.failure("a key of letters, digits, _, and - or a key in quotes must appear here, with = after it")
	}
	key := pair[1] + pair[2] + pair[3]
	if _, exists := into[key]; exists {
		return p.failure("%s is defined twice", key)
	}
	value, err := p.readValue()
	into[key] = value
	return err
}

func (p *parser) readValue() (any, error) {
	if match := p.take(stringPattern); match != nil {
		return match[1] + match[2], nil
	}
	switch {
	case strings.HasPrefix(p.unread, `"`):
		return nil, p.failure(`a string in double quotes must end on its line and hold no backslash`)
	case strings.HasPrefix(p.unread, "'"):
		return nil, p.failure("a string in single quotes must end on its line")
	case strings.HasPrefix(p.unread, "["):
		array := []any{}
		err := p.readList("]", func() error {
			value, err := p.readValue()
			array = append(array, value)
			return err
		})
		return array, err
	case strings.HasPrefix(p.unread, "{"):
		inline := table{}
		return inline, p.readList("}", func() error { return p.readPair(inline) })
	}
	word := p.take(wordPattern)
	switch {
	case word == nil:
		return nil, p.failure("a value must appear here")
	case word[0] == "true" || word[0] == "false":
		return word[0] == "true", nil
	case !integerPattern.MatchString(word[0]):
		return nil, p.failure("%s must be a string in quotes, an integer in decimal or after 0x, true, or false", word[0])
	}
	number, err := strconv.ParseInt(word[0], 0, 64)
	if err != nil {
		return nil, p.failure("%s must fit in 64 bits with its sign", word[0])
	}
	return number, nil
}

func (p *parser) readList(closing string, readElement func() error) error {
	if p.depth == maximumDepth {
		return p.failure("arrays and inline tables must nest at most %d deep", maximumDepth)
	}
	p.depth++
	defer func() { p.depth-- }()
	p.unread = p.unread[1:]
	for {
		p.take(blankPattern)
		if strings.HasPrefix(p.unread, closing) {
			break
		}
		if err := readElement(); err != nil {
			return err
		}
		p.take(blankPattern)
		if !strings.HasPrefix(p.unread, ",") {
			break
		}
		p.unread = p.unread[1:]
	}
	if !strings.HasPrefix(p.unread, closing) {
		return p.failure("a comma or %s must appear here", closing)
	}
	p.unread = p.unread[1:]
	return nil
}
