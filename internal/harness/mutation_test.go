package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// fakeMutationGo stands for the go in GOROOT, which tests the tree and runs
// go-mutesting. It fails outside a working tree that has node_modules.
const fakeMutationGo = fakeStep + `
[ -d node_modules ] || exit 9
case $1 in
test)
	echo "go $*" >>"$CALLS"
	echo "tested"
	step test
	;;
tool)
	shift 2
	echo "$*" >>"$CALLS"
	echo "mutated"
	step go-mutesting
	echo '{"stats": {"killedCount": 3, "escapedCount": 1, "skippedCount": 2, "errorCount": 0}}' >report.json
	;;
esac
`

// newMutationRepo returns a repository whose branch changes internal/a alone.
func newMutationRepo(t *testing.T) *scratchRepo {
	t.Helper()
	r := newScratchRepo(t)
	r.write(".gitignore", "mutation\nnode_modules\n")
	r.write("internal/a/a.go", "package a\n")
	r.write("internal/b/b.go", "package b\n")
	r.write("node_modules/m.js", "")
	r.git("add", ".")
	r.git("commit", "--quiet", "--message", "base")
	r.git("checkout", "--quiet", "-b", "branch")
	r.write("internal/a/a.go", "package a // Changed.\n")
	r.git("commit", "--quiet", "--all", "--message", "change")
	return r
}

// runMutation runs scripts/mutation.sh in r for internal/a and internal/b. The
// go that is first on PATH knows only its GOROOT, whose own go is the one that
// has to do the work.
func runMutation(r *scratchRepo, env ...string) scriptRun {
	r.t.Helper()
	goroot := r.t.TempDir()
	if err := os.Mkdir(filepath.Join(goroot, "bin"), 0o750); err != nil {
		r.t.Fatal(err)
	}
	writeFake(r.t, filepath.Join(goroot, "bin/go"), fakeMutationGo)
	first := "#!/bin/sh\n[ \"$*\" = 'env GOROOT' ] && echo '" + goroot + "'\n"
	return runWithFakes(r.t, r.dir, "scripts/mutation.sh", map[string]string{"go": first}, env, "internal/a", "internal/b")
}

func TestMutation(t *testing.T) {
	t.Parallel()
	const baseline = "go test -count=1 ./..."
	mutate := func(name string) string {
		return "go-mutesting --config=scripts/go-mutesting.yml --exec=scripts/mutation-exec.sh ./internal/" + name
	}
	const counts = "killed 3, lived 1, did not compile 2, not decided 0\n"
	tests := []struct {
		name   string
		env    []string
		code   int
		calls  []string
		stdout string
		stderr string
	}{
		{name: "changed_package", env: []string{"MUTATION_BASE=main"}, calls: []string{baseline, mutate("a")}, stdout: counts},
		{
			name:   "named_packages",
			env:    []string{"MUTATION_BASE=main", "MUTATION_PACKAGES=internal/b internal/a"},
			calls:  []string{baseline, mutate("b"), mutate("a")},
			stdout: counts,
		},
		{name: "no_package_changed", env: []string{"MUTATION_BASE=HEAD"}, stdout: "no security-critical package changed since HEAD"},
		{name: "unknown_base", env: []string{"MUTATION_BASE=gone"}, code: 128, stderr: "gone"},
		{name: "no_base", code: 1, stderr: "MUTATION_BASE"},
		{
			name:   "tests_fail_without_a_mutant",
			env:    []string{"MUTATION_BASE=main", "FAIL=test"},
			code:   1,
			calls:  []string{baseline},
			stderr: "the tests fail without a mutant",
		},
		{
			name:   "go-mutesting_fails",
			env:    []string{"MUTATION_BASE=main", "MUTATION_PACKAGES=internal/a internal/b", "FAIL=go-mutesting"},
			code:   1,
			calls:  []string{baseline, mutate("a")},
			stderr: "the end of mutation/a.log:\nmutated\n",
		},
		{
			name:  "interrupted",
			env:   []string{"MUTATION_BASE=main", "SIGNAL=INT", "SIGNAL_AT=go-mutesting"},
			code:  130,
			calls: []string{baseline, mutate("a")},
		},
		{
			name:  "terminated",
			env:   []string{"MUTATION_BASE=main", "SIGNAL=TERM", "SIGNAL_AT=test"},
			code:  143,
			calls: []string{baseline},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newMutationRepo(t)
			got := runMutation(r, tt.env...)

			if got.code != tt.code {
				t.Errorf("mutation.sh exit = %d, want %d; stderr:\n%s", got.code, tt.code, got.stderr)
			}
			if diff := cmp.Diff(tt.calls, got.calls); diff != "" {
				t.Errorf("mutation.sh calls mismatch (-want +got):\n%s", diff)
			}
			if !strings.Contains(got.stdout, tt.stdout) {
				t.Errorf("mutation.sh stdout = %q, want it to contain %q", got.stdout, tt.stdout)
			}
			if !strings.Contains(got.stderr, tt.stderr) {
				t.Errorf("mutation.sh stderr = %q, want it to contain %q", got.stderr, tt.stderr)
			}
			if trees := r.git("worktree", "list"); strings.Contains(trees, "\n") {
				t.Errorf("mutation.sh left a working tree behind:\n%s", trees)
			}
		})
	}
}

func TestMutationReports(t *testing.T) {
	t.Parallel()
	r := newMutationRepo(t)
	if got := runMutation(r, "MUTATION_BASE=main"); got.code != 0 {
		t.Fatalf("mutation.sh exit = %d, want 0; stderr:\n%s", got.code, got.stderr)
	}

	for name, want := range map[string]string{"baseline.log": "tested\n", "a.log": "mutated\n", "a.json": `"killedCount": 3`} {
		b, err := os.ReadFile(filepath.Join(r.dir, "mutation", name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("mutation/%s = %q, want it to contain %q", name, b, want)
		}
	}
}
