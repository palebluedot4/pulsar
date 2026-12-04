// Package harness tests the harness scripts: the Stop and format hooks in
// .claude/hooks, and the commit message check, the plugin setup and the
// mutant runner in scripts. It has no code of its own: the scripts are the
// subject, and Go's test runner is what keeps them honest.
package harness
