// Package diagnostic implements checks used by the go-project-doctor command.
package diagnostic

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Options configures project diagnostics.
type Options struct {
	Root        string
	ExpectedCGO string
	RequiredEnv []string
	Fixtures    []string
}

// Check is one diagnostic result.
type Check struct {
	Name    string
	Warning bool
	Detail  string
}

// Result contains the completed checks.
type Result struct {
	Checks []Check
}

// Run executes diagnostics for one project root.
func Run(options Options) (Result, error) {
	if options.ExpectedCGO != "" && options.ExpectedCGO != "0" && options.ExpectedCGO != "1" {
		return Result{}, fmt.Errorf("expected CGO_ENABLED must be 0 or 1, got %q", options.ExpectedCGO)
	}
	root, err := filepath.Abs(options.Root)
	if err != nil {
		return Result{}, fmt.Errorf("resolve project directory: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return Result{}, fmt.Errorf("read project directory: %w", err)
	}
	if !info.IsDir() {
		return Result{}, fmt.Errorf("project path %q is not a directory", root)
	}

	result := Result{Checks: []Check{{Name: "Go version detected", Detail: runtime.Version()}}}
	result.Checks = append(result.Checks, fileCheck(root, "go.mod", "go.mod found"))
	if options.ExpectedCGO != "" {
		result.Checks = append(result.Checks, cgoCheck(options.ExpectedCGO))
	}
	if len(options.RequiredEnv) > 0 {
		result.Checks = append(result.Checks, requiredEnvironmentCheck(options.RequiredEnv))
	}
	if ignored := ignoredConfiguration(root); len(ignored) > 0 {
		result.Checks = append(result.Checks, Check{
			Name: "Git-ignored configuration file detected", Warning: true,
			Detail: strings.Join(ignored, ", "),
		})
	}
	for _, fixture := range options.Fixtures {
		result.Checks = append(result.Checks, fixtureCheck(root, fixture))
	}
	return result, nil
}

func fileCheck(root, name, label string) Check {
	if _, err := os.Stat(filepath.Join(root, name)); err == nil {
		return Check{Name: label}
	}
	return Check{Name: label, Warning: true, Detail: name + " is missing"}
}

func cgoCheck(expected string) Check {
	actual := os.Getenv("CGO_ENABLED")
	if actual == "" {
		actual = "default"
	}
	if actual != expected {
		return Check{Name: "CGO_ENABLED differs from expected environment", Warning: true, Detail: fmt.Sprintf("expected %s, got %s", expected, actual)}
	}
	return Check{Name: "CGO_ENABLED matches expected environment", Detail: actual}
}

func requiredEnvironmentCheck(names []string) Check {
	missing := make([]string, 0, len(names))
	for _, name := range names {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return Check{Name: "Required environment variables missing", Warning: true, Detail: strings.Join(missing, ", ")}
	}
	return Check{Name: "Required environment variables present"}
}

func fixtureCheck(root, fixture string) Check {
	path := fixture
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	if _, err := os.Stat(path); err != nil {
		return Check{Name: "Test fixture path unavailable", Warning: true, Detail: fixture}
	}
	return Check{Name: "Test fixture path available", Detail: fixture}
}

func ignoredConfiguration(root string) []string {
	patterns := []string{".env", ".env.*", "*.local.json", "*.local.yaml", "*.local.yml", "config.local.*"}
	seen := make(map[string]struct{})
	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			continue
		}
		for _, match := range matches {
			if isGitIgnored(root, match) {
				relative, err := filepath.Rel(root, match)
				if err == nil {
					seen[filepath.ToSlash(relative)] = struct{}{}
				}
			}
		}
	}
	ignored := make([]string, 0, len(seen))
	for file := range seen {
		ignored = append(ignored, file)
	}
	sort.Strings(ignored)
	return ignored
}

func isGitIgnored(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	command := exec.Command("git", "-C", root, "check-ignore", "-q", "--", relative)
	return command.Run() == nil
}

// WriteReport formats a diagnostic result for a terminal.
func WriteReport(writer io.Writer, result Result) {
	fmt.Fprintln(writer, "Project diagnostics")
	fmt.Fprintln(writer)
	passed, warnings := 0, 0
	for _, check := range result.Checks {
		status := "PASS"
		if check.Warning {
			status = "WARN"
			warnings++
		} else {
			passed++
		}
		fmt.Fprintf(writer, "[%s] %s", status, check.Name)
		if check.Detail != "" {
			fmt.Fprintf(writer, ": %s", check.Detail)
		}
		fmt.Fprintln(writer)
	}
	fmt.Fprintf(writer, "\nSummary: %d passed, %d warnings\n", passed, warnings)
}
