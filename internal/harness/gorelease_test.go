package harness

import (
	"strings"
	"testing"
)

func TestCheckGoRelease(t *testing.T) {
	t.Parallel()
	const (
		dockerfile = "# syntax=docker/dockerfile:1\nFROM golang:1.27.5-trixie@sha256:0 AS build\n"
		module     = "module example.com/m\n\ngo 1.27.5\n"
	)
	tests := []struct {
		name  string
		files map[string]string
		code  int
		err   string
	}{
		{name: "all_name_it", files: map[string]string{"Dockerfile": dockerfile, "a/go.mod": module, "b/go.mod": module}},
		{
			name:  "image_of_another_release",
			files: map[string]string{"Dockerfile": strings.Replace(dockerfile, "1.27.5", "1.27.4", 1), "a/go.mod": module, "b/go.mod": module},
			code:  1,
			err:   "Dockerfile: the golang image must be Go 1.27.5",
		},
		{
			name:  "second_module_of_another_release",
			files: map[string]string{"Dockerfile": dockerfile, "a/go.mod": module, "b/go.mod": "module example.com/m\n\ngo 1.27.50\n"},
			code:  1,
			err:   "b/go.mod: the go line must be 1.27.5",
		},
		{
			name:  "module_without_a_go_line",
			files: map[string]string{"Dockerfile": dockerfile, "a/go.mod": "module example.com/m\n", "b/go.mod": module},
			code:  1,
			err:   "a/go.mod: the go line must be 1.27.5",
		},
		{name: "no_Dockerfile", files: map[string]string{"a/go.mod": module, "b/go.mod": module}, code: 1, err: "Dockerfile"},
		{name: "no_module", files: map[string]string{"Dockerfile": dockerfile, "a/go.mod": module}, code: 1, err: "b/go.mod"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for name, content := range tt.files {
				writeFile(t, dir, name, content)
			}

			got := runWithFakes(t, dir, "scripts/check-go-release.sh", nil, nil, "1.27.5", "a/go.mod", "b/go.mod")
			if got.code != tt.code || !strings.Contains(got.stderr, tt.err) {
				t.Errorf("check-go-release.sh exit = %d, stderr %q, want %d and %q", got.code, got.stderr, tt.code, tt.err)
			}
		})
	}
}

// A go.mod without a go line leaves the Makefile's variable empty, which must
// not pass for a release that every file names.
func TestCheckGoReleaseFailsWithoutRelease(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{nil, {"", "a/go.mod"}} {
		if got := runWithFakes(t, t.TempDir(), "scripts/check-go-release.sh", nil, nil, args...); got.code == 0 {
			t.Errorf("check-go-release.sh(%q) exit = 0, want nonzero", args)
		}
	}
}
