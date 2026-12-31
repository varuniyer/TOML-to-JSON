package tomltojson

import (
	"strings"
	"testing"
)

func TestConvertReadsTheSubset(t *testing.T) {
	for _, test := range []struct{ name, toml, json string }{
		{"an empty file", "", `{}`},
		{"comments alone", "# one\n\n\t# two", `{}`},
		{"a comment after each form", "a = 1 # one\n[b] # two\nc = \"#\" # three", `{"a":1,"b":{"c":"#"}}`},
		{"strings", `a = ""` + "\n" + `b = 'C:\d "e"'` + "\n" + `c = "it's é"`, `{"a":"","b":"C:\\d \"e\"","c":"it's é"}`},
		{"integers", "a = 0\nb = -17\nc = 1_000\nd = 0x8913\ne = 0xdead_BEEF", `{"a":0,"b":-17,"c":1000,"d":35091,"e":3735928559}`},
		{"the ends of 64 bits", "a = 9223372036854775807\nb = -9223372036854775808", `{"a":9223372036854775807,"b":-9223372036854775808}`},
		{"Booleans", "a = true\nb = false", `{"a":true,"b":false}`},
		{"keys", "a-B_9 = 1\n12 = 2\ntrue = 3\n\"/var\" = 4\n'a.\"b\"' = 5", `{"/var":4,"12":2,"a-B_9":1,"a.\"b\"":5,"true":3}`},
		{"arrays", "a = []\nb = [ 1, \"c\", [true], {d = 2} ]", `{"a":[],"b":[1,"c",[true],{"d":2}]}`},
		{"an array over lines", "a = [ # one\n  1, # two\n\n  2, # three\n]\nb = 3", `{"a":[1,2],"b":3}`},
		{"an inline table over lines", "a = { # one\n  b = 1, # two\n  c = {},\n}", `{"a":{"b":1,"c":{}}}`},
		{"tables", "a = 1\n[b]\nc = 2\n[b.d]\ne = 3\n[f]", `{"a":1,"b":{"c":2,"d":{"e":3}},"f":{}}`},
		{"arrays of tables", "[[a]]\nb = 1\n[a.c]\nd = 2\n[[a.e]]\n[[a.e]]\nf = 3\n[[a]]\n[a.c]\nd = 4",
			`{"a":[{"b":1,"c":{"d":2},"e":[{},{"f":3}]},{"c":{"d":4}}]}`},
		{"depth 100", "a = " + strings.Repeat("[", 100) + strings.Repeat("]", 100), `{"a":` + strings.Repeat("[", 100) + strings.Repeat("]", 100) + `}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if json, err := Convert([]byte(test.toml)); err != nil || string(json) != test.json {
				t.Errorf("Convert returned %s and the error %v, and the test expects %s", json, err, test.json)
			}
		})
	}
}

func TestConvertRefusesTheRestAtItsLine(t *testing.T) {
	for _, test := range []struct{ name, toml, failure string }{
		{"invalid UTF-8", "a = 1\nb = \"é\xff\"", "line 2: the byte 0xff must be left out"},
		{"a carriage return", "a = 1\nb = 2\r\n", "line 2: the byte 0x0d must be left out"},
		{"a control character in a comment", "# \x00", "line 1: the byte 0x00 must be left out"},
		{"a repeated key", "a = 1\n\na = 2", "line 3: a is defined twice"},
		{"a repeated key in an inline table", "a = {b = 1, b = 2}", "line 1: b is defined twice"},
		{"a repeated table", "[a]\n[a]", "line 2: a is defined twice"},
		{"a table over a value", "a = 1\n[a]", "line 2: a is defined twice"},
		{"a table over an array of tables", "[[a]]\n[a]", "line 2: a is defined twice"},
		{"an array of tables over a table", "[a]\n[[a]]", "line 2: a is defined twice"},
		{"an array of tables over an array", "a = [{}]\n[[a]]", "line 2: a is defined twice"},
		{"an array of tables over an empty array", "a = []\n[[a]]", "line 2: a is defined twice"},
		{"an array of tables over an earlier table's array", "[[a]]\n[[a.b]]\n[[a]]\nb = []\n[[a.b]]", "line 5: a.b is defined twice"},
		{"a table without its parent", "[a.b]", "line 1: [a.b] needs an earlier header for a"},
		{"a table of an earlier array element", "[[a]]\n[a.b]\n[[a]]\n[a.b.c]", "line 4: [a.b.c] needs an earlier header for a.b"},
		{"a table inside an inline table", "a = {}\n[a.b]", "line 2: [a.b] needs an earlier header for a"},
		{"a dotted key", "a.b = 1", "line 1: a key of letters"},
		{"a repeated key in quotes", "a = 1\n\"a\" = 2", "line 2: a is defined twice"},
		{"a backslash in a key", `"a\n" = 1`, "line 1: a key of letters"},
		{"a header with a quoted key", `["a"]`, "line 1: a key of letters"},
		{"a header with a bracket too few", "[[a]", "line 1: [[a] must close"},
		{"a header with a bracket too many", "[a]]", "line 1: [a]] must close"},
		{"a backslash in double quotes", `a = "\n"`, "line 1: a string in double quotes"},
		{"a string over lines", "a = \"b\nc\"", "line 1: a string in double quotes"},
		{"an open string in single quotes", "a = 'b", "line 1: a string in single quotes"},
		{"three quotes", `a = """b"""`, "line 1: the line must end"},
		{"a missing value", "a =\nb = 1", "line 1: a value must appear here"},
		{"a float", "a = 1.5", "line 1: 1.5 must be"},
		{"a date", "a = 2026-12-30", "line 1: 2026-12-30 must be"},
		{"a leading zero", "a = 010", "line 1: 010 must be"},
		{"an octal integer", "a = 0o10", "line 1: 0o10 must be"},
		{"an integer past 64 bits", "a = 9223372036854775808", "line 1: 9223372036854775808 must fit"},
		{"a negative integer past 64 bits", "a = -9223372036854775809", "line 1: -9223372036854775809 must fit"},
		{"two values on a line", "a = 1 b = 2", "line 1: the line must end"},
		{"an array without a comma", "a = [\n1\n2]", "line 3: a comma or ] must appear here"},
		{"an open array", "a = [1,\n", "line 2: a value must appear here"},
		{"an open inline table", "a = {b = 1", "line 1: a comma or } must appear here"},
		{"a comma alone", "a = [,]", "line 1: a value must appear here"},
		{"depth 101", "a = " + strings.Repeat("[", 101), "line 1: arrays and inline tables must nest at most 100 deep"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if json, err := Convert([]byte(test.toml)); json != nil || err == nil || !strings.HasPrefix(err.Error(), test.failure) {
				t.Errorf("Convert returned %s and the error %v, and the test expects the error %s", json, err, test.failure)
			}
		})
	}
}
