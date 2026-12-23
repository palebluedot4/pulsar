# How long a survey lives: keeping, trimming, deleting and rechecking

Surveyed 2026-12-23. `docs/research/` has grown past what one maintainer can
keep current: rechecking its older surveys on this date took more than ten
agents. This asks which surveys to keep, how much of each, what to do with the
rest, and when to check one again. What stale documents cost agents is surveyed
in [ai-development.md](ai-development.md) ("Studies of context files and
harnesses"). #124 commits the surveys whole, #125 wrote the rules for them in
`.claude/rules/research.md`, and #131 trims them. Sources were read on 2026-12-23, those on GitHub at the
commit in their link. Anything not confirmed is marked **UNVERIFIED**.

## What pulsar has

Counted in the working tree on 2026-12-23 at 23:22 (UTC+8), with that day's
uncommitted surveys and before this file; more were being written.

| Measure                                                |                            Count |
| ------------------------------------------------------ | -------------------------------: |
| Surveys                                                |          33, of which 9 were new |
| Lines                                                  |        11,787, about 1 MB in all |
| Longer than 300 lines                                  | 17, holding 8,687 of those lines |
| Lines in "Rechecked", "Added" and "Corrected" sections |                              982 |
| Named by a file outside `docs/research/`               |                               21 |
| Not named outside, among the 24 older surveys          |                                3 |
| Links from outside to a section of a survey            |                               18 |

The three are `oidc.md`, `readme-conventions.md` and
`unverified-recheck.md`. All links between documents resolve, but no gate
checks that: markdownlint's MD051 looks only within one document.

## What others do

### A decision is frozen; documentation is not

- Nygard: "If a decision is reversed, we will keep the old one around, but
  mark it as superseded." And: "Large documents are never kept up to date."
  (<https://www.cognitect.com/blog/2011/11/15/documenting-architecture-decisions>)
- AWS: "When the team accepts an ADR, it becomes immutable"; a new one
  supersedes it.
  (<https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html>)
  [Google
  Cloud](https://docs.cloud.google.com/architecture/architecture-decision-records)
  lets it be adjusted, if it says what changed and why.
- PEP 1: once resolved, "a PEP is considered a historical document rather
  than a living specification".
  (<https://github.com/python/peps/blob/d4e9da7d/peps/pep-0001.rst>) Rust's
  accepted RFCs ["should not be substantially
  changed"](https://github.com/rust-lang/rfcs/blob/8d546453/README.md). A
  KEP's status can be [`withdrawn` or
  `replaced`](https://github.com/kubernetes/enhancements/blob/4bc1288e/keps/NNNN-kep-template/kep.yaml),
  and Go [names a design document after its
  issue](https://github.com/golang/proposal/blob/83ee2aaf/README.md).
- MADR says where evidence goes: an optional "More Information" section for
  "additional evidence/confidence for the decision outcome" and "if/when it
  should be re-visited".
  (<https://github.com/adr/madr/blob/0aeec91a/template/adr-template.md>)

No rule was found for a research document that a decision cites; what
follows is this survey's inference.

### Old documentation is deleted

- Google's guide: "A small set of fresh and accurate docs is better than a
  large assembly of 'documentation' in various states of disrepair"; under
  "Delete Dead Documentation", "Default to delete" and "Stragglers can
  always be recovered".
  (<https://github.com/google/styleguide/blob/c0dac57f/docguide/best_practices.md>)
- Google's book: when a document "no longer serves any purpose, either
  remove it or identify it as obsolete". Freshness dates remind its owner
  after, "for example, three months".
  (<https://abseil.io/resources/swe-book/html/ch10.html>) GOV.UK's tool has
  [`last_reviewed_on` and
  `review_in`](https://github.com/alphagov/tech-docs-gem/blob/b5a38742/documentation/source/configure_project/page_expiry_and_review/index.html.md.erb).

### Agents make both problems worse

- The Radar puts "AI-driven documentation sprawl" at _Caution_ (2026-11-04):
  the volume "can create an illusion of software quality", and outdated
  decision records "consume valuable context and provide unreliable
  information". Its remedy is "deliberate human effort to prune".
  (<https://www.thoughtworks.com/radar/techniques/ai-driven-documentation-sprawl>)
- OpenAI indexes design documents "including verification status", has
  linters and CI check that they are "up to date, cross-linked, and
  structured correctly", and runs a recurring "doc-gardening" agent that
  compares them with "the real code behavior".
  (<https://openai.com/index/harness-engineering/>) A survey's subject is
  outside the repository, so no such check fits it.
- Anthropic asks for "the smallest possible set of high-signal tokens".
  (<https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents>)
  A long survey costs its whole length each time it is read.

## Git as the archive

PEP 1 relies on it: a PEP's "revision history is the historical record".
What deletion loses is discovery, not text:

- GitHub code search covers only the default branch
  (<https://docs.github.com/en/search-github/github-code-search/about-github-code-search>),
  and an agent's `grep` only the working tree.
- Links through `main` break. A link with a commit ID is permanent
  (<https://docs.github.com/en/repositories/working-with-files/using-files/getting-permanent-links-to-files>),
  but link one on `main` or a tag: a rebase merge has already rewritten SHAs
  recorded here (7a1e276).

`git log --diff-filter=D --name-only -- docs/research` lists what was
deleted, and `git show <commit>^:docs/research/<name>.md` prints it.

## When to recheck

A survey with a date and versions does not go stale: "Keycloak 26.8.4 does
X" stays true. What goes stale is a decision resting on it. A schedule suits
documents that claim to describe today and have many owners: Google's three
months, applied to 33 surveys, is two or three rechecks a week.

| Event                                                                         | Recheck                                                              |
| ----------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| An issue reopens a decision, or its survey's "What would change this" happens | That survey, and only the claims the decision rests on               |
| A cited specification is obsoleted, or a draft becomes RFC                    | The surveys that cite it                                             |
| A security advisory or a major release of a dependency                        | The surveys about it                                                 |
| Work resumes after a pause                                                    | Only the surveys behind the first issues taken up, not the directory |
| Another provider or tool makes a release                                      | Never; the survey names the version it read                          |

Dependabot and govulncheck already report releases and vulnerabilities. Two
or three subscriptions cover the rest:

- The OAuth working group's Atom feed of significant changes,
  <https://datatracker.ietf.org/group/oauth/documents/feed/?significant=1>,
  and for one draft or RFC
  `https://datatracker.ietf.org/feed/document-changes/<name>/`.
- The OpenID Foundation's feed, <https://openid.net/feed/>.
- GitHub's Watch, Custom, for releases of a repository a decision waits on,
  such as go-jose for `Ed25519`.

Whether errata have a feed is **UNVERIFIED**. Vendors' documentation on
agents moves too fast to be worth watching: check it when a control changes.

## What this means for pulsar

A recommendation for the maintainer, not a decision.

**1. A survey's citations are its status,** not a field to maintain:

| State | Test                                                 | Rule                                                                               |
| ----- | ---------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Open  | Its opening names the issue that will decide (`#12`) | Keep it whole until that issue closes                                              |
| Cited | Something in force outside `docs/research/` names it | Trim it in the pull request that carries out the decision; then leave it           |
| Spent | Neither                                              | Delete it; its commit message says where its conclusion went, or that nothing took |

**2. What a cited survey keeps, in at most 300 lines:** the question; the
answer; the evidence the decision rests on, with sources, versions and
dates; the alternatives rejected, a line each; and "What would change this".
Git history keeps the rest: size estimates, proposed diffs, tickets, what
pulsar did before, evidence nothing rests on, and "Rechecked" sections,
whose old-to-new lists are what `git diff` shows. The opening keeps both
dates. 300 is a judgment that 16 of the 33 already meet; no source gives a
number.

**3. ADRs stay immutable; surveys may be corrected.** The ADR therefore
states its reasons itself, and the survey is where to check them. If a
recheck defeats a reason, a new ADR supersedes the old one.

**4. The rule lives in `.claude/rules/research.md`**, scoped to
`docs/research/**`. Claude Code loads it when a matching file is read,
written or edited (<https://code.claude.com/docs/en/memory>). It holds rules
1 to 3 in about fifteen lines, and one more: a survey is a dated record, so
where it differs from the code or an ADR, they win.

**5. One `repocheck` rule:** a `docs/research/` path named in a tracked file
must exist, and so must the heading a link to it names. Trimming and
deleting are what break the 18 links into sections. `git grep` finds the
spent ones.

**6. The order matters once.** Commit the surveys of 2026-12-23 whole, then
trim in later commits, or the full text is never in history to recover. Trim
each when its topic is next touched:
[Diátaxis](https://diataxis.fr/how-to-use-diataxis/) too advises small
steps.

**`docs/harness.md` by the same scheme.** Its controls are in force; its
changelog, 310 of 813 lines when counted, is spent. It does not quite repeat
the commit messages: of the 47 commits that wrote it, five have no body. But
all of it, bar the entry #121 has since added, is in the file at tag
`v0.1.0`. Move what is in force and stated nowhere
else to its control or "Versions", replace each "(Changelog)" with an issue,
pull request or commit, link the tagged file once, and delete the section.
The pull request then explains a change, and the control's Evidence names
it.

**Do not build** front matter, an index, an `archive/` directory (agents
would still search it), expiry dates, a scheduled agent or a length gate.

**The counter-argument** is that the surveys are what this repository
demonstrates, so they are worth more than their use. That holds for the link
from a control or an ADR to its evidence, which this scheme keeps, and is
why "cited" is the test rather than "read lately". It does not hold for
volume, which slows a reader checking one decision and which the Radar warns
can pass for quality.

What would change this: a second maintainer who could own surveys, which
makes review dates workable; a decision found to have rested on stale
evidence, which would justify a schedule for that topic; or deleted surveys
often restored, which would mean the test is too strict.
