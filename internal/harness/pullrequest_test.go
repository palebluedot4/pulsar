package harness

import (
	"strings"
	"testing"
)

// pullRequest is a scratch repository with a commit on main and the commits
// of a pull request on a branch after it.
type pullRequest struct {
	*scratchRepo
	base string // the commit on main
}

func newPullRequest(t *testing.T, messages ...string) *pullRequest {
	t.Helper()
	p := &pullRequest{scratchRepo: newScratchRepo(t)}
	p.link("scripts")
	// One that breaks the rule, which is not the pull request's.
	p.git("commit", "--quiet", "--allow-empty", "--message", "Base")
	p.base = p.git("rev-parse", "HEAD")
	p.git("checkout", "--quiet", "-b", "branch")
	for _, m := range messages {
		// --cleanup=verbatim keeps a line that starts with #.
		p.git("commit", "--quiet", "--allow-empty", "--cleanup=verbatim", "--message", m)
	}
	return p
}

// check runs scripts/check-pull-request.sh as the Commits workflow does,
// and returns its exit status and combined output.
func (p *pullRequest) check(title, base, opener string) (int, string) {
	p.t.Helper()
	cmd := scriptCommand(p.t, "scripts/check-pull-request.sh", []string{"TITLE=" + title, "BASE_SHA=" + base, "OPENER=" + opener})
	cmd.Dir = p.dir
	out, err := cmd.CombinedOutput()
	return exitStatus(p.t, err), string(out)
}

func TestCheckPullRequest(t *testing.T) {
	t.Parallel()
	const (
		title  = "feat: add discovery"
		person = "someone"
		bump   = "build: Bump golang.org/x/exp from 0.0.0-20250620022241-b7579e27df2b to 0.0.0-20260101000000-0123456789ab"
	)
	tests := []struct {
		name    string
		title   string
		opener  string
		commits []string
		// refused is the header the check must refuse; empty means it
		// must accept them all.
		refused string
	}{
		{name: "conventional", title: title, opener: person, commits: []string{"feat: add discovery\n\n# A heading\n", "docs: say so"}},
		{name: "no commits", title: title, opener: person},
		{name: "a title that is not", title: "Add discovery", opener: person, refused: "Add discovery"},
		{name: "the last commit is not", title: title, opener: person, commits: []string{"feat: a", "Say so"}, refused: "Say so"},
		{name: "the first commit is not", title: title, opener: person, commits: []string{"Say so", "feat: a"}, refused: "Say so"},

		// What the hook lets through, and would land on main.
		{name: "a fixup title", title: "fixup! feat: a", opener: person, refused: "fixup! feat: a"},
		{name: "a fixup", title: title, opener: person, commits: []string{"feat: a", "fixup! feat: a"}, refused: "fixup! feat: a"},
		{name: "a squash", title: title, opener: person, commits: []string{"squash! feat: a"}, refused: "squash! feat: a"},
		{name: "an amend", title: title, opener: person, commits: []string{"amend! feat: a"}, refused: "amend! feat: a"},
		{name: "a revert as git writes it", title: title, opener: person, commits: []string{`Revert "feat: a"`}, refused: `Revert "feat: a"`},
		{name: "a title that says merge", title: "Merge the endpoints", opener: person, refused: "Merge the endpoints"},
		{name: "a title that starts with #", title: "#12 discovery", opener: person, refused: "#12 discovery"},
		{name: "a commit that starts with #", title: title, opener: person, commits: []string{"#12 discovery\n\nfeat: a"}, refused: "#12 discovery"},

		{name: "Dependabot", title: bump, opener: "dependabot[bot]", commits: []string{bump}},
		{name: "Dependabot's title from someone else", title: bump, opener: person, refused: bump},
		{name: "Dependabot without a type", title: "Bump a from 1 to 2", opener: "dependabot[bot]", refused: "Bump a from 1 to 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newPullRequest(t, tt.commits...)
			want := 0
			if tt.refused != "" {
				want = 1
			}

			code, out := p.check(tt.title, p.base, tt.opener)
			if code != want {
				t.Errorf("check-pull-request.sh(title %q, commits %q) exit = %d, want %d; output:\n%s", tt.title, tt.commits, code, want, out)
			}
			if tt.refused != "" && !strings.Contains(out, "got: "+tt.refused+"\n") {
				t.Errorf("check-pull-request.sh(title %q, commits %q) output = %q, want it to name %q", tt.title, tt.commits, out, tt.refused)
			}
		})
	}
}

// The checkout is GitHub's merge of the pull request into its base, whose
// message GitHub writes; it never lands, so it is not checked.
func TestCheckPullRequestSkipsMergeCommit(t *testing.T) {
	t.Parallel()
	p := newPullRequest(t, "feat: a")
	p.git("checkout", "--quiet", "--detach", "main")
	p.git("merge", "--quiet", "--no-ff", "--message", "Merge a into b", "branch")

	if code, out := p.check("feat: a", p.base, "someone"); code != 0 {
		t.Errorf("check-pull-request.sh on a merge commit exit = %d, want 0; output:\n%s", code, out)
	}
}

// A base commit Git does not have, as in a shallow checkout, leaves no list
// of commits to check, which must not pass for a list of none.
func TestCheckPullRequestFailsWithoutBase(t *testing.T) {
	t.Parallel()
	p := newPullRequest(t, "Not conventional")

	if code, out := p.check("feat: a", strings.Repeat("0123", 10), "someone"); code == 0 {
		t.Errorf("check-pull-request.sh with an unknown base exit = 0, want nonzero; output:\n%s", out)
	}
}
