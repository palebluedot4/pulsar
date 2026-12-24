package harness

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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

// A repository with no index cannot be fingerprinted. The hook must then
// check every time rather than cache a result it cannot key, and fall back on
// stop_hook_active to avoid a loop.
func TestStopCheckWithoutFingerprintAlwaysChecks(t *testing.T) {
	t.Parallel()
	s := newStopCheck(t, false)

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
