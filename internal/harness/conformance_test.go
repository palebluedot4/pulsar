package harness

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// expectedFiles are the files scripts/conformance.sh checks before it runs
// anything.
var expectedFiles = []string{"expected-failures.json", "expected-warnings.json", "expected-skips.json"}

// newConformanceDir returns a directory with the repository's own
// expected-results files, and a result of a run before this one.
func newConformanceDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range expectedFiles {
		b, err := os.ReadFile(filepath.Join("../../conformance", name))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, "conformance/"+name, string(b))
	}
	writeFile(t, dir, "conformance/results/old.zip", "")
	return dir
}

func TestConformance(t *testing.T) {
	t.Parallel()
	const down = "docker down --volumes --remove-orphans --timeout 0"
	cleanUp := []string{"docker config --services", "docker logs --no-color postgres", "docker logs --no-color pulsar", down}
	run := append([]string{down, "docker build", "docker run --rm runner"}, cleanUp...)
	tests := []struct {
		name  string
		env   []string
		code  int
		calls []string
	}{
		{name: "results_as_expected", calls: run},
		{name: "runner_fails", env: []string{"FAIL=run"}, code: 7, calls: run},
		{name: "build_fails", env: []string{"FAIL=build"}, code: 7, calls: append([]string{down, "docker build"}, cleanUp...)},
		{name: "last_stack_stays", env: []string{"FAIL=down"}, code: 7, calls: []string{down}},
		{name: "log_not_saved", env: []string{"FAIL=logs"}, calls: run},
		{name: "interrupted", env: []string{"SIGNAL=INT", "SIGNAL_AT=run"}, code: 130, calls: run},
		{name: "terminated", env: []string{"SIGNAL=TERM", "SIGNAL_AT=run"}, code: 143, calls: run},
		{name: "interrupted_while_cleaning_up", env: []string{"FAIL=run", "SIGNAL=INT", "SIGNAL_AT=logs"}, code: 7, calls: run},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := runWithFakes(t, newConformanceDir(t), "scripts/conformance.sh",
				map[string]string{"docker": fakeDocker}, append([]string{"PULSAR_VERSION=v1.2.3"}, tt.env...))

			if got.code != tt.code {
				t.Errorf("conformance.sh exit = %d, want %d; stderr:\n%s", got.code, tt.code, got.stderr)
			}
			if diff := cmp.Diff(tt.calls, got.calls); diff != "" {
				t.Errorf("conformance.sh calls mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestConformanceFiles(t *testing.T) {
	t.Parallel()
	dir := newConformanceDir(t)
	got := runWithFakes(t, dir, "scripts/conformance.sh", map[string]string{"docker": fakeDocker}, []string{"PULSAR_VERSION=v1.2.3"})
	if got.code != 0 {
		t.Fatalf("conformance.sh exit = %d, want 0; stderr:\n%s", got.code, got.stderr)
	}

	if want := "version v1.2.3, secret "; !strings.Contains(got.stdout, want) {
		t.Errorf("conformance.sh gave the stack no version or secret: stdout %q, want it to contain %q", got.stdout, want)
	}
	files := map[string]string{}
	for _, name := range []string{"results/postgres.log", "results/pulsar.log", "results/runner.log", "results/old.zip"} {
		b, err := os.ReadFile(filepath.Join(dir, "conformance", name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		if err == nil {
			files[name] = string(b)
		}
	}
	want := map[string]string{"results/postgres.log": "log of postgres\n", "results/pulsar.log": "log of pulsar\n"}
	if diff := cmp.Diff(want, files); diff != "" {
		t.Errorf("conformance.sh results mismatch (-want +got):\n%s", diff)
	}
	for name, want := range map[string]string{"cert.pem": "BEGIN CERTIFICATE", "key.pem": "PRIVATE KEY"} {
		b, err := os.ReadFile(filepath.Join(dir, "conformance/tls", name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("conformance.sh wrote tls/%s without %q", name, want)
		}
	}
}

// A plan takes minutes, and the suite's runner reads these files only after it:
// a mistake in one must stop the run before anything starts.
func TestConformanceRefusesExpectedFile(t *testing.T) {
	t.Parallel()
	const module = `"test-name": "m", "variant": "*", "configuration-filename": "*"`
	tests := []struct {
		name    string
		file    string
		content string
	}{
		{name: "not_JSON", file: "expected-failures.json", content: "["},
		{name: "not_an_array", file: "expected-failures.json", content: "{}"},
		{name: "no_reason", file: "expected-failures.json", content: `[{` + module + `, "current-block": "", "condition": "c", "expected-result": "failure"}]`},
		{name: "empty_reason", file: "expected-skips.json", content: `[{` + module + `, "comment": ""}]`},
		{name: "no_condition", file: "expected-warnings.json", content: `[{` + module + `, "current-block": "", "expected-result": "warning", "comment": "r"}]`},
		{name: "no_module", file: "expected-skips.json", content: `[{"variant": "*", "configuration-filename": "*", "comment": "r"}]`},
		{name: "result_of_another_file", file: "expected-warnings.json", content: `[{` + module + `, "current-block": "", "condition": "c", "expected-result": "failure", "comment": "r"}]`},
		{name: "skip_with_a_condition", file: "expected-skips.json", content: `[{` + module + `, "condition": "c", "comment": "r"}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := newConformanceDir(t)
			writeFile(t, dir, "conformance/"+tt.file, tt.content)

			got := runWithFakes(t, dir, "scripts/conformance.sh", map[string]string{"docker": fakeDocker}, []string{"PULSAR_VERSION=v1.2.3"})
			if got.code != 1 {
				t.Errorf("conformance.sh exit = %d, want 1", got.code)
			}
			if !strings.Contains(got.stderr, tt.file+": must be a JSON array") {
				t.Errorf("conformance.sh stderr = %q, want it to name %s", got.stderr, tt.file)
			}
			if len(got.calls) != 0 {
				t.Errorf("conformance.sh called %q, want nothing started", got.calls)
			}
			if _, err := os.Stat(filepath.Join(dir, "conformance/results/old.zip")); err != nil {
				t.Errorf("the results of the last run are gone: %v", err)
			}
		})
	}
}

func TestConformanceStopsBeforeTheStack(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		fakes map[string]string
		env   []string
		err   string
	}{
		{name: "no_version", err: "PULSAR_VERSION"},
		{name: "no_certificate", fakes: map[string]string{"openssl": "#!/bin/sh\nexit 1\n"}, env: []string{"PULSAR_VERSION=v1.2.3"}, err: "openssl could not make pulsar's certificate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fakes := map[string]string{"docker": fakeDocker}
			maps.Copy(fakes, tt.fakes)

			got := runWithFakes(t, newConformanceDir(t), "scripts/conformance.sh", fakes, tt.env)
			if got.code == 0 || !strings.Contains(got.stderr, tt.err) {
				t.Errorf("conformance.sh exit = %d, stderr %q, want nonzero and %q", got.code, got.stderr, tt.err)
			}
			if len(got.calls) != 0 {
				t.Errorf("conformance.sh called %q, want nothing started", got.calls)
			}
		})
	}
}
