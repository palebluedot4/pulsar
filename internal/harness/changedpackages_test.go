package harness

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// changedPackages runs scripts/changed-packages.sh in r and returns its exit
// status and standard output.
func changedPackages(r *scratchRepo, args ...string) (int, string) {
	r.t.Helper()
	cmd := scriptCommand(r.t, scriptPath(r.t, "scripts/changed-packages.sh"), nil, args...)
	cmd.Dir = r.dir
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	return exitStatus(r.t, cmd.Run()), stdout.String()
}

func TestChangedPackages(t *testing.T) {
	t.Parallel()
	packages := []string{"internal/a", "internal/b", "internal/c"}
	tests := []struct {
		name    string
		changed []string
		want    string
	}{
		{name: "nothing"},
		{name: "a_file_of_one", changed: []string{"internal/b/b.go"}, want: "internal/b\n"},
		{name: "files_of_two", changed: []string{"internal/c/c.sql", "internal/a/a.go", "internal/a/a_test.go"}, want: "internal/a\ninternal/c\n"},
		{name: "a_file_below_one", changed: []string{"internal/a/queries/q.go"}, want: "internal/a\n"},
		{name: "a_sibling_whose_name_begins_with_ones", changed: []string{"internal/ab/a.go"}},
		{name: "a_file_of_none", changed: []string{"README.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newScratchRepo(t)
			r.git("commit", "--quiet", "--allow-empty", "--message", "base")
			r.git("checkout", "--quiet", "-b", "branch")
			for _, name := range tt.changed {
				r.write(name, "x\n")
			}
			r.git("add", ".")
			r.git("commit", "--quiet", "--allow-empty", "--message", "change")
			// A change to main since is not the branch's.
			r.git("checkout", "--quiet", "main")
			r.write("internal/c/main.go", "x\n")
			r.git("add", ".")
			r.git("commit", "--quiet", "--message", "main moves on")
			r.git("checkout", "--quiet", "branch")

			code, got := changedPackages(r, append([]string{"main"}, packages...)...)
			if code != 0 {
				t.Fatalf("changed-packages.sh with %q changed exit = %d, want 0", tt.changed, code)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("changed-packages.sh with %q changed mismatch (-want +got):\n%s", tt.changed, diff)
			}
		})
	}
}

// A call without a base, as from a Makefile whose variable is empty, must not
// pass for a branch that changes nothing.
func TestChangedPackagesFailsWithoutArguments(t *testing.T) {
	t.Parallel()
	r := newScratchRepo(t)

	for _, args := range [][]string{nil, {"", "internal/a"}} {
		if code, got := changedPackages(r, args...); code == 0 {
			t.Errorf("changed-packages.sh(%q) exit = 0, want nonzero; stdout %q", args, got)
		}
	}
}

// Without the base the packages cannot be told, which must not pass for a
// branch that changes none.
func TestChangedPackagesFailsWithoutBase(t *testing.T) {
	t.Parallel()
	r := newScratchRepo(t)
	r.git("commit", "--quiet", "--allow-empty", "--message", "base")

	if code, got := changedPackages(r, "origin/main", "internal/a"); code == 0 {
		t.Errorf("changed-packages.sh with an unknown base exit = 0, want nonzero; stdout %q", got)
	}
}
