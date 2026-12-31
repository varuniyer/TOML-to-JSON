# Builds

`go run ./check` starts as root on a throwaway Fedora instance with the newest stable Go. It runs every check as user nobody on a copy of the repository. [`check/`](../check/main.go) holds the commands of each check.

One check lists the packages that the root package imports from outside the standard library. It fails when the list holds a package.

The check command imports my Go-CI-checks package, which go.mod replaces with the directory `../Go-CI-checks`. A run of the check therefore needs that repository's checkout beside this one.
