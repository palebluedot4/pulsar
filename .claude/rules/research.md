---
paths:
  - "docs/research/**"
---

# Surveys in `docs/research/`

A survey is a dated record of what was found, not a description of today.
Where it differs from the code or an ADR, they win. Why these rules:
`docs/research/research-lifecycle.md`.

- **What names it is its status.** While its opening names the open issue
  that will decide, keep it whole. Once something in force outside
  `docs/research/` cites it, trim it in the pull request that carries out the
  decision, then leave it. When neither holds, delete it, and say in the
  commit message where its conclusion went, or that nothing took it.
- **A cited survey keeps, in at most 300 lines:** the question; the answer;
  the evidence the decision rests on, with sources, versions and dates; the
  alternatives rejected, a line each; and what would change the answer. Git
  keeps the rest, so the full text is committed before it is trimmed.
  #131 trimmed those that something cited before this rule did.
- **An ADR states its reasons itself** and is not edited when a survey
  changes. A survey may be corrected; if that defeats a reason, a new ADR
  supersedes the old one.
- **Recheck a survey when its decision is reopened** or what it rests on
  changes, not on a schedule, and only the claims the decision rests on.
- Mark what a source did not confirm **UNVERIFIED**. Quote exactly, and link
  the page or commit read.
