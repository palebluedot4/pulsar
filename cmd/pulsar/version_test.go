package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// `pulsar version`, with no configuration at all, prints the version the
// build set, on a line of its own. This checks the command; that a build
// sets the version is TestBuildStampsVersion's to check.
func TestRunVersion(t *testing.T) {
	t.Parallel()

	out, err := runWithoutConfig(t, "version")
	if err != nil {
		t.Fatalf("run(version) = %v, want nil", err)
	}
	if want := version + "\n"; out != want {
		t.Errorf("run(version) printed %q, want %q", out, want)
	}
}

// A binary built with -ldflags "-X main.version=...", as the Dockerfile
// builds pulsar, prints that version: the linker ignores -X for a variable
// that is renamed or made a constant, which no test of run would notice.
func TestBuildStampsVersion(t *testing.T) {
	t.Parallel()

	const stamped = "v0.0.0-test"
	bin := filepath.Join(t.TempDir(), "pulsar")
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags=-X main.version="+stamped, "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	out, err := exec.CommandContext(t.Context(), bin, "version").Output()
	if err != nil {
		t.Fatalf("pulsar version: %v", err)
	}
	if got, want := string(out), stamped+"\n"; got != want {
		t.Errorf("pulsar version printed %q, want %q", got, want)
	}
}
