// The module's name is the repository's, the directory that an importer's replace directive names. A package
// name is an identifier, which admits no hyphen, so the package is tomltojson.
module TOML-to-JSON

go 1.27

require Go-CI-checks v0.0.0

replace Go-CI-checks => ../Go-CI-checks
