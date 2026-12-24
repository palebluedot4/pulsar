package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// link makes name in the repository a symbolic link to the same path of
// this one, so that a test runs the scripts as they are here.
func (r *scratchRepo) link(name string) {
	r.t.Helper()
	if err := os.Symlink(scriptPath(r.t, name), filepath.Join(r.dir, name)); err != nil {
		r.t.Fatal(err)
	}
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
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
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
