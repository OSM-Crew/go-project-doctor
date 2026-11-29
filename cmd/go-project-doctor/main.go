// Command go-project-doctor reports common differences between a local Go
// checkout and a continuous-integration environment.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/OSM-Crew/go-project-doctor/internal/diagnostic"
)

type stringList []string

func (values *stringList) String() string { return strings.Join(*values, ",") }

func (values *stringList) Set(value string) error {
	*values = append(*values, value)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("go-project-doctor", flag.ContinueOnError)
	flags.SetOutput(stderr)
	expectedCGO := flags.String("expect-cgo", "", "expected CGO_ENABLED value (0 or 1)")
	requiredEnv := flags.String("require-env", "", "comma-separated environment variable names required by the project")
	var fixtures stringList
	flags.Var(&fixtures, "fixture", "path to a required test fixture (may be repeated)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: go-project-doctor [options] [project-directory]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return 2
	}

	root := "."
	if flags.NArg() == 1 {
		root = flags.Arg(0)
	}
	result, err := diagnostic.Run(diagnostic.Options{
		Root:        root,
		ExpectedCGO: *expectedCGO,
		RequiredEnv: splitNames(*requiredEnv),
		Fixtures:    fixtures,
	})
	if err != nil {
		fmt.Fprintf(stderr, "go-project-doctor: %v\n", err)
		return 2
	}
	diagnostic.WriteReport(stdout, result)
	return 0
}

func splitNames(value string) []string {
	var names []string
	for _, name := range strings.Split(value, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}
