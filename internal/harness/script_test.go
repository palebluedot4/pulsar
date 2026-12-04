package harness

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

// exitStatus returns the exit status of a script, given what running it
// returned; an error other than a non-zero exit fails the test.
func exitStatus(t *testing.T, err error) int {
	t.Helper()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0
}

// writeFake writes content to path as an executable, a fake of the tool a
// script runs.
func writeFake(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil { //nolint:gosec // The fake must be executable.
		t.Fatal(err)
	}
}
