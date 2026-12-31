# Tests

`go test ./...` runs the two tests of convert_test.go. The first test converts an example of each form in the [language](language.md) and compares the JSON with the expected text. The second test converts files outside the language and requires the expected error, with its line. Those files hold other forms of TOML, repeated definitions, headers without a parent, and unfinished arrays, tables, and strings.
