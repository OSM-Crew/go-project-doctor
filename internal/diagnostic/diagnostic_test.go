package diagnostic

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReportsConfiguredProblems(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("PRESENT", "value")
	result, err := Run(Options{Root: root, ExpectedCGO: "0", RequiredEnv: []string{"PRESENT", "MISSING"}, Fixtures: []string{"missing-fixture"}})
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	WriteReport(&output, result)
	for _, want := range []string{"[PASS] Go version detected", "[PASS] go.mod found", "[WARN] CGO_ENABLED differs", "[WARN] Required environment variables missing", "[WARN] Test fixture path unavailable", "Summary: 2 passed, 3 warnings"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("report missing %q:\n%s", want, output.String())
		}
	}
}

func TestRunWarnsWhenGoModMissing(t *testing.T) {
	result, err := Run(Options{Root: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Checks) != 2 || !result.Checks[1].Warning {
		t.Fatalf("checks = %#v, want missing go.mod warning", result.Checks)
	}
}

func TestRunRejectsInvalidCGOExpectation(t *testing.T) {
	_, err := Run(Options{Root: t.TempDir(), ExpectedCGO: "enabled"})
	if err == nil || !strings.Contains(err.Error(), "must be 0 or 1") {
		t.Fatalf("Run error = %v, want validation error", err)
	}
}
