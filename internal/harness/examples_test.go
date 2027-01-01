package harness

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// fakeExamplesGo stands for the go that runs the examples' tests.
const fakeExamplesGo = fakeStep + `
echo "go $*" >>"$CALLS"
echo "issuer $PULSAR_EXAMPLES_ISSUER, rotate $PULSAR_EXAMPLES_ROTATE"
step test
`

func TestExamples(t *testing.T) {
	t.Parallel()
	const (
		down = "docker down --volumes --remove-orphans --timeout 0"
		up   = "docker up --build --detach"
		test = "go -C examples test -race -count=1 -timeout 10m ./..."
		logs = "docker logs --no-color"
	)
	tests := []struct {
		name  string
		env   []string
		code  int
		calls []string
	}{
		{name: "tests_pass", calls: []string{down, up, test, down}},
		{name: "tests_fail", env: []string{"FAIL=test"}, code: 7, calls: []string{down, up, test, logs, down}},
		{name: "stack_does_not_start", env: []string{"FAIL=up"}, code: 7, calls: []string{down, up, logs, down}},
		{name: "last_stack_stays", env: []string{"FAIL=down"}, code: 7, calls: []string{down}},
		{name: "logs_not_printed", env: []string{"FAIL=test logs"}, code: 7, calls: []string{down, up, test, logs, down}},
		{name: "interrupted", env: []string{"SIGNAL=INT", "SIGNAL_AT=test"}, code: 130, calls: []string{down, up, test, logs, down}},
		{name: "terminated", env: []string{"SIGNAL=TERM", "SIGNAL_AT=test"}, code: 143, calls: []string{down, up, test, logs, down}},
		{name: "interrupted_while_cleaning_up", env: []string{"FAIL=test", "SIGNAL=INT", "SIGNAL_AT=logs"}, code: 7, calls: []string{down, up, test, logs, down}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := runWithFakes(t, t.TempDir(), "scripts/examples.sh",
				map[string]string{"docker": fakeDocker, "go": fakeExamplesGo}, append([]string{"PULSAR_VERSION=v1.2.3"}, tt.env...))

			if got.code != tt.code {
				t.Errorf("examples.sh exit = %d, want %d; stderr:\n%s", got.code, tt.code, got.stderr)
			}
			if diff := cmp.Diff(tt.calls, got.calls); diff != "" {
				t.Errorf("examples.sh calls mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// The tests reach pulsar where the stack publishes it, and rotate its key with
// a command that works from their own directory.
func TestExamplesEnvironment(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	got := runWithFakes(t, dir, "scripts/examples.sh",
		map[string]string{"docker": fakeDocker, "go": fakeExamplesGo}, []string{"PULSAR_VERSION=v1.2.3"})

	for _, want := range []string{
		"version v1.2.3, secret ",
		"issuer http://127.0.0.1:9080, rotate docker compose --file '",
		dir + "/examples/compose.yaml' exec -T pulsar /pulsar keys rotate\n",
	} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("examples.sh stdout = %q, want it to contain %q", got.stdout, want)
		}
	}
}

func TestExamplesFailsWithoutVersion(t *testing.T) {
	t.Parallel()
	got := runWithFakes(t, t.TempDir(), "scripts/examples.sh", map[string]string{"docker": fakeDocker, "go": fakeExamplesGo}, nil)

	if got.code == 0 || !strings.Contains(got.stderr, "PULSAR_VERSION") {
		t.Errorf("examples.sh without PULSAR_VERSION exit = %d, stderr %q, want nonzero and the variable's name", got.code, got.stderr)
	}
	if len(got.calls) != 0 {
		t.Errorf("examples.sh without PULSAR_VERSION called %q, want nothing started", got.calls)
	}
}
