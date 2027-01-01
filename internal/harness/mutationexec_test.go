package harness

import (
	"bytes"
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMutationExec runs scripts/mutation-exec.sh on mutants of a scratch
// module whose test checks that F returns "ok", and checks the exit status
// go-mutesting reads, what the script prints, and that the original file is
// back afterward.
func TestMutationExec(t *testing.T) {
	t.Parallel()
	// The build cache go test uses, without which each case would compile
	// the standard library.
	cache, err := exec.CommandContext(t.Context(), "go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}

	const original = "package p\n\nfunc F() string { return \"ok\" }\n"
	tests := []struct {
		name   string
		mutant string
		want   int
		// out is what stdout must begin with; empty means nothing printed.
		out string
		// timeout bounds the mutant's test run; long unless the case
		// times out on purpose, so that a loaded machine fails no other.
		timeout string
	}{
		{
			name:   "killed",
			mutant: "package p\n\nfunc F() string { return \"no\" }\n",
			want:   0,
		},
		{
			name:   "lived",
			mutant: "package p\n\nfunc F() string { return \"o\" + \"k\" }\n",
			want:   1,
			out:    "LIVED ",
		},
		{
			name:   "does_not_compile",
			mutant: "package p\n\nfunc F() string { return 1 }\n",
			want:   2,
		},
		{
			name:    "timed_out",
			mutant:  "package p\n\nfunc F() string { for {} }\n",
			want:    3,
			out:     "TIMED OUT ",
			timeout: "2s",
		},
		{
			name:   "database_out_of_connections",
			mutant: "package p\n\nfunc F() string { return \"SQLSTATE 53300\" }\n",
			want:   4,
			out:    "DATABASE FULL ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for name, content := range map[string]string{
				"go.mod":    "module example.com/p\n\ngo 1.24\n",
				"p.go":      original,
				"p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif got := F(); got != \"ok\" {\n\t\tt.Fatal(got)\n\t}\n}\n",
			} {
				writeFile(t, dir, name, content)
			}
			// Outside the package, as go-mutesting writes it.
			mutant := writeFile(t, t.TempDir(), "mutant.go", tt.mutant)

			cmd := scriptCommand(t, scriptPath(t, "scripts/mutation-exec.sh"), []string{
				"GOCACHE=" + strings.TrimSpace(string(cache)),
				"MUTATE_CHANGED=" + mutant,
				"MUTATE_ORIGINAL=" + filepath.Join(dir, "p.go"),
				"MUTATE_PACKAGE=./",
				"MUTATION_TEST_TIMEOUT=" + cmp.Or(tt.timeout, "2m"),
			})
			cmd.Dir = dir
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			got := exitStatus(t, cmd.Run())

			if got != tt.want {
				t.Errorf("mutation-exec.sh(%s) exit = %d, want %d; stdout:\n%s", tt.name, got, tt.want, stdout.String())
			}
			if tt.out == "" && stdout.Len() != 0 {
				t.Errorf("mutation-exec.sh(%s) printed %q, want nothing", tt.name, stdout.String())
			}
			if tt.out != "" && (!strings.HasPrefix(stdout.String(), tt.out) || !strings.Contains(stdout.String(), "+++ mutant")) {
				t.Errorf("mutation-exec.sh(%s) printed %q, want %q and the mutant's diff", tt.name, stdout.String(), tt.out)
			}
			b, err := os.ReadFile(filepath.Join(dir, "p.go"))
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != original {
				t.Errorf("p.go after mutation-exec.sh(%s) = %q, want the original %q", tt.name, b, original)
			}
		})
	}
}

// A mutant that was never in place was not tested, which must read neither as
// killed or lived nor as one that does not compile. The original stays as it
// was.
func TestMutationExecNotTested(t *testing.T) {
	t.Parallel()
	const original = "package p\n"
	tests := []struct {
		name string
		// env returns what the script gets beside MUTATE_PACKAGE, for an
		// original and a mutant that both exist.
		env func(original, mutant string) []string
	}{
		{name: "no_variables", env: func(string, string) []string { return nil }},
		{name: "no_original", env: func(original, mutant string) []string {
			return []string{"MUTATE_ORIGINAL=" + original + ".missing", "MUTATE_CHANGED=" + mutant}
		}},
		{name: "no_mutant", env: func(original, mutant string) []string {
			return []string{"MUTATE_ORIGINAL=" + original, "MUTATE_CHANGED=" + mutant + ".missing"}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			file := writeFile(t, dir, "p.go", original)
			mutant := writeFile(t, t.TempDir(), "mutant.go", "package p // mutant\n")

			cmd := scriptCommand(t, scriptPath(t, "scripts/mutation-exec.sh"), append(tt.env(file, mutant), "MUTATE_PACKAGE=./"))
			cmd.Dir = dir
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			if got := exitStatus(t, cmd.Run()); got != 5 {
				t.Errorf("mutation-exec.sh exit = %d, want 5; stdout:\n%s", got, stdout.String())
			}
			if !strings.HasPrefix(stdout.String(), "NOT TESTED") {
				t.Errorf("mutation-exec.sh printed %q, want it to begin with NOT TESTED", stdout.String())
			}
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != original {
				t.Errorf("p.go afterward = %q, want the original %q", b, original)
			}
		})
	}
}
