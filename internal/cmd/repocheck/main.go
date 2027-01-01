// Repocheck enforces the repository conventions that no linter covers:
//
//   - every requirement ID is defined once under docs/requirements, by a list
//     item that starts with it and its clause, as in "- REQ-PKCE-4 (RFC 7636
//     §4.6): …"; is cited in a comment of at least one test file; and is
//     defined if a test, or another entry, names it;
//   - every to-do comment in Go code names its issue, as in TODO(#123);
//   - every path that AGENTS.md or a file of .claude/rules names in a code
//     span, from a directory of the root or by its trailing slash or file
//     extension, exists, except in a rule file that belongs to the template;
//   - every relative link in a Markdown file leads to a file, and to a
//     heading of it if the link names one, and every survey of docs/research
//     that any file names by its path exists, except in an eval case of a
//     skill, which is about an invented project;
//   - every YAML file that names a postgres image names the same one, so that
//     the tests, the conformance suite and the examples run on one.
//
// It reads the files Git tracks and those it neither tracks nor ignores,
// prints one line per violation and exits with status 1 if there are any.
//
// Usage:
//
//	go run ./internal/cmd/repocheck
package main

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"syscall"
)

var (
	reqID   = regexp.MustCompile(`\bREQ-[A-Z0-9]+(?:-[A-Z0-9]+)*\b`)
	reqItem = regexp.MustCompile(`(?m)^[ \t]*- (REQ-[A-Z0-9]+(?:-[A-Z0-9]+)*) \(`)
	todo    = regexp.MustCompile(`\bTODO\b(\(#[0-9]+\))?`)

	// A survey's path from the root, not the end of a longer path or URL.
	survey = regexp.MustCompile(`(?:^|[^\w/.-])(docs/research/[\w.-]+\.md)\b`)
	// A file of an eval case, as opposed to one beside the cases.
	evalCase = regexp.MustCompile(`^\.claude/skills/[^/]+/evals/[^/]+/`)
	// The value of an image key in a Compose file or a workflow.
	image = regexp.MustCompile(`(?m)^\s*(?:-\s+)?image:\s*["']?([^\s"'#]+)`)
)

