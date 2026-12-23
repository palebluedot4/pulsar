package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestCheckCommitMsg runs scripts/check-commit-msg.sh, which once let
// "feat: A new endpoint" through because it only rejected a capital followed
// by a lower-case letter, and later refused every pull request Dependabot
// opened, whose titles read "build: Bump …".
func TestCheckCommitMsg(t *testing.T) {
	t.Parallel()
	const longDependabot = "build: Bump golang.org/x/exp from 0.0.0-20250620022241-b7579e27df2b " +
		"to 0.0.0-20260101000000-0123456789ab in /tools"
	tests := []struct {
		header     string
		dependabot bool
		want       bool
	}{
		{header: "feat: add discovery", want: true},
		{header: "fix(token)!: reject reused codes", want: true},
		{header: "feat: add JWKS rotation", want: true},
		{header: "docs: OAuth error formats", want: true},
		{header: "fixup! feat: add discovery", want: true},
		{header: "feat: Add discovery", want: false},
		{header: "feat: A new endpoint", want: false},
		{header: "feat: I added discovery", want: false},
		{header: "feat: add discovery.", want: false},
		{header: "Feat: add discovery", want: false},
		{header: "add discovery", want: false},
		{header: "feat: this header runs well past the seventy-two character limit on headers", want: false},
		{header: "build: Bump github.com/google/cel-go from 0.28.0 to 0.29.0 in /tools", want: false},
		{header: longDependabot, want: false},

		// Dependabot's own pull requests: its case and its lengths, but
		// still a known type and no trailing period.
		{header: "build: Bump github.com/google/cel-go from 0.28.0 to 0.29.0 in /tools", dependabot: true, want: true},
		{header: "ci: Bump the actions group with 2 updates", dependabot: true, want: true},
		{header: "build(deps): Bump google.golang.org/grpc from 1.80.0 to 1.83.2", dependabot: true, want: true},
		{header: "build: bump google.golang.org/grpc from 1.80.0 to 1.83.2 in /tools", dependabot: true, want: true},
		{header: longDependabot, dependabot: true, want: true},
		{header: "Bump github.com/google/cel-go from 0.28.0 to 0.29.0", dependabot: true, want: false},
		{header: "chores: Bump github.com/google/cel-go from 0.28.0 to 0.29.0", dependabot: true, want: false},
		{header: "build: Bump github.com/google/cel-go.", dependabot: true, want: false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/dependabot=%t", tt.header, tt.dependabot), func(t *testing.T) {
			t.Parallel()
			msg := filepath.Join(t.TempDir(), "msg")
			if err := os.WriteFile(msg, []byte(tt.header+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			var args []string
			if tt.dependabot {
				args = append(args, "--dependabot")
			}
			args = append(args, msg)
			code := exitStatus(t, scriptCommand(t, scriptPath(t, "scripts/check-commit-msg.sh"), nil, args...).Run())
			if code != 0 && code != 1 {
				t.Fatalf("check-commit-msg.sh exit = %d, want 0 or 1", code)
			}
			if got := code == 0; got != tt.want {
				t.Errorf("check-commit-msg.sh(dependabot=%t, %q) accepted = %v, want %v", tt.dependabot, tt.header, got, tt.want)
			}
		})
	}
}

// TestCommitMsgHook commits in a scratch repository set up as make hooks
// sets up a clone, so that Git runs .githooks/commit-msg itself.
func TestCommitMsgHook(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		message string
		want    bool
	}{
		{name: "a conventional header", message: "feat: add discovery\n\nA body.\n", want: true},
		{name: "a header that is not", message: "Add discovery\n", want: false},
		// Fine on a branch, for git rebase --autosquash; CI refuses it.
		{name: "a fixup", message: "fixup! feat: add discovery\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newScratchRepo(t)
			r.link(".githooks")
			r.link("scripts")
			r.git("config", "core.hooksPath", ".githooks")

			code, out := r.tryGit("commit", "--allow-empty", "--message", tt.message)
			if got := code == 0; got != tt.want {
				t.Errorf("git commit of %q accepted = %t, want %t; output:\n%s", tt.message, got, tt.want, out)
			}
			// Without a commit HEAD names a branch that does not exist yet.
			if code, _ := r.tryGit("rev-parse", "--verify", "--quiet", "HEAD"); (code == 0) != tt.want {
				t.Errorf("git commit of %q left a commit = %t, want %t", tt.message, code == 0, tt.want)
			}
		})
	}
}
