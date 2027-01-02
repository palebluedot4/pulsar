---
name: release
description: Releases a version of this project, with its number, its notes and the commands. Use whenever the user wants to release or tag a version, asks which number comes next, or wants release notes written or corrected, however small the release. Not for commit messages, for a deployment without a version, or for somebody else's release.
---

# Release a version

This skill belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here. If `AGENTS.md` names more for a
release of this project, follow that too.

**REL-1. Start from what changed, not from memory.** List the commits since the
last tag, and read the diff of each whose title does not tell a user what is
different. Done means that every commit is either in the notes or left out by REL-3,
and every claim in them was checked at its source. Say what you could not check.

```sh
git fetch --tags origin
git log --oneline <last tag>..origin/main
```

If the fetch fails, ask the user to run it, and wait: the tags and `origin/main` here can
be old. Where the last release has a form of its own, keep it: `gh release view <last tag>`.

**REL-2. The first row that fits picks the number.** The first version is `v0.1.0`.

| A version with                        | Before 1.0.0 | From 1.0.0 |
| ------------------------------------- | ------------ | ---------- |
| A change that its users must react to | Minor        | Major      |
| Something new                         | Patch        | Minor      |
| A correction                          | Patch        | Patch      |

Its users are whoever installs, calls or copies it, and for a site its visitors. If
a manifest that is published holds the version, change it first, in a commit.

**REL-3. Write the notes for somebody who decides whether to update.** Say what is
different for them, not what a commit did. A change that no user notices, such as in
tests or CI, is left out, unless there is nothing else: then the first sentence says
so. Do not use GitHub's generated list.

```markdown
What this version is for, and who should take it, in one or two sentences.

## Security

- What was possible, in which versions, with a link to the advisory.

## When you update

What to do before and after, and how to see that it worked.

## Added

## Changed

## Deprecated

## Fixed

## Removed

**Full changelog:** https://github.com/<owner>/<repository>/compare/v0.1.0...v0.1.1
```

- Leave out each empty section. "When you update" stays, and says "There is nothing
  to do." if that is so. Only a first version has none, and a project that nobody
  updates, such as a site.
- The last line of a first version links its commits.
- Write each paragraph and each entry on one line: GitHub shows a line break in the
  notes as one.

**REL-4. Tag only a commit on main whose checks passed,** in CI if the project has
it. Never move a tag or use it again: whoever has it keeps the old one. A mistake in
the notes is corrected in place, and one in the code is a new version.

**REL-5. Ask once, with everything in sight:** the number and why, the commit, the
notes in full, and the commands. Run them after the user's yes, each alone: with a
`cd`, a pipe or a second command, `gh` stays in the sandbox and fails.

```sh
git tag -a v0.1.1 -m v0.1.1 <commit>
git push origin v0.1.1
gh release create v0.1.1 --verify-tag --title v0.1.1 --notes-file <file>

# To correct the notes later
gh release edit v0.1.1 --notes-file <file>
```
