# Wide tables in Markdown: diffs, Prettier, and a format for the harness registry

Surveyed 2026-12-03 for `docs/harness.md`, and rechecked 2026-12-23. At the
survey its Controls table held 28 controls in four columns, two of them
prose, with rows of up to 1,085 characters; it has since been converted as
recommended below. Prettier formats every Markdown file on each edit (the
PostToolUse hook) and in `make check`, and pads every cell of a table to its
column's width, so one edit that widens a column rewrites every row. The
question: what format keeps a one-control change a small diff and still
reads well? Sources were read on 2026-12-23 unless dated otherwise; the
measurements were run on 2026-12-03, on a scratch copy of `docs/harness.md`
under `$TMPDIR`, never on the file itself. Anything not confirmed is marked
**UNVERIFIED**.

## What the tools do

**Prettier** (3.10.3, the latest release, 2026-12-14; `package.json` pinned
3.10.1 at the recheck, and pins 3.10.3 since #121). Its Markdown printer pads
every table to aligned columns unless `proseWrap` is `"never"`; only then does a
table that would exceed `printWidth` print compact, one space either side of
each cell. In the bundled `plugins/markdown.js`:
`if(t.proseWrap!=="never")return[Wt,a]`, where `a` is the aligned table, and
otherwise a group that breaks to the compact one. That shipped in 1.17
(PR #5701): "The aligned table is less readable than the compact one if it's
particularly long and the word wrapping is not enabled in the editor so we now
print them as compact tables in these situations."
<https://prettier.io/blog/2019/04/12/1.17.0.html>

- There is no table option. `proseWrap` has three values, "always", "never"
  and "preserve", default "preserve", which keeps hand-wrapped prose as it
  is. <https://prettier.io/docs/options>
- None will be added: "Option requests aren't accepted anymore."
  <https://prettier.io/docs/option-philosophy>
- The request is open as
  [#12074](https://github.com/prettier/prettier/issues/12074), "Keep
  Markdown compact tables compact & Git history clean" (2022-01-11), and
  [#17148](https://github.com/prettier/prettier/issues/17148) reports the
  `never` behavior as surprising. In #5651 (2018) a maintainer answered
  "Feel free to use `<!-- prettier-ignore -->` to stop Prettier from
  formatting this table."
- `<!-- prettier-ignore -->` before a block, or the pair
  `<!-- prettier-ignore-start -->` and `<!-- prettier-ignore-end -->` around
  several, leave them as written; the range form is "aimed to disable
  formatting for auto-generated content". <https://prettier.io/docs/ignore>
- A community plugin, `prettier-plugin-markdown-compact-tables`, prints
  tables without padding. It was added to Prettier's community plugin list
  (PR #19984, merged 2026-09-04); on npm it is at 1.0.1 (2026-12-11), first
  published 2026-09-03, with 24,461 downloads from 2026-11-23 to 2026-12-22.
- 3.10.0 (2026-11-11) to 3.10.3 change nothing about tables
  (<https://prettier.io/blog/2026/11/11/3.10.0>,
  [`CHANGELOG.md`](https://github.com/prettier/prettier/blob/3.10.3/CHANGELOG.md)),
  and neither of the two Markdown changes waiting for the next release does
  ([`changelog_unreleased/markdown`](https://github.com/prettier/prettier/tree/main/changelog_unreleased/markdown)).

**markdownlint** (0.42.2, through markdownlint-cli2 0.24.2, which
`package.json` pins, or 0.25.0, the latest, 2026-12-18). MD060,
`table-column-style`, takes `aligned`, `compact`, `tight` or `any`, default
`any`: "each table is analyzed to see if it satisfies any supported style.
If so, no violations are reported." The repository's `.markdownlint.jsonc`
does not set it, so both Prettier's aligned tables and a hand-written
compact table pass (both checked on the scratch copy).
<https://github.com/DavidAnson/markdownlint/blob/v0.42.2/doc/md060.md>

**GitHub.** Rendering ignores padding: "Cells can vary in width and do not
need to be perfectly aligned within columns."
<https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/organizing-information-with-tables>
A reviewer "can also hide whitespace differences" in a pull request's diff.
<https://docs.github.com/en/pull-requests/how-tos/review-pull-requests/reviewing-proposed-changes-in-a-pull-request>
"GitHub will automatically generate a table of contents based on section
headings", and "You can link directly to any section that has a heading."
<https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes>

## Measured here, 2026-12-03

With Prettier 3.9.10. Each format was committed on the scratch copy, then
edited, formatted with `prettier --write`, and measured with
`git diff --numstat`. The edit appends ", as observed on two machines" to
the widest Why cell (the `right-sizing` row); the first row instead adds ",
#14" to the short Evidence cell "Maintainer's decision (#13)":

| Format of the Controls table                      | One-time change    | The edit |
| ------------------------------------------------- | ------------------ | -------- |
| Aligned (as it was), edit within the column width | none               | 1+, 1-   |
| Aligned (as it was), edit widens the column       | none               | 30+, 30- |
| The same, `git diff -w`                           | none               | 2+, 2-   |
| `proseWrap: "never"` for the file                 | 115+, 470-         | 1+, 1-   |
| `<!-- prettier-ignore -->`, compact by hand       | the 30 table lines | 1+, 1-   |
| One heading per control, fields as a list         | 271+, 30-          | 1+, 1-   |

- Widening a column re-pads all 30 lines: the header, the delimiter and 28
  rows. Whether an edit widens one depends on the row, not on the edit's
  size. `-w` hides the padding but leaves `git blame` pointing every row at
  the edit.
- `proseWrap: "never"` joins every hand-wrapped paragraph of the file onto
  one line, so later prose edits diff a whole paragraph, against the
  Kubernetes advice below. The compact rows are still 900 characters wide.
- `prettier-ignore` keeps the table out of formatting altogether; nothing
  then checks it but MD060's consistency test. Rows stay about 900
  characters wide.
- The list form grew the file from 530 to 771 lines. An edit to a field
  that rewraps it by hand changes that field's lines only, at most the
  eight of the longest field.

## How others document long registries

**Google's Markdown style guide**
(<https://google.github.io/styleguide/docguide/style.html>, "Use tables
wisely"; last changed in `google/styleguide` at `8bdadbb`, 2026-11-19):
"Avoid using tables when your data could easily be presented in a list.
Lists are much easier to write and read in Markdown." Among the problems of
its bad example: "**Rambling prose** in some cells. Tables should tell a
succinct story at a glance." Its good version gives each item a subheading
and a list of attributes, then prose: "The list form is more spacious, and
arguably therefore much easier for the reader to find what interests her in
this case." Tables suit "Many parallel items with distinct attributes", and
"It is particularly important to keep table content short, since Markdown
does not provide a facility to break text in cell tables across multiple
lines".

**Kubernetes feature gates.** Each gate is a file of its own under
`content/en/docs/reference/command-line-tools-reference/feature-gates/`
(526 on 2026-12-23), with its stages in front matter and its description as
hand-wrapped prose. The page builds a table of the short fields only,
"Feature | Default | Stage | Since | Until", with the shortcode
`feature-gate-table`, and the descriptions as a separate list with
`feature-gate-list`.
<https://github.com/kubernetes/website/tree/main/content/en/docs/reference/command-line-tools-reference/feature-gates>
Its style guide: "Manually wrap paragraphs in the Markdown source when
appropriate. Since the git tool and the GitHub website generate file diffs
on a line-by-line basis, manually wrapping long lines helps the reviewers to
easily find out the changes made in a PR".
<https://kubernetes.io/docs/contribute/style/style-guide/#line-breaks>

**Go's GODEBUG settings.** "GODEBUG History" has one H3 per Go release and
one prose paragraph per setting, for example "Go 1.27 removed the
`gotypesalias` setting, as noted in the Go 1.22 section." No table.
<https://go.dev/doc/godebug>

Each puts short, uniform fields in a table if anywhere, and prose outside
it.

## What pulsar takes from this

The Controls table is the case Google's guide names: parallel items, but
two of four fields are prose of up to 545 characters. No Prettier setting
keeps it a table with small diffs and readable source: `never` damages the
prose around it, `prettier-ignore` leaves 900-character lines and no
formatter, and the plugin is a new dependency of a few months' standing for
a problem a format change removes. Nothing released since changes that.

**Recommendation, taken on 2026-12-04 (`docs/harness.md`): one H3 per
control under "Controls", with Kind, Why and Evidence as a list, wrapped by
hand like the rest of the file.** A change to one control changes only its
lines; source and rendered page read the same; each control gets an anchor
that the changelog, `AGENTS.md` or a pull request can link; GitHub's outline
lists the controls by name. It passes Prettier and markdownlint as
configured (checked on the scratch copy).

```markdown
### `make mutation` (go-mutesting)

- **Kind:** Sensor, computational
- **Why:** `repocheck` sees that a test cites a requirement, not that it
  fails when the requirement is broken; mutation testing measures that, on
  the security-critical packages. Run by hand, never in a gate: it takes
  almost six hours
- **Evidence:** Maintainer's decision (#5), after the survey in
  `docs/research/evals.md`; tool chosen in #97
  (`docs/research/mutation-testing-tools.md`); scores in
  `docs/mutation-testing.md`
```

What it cost, and what it leaves:

- Seeing every control's Kind at once is lost. The trigger table in "How
  controls are added" is narrow and stayed a table.
- The conversion was one large diff (271 added, 30 removed lines on the
  scratch copy). An edit since then changes its own lines.
- `AGENTS.md`'s "Commands" and "Deliberately not doing" tables are wide
  too. They are out of this survey's scope; the same reasoning applies,
  weighed against `AGENTS.md` being read in every session.

## Rechecked 2026-12-23

Changed:

- Prettier 3.9.10 -> 3.10.3, with the same table code and no table option.
  Its output was checked on a sample table: aligned by default, compact with
  `--prose-wrap never`. It leaves every Markdown, YAML and JSON file of the
  repository as it is.
- `prettier-plugin-markdown-compact-tables` 1.0.0 -> 1.0.1, from 14,874 to
  24,461 downloads in a month
  ([npm](https://www.npmjs.com/package/prettier-plugin-markdown-compact-tables)).
- markdownlint 0.42.0 -> 0.42.2 and markdownlint-cli2 0.24.0 -> 0.25.0, which
  adds `--no-modules` and an `inherit` setting for `overrides`
  ([changelog](https://github.com/DavidAnson/markdownlint-cli2/blob/v0.25.0/CHANGELOG.md));
  MD060 still defaults to `any`.
- GitHub moved the page on reviewing proposed changes -> new link.
- The recommendation is now marked as taken, and its to-do list for the
  conversion is gone.

Confirmed unchanged: the frozen option set, issues #12074 and #17148 (both
open), and the quotations from Google's, Kubernetes's, GitHub's and Go's
pages. The conclusion holds. Not repeated: the measurements of 2026-12-03,
since the code that decides them did not change.
