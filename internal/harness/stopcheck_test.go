package harness

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// stopCheck runs .claude/hooks/stop-check.sh against a scratch repository in
// which `make` is a fake whose exit status the test controls and whose runs
// it counts.
type stopCheck struct {
	*scratchRepo
	bin    string
	stdout string // what the last stop wrote to standard output
}

func newStopCheck(t *testing.T, withIndex bool) *stopCheck {
	t.Helper()
	s := &stopCheck{scratchRepo: newScratchRepo(t), bin: t.TempDir()}
	s.write("a.txt", "a")
	if withIndex {
		s.git("add", "a.txt")
	}

	fake := "#!/bin/sh\n" +
		`echo run >> "` + filepath.Join(s.bin, "runs") + "\"\n" +
		`cat "` + filepath.Join(s.bin, "output") + "\" >&2\n" +
		`exit "$(cat "` + filepath.Join(s.bin, "status") + "\")\"\n"
	writeFake(t, filepath.Join(s.bin, "make"), fake)
	s.setGate(0, "")
	return s
}

// setGate sets the exit status of the fake `make check` and what it prints.
func (s *stopCheck) setGate(status int, output string) {
	s.t.Helper()
	for name, content := range map[string]string{"status": strconv.Itoa(status), "output": output} {
		if err := os.WriteFile(filepath.Join(s.bin, name), []byte(content), 0o600); err != nil {
			s.t.Fatal(err)
		}
	}
}

// runs reports how many times the gate has run.
func (s *stopCheck) runs() int {
	s.t.Helper()
	b, err := os.ReadFile(filepath.Join(s.bin, "runs"))
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		s.t.Fatal(err)
	}
	return strings.Count(string(b), "run")
}

// stop runs the hook as Claude Code would and returns its exit status and
// standard error.
func (s *stopCheck) stop(input string) (int, string) {
	s.t.Helper()
	cmd := scriptCommand(s.t, scriptPath(s.t, ".claude/hooks/stop-check.sh"), []string{"CLAUDE_PROJECT_DIR=" + s.dir, pathFirst(s.bin)})
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := exitStatus(s.t, cmd.Run())
	s.stdout = stdout.String()
	return code, stderr.String()
}

func TestStopCheckPassIsCached(t *testing.T) {
	t.Parallel()
	s := newStopCheck(t, true)

	if code, _ := s.stop("{}"); code != 0 {
		t.Fatalf("first stop exit = %d, want 0", code)
	}
	if code, _ := s.stop("{}"); code != 0 {
		t.Errorf("second stop exit = %d, want 0", code)
	}
	if got := s.runs(); got != 1 {
		t.Errorf("gate runs = %d, want 1: an unchanged tree that passed is not checked again", got)
	}

	s.write("a.txt", "changed")
	s.stop("{}")
	if got := s.runs(); got != 2 {
		t.Errorf("gate runs after an edit = %d, want 2", got)
	}
}

func TestStopCheckFailureIsReportedOncePerTree(t *testing.T) {
	t.Parallel()
	s := newStopCheck(t, true)
	s.setGate(1, "a test failed\n")

	code, stderr := s.stop("{}")
	if code != 2 {
		t.Fatalf("stop on a failing gate exit = %d, want 2", code)
	}
	if !strings.Contains(stderr, "make check failed") {
		t.Errorf("stderr = %q, want it to report the failure", stderr)
	}

	if code, _ := s.stop(`{"stop_hook_active":true}`); code != 0 {
		t.Errorf("second stop on the same tree exit = %d, want 0 so Claude is not trapped", code)
	}
	if got := s.runs(); got != 1 {
		t.Errorf("gate runs = %d, want 1", got)
	}

	s.write("a.txt", "fixed")
	s.setGate(0, "")
	if code, _ := s.stop("{}"); code != 0 {
		t.Errorf("stop after a fix exit = %d, want 0", code)
	}
	if got := s.runs(); got != 2 {
		t.Errorf("gate runs after an edit = %d, want 2", got)
	}
}

// Two sessions can stop in the same checkout at once. If they shared a
// throwaway index, one could hash the other's copy of the real index, which
// does not hold the edits, and find that tree already passed. The fake git
// has a second session copy the index, and get no further with it, just
// before the first hashes its own.
func TestStopCheckDuringAnotherStopRunsGate(t *testing.T) {
	t.Parallel()
	s := newStopCheck(t, true)
	if code, _ := s.stop("{}"); code != 0 {
		t.Fatalf("stop before the edit exit = %d, want 0", code)
	}

	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(s.bin, "copied")
	writeFake(t, filepath.Join(s.bin, "git"), `#!/bin/sh
case "${SECOND_SESSION:-}$1" in
write-tree) echo '{"stop_hook_active":true}' | SECOND_SESSION=second- "`+scriptPath(t, ".claude/hooks/stop-check.sh")+`" ;;
second-add) echo copied >"`+copied+`"; kill -KILL "$PPID"; exit 1 ;;
esac
exec "`+git+`" "$@"
`)
	s.write("a.txt", "broken")
	s.setGate(1, "a test failed\n")

	if code, _ := s.stop("{}"); code != 2 {
		t.Errorf("stop on a failing gate during another stop exit = %d, want 2", code)
	}
	if got := s.runs(); got != 2 {
		t.Errorf("gate runs = %d, want 2: the edited tree has not been checked", got)
	}
	if _, err := os.Stat(copied); err != nil {
		t.Errorf("the second session did not reach git add: %v", err)
	}
}

