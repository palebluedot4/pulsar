package main

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// These read the part of Markdown that this repository's documents use, line
// by line, and not all of CommonMark: a code block made by indentation, for
// one, is read as text. If they miss something again, a Markdown parser should
// take their place.
var (
	// A code fence, after the markers of the quotations and list items that
	// start on its line.
	fence    = regexp.MustCompile("^[ \\t]*((?:>[ \\t]*|(?:[-*+]|[0-9]+[.)])[ \\t]+)*)(```+|~~~+)(.*)")
	backtick = regexp.MustCompile("`+")
	heading  = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	// Where a paragraph ends, and with it any code span: a blank line, or one
	// that starts a list item, a heading, a quotation or a table's row.
	blockEnd = regexp.MustCompile(`\n[ \t]*(?:\n|[-*+][ \t]|[0-9]+[.)][ \t]|#{1,6}[ \t]|>|\|)`)
	linkText = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)

	// The target of an inline link or image, and of a reference
	// definition, which a footnote's, "[^1]: …", is not. A target may be on
	// the line after its link's text.
	inlineLink    = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)`)
	referenceLink = regexp.MustCompile(`(?m)^ {0,3}\[[^\]^][^\]]*\]:\s*<?([^\s>]+)`)

	// What may be a path in a code span: words and dots between slashes.
	pathLike = regexp.MustCompile("`([\\w.-]+(?:/[\\w.-]+)*/?)`")
	// The end of one that is a path wherever it starts: the slash a
	// directory is written with here, or a file name extension.
	pathEnd = regexp.MustCompile(`(?:/|\.(?:go|json|jsonc|md|mod|sh|sql|yaml|yml))$`)
)

// templateRule is what a rule file from the template says of itself. Such a
// file is written for any project, so a path in it is an example.
const templateRule = "This file belongs to the template"

// checkPaths checks the paths named in the instructions agents act on.
func (r *repository) checkPaths() {
	for _, name := range r.sorted() {
		rule := strings.HasPrefix(name, ".claude/rules/") && path.Ext(name) == ".md" &&
			!strings.Contains(r.sources[name], templateRule)
		if name != "AGENTS.md" && !rule {
			continue
		}
		src := withoutFences(r.sources[name])
		for _, m := range pathLike.FindAllStringSubmatchIndex(src, -1) {
			p := src[m[2]:m[3]]
			// One such as testing/synctest, whose first directory is not
			// here, is an import path.
			dir, _, nested := strings.Cut(p, "/")
			isPath := pathEnd.MatchString(p) || nested && r.exists[dir]
			if isPath && !r.exists[path.Clean(p)] {
				r.report("%s: %s does not exist", position(name, src, m[2]), p)
			}
		}
	}
}

// checkLinks checks the relative links of every Markdown file, and every
// mention of a survey.
func (r *repository) checkLinks() {
	anchors := make(map[string]map[string]bool) // by file, filled as links name them
	for _, name := range r.sorted() {
		src := r.sources[name]
		if evalCase.MatchString(name) {
			continue
		}
		for _, m := range survey.FindAllStringSubmatchIndex(src, -1) {
			if p := src[m[2]:m[3]]; !r.exists[p] {
				r.report("%s: %s does not exist", position(name, src, m[2]), p)
			}
		}
		if path.Ext(name) != ".md" {
			continue
		}
		prose := withoutCodeSpans(withoutFences(src))
		for _, re := range []*regexp.Regexp{inlineLink, referenceLink} {
			for _, m := range re.FindAllStringSubmatchIndex(prose, -1) {
				if problem := r.checkLink(name, prose[m[2]:m[3]], anchors); problem != "" {
					r.report("%s: %s", position(name, prose, m[2]), problem)
				}
			}
		}
	}
}

// checkLink returns what is wrong with a link in the file name to target, or
// "" if nothing is or it leads out of the repository.
func (r *repository) checkLink(name, target string, anchors map[string]map[string]bool) string {
	u, err := url.Parse(target)
	if err != nil {
		return fmt.Sprintf("link to %s: %v", target, err)
	}
	if u.Scheme != "" || u.Host != "" {
		return ""
	}
	to := name
	if u.Path != "" {
		to = path.Join(path.Dir(name), u.Path)
	}
	if to != "." && !r.exists[to] {
		return fmt.Sprintf("link to %s: %s does not exist", target, to)
	}
	src, ok := r.sources[to]
	if u.Fragment == "" || !ok || path.Ext(to) != ".md" {
		return ""
	}
	if anchors[to] == nil {
		anchors[to] = headingAnchors(src)
	}
	if !anchors[to][u.Fragment] {
		return fmt.Sprintf("link to %s: %s has no heading with that anchor", target, to)
	}
	return ""
}

// headingAnchors returns the anchors GitHub gives the headings of a Markdown
// file: the text in lower case, with spaces as hyphens and without
// punctuation, and -1, -2 and so on added to one that repeats.
func headingAnchors(src string) map[string]bool {
	anchors := make(map[string]bool)
	seen := make(map[string]int)
	for line := range strings.Lines(withoutFences(src)) {
		m := heading.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if m == nil {
			continue
		}
		anchor := strings.Map(func(c rune) rune {
			switch {
			case c == ' ':
				return '-'
			case c == '-' || c == '_' || unicode.IsLetter(c) || unicode.IsNumber(c) || unicode.IsMark(c):
				return unicode.ToLower(c)
			}
			return -1
		}, linkText.ReplaceAllString(m[1], "$1"))
		n := seen[anchor]
		seen[anchor]++
		if n > 0 {
			anchor = fmt.Sprintf("%s-%d", anchor, n)
		}
		anchors[anchor] = true
	}
	return anchors
}

// withoutFences returns src with its fenced code blocks blanked.
func withoutFences(src string) string {
	var b strings.Builder
	var open string // the fence that opened the block the line is in, if any
	for line := range strings.Lines(src) {
		m := fence.FindStringSubmatch(line)
		switch {
		// A line such as "```x``` is code" starts with a code span.
		case open == "" && (m == nil || m[2][0] == '`' && strings.Contains(m[3], "`")):
			b.WriteString(line)
			continue
		case open == "":
			open = m[2]
		// A list item's marker does not come before a closing fence.
		case m != nil && strings.Trim(m[1], "> \t") == "" &&
			strings.HasPrefix(m[2], open) && strings.TrimSpace(m[3]) == "":
			open = ""
		}
		b.WriteString(blank(line))
	}
	return b.String()
}

// withoutCodeSpans returns src with its code spans blanked. A span ends at a
// run of as many backticks as opened it, in the same paragraph; without one,
// the backticks are text, and so is one after a backslash.
func withoutCodeSpans(src string) string {
	var b strings.Builder
	for {
		open := backtick.FindStringIndex(src)
		if open == nil {
			b.WriteString(src)
			return b.String()
		}
		start, end := open[0], open[1]
		if start > 0 && src[start-1] == '\\' {
			b.WriteString(src[:start+1])
			src = src[start+1:]
			continue
		}
		paragraph := src[end:]
		if m := blockEnd.FindStringIndex(paragraph); m != nil {
			paragraph = paragraph[:m[0]]
		}
		b.WriteString(src[:start])
		length := end - start
		for _, m := range backtick.FindAllStringIndex(paragraph, -1) {
			if m[1]-m[0] == length {
				end += m[1]
				break
			}
		}
		b.WriteString(blank(src[start:end]))
		src = src[end:]
	}
}

// blank returns s with every byte but a newline replaced by a space, so that
// offsets and lines stay what they were.
func blank(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] != '\n' {
			b[i] = ' '
		}
	}
	return string(b)
}
