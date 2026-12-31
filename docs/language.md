# Language

`Convert` reads a subset of [TOML 1.1](https://toml.io/en/v1.1.0). Every file that it accepts is a TOML file with the same meaning. It refuses the rest of TOML with an error that names the line.

| Form | Example | JSON |
| --- | --- | --- |
| Comment | `# text` | nothing |
| String in double quotes | `"it's"` | `"it's"` |
| String in single quotes | `'C:\d'` | `"C:\\d"` |
| Decimal integer | `-1_000` | `-1000` |
| Hexadecimal integer | `0x8913` | `35091` |
| Boolean | `true` | `true` |
| Array | `[1, "a"]` | `[1,"a"]` |
| Inline table | `{a = 1}` | `{"a":1}` |
| Table | `[a]` | an object under `a` |
| Array of tables | `[[a]]` | an object at the end of the array under `a` |

- A key without quotes holds ASCII letters, digits, `_`, and `-`. A key in quotes, such as the path in `"/var" = 1`, takes the form of a string, and a header takes only keys without quotes. A table holds each key once.
- A string takes one line, and each of its characters means itself. A string in double quotes holds any character but `"` and `\`, and one in single quotes holds any character but `'`.
- An integer fits in 64 bits with its sign. JSON states it in full, and a reader that takes JSON numbers as floating-point numbers rounds an integer past 2^53.
- An array or an inline table can take several lines, with comments and a comma after its last element. They nest at most 100 deep.
- A header with dots, such as `[a.b]`, needs an earlier header for `a`, so a misspelled parent is an error. Under an array of tables, it names a table of the array's last element.
- The file is UTF-8, and its lines end in a line feed. Tabs and line feeds are its only control characters.

The JSON holds each table's keys in sorted order, and each array's elements in the file's order.
