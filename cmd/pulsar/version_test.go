package main

import "testing"

// `pulsar version`, with no configuration at all, prints the version the
// build set, on a line of its own.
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
