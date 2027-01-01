package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
)

func TestCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files fstest.MapFS
		want  []string
	}{
		{
			name: "requirement_cited_by_a_test",
			files: fstest.MapFS{
				"docs/requirements/pkce.md": file("- REQ-PKCE-1 (RFC 7636 §4.6): The server MUST reject a mismatched verifier."),
				"internal/oidc/pkce_test.go": file(
					"package oidc\n\n// REQ-PKCE-1\nfunc TestVerifier() {}\n"),
			},
			want: nil,
		},
		{
			name: "requirement_without_a_test",
			files: fstest.MapFS{
				"docs/requirements/pkce.md": file("- REQ-PKCE-1 (§4.6): …\n- REQ-PKCE-2 (§4.6): …"),
				"internal/oidc/pkce_test.go": file(
					"package oidc\n\n// REQ-PKCE-1\nfunc TestVerifier() {}\n"),
			},
			want: []string{"docs/requirements/pkce.md:2: REQ-PKCE-2 is not cited by any test"},
		},
		{
			name: "test_cites_an_undefined_requirement",
			files: fstest.MapFS{
				"internal/oidc/pkce_test.go": file(
					"package oidc\n\n// REQ-PKCE-9\nfunc TestVerifier() {}\n"),
			},
			want: []string{"internal/oidc/pkce_test.go: REQ-PKCE-9 is not defined under docs/requirements"},
		},
		{
			name: "a_citation_outside_tests_does_not_count",
			files: fstest.MapFS{
				"docs/requirements/pkce.md": file("- REQ-PKCE-1 (§4.6): …"),
				"internal/oidc/pkce.go":     file("package oidc\n\n// REQ-PKCE-1\nfunc verify() {}\n"),
			},
			want: []string{"docs/requirements/pkce.md:1: REQ-PKCE-1 is not cited by any test"},
		},
		{
			name: "a_string_literal_in_a_test_does_not_cite",
			files: fstest.MapFS{
				"docs/requirements/pkce.md": file("- REQ-PKCE-1 (§4.6): …"),
				"internal/oidc/pkce_test.go": file(
					"package oidc\n\nvar fixture = \"REQ-PKCE-1\"\n"),
			},
			want: []string{"docs/requirements/pkce.md:1: REQ-PKCE-1 is not cited by any test"},
		},
		{
			// Another entry's mention once hid a definition that was
			// deleted.
			name: "a_mention_is_not_a_definition",
			files: fstest.MapFS{
				"docs/requirements/pkce.md": file("- REQ-PKCE-1 (§4.6): …\n  See REQ-PKCE-2.\n- REQ-PKCE-3: no clause\n"),
				"internal/oidc/pkce_test.go": file(
					"package oidc\n\n// REQ-PKCE-1, REQ-PKCE-2\nfunc TestVerifier() {}\n"),
			},
			want: []string{
				`docs/requirements/pkce.md:2: REQ-PKCE-2 is not defined: no list item starts "- REQ-PKCE-2 ("`,
				`docs/requirements/pkce.md:3: REQ-PKCE-3 is not defined: no list item starts "- REQ-PKCE-3 ("`,
				"internal/oidc/pkce_test.go: REQ-PKCE-2 is not defined under docs/requirements",
			},
		},
		{
			name: "a_requirement_defined_twice",
			files: fstest.MapFS{
				"docs/requirements/a.md": file("# A\n\n- REQ-PKCE-1 (§4.6): …\n"),
				"docs/requirements/b.md": file("- REQ-PKCE-1 (§4.7): …\n  - REQ-PKCE-1 (§4.8): …\n"),
				"internal/oidc/pkce_test.go": file(
					"package oidc\n\n// REQ-PKCE-1\nfunc TestVerifier() {}\n"),
			},
			want: []string{
				"docs/requirements/b.md:1: REQ-PKCE-1 is already defined at docs/requirements/a.md:3",
				"docs/requirements/b.md:2: REQ-PKCE-1 is already defined at docs/requirements/a.md:3",
			},
		},
		{
			name: "to_do_comments",
			files: fstest.MapFS{
				"a.go": file("package a\n\n// TODO(#12): fine.\n// TODO: no issue.\n/* TODO(alice) */\nvar s = \"TODO\"\n"),
			},
			want: []string{
				"a.go:4:1: TODO must name its issue, as in TODO(#123)",
				"a.go:5:1: TODO must name its issue, as in TODO(#123)",
			},
		},
		{
			name: "hidden_directories_and_fixtures_are_skipped",
			files: fstest.MapFS{
				".claude/x.go":       file("package x\n\n// TODO: ignored.\n"),
				"pkg/testdata/y.go":  file("package y\n\n// TODO: ignored.\n"),
				"vendor/v/v.go":      file("package v\n\n// TODO: ignored.\n"),
				"docs/other/note.md": file("REQ-NOT-A-DEFINITION"),
			},
			want: nil,
		},
		{
			name: "paths_in_the_instructions",
			files: fstest.MapFS{
				"AGENTS.md": file("`cmd/a/`, `cmd/gone/`, `cmd/a/main.go` and `docs/gone.md`; `cmd/gone2`, `cmd/a`; " +
					"not `testing/synctest`, `make check` or `/code-review`.\n\n```sh\n`in/a/fence.md`\n```\n"),
				".claude/rules/go.md":  file("---\npaths:\n  - \"**/*.go\"\n---\n\nSee `cmd/gone.go` and `AGENTS.md`.\n"),
				".claude/rules/any.md": file("This file belongs to the template: do not edit it.\n\nOne command: `main.go`.\n"),
				"README.md":            file("`docs/gone.md`, which only the instructions may not name.\n"),
				"cmd/a/main.go":        file("package main\n"),
			},
			want: []string{
				".claude/rules/go.md:6: cmd/gone.go does not exist",
				"AGENTS.md:1: cmd/gone/ does not exist",
				"AGENTS.md:1: cmd/gone2 does not exist",
				"AGENTS.md:1: docs/gone.md does not exist",
			},
		},
		{
			name: "links_to_files",
			files: fstest.MapFS{
				"docs/a.md": file("[b](b.md), [up](../README.md), [dir](sub/), [root](..), ![pic](pic.png),\n" +
					"[gone](gone.md), [wrapped\ntext](gone2.md) and [angled](<gone3.md>).\n" +
					"[web](https://example.com/gone.md), [mail](mailto:a@example.com).\n" +
					"`[code](gone.md)`\n\n~~~md\n[fence](gone.md)\n~~~\n\n[ref]: gone4.md\n[^1]: Note.\n"),
				"docs/b.md":     file(""),
				"docs/pic.png":  file(""),
				"docs/sub/c.md": file(""),
				"README.md":     file(""),
			},
			want: []string{
				"docs/a.md:11: link to gone4.md: docs/gone4.md does not exist",
				"docs/a.md:2: link to gone.md: docs/gone.md does not exist",
				"docs/a.md:3: link to gone2.md: docs/gone2.md does not exist",
				"docs/a.md:3: link to gone3.md: docs/gone3.md does not exist",
			},
		},
		{
			name: "backticks_around_links",
			files: fstest.MapFS{
				"a.md": file("A stray ` here.\n\n[1](gone1.md)\n\n`code` and `` a ` [no](gone.md) ``\n" +
					"- a stray `\n- [2](gone2.md) `code`\n\n" +
					"\\`[3](gone3.md)\\`, `wrapped\n[no](gone.md)`\n\n" +
					"```[no](gone.md)``` starts a line\n\n[4](gone4.md)\n\n" +
					"```md\n```go\n[no](gone.md)\n```\n\n[5](gone5.md)\n"),
			},
			want: []string{
				"a.md:14: link to gone4.md: gone4.md does not exist",
				"a.md:21: link to gone5.md: gone5.md does not exist",
				"a.md:3: link to gone1.md: gone1.md does not exist",
				"a.md:7: link to gone2.md: gone2.md does not exist",
				"a.md:9: link to gone3.md: gone3.md does not exist",
			},
		},
		{
			name: "fences_in_lists",
			files: fstest.MapFS{
				"a.md": file("- ```sh\n  [no](gone.md)\n  ```\n\n[1](gone1.md), [later](#later)\n\n" +
					"> 1. ~~~\n>    [no](gone.md)\n>    ~~~\n\n[2](gone2.md)\n\n" +
					"```md\n- ```\n[no](gone.md)\n```\n\n## Later\n\n[3](gone3.md)\n"),
			},
			want: []string{
				"a.md:11: link to gone2.md: gone2.md does not exist",
				"a.md:20: link to gone3.md: gone3.md does not exist",
				"a.md:5: link to gone1.md: gone1.md does not exist",
			},
		},
		{
			name: "links_to_headings",
			files: fstest.MapFS{
				"a.md": file("[1](b.md#one), [2](b.md#one-1), [3](b.md#use-gofmt--fast), [4](b.md#a_b-é), [5](b.md#a-link),\n" +
					"[6](#here), [7](main.go#L3)\n\n# Here\n\n" +
					"[8](b.md#two), [9](b.md#one-2), [10](b.md#in-a-fence), [11](#there)\n"),
				"b.md":    file("# One\n\n## One\n\n### Use `gofmt` — fast! ###\n\n## a_b É\n\n## [A link](a.md)\n\n```\n# In a fence\n```\n"),
				"main.go": file("package main\n"),
			},
			want: []string{
				"a.md:6: link to #there: a.md has no heading with that anchor",
				"a.md:6: link to b.md#in-a-fence: b.md has no heading with that anchor",
				"a.md:6: link to b.md#one-2: b.md has no heading with that anchor",
				"a.md:6: link to b.md#two: b.md has no heading with that anchor",
			},
		},
		{
			name: "surveys_named_by_path",
			files: fstest.MapFS{
				surveys + "a.md":                         file("(`" + surveys + "gone.md`, `" + surveys + "a.md`)\n"),
				"a.go":                                   file("package a\n\n// See " + surveys + "gone.md.\n"),
				"a.sql":                                  file("-- " + surveys + "gone.md\n"),
				"Makefile":                               file("# https://example.com/" + surveys + "gone.md\n# " + surveys + "gone.md\n"),
				"project.mk":                             file("# " + surveys + "gone.md\n"),
				".claude/skills/s/evals/case/fixture.sh": file("# " + surveys + "gone.md\n"),
				".claude/skills/s/evals/results.md":      file(surveys + "gone.md\n"),
			},
			want: []string{
				".claude/skills/s/evals/results.md:1: " + surveys + "gone.md does not exist",
				"Makefile:2: " + surveys + "gone.md does not exist",
				"a.go:3: " + surveys + "gone.md does not exist",
				"a.sql:1: " + surveys + "gone.md does not exist",
				surveys + "a.md:1: " + surveys + "gone.md does not exist",
				"project.mk:1: " + surveys + "gone.md does not exist",
			},
		},
		{
			name: "postgres_images",
			files: fstest.MapFS{
				".github/workflows/ci.yml": file("jobs:\n  a:\n    services:\n      db:\n        image: postgres:18.7@sha256:aa\n"),
				"a/compose.yaml":           file("services:\n  db:\n    image: \"postgres:18.7@sha256:aa\" # the same\n  mongo:\n    image: mongo:8\n"),
				"b/compose.yaml":           file("services:\n  db:\n    image: postgres:18.7@sha256:bb\n  other:\n    image: docker.io/library/postgres:18.8\n"),
			},
			want: []string{
				"b/compose.yaml:3: the postgres image is postgres:18.7@sha256:bb, but postgres:18.7@sha256:aa at .github/workflows/ci.yml:5",
				"b/compose.yaml:5: the postgres image is docker.io/library/postgres:18.8, but postgres:18.7@sha256:aa at .github/workflows/ci.yml:5",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := check(tt.files, slices.Collect(maps.Keys(tt.files)))
			if err != nil {
				t.Fatalf("check() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("check() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// A file Git still lists but that is gone from the working tree is one that
// is being deleted: it is not read, and nothing may lead to it.
func TestCheckDeletedFile(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{"README.md": file("[a](a.md)\n")}

	got, err := check(files, []string{"README.md", "a.md"})
	if err != nil {
		t.Fatalf("check() error = %v", err)
	}
	if diff := cmp.Diff([]string{"README.md:1: link to a.md: a.md does not exist"}, got); diff != "" {
		t.Errorf("check() mismatch (-want +got):\n%s", diff)
	}
}

// Git lists another repository in the working tree, a clone or a worktree, as
// one directory. Its files are not this repository's. The directory is a real
// one, since os.DirFS refuses a trailing slash and fstest.MapFS only does not
// find it.
func TestCheckNestedRepository(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("[a](nested/)\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := check(os.DirFS(dir), []string{"README.md", "nested/"})
	if err != nil {
		t.Fatalf("check() error = %v", err)
	}
	want := []string{"README.md:1: link to nested/: nested does not exist"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("check() mismatch (-want +got):\n%s", diff)
	}
}

// Git goes on listing a file whose directory was replaced by a file, or that
// was replaced by a directory, until the change is staged.
func TestCheckReplacedFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "b.md"), 0o750); err != nil {
		t.Fatal(err)
	}

	got, err := check(os.DirFS(dir), []string{"a", "a/main.go", "b.md"})
	if err != nil {
		t.Fatalf("check() error = %v", err)
	}
	if len(got) > 0 {
		t.Errorf("check() = %q, want no problems", got)
	}
}

// surveys is the directory of the surveys, kept apart from the names of
// those that do not exist: repocheck reads this file too.
const surveys = "docs/research/"

func file(s string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(s)}
}
