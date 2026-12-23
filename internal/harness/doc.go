// Package harness tests the harness scripts: the Stop and format hooks in
// .claude/hooks, the commit-msg hook in .githooks, those in scripts, and the
// conformance suite's runner in conformance/runner. It has no code of its
// own: the scripts are the subject, and Go's test runner is what keeps them
// honest.
package harness
