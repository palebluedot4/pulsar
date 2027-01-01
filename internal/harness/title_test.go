package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCheckTitle runs scripts/check-title.sh from the repository's root, as the
// Commits workflow does, with the Node.js that pnpm installed and env added to
// its environment. It returns the exit status, the combined output and the
// files that the script left in its temporary directory.
func runCheckTitle(t *testing.T, env ...string) (code int, out string, left []os.DirEntry) {
	t.Helper()
	tmp := t.TempDir()
	env = append([]string{pathFirst(scriptPath(t, "node_modules/.bin")), "TMPDIR=" + tmp}, env...)
	cmd := scriptCommand(t, scriptPath(t, "scripts/check-title.sh"), env)
	cmd.Dir = scriptPath(t, ".")
	b, err := cmd.CombinedOutput()
	code = exitStatus(t, err)
	left, err = os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	return code, string(b), left
}

func TestCheckTitle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		title string
		want  bool
	}{
		{name: "conventional", title: "feat: add discovery", want: true},
		{name: "breaking", title: "feat!: drop a claim", want: true},
		{name: "shell_syntax_is_text", title: "fix: quote $(exit 9) and `exit 9`", want: true},
		{name: "squash_suffix", title: "feat: add discovery (#123)", want: true},
		{name: "too_long_with_suffix", title: "feat: " + strings.Repeat("a", 60) + " (#123)"},
		{name: "no_type", title: "Add discovery"},
		{name: "empty", title: ""},
		{name: "only_the_suffix", title: " (#123)"},
		{name: "starts_with_hash", title: "#12 discovery"},
		{name: "starts_with_dash", title: "--range"},
		{name: "starts_with_space", title: " Merge the endpoints"},

		// The checker lets these through, since Git writes them on a branch.
		{name: "fixup", title: "fixup! feat: a"},
		{name: "squash", title: "squash! feat: a"},
		{name: "amend", title: "amend! feat: a"},
		{name: "merge", title: "Merge the endpoints"},
		{name: "revert", title: `Revert "feat: a"`},
		{name: "reapply", title: `Reapply "feat: a"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			code, out, left := runCheckTitle(t, "TITLE="+tt.title)
			if got := code == 0; got != tt.want {
				t.Errorf("check-title.sh(%q) accepted = %t, want %t; output:\n%s", tt.title, got, tt.want, out)
			}
			if !tt.want && !strings.Contains(out, "was refused") {
				t.Errorf("check-title.sh(%q) output = %q, want it to say that the title was refused", tt.title, out)
			}
			if len(left) != 0 {
				t.Errorf("check-title.sh(%q) left %v in TMPDIR, want nothing", tt.title, left)
			}
		})
	}
}

// A workflow that stops passing the title must not pass for one whose title is
// good, and neither must a step that fails.
func TestCheckTitleFailsWhenItCannotCheck(t *testing.T) {
	t.Parallel()
	failing := func(t *testing.T, tool string) string {
		t.Helper()
		bin := t.TempDir()
		writeFake(t, filepath.Join(bin, tool), "#!/bin/sh\nexit 1\n")
		return pathFirst(bin)
	}
	tests := []struct {
		name string
		env  func(t *testing.T) []string
	}{
		{name: "no_title", env: func(*testing.T) []string { return nil }},
		{name: "mktemp_fails", env: func(t *testing.T) []string {
			t.Helper()
			return []string{"TITLE=feat: a", failing(t, "mktemp")}
		}},
		{name: "node_fails", env: func(t *testing.T) []string {
			t.Helper()
			return []string{"TITLE=feat: a", failing(t, "node")}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			code, out, left := runCheckTitle(t, tt.env(t)...)
			if code == 0 {
				t.Errorf("check-title.sh exit = 0, want nonzero; output:\n%s", out)
			}
			if len(left) != 0 {
				t.Errorf("check-title.sh left %v in TMPDIR, want nothing", left)
			}
		})
	}
}