// When all that the index records of a file, such as its times, size and
// inode, still matches, Git compares the content only if the file is not
// older than the index. A copy of the index newer than the original would
// thus hide an edit made in place, of the same size, in the same second as
// git add. The test gives the file, before and after such an edit, and the
// index one time.
func TestStopCheckSeesEditAtTimeOfIndex(t *testing.T) {
	t.Parallel()
	s := newStopCheck(t, true)
	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	setTime := func(name string) {
		t.Helper()
		if err := os.Chtimes(filepath.Join(s.dir, name), at, at); err != nil {
			t.Fatal(err)
		}
	}
	// No test can set a file's change time, so Git is told to ignore it.
	s.git("config", "core.trustctime", "false")
	setTime("a.txt")
	s.git("add", "a.txt")
	setTime(".git/index")
	if code, _ := s.stop("{}"); code != 0 {
		t.Fatalf("stop before the edit exit = %d, want 0", code)
	}

	s.write("a.txt", "b")
	setTime("a.txt")
	s.setGate(1, "a test failed\n")
	if code, _ := s.stop("{}"); code != 2 {
		t.Errorf("stop on a failing gate after the edit exit = %d, want 2", code)
	}
	if got := s.runs(); got != 2 {
		t.Errorf("gate runs = %d, want 2: the edited tree has not been checked", got)
	}
}

// A check that fails does not hide another: the hook names both, even when
// the output of the last leaves no room for that of the first. This runs the
// real make, whose -k and messages the hook relies on.
func TestStopCheckReportsEveryFailedCheck(t *testing.T) {
	t.Parallel()
	s := newStopCheck(t, true)
	if err := os.Remove(filepath.Join(s.bin, "make")); err != nil {
		t.Fatal(err)
	}
	s.write("Makefile", `check: lint spell test
lint:
	@echo bad lint; exit 1
spell:
	@echo good spelling
test:
	@i=0; while [ $$i -lt 100 ]; do echo bad test; i=$$((i + 1)); done; exit 1
`)

	code, stderr := s.stop("{}")
	if code != 2 {
		t.Errorf("stop on a failing gate exit = %d, want 2", code)
	}
	for _, want := range []string{"lint] Error 1", "test] Error 1", "bad test"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	if strings.Contains(stderr, "spell]") {
		t.Errorf("stderr = %q, want it not to name spell, which passed", stderr)
	}
}

// A repository with no index cannot be fingerprinted, nor can one where a
// step of doing so fails. The hook must then check every time rather than
// cache a result it cannot key, and fall back on stop_hook_active to avoid a
// loop.
func TestStopCheckWithoutFingerprintAlwaysChecks(t *testing.T) {
	t.Parallel()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	// failing returns a fake git that fails its subcommand name.
	failing := func(name string) string {
		return "#!/bin/sh\n[ \"$1\" = " + name + " ] && exit 1\nexec \"" + git + "\" \"$@\"\n"
	}
	tests := []struct {
		name      string
		withIndex bool
		tool      string // the tool to replace with fake, if any
		fake      string
	}{
		{name: "no index"},
		{name: "mktemp fails", withIndex: true, tool: "mktemp", fake: "#!/bin/sh\nexit 1\n"},
		{name: "git add fails", withIndex: true, tool: "git", fake: failing("add")},
		{name: "git write-tree fails", withIndex: true, tool: "git", fake: failing("write-tree")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStopCheck(t, tt.withIndex)
			if tt.tool != "" {
				writeFake(t, filepath.Join(s.bin, tt.tool), tt.fake)
			}

			s.stop("{}")
			s.stop("{}")
			if got := s.runs(); got != 2 {
				t.Errorf("gate runs = %d, want 2: nothing may be cached without a fingerprint", got)
			}

			s.setGate(1, "")
			if code, _ := s.stop("{}"); code != 2 {
				t.Errorf("stop on a failing gate exit = %d, want 2", code)
			}
			if code, _ := s.stop(`{"stop_hook_active":true}`); code != 0 {
				t.Errorf("stop with stop_hook_active exit = %d, want 0", code)
			}
			if got := s.runs(); got != 3 {
				t.Errorf("gate runs = %d, want 3: stop_hook_active skips the check", got)
			}

			left, err := filepath.Glob(filepath.Join(s.dir, ".git", "pulsar-stop-check*"))
			if err != nil {
				t.Fatal(err)
			}
			if len(left) != 0 {
				t.Errorf("files left in .git = %q, want none", left)
			}
		})
	}
}

// Claude Code lets Claude stop, whatever the exit status, when a Stop hook
// writes nothing to stdout and "No such file" or "can't open" to stderr,
// which it takes for a hook that is missing. A failing gate can print either,
// so the hook has to write something to stdout.
func TestStopCheckFailureIsNotTakenForMissingHook(t *testing.T) {
	t.Parallel()
	for _, output := range []string{"open testdata/x: No such file or directory\n", "sh: can't open x\n", ""} {
		t.Run(output, func(t *testing.T) {
			t.Parallel()
			s := newStopCheck(t, true)
			s.setGate(2, output)

			code, stderr := s.stop("{}")
			if code != 2 {
				t.Errorf("stop on a failing gate exit = %d, want 2", code)
			}
			if !strings.Contains(stderr, output) {
				t.Errorf("stderr = %q, want it to contain the gate's output %q", stderr, output)
			}
			if strings.TrimSpace(s.stdout) == "" {
				t.Errorf("stdout = %q, want text, so that Claude Code reads exit status 2 as a block", s.stdout)
			}
		})
	}
}
