// This command must start in the repository's root. docs/builds.md describes its checks.
package main

import (
	"io"
	"os"
	"path/filepath"

	gocichecks "Go-CI-checks"
)

// unprivilegedFlag selects the run as nobody, and repositoryName names the repository's copy in the work directory.
const unprivilegedFlag, repositoryName = "-unprivileged", "repository"

func main() {
	gocichecks.ExitOnFailure(func() error {
		if len(os.Args) == 3 && os.Args[1] == unprivilegedFlag {
			repository := filepath.Join(os.Args[2], repositoryName)
			forEachArchitecture := func(log io.Writer, arguments ...string) error {
				for _, architecture := range gocichecks.Architectures {
					if err := gocichecks.Run(log, repository, []string{"GOARCH=" + architecture}, "go", arguments...); err != nil {
						return err
					}
				}
				return nil
			}
			return gocichecks.InParallel([]gocichecks.Check{
				{Name: "static_checks", Body: func(log io.Writer) error {
					if err := gocichecks.Gofmt(log, repository); err != nil {
						return err
					}
					if err := forEachArchitecture(log, "vet", "./..."); err != nil {
						return err
					}
					if err := gocichecks.OutsideImports(log, repository, nil, nil, "."); err != nil {
						return err
					}
					return gocichecks.Run(log, repository, nil, "go", "run", "golang.org/x/vuln/cmd/govulncheck@latest", "./...")
				}},
				{Name: "go test ./...", Body: func(log io.Writer) error { return gocichecks.Run(log, repository, nil, "go", "test", "./...") }},
				{Name: "cross_builds", Body: func(log io.Writer) error { return forEachArchitecture(log, "build", "./...") }},
			})
		}
		work, err := gocichecks.WorkDirectory(map[string]string{repositoryName: "."})
		if work != "" {
			defer os.RemoveAll(work)
		}
		if err != nil {
			return err
		}
		return gocichecks.RunUnprivileged(work, unprivilegedFlag, work)
	})
}
