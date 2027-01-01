package harness

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// scriptPath returns the absolute path of the script at name, relative to
// the repository's root.
func scriptPath(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("../..", name))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// scriptCommand returns a command that runs script with args as Claude
// Code, Git and make do: by its path, so that its mode and its #! line are
// tested too. Its environment is built from nothing but PATH, so that no
// variable of the shell or the Git hook that runs the tests, GIT_DIR for
// instance, reaches it. env is added last, and wins.
func scriptCommand(t *testing.T, script string, env []string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), script, args...)
	cmd.Env = append(scratchEnv(t), env...)
	return cmd
}

// scratchEnv returns an environment with PATH as it is, a home and a
// temporary directory of its own, and a Git that reads no configuration but
// a repository's and knows who commits.
func scratchEnv(t *testing.T) []string {
	t.Helper()
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"TMPDIR=" + t.TempDir(),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com",
		"GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com",
	}
}

// pathFirst returns PATH with dir before what it holds now.
func pathFirst(dir string) string {
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

// scratchRepo is a Git repository in a directory of its own.
type scratchRepo struct {
	t   *testing.T
	dir string
	env []string
}

func newScratchRepo(t *testing.T) *scratchRepo {
	t.Helper()
	r := &scratchRepo{t: t, dir: t.TempDir(), env: scratchEnv(t)}
	r.git("init", "--quiet", "--initial-branch=main")
	return r
}

// tryGit runs git in the repository and returns its exit status and
// combined output.
func (r *scratchRepo) tryGit(args ...string) (int, string) {
	r.t.Helper()
	cmd := exec.CommandContext(r.t.Context(), "git", args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	out, err := cmd.CombinedOutput()
	return exitStatus(r.t, err), string(out)
}

// git runs git in the repository and returns its output, trimmed; a failure
// fails the test.
func (r *scratchRepo) git(args ...string) string {
	r.t.Helper()
	code, out := r.tryGit(args...)
	if code != 0 {
		r.t.Fatalf("git %s: exit %d\n%s", strings.Join(args, " "), code, out)
	}
	return strings.TrimSpace(out)
}

// write writes content to name in the repository.
func (r *scratchRepo) write(name, content string) {
	r.t.Helper()
	writeFile(r.t, r.dir, name, content)
}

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

// writeFile writes content to name, a path relative to dir, creating the
// directories it needs, and returns the file's path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil { //nolint:gosec // The tests themselves choose every path.
		t.Fatal(err)
	}
	return path
}

// writeFake writes content to path as an executable, a fake of the tool a
// script runs.
func writeFake(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil { //nolint:gosec // The fake must be executable.
		t.Fatal(err)
	}
}

// fakeStep begins the fake of a tool whose work no test can do, such as
// docker: step, called with the name of what the tool is asked for, fails with
// status 7 where FAIL lists it, and where SIGNAL_AT does, first sends SIGNAL to
// the whole process group, as a terminal does on an interrupt.
const fakeStep = `#!/bin/sh
step() {
	if [ "$1" = "${SIGNAL_AT:-}" ]; then
		trap '' INT TERM
		kill -s "$SIGNAL" 0
	fi
	case " ${FAIL:-} " in
	*" $1 "*) exit 7 ;;
	esac
}
`

// fakeDocker stands for docker compose with a stack of three services.
const fakeDocker = fakeStep + `
shift 3
echo "docker $*" >>"$CALLS"
case $1 in
config) printf 'postgres\npulsar\nrunner\n' ;;
logs) echo "log of ${3:-every service}" ;;
run | up) echo "version $PULSAR_VERSION, secret ${PULSAR_SECRET:?}" ;;
esac
step "$1"
`

// scriptRun is what a script did: its exit status, what it printed, and the
// calls its fakes logged to the file CALLS names.
type scriptRun struct {
	code           int
	stdout, stderr string
	calls          []string
}

// runWithFakes runs the repository's script at name in dir with args, in a
// process group of its own. fakes holds the fakes by the name of the tool.
func runWithFakes(t *testing.T, dir, name string, fakes map[string]string, env []string, args ...string) scriptRun {
	t.Helper()
	bin := t.TempDir()
	for tool, content := range fakes {
		writeFake(t, filepath.Join(bin, tool), content)
	}
	calls := writeFile(t, t.TempDir(), "calls", "")
	cmd := scriptCommand(t, scriptPath(t, name), append([]string{pathFirst(bin), "CALLS=" + calls}, env...), args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := exitStatus(t, cmd.Run())
	b, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for line := range strings.Lines(string(b)) {
		lines = append(lines, strings.TrimSuffix(line, "\n"))
	}
	return scriptRun{code: code, stdout: stdout.String(), stderr: stderr.String(), calls: lines}
}
