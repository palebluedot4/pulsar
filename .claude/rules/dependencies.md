---
paths:
  - "**/package.json"
  - "**/pnpm-workspace.yaml"
  - "**/go.mod"
  - ".github/dependabot.yml"
  - ".github/workflows/*.yml"
---

# Dependencies

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

- **DEP-1. Wait 7 days.** Take the newest release that is at least 7 days old,
  without asking: most bad releases are caught within days. pnpm enforces
  it. For Go modules, actions and other tools, read the publication date first.
- **DEP-2. Take a security fix at once**, if the major version stays and an
  advisory names it. Some fixes have no advisory: one that only the release
  notes in the project's own repository name counts if the flaw matters here.
  Exempt that one version, never the whole package, and put the advisory ID or
  the link beside it. Before you hold a version back for its age, read its
  release notes for such a fix.
- **DEP-3. Pin exactly, and commit the lockfile.** Never edit a lockfile by hand.
- **DEP-4. Update in this order:** `make audit`, `make outdated`, fixes, then
  patch and minor versions together, then `make check`. If it fails, put back
  the package that broke it and keep the rest. The sandbox refuses an install:
  change the manifest, then ask the user to run `make setup`.
- **DEP-5. Leave these, and ask about all of them in one message at the end:** a
  major version, a minor of a `0.x` package, a changed license, a new install
  script, a `trustPolicy` failure, a package that broke the gate. Never approve
  a script or loosen a policy to get past an error.
- **DEP-6. A new package needs a reason.** Use the standard library or a package
  already here: each one has to be kept up to date. If the task does not name
  the package, ask once: name, purpose, license, alternative. Check the exact
  name at its registry; look-alikes exist.
- **DEP-7. Do not bump what the template owns:** tools pinned by
  digest. Say that the template needs the bump.
- **DEP-8. Report** each package with old and new version, every advisory fixed,
  every exemption added, and what was held back and why.
- **DEP-9. A skill or plugin from someone else is a dependency too.** Read every
  file of it before it goes in and before each update, hooks and MCP servers
  included. Add it only to a project that uses it, never for all of the user's
  projects. The user runs the command, since the sandbox refuses it.
  - One that shapes what you write is a copy in the repository, so that an update
    is a diff to read. List its directory in `.prettierignore`. The checks read
    its scripts too: if they fail, ask, and leave the copy as it is.
    `gh skill install <owner>/<repository> <skill> --agent claude-code --pin <tag>`
    To update, delete its directory and install the new tag: installing over it
    keeps the files that the new version dropped.
  - A service's guide to itself, such as a cloud provider's, is its plugin, in
    this clone's own settings. Pin its marketplace to the commit that was read:
    one pin serves every project on the machine.
    `claude plugin marketplace add <owner>/<repository>#<commit>`, then
    `claude plugin install <plugin>@<marketplace> --scope local`.
    To update, note which projects use which of its plugins, run
    `claude plugin marketplace remove <marketplace>`, then both again, the second
    in each of these projects for each plugin it had. The removal uninstalls them
    in every project, and deletes the options and secrets they saved.

## Taking a fix before it is 7 days old

- **pnpm:** `pnpm audit --fix=update`, then `pnpm update --latest <name>` for a
  direct dependency. If a transitive one remains, `pnpm audit --fix`, then
  `pnpm install --no-frozen-lockfile`.
- **Go:** `go get <module>@<version>`, then `go mod tidy`.
- Remove exemptions older than 7 days at the next update.