func main() {
	files, err := listFiles()
	if err != nil {
		fmt.Fprintf(os.Stderr, "repocheck: %v\n", err)
		os.Exit(2)
	}
	problems, err := check(os.DirFS("."), files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "repocheck: %v\n", err)
		os.Exit(2)
	}
	for _, p := range problems {
		fmt.Println(p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}

// listFiles returns the files of the working tree, those Git tracks and the
// new ones it does not ignore, by their path from the current directory.
func listFiles() ([]string, error) {
	out, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output() //nolint:noctx // A one-shot command with nothing to cancel it.
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// A repository is what the checks have read so far.
type repository struct {
	sources  map[string]string // the content of each file read, by path
	exists   map[string]bool   // every file and every directory that holds one
	problems []string
}

func (r *repository) report(format string, args ...any) {
	r.problems = append(r.problems, fmt.Sprintf(format, args...))
}

// check reads files, paths in fsys, and returns their violations, sorted.
// One that is not there, deleted or replaced by a directory or a file in its
// path but not yet removed from Git's index, is left out, and so is another
// repository inside this one, which Git lists as a directory with a trailing
// slash.
func check(fsys fs.FS, files []string) ([]string, error) {
	r := &repository{sources: make(map[string]string), exists: make(map[string]bool)}
	for _, name := range files {
		if strings.HasSuffix(name, "/") {
			continue
		}
		info, err := fs.Stat(fsys, name)
		// ENOTDIR: a directory of its path is now a file.
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			continue
		} else if err != nil {
			return nil, err
		}
		for p := name; p != "."; p = path.Dir(p) {
			r.exists[p] = true
		}
		if info.IsDir() || !isText(name) {
			continue
		}
		src, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		r.sources[name] = string(src)
	}

	cited, err := r.checkGo()
	if err != nil {
		return nil, err
	}
	r.checkRequirements(cited)
	r.checkPaths()
	r.checkLinks()
	r.checkPostgres()
	slices.Sort(r.problems)
	return r.problems, nil
}

// isText reports whether a check reads the file at name.
func isText(name string) bool {
	switch path.Ext(name) {
	case ".go", ".json", ".jsonc", ".md", ".mk", ".sh", ".sql", ".yaml", ".yml":
		return true
	}
	base := path.Base(name)
	return base == "Makefile" || base == "Dockerfile"
}

// checkGo checks the to-do comments of every Go file and returns the
// requirement IDs the comments of the test files cite, each with the first
// file that does.
func (r *repository) checkGo() (cited map[string]string, err error) {
	cited = make(map[string]string)
	for _, name := range r.sorted() {
		if path.Ext(name) != ".go" || skipGo(name) {
			continue
		}
		var citing map[string]string
		if strings.HasSuffix(name, "_test.go") {
			citing = cited
		}
		found, err := comments(name, []byte(r.sources[name]), citing)
		if err != nil {
			return nil, err
		}
		r.problems = append(r.problems, found...)
	}
	return cited, nil
}

// checkRequirements checks the definitions under docs/requirements against
// each other and against the IDs the tests cite.
func (r *repository) checkRequirements(cited map[string]string) {
	defined := make(map[string]string) // requirement ID → where it is defined
	named := make(map[string]string)   // requirement ID → where docs/requirements first names it
	for _, name := range r.sorted() {
		if !strings.HasPrefix(name, "docs/requirements/") || path.Ext(name) != ".md" {
			continue
		}
		src := r.sources[name]
		for _, m := range reqItem.FindAllStringSubmatchIndex(src, -1) {
			id, at := src[m[2]:m[3]], position(name, src, m[2])
			if first, ok := defined[id]; ok {
				r.report("%s: %s is already defined at %s", at, id, first)
				continue
			}
			defined[id] = at
			if _, ok := cited[id]; !ok {
				r.report("%s: %s is not cited by any test", at, id)
			}
		}
		for _, m := range reqID.FindAllStringIndex(src, -1) {
			if id := src[m[0]:m[1]]; named[id] == "" {
				named[id] = position(name, src, m[0])
			}
		}
	}
	for id, at := range named {
		if _, ok := defined[id]; !ok {
			r.report("%s: %s is not defined: no list item starts %q", at, id, "- "+id+" (")
		}
	}
	for id, name := range cited {
		if _, ok := defined[id]; !ok {
			r.report("%s: %s is not defined under docs/requirements", name, id)
		}
	}
}

// checkPostgres checks that every postgres image is the first one's.
func (r *repository) checkPostgres() {
	var first, firstAt string
	for _, name := range r.sorted() {
		if ext := path.Ext(name); ext != ".yml" && ext != ".yaml" {
			continue
		}
		src := r.sources[name]
		for _, m := range image.FindAllStringSubmatchIndex(src, -1) {
			ref := src[m[2]:m[3]]
			repo, _, _ := strings.Cut(ref, "@")
			repo, _, _ = strings.Cut(path.Base(repo), ":")
			switch at := position(name, src, m[2]); {
			case repo != "postgres":
			case first == "":
				first, firstAt = ref, at
			case ref != first:
				r.report("%s: the postgres image is %s, but %s at %s", at, ref, first, firstAt)
			}
		}
	}
}

// sorted returns the names of the files read, sorted.
func (r *repository) sorted() []string {
	return slices.Sorted(maps.Keys(r.sources))
}

// skipGo reports whether the Go file at name is in a directory that holds
// nothing the conventions apply to: a hidden one, test fixtures or vendored
// code.
func skipGo(name string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(name), "/"), func(dir string) bool {
		return dir != "." && strings.HasPrefix(dir, ".") || dir == "testdata" || dir == "vendor"
	})
}

// comments checks the comments of a Go file. It returns a violation for each
// to-do comment that does not name an issue and, if cited is non-nil, records
// the requirement IDs the comments mention, keeping the first path seen.
// String literals are not comments, so test fixtures cannot cite a
// requirement by accident.
func comments(name string, src []byte, cited map[string]string) ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var problems []string
	for _, group := range f.Comments {
		for _, c := range group.List {
			if cited != nil {
				for _, id := range reqID.FindAllString(c.Text, -1) {
					if _, ok := cited[id]; !ok {
						cited[id] = name
					}
				}
			}
			for _, m := range todo.FindAllStringSubmatch(c.Text, -1) {
				if m[1] == "" {
					problems = append(problems, fmt.Sprintf("%s: TODO must name its issue, as in TODO(#123)", fset.Position(c.Pos())))
				}
			}
		}
	}
	return problems, nil
}

// position returns name and the line of src that offset is on.
func position(name, src string, offset int) string {
	return fmt.Sprintf("%s:%d", name, 1+strings.Count(src[:offset], "\n"))
}
