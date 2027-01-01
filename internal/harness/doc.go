// Package harness tests pulsar's own scripts: those in scripts/ and the
// conformance suite's runner in conformance/runner. It has no code of its own:
// the scripts are the subject, and Go's test runner is what keeps them honest.
// The template's scripts, in scripts/harness/ and .claude/hooks/, have their
// tests in the template.
package harness
