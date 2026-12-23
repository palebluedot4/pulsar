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
// back afterwards.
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
			name:   "does not compile",
			mutant: "package p\n\nfunc F() string { return 1 }\n",
			want:   2,
		},
		{
			name:    "timed out",
			mutant:  "package p\n\nfunc F() string { for {} }\n",
			want:    3,
			out:     "TIMED OUT ",
			timeout: "2s",
		},
		{
			name:   "database out of connections",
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
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			// Outside the package, as go-mutesting writes it.
			mutant := filepath.Join(t.TempDir(), "mutant.go")
			if err := os.WriteFile(mutant, []byte(tt.mutant), 0o600); err != nil {
				t.Fatal(err)
			}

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
