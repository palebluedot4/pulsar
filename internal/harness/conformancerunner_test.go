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

// The fakes of the commands conformance/runner/run.sh runs. python3 stands
// for both of its uses: with -c it is the readiness probe, which succeeds
// once it has been asked as often as the file ready says; otherwise it is
// the suite's runner, which logs its arguments and fails with status 3. date
// is a clock that sleep alone moves, 20 times as far as it is asked to, so
// that no test waits.
const (
	fakePython = `#!/bin/sh
bin=$(dirname "$0")
if [ "$1" = -c ]; then
	echo "$3" >>"$bin/probes"
	[ "$(wc -l <"$bin/probes")" -ge "$(cat "$bin/ready")" ]
	exit
fi
printf '%s\n' "$@" >"$bin/suite"
exit 3
`
	fakeDate  = "#!/bin/sh\n" + `cat "$(dirname "$0")/clock"` + "\n"
	fakeSleep = "#!/bin/sh\n" + `clock=$(dirname "$0")/clock` + "\n" + `echo $(($(cat "$clock") + 20 * $1)) >"$clock"` + "\n"
)

// runConformance runs conformance/runner/run.sh with a pulsar that is ready
// at the given probe. It returns the exit status, standard error, the number
// of probes and the arguments the suite's runner got, none if it never ran.
// fakes replaces the fakes of the commands it names.
func runConformance(t *testing.T, ready int, fakes map[string]string) (code int, stderr string, probes int, suite []string) {
	t.Helper()
	bin := t.TempDir()
	for name, content := range map[string]string{"python3": fakePython, "date": fakeDate, "sleep": fakeSleep} {
		writeFake(t, filepath.Join(bin, name), content)
	}
	for name, content := range fakes {
		writeFake(t, filepath.Join(bin, name), content)
	}
	for name, content := range map[string]string{"clock": "1000\n", "ready": strconv.Itoa(ready)} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// The runner's Dockerfile copies it so, and makes it executable.
	b, err := os.ReadFile("../../conformance/runner/run.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(t.TempDir(), "run.sh")
	writeFake(t, script, string(b))
	cmd := scriptCommand(t, script, []string{pathFirst(bin)})
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	code = exitStatus(t, cmd.Run())

	b, err = os.ReadFile(filepath.Join(bin, "probes"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	probes = strings.Count(string(b), "https://pulsar:9443/readyz\n")
	b, err = os.ReadFile(filepath.Join(bin, "suite"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return code, errOut.String(), probes, strings.Fields(string(b))
}

// make conformance runs the script for real on every pull request, but with
// a pulsar that becomes ready; these are the paths it does not take.
func TestConformanceRunnerGivesUpWaiting(t *testing.T) {
	t.Parallel()
	code, stderr, probes, suite := runConformance(t, 1000, nil)

	if code != 1 {
		t.Errorf("run.sh with pulsar never ready exit = %d, want 1", code)
	}
	if want := "pulsar was not ready"; !strings.Contains(stderr, want) {
		t.Errorf("run.sh with pulsar never ready stderr = %q, want it to contain %q", stderr, want)
	}
	if probes != 4 {
		t.Errorf("run.sh with pulsar never ready probed %d times, want 4: at once and every 20 seconds until 60 have passed", probes)
	}
	if len(suite) != 0 {
		t.Errorf("run.sh with pulsar never ready ran the suite with %q, want it not run", suite)
	}
}

func TestConformanceRunnerRunsSuiteOnceReady(t *testing.T) {
	t.Parallel()
	code, stderr, probes, suite := runConformance(t, 3, nil)

	if code != 3 {
		t.Errorf("run.sh exit = %d, want 3, the suite's own; stderr:\n%s", code, stderr)
	}
	if probes != 3 {
		t.Errorf("run.sh probed %d times, want 3", probes)
	}
	if len(suite) == 0 || suite[0] != "/suite/run-test-plan.py" {
		t.Errorf("run.sh ran %q, want /suite/run-test-plan.py first", suite)
	}
}

// Without a clock the wait has no end, and without sleep it spins: either must
// stop the run before the suite starts.
func TestConformanceRunnerStopsWhenItCannotWait(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"date", "sleep"} {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()
			code, stderr, _, suite := runConformance(t, 3, map[string]string{tool: "#!/bin/sh\nexit 1\n"})

			if code == 0 {
				t.Errorf("run.sh with a failing %s exit = 0, want nonzero; stderr:\n%s", tool, stderr)
			}
			if len(suite) != 0 {
				t.Errorf("run.sh with a failing %s ran the suite with %q, want it not run", tool, suite)
			}
		})
	}
}
