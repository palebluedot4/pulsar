package harness

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// recorder is a fake tool that appends its name and arguments to the log
// and exits with FAKE_STATUS, so that a test sees which tool ran on which
// file, not what the tool did.
const recorder = "#!/bin/sh\n" + `echo "$(basename "$0") $*" >> "$FAKE_LOG"` + "\n" + `exit "${FAKE_STATUS:-0}"` + "\n"

// formatHook runs .claude/hooks/format.sh against a scratch project whose
// formatters are recorders: golangci-lint at the path the project's Makefile
// names, Prettier and markdownlint in node_modules/.bin, and go, for shfmt,
// on PATH.
type formatHook struct {
	t       *testing.T
	project string
	bin     string
	log     string
	script  string
}

func newFormatHook(t *testing.T) *formatHook {
	t.Helper()
	script, err := filepath.Abs("../../.claude/hooks/format.sh")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	h := &formatHook{
		t:       t,
		project: filepath.Join(root, "project"),
		bin:     filepath.Join(root, "bin"),
		log:     filepath.Join(root, "log"),
		script:  script,
	}
	h.write("Makefile", "GOLANGCI_LINT := bin/golangci-lint\nprint-%:\n\t@echo $($*)\n")
	for _, tool := range []string{"bin/golangci-lint", "node_modules/.bin/prettier", "node_modules/.bin/markdownlint-cli2"} {
		h.fake(filepath.Join(h.project, tool))
	}
	h.fake(filepath.Join(h.bin, "go"))
	return h
}

// write creates name, a path relative to the project, with content.
func (h *formatHook) write(name, content string) string {
	h.t.Helper()
	path := filepath.Join(h.project, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		h.t.Fatal(err)
	}
	return path
}

func (h *formatHook) fake(path string) {
	h.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		h.t.Fatal(err)
	}
	writeFake(h.t, path, recorder)
}

// calls returns the tools that ran, one line each, in order.
func (h *formatHook) calls() []string {
	h.t.Helper()
	b, err := os.ReadFile(h.log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		h.t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// edit runs the hook as Claude Code would after a tool wrote file, with the
// fakes exiting with status, and returns the hook's exit status and
// standard error.
func (h *formatHook) edit(file, status string) (int, string) {
	h.t.Helper()
	input, err := json.Marshal(map[string]any{"tool_input": map[string]string{"file_path": file}})
	if err != nil {
		h.t.Fatal(err)
	}
	cmd := exec.CommandContext(h.t.Context(), "bash", h.script) //nolint:gosec // G204: the script is the repository's own hook.
	cmd.Stdin = bytes.NewReader(input)
	cmd.Env = append(os.Environ(),
		"CLAUDE_PROJECT_DIR="+h.project,
		"PATH="+h.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_LOG="+h.log,
		"FAKE_STATUS="+status,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	return exitStatus(h.t, cmd.Run()), stderr.String()
}

// TestFormatHookRunsFormatterForFileType checks that each kind of file the
// hook formats goes to its own tools, with the file as the only path, and
// that any other file goes to none.
func TestFormatHookRunsFormatterForFileType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// want holds the calls expected, with FILE for the file's path.
		want []string
	}{
		{name: "main.go", want: []string{"golangci-lint fmt FILE"}},
		{name: "docs/a.md", want: []string{
			"prettier --write --log-level warn FILE",
			"markdownlint-cli2 --no-globs --fix FILE",
		}},
		{name: "a.yml", want: []string{"prettier --write --log-level warn --ignore-unknown FILE"}},
		{name: "a.yaml", want: []string{"prettier --write --log-level warn --ignore-unknown FILE"}},
		{name: "a.json", want: []string{"prettier --write --log-level warn --ignore-unknown FILE"}},
		{name: "a.jsonc", want: []string{"prettier --write --log-level warn --ignore-unknown FILE"}},
		{name: "scripts/a.sh", want: []string{"go tool -modfile=tools/go.mod shfmt -w FILE"}},
		{name: ".githooks/commit-msg", want: []string{"go tool -modfile=tools/go.mod shfmt -w FILE"}},
		{name: "Dockerfile"},
		{name: "a.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newFormatHook(t)
			file := h.write(tt.name, "x\n")

			if code, stderr := h.edit(file, "0"); code != 0 {
				t.Fatalf("format.sh(%s) exit = %d, want 0; stderr:\n%s", tt.name, code, stderr)
			}
			var want []string
			for _, c := range tt.want {
				want = append(want, strings.ReplaceAll(c, "FILE", file))
			}
			if diff := cmp.Diff(want, h.calls()); diff != "" {
				t.Errorf("format.sh(%s) calls mismatch (-want +got):\n%s", tt.name, diff)
			}
		})
	}
}

// TestFormatHookIgnoresFileOutsideProject checks that the hook formats only
// a file that exists inside the project: not one in a sibling directory
// whose name begins with the project's, and not one that is gone.
func TestFormatHookIgnoresFileOutsideProject(t *testing.T) {
	t.Parallel()
	h := newFormatHook(t)
	sibling := h.project + "-other"
	if err := os.MkdirAll(sibling, 0o750); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(sibling, "a.md")
	if err := os.WriteFile(outside, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{outside, filepath.Join(h.project, "missing.md")} {
		if code, stderr := h.edit(file, "0"); code != 0 {
			t.Errorf("format.sh(%s) exit = %d, want 0; stderr:\n%s", file, code, stderr)
		}
	}
	if got := h.calls(); len(got) != 0 {
		t.Errorf("format.sh ran %q, want nothing run", got)
	}
}

// TestFormatHookReportsProblem checks that a formatter's failure, and a
// formatter that is not installed, block with exit status 2, which Claude
// Code shows to Claude, and say why.
func TestFormatHookReportsProblem(t *testing.T) {
	t.Parallel()

	t.Run("formatter fails", func(t *testing.T) {
		t.Parallel()
		h := newFormatHook(t)
		file := h.write("a.json", "x\n")

		code, stderr := h.edit(file, "1")
		if code != 2 {
			t.Errorf("format.sh(a.json) with a failing formatter exit = %d, want 2", code)
		}
		if want := "reported problems in " + file; !strings.Contains(stderr, want) {
			t.Errorf("format.sh(a.json) stderr = %q, want it to contain %q", stderr, want)
		}
	})

	t.Run("formatter missing", func(t *testing.T) {
		t.Parallel()
		h := newFormatHook(t)
		file := h.write("a.json", "x\n")
		if err := os.Remove(filepath.Join(h.project, "node_modules/.bin/prettier")); err != nil {
			t.Fatal(err)
		}

		code, stderr := h.edit(file, "0")
		if code != 2 {
			t.Errorf("format.sh(a.json) without Prettier exit = %d, want 2", code)
		}
		if want := "is not installed"; !strings.Contains(stderr, want) {
			t.Errorf("format.sh(a.json) stderr = %q, want it to contain %q", stderr, want)
		}
	})
}
