# TOML-to-JSON

TOML-to-JSON is a Go package that converts a configuration file from a subset of TOML to JSON. A person can then write comments in the file, and a program reads it with Go's `encoding/json/v2`. The package's one function is `Convert`. The package imports Go's standard library alone, which one of the checks in [Builds](docs/builds.md) confirms.

## Quickstart

You need Go 1.27 or newer.

1. Clone this repository beside your program's repository, and name it in your program's go.mod:
   ```
   require TOML-to-JSON v0.0.0

   replace TOML-to-JSON => ../TOML-to-JSON
   ```
2. Write the configuration file:
   ```toml
   # The request number of SIOCGIFFLAGS
   allowed_ioctls = [0x8913]

   [[services]]
   name = "caddy"
   ```
3. Import the package as `tomltojson "TOML-to-JSON"`, convert the file, and read the JSON into your program's struct:
   ```go
   converted, err := tomltojson.Convert(content)
   if err != nil {
   	return err
   }
   err = jsonv2.Unmarshal(converted, &configuration, jsonv2.RejectUnknownMembers(true))
   ```
4. Run the tests:
   ```
   go test ./...
   ```

## Documentation

- The [language](docs/language.md) page states the subset of TOML and the JSON that each form becomes.
- The [tests](docs/tests.md) page explains what the tests require.
- The [builds](docs/builds.md) page explains the check command.
