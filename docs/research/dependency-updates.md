---
checked: 2026-12-23
look_by: 2027-07-01
decides:
  - .github/dependabot.yml
watches: dependabot
---

# Dependency updates: keeping every pin current with one maintainer

**Changed in January 2027.** The group, the month and the seven days stayed, and so did
the reasons. The pinned tools and GitHub's actions now come from the template
[nebula](https://github.com/palebluedot4/nebula/tree/main/docs/research),
which bumps them, and CI starts PostgreSQL from the Compose file, so it has no image of
its own to bump. What is left to do by hand is in `AGENTS.md`, under Dependencies.

Surveyed 2026-12-23. It asks how a repository with one maintainer should keep
every pinned version current, and whether that can arrive as one pull request
a month instead of several, because merging many small ones is tedious and
some pins get no pull request at all. It does not reopen pinning by tag and
digest, which is settled.

The answer, carried out in #125: one Dependabot group for the Go modules, the
actions and the images, monthly, with a seven-day cooldown, finished by hand in
the same pull request with the rest; and `make repocheck` fails when the
`postgres` images differ. The configuration is `.github/dependabot.yml`, and
what is bumped by hand was listed in `docs/harness.md`. Renovate was
not taken.

Read for it: GitHub's documentation on 2026-12-23; `dependabot-core` at
[`v0.409.0`](https://github.com/dependabot/dependabot-core/tree/v0.409.0)
(2026-12-14) and its issues; Renovate's documentation and source at
[`45.49.7`](https://github.com/renovatebot/renovate/tree/45.49.7); OpenSSF
Scorecard's checks on its `main` branch; zizmor `v1.33.1`; and other
projects' configuration at the commits linked. Anything not confirmed is
marked **UNVERIFIED**.

## What Dependabot can see

Before #125 it had four entries, for the Go modules in `/`, `/tools` and
`/examples` and for GitHub Actions, and opened up to four pull requests a
month. Everything else was bumped by hand.

| Pin                                                        | Dependabot can see it                       |
| ---------------------------------------------------------- | ------------------------------------------- |
| Go modules; actions                                        | Yes                                         |
| `golang`, distroless and `python` images                   | Yes, `docker`                               |
| `postgres`, `mongo` and the conformance suite's two images | Yes, `docker-compose`                       |
| pnpm, Prettier, markdownlint-cli2                          | Yes in general; untested here, see below    |
| The runner's Python packages                               | Yes, `pip`; they follow the suite's scripts |
| The `go` line, in three `go.mod` files                     | No option for it found                      |
| CI's `postgres` service image                              | No                                          |
| golangci-lint, ShellCheck, zizmor and their digests        | No                                          |
| The suite's runner scripts, by commit and SHA-256          | No                                          |

- **One pull request across ecosystems.** `multi-ecosystem-groups` puts
  "updates from all ecosystems in the group" in "a single pull request"
  ([how-to](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/secure-your-dependencies/configuring-multi-ecosystem-updates)).
  Each entry names its group and must set `patterns`; `commit-message` can be
  set only on the group
  ([concept](https://docs.github.com/en/code-security/concepts/supply-chain-security/multi-ecosystem-updates)),
  so one prefix serves all. The feature is for version updates; the
  [options reference](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
  does not mark it for security updates, which keep arriving on their own.
- **On demand.** Since 2026-12-15 the REST API can trigger a group "so all of
  its entries run together and update the group's combined pull request"
  ([changelog](https://github.blog/changelog/2026-12-15-trigger-version-updates-from-the-dependabot-api-ga/)).
- **Images.** The `docker` ecosystem reads Dockerfiles and `docker-compose`
  reads Compose files; both follow a tag and its digest. At `v0.409.0` the
  cooldown uses the time Docker Hub says a tag was last pushed; for any
  other registry the updater logs "No verified registry publication date
  source" and skips the cooldown
  ([`update_checker.rb`](https://github.com/dependabot/dependabot-core/blob/v0.409.0/docker/lib/dependabot/docker/update_checker.rb)).
  That is the case for distroless on `gcr.io`.
- **Service images in workflows** are not updated: a request for it, opened
  2026-12-06, is
  [open](https://github.com/dependabot/dependabot-core/issues/17153).
- **The Go release.** A dependency that needs a newer `go` line raises it,
  and Dependabot leaves the Dockerfile's `golang` image behind
  ([open issue](https://github.com/dependabot/dependabot-core/issues/15135)).
  The reverse holds too: it can bump the image, and not the `go` line.
  `make dockerfile-check` catches either.
- **pnpm 12** has been among Dependabot's supported versions since
  [2026-09-15](https://github.com/dependabot/dependabot-core/pull/16169). It
  failed to update the lockfile here on 2026-11-05, and the log line,
  "VulnerabilityAuditor: missing lockfile", comes from a helper that looks only
  for npm's lockfiles
  ([source](https://github.com/dependabot/dependabot-core/blob/v0.409.0/npm_and_yarn/lib/dependabot/npm_and_yarn/update_checker/vulnerability_auditor.rb)),
  so it does not show that pnpm 12 is the cause. But an [open
  issue](https://github.com/dependabot/dependabot-core/issues/17187) reports
  every job failing when `packageManager` pins a pnpm 12 other than the one in
  Dependabot's image. That image has 12.22.0 at `v0.409.0`; pulsar pinned
  12.24.0 when surveyed. Whether it works here is **UNVERIFIED**, so there is
  no `npm` entry.
- **Cooldown.** Three days by default since
  [2026-07-14](https://github.blog/changelog/2026-07-14-dependabot-version-updates-introduce-default-package-cooldown/),
  and it never applies to security updates.
- **Extra commits.** "By default, Dependabot will stop rebasing a pull
  request once extra commits have been pushed to it"
  ([docs](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/manage-your-dependency-security/manage-dependabot-prs)).
  A maintainer can therefore finish Dependabot's pull request by hand
  without losing the work.
- **It goes quiet.** Updates pause when a Dependabot pull request has been
  open for more than 90 days and nobody has merged or closed one, used a
  Dependabot command or changed its configuration in that time
  ([docs](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-updates-stopped)).
  Since December 2026 GitHub also turns alerts off on most repositories with
  no activity for a year; any push turns them back on
  ([changelog](https://github.blog/changelog/2026-12-08-dependabot-alerts-on-inactive-repos-on-github-com-move-to-cold-storage-ga/)).

Known defects of the combined pull request:

- It is not refreshed with dependencies that became outdated after it was
  opened ([#16791](https://github.com/dependabot/dependabot-core/issues/16791),
  open, reported for ordinary groups).
- A group limited to minor and patch updates leaves major ones without any
  pull request
  ([#17013](https://github.com/dependabot/dependabot-core/issues/17013),
  open).
- A zizmor maintainer reported that with a cooldown on such a group only one
  ecosystem is updated at a time
  ([#1501](https://github.com/zizmorcore/zizmor/issues/1501)). Pocket ID,
  below, uses both and does get several ecosystems in one pull request.

Check on the first run that the `ignore` names in `.github/dependabot.yml`
match: Dependabot names an image
[without its registry host](https://github.com/dependabot/dependabot-core/pull/16595).

## Actions: a lockfile now exists

Workflow lockfiles became
[generally available on 2026-10-28](https://github.blog/changelog/2026-10-28-github-actions-workflow-lockfiles-are-generally-available/).
`gh actions-lock` writes `.github/workflows/actions.lock`, workflows go back
to readable tags, and the locked commit is what runs, including for actions
that actions use. GitHub calls it "the strongest protection available", which
"supersedes SHA pinning for repositories that adopt it"
([secure use reference](https://docs.github.com/en/actions/reference/security/secure-use)).
Dependabot updates the lockfile in the same pull request. It would also close
a gap: Dependabot "will not create alerts for actions pinned to SHA values"
(same page), which is how pulsar pins them.

Two tools pulsar runs are not ready. Scorecard still reports locked actions
as unpinned
([#5533](https://github.com/ossf/scorecard/issues/5533), open), and zizmor
calls its support
[experimental](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md).

So pulsar stays with SHA pins until Scorecard accepts the lockfile. Then it
should move: GitHub recommends it over SHA pins, it covers the actions that
actions use, and, with tags back in the workflows, alerts should work again.

## Renovate: considered and not taken

It can reach most of what Dependabot cannot: the `go` line, once a rule
enables it
([gomod manager](https://github.com/renovatebot/renovate/blob/45.49.7/lib/modules/manager/gomod/readme.md));
workflow service images
([`extract.ts`](https://github.com/renovatebot/renovate/blob/45.49.7/lib/modules/manager/github-actions/extract.ts));
`_VERSION` variables in a Makefile
([`customManagers:makefileVersions`](https://github.com/renovatebot/renovate/blob/45.49.7/lib/config/presets/internal/custom-managers.preset.ts));
and anything a regular expression can match. Authelia updates the OpenID
conformance suite's tag and commit this way
([`.renovaterc.json`](https://github.com/authelia/authelia/blob/3cb69bd28e310293883f8103b21b451bcdc7c5db/.renovaterc.json)).

The cost is trust and upkeep. The hosted app needs read and write access to
code, workflows, pull requests, issues, checks and commit statuses
([permissions](https://github.com/renovatebot/renovate/blob/45.49.7/docs/usage/security-and-permissions.md));
running it oneself means another workflow holding a token that can do the
same. For one maintainer that is a lot to add to save one short commit a
month.

## What the guidance says

- **Pin, and automate the bump.** OpenSSF Scorecard's
  [Pinned-Dependencies](https://github.com/ossf/scorecard/blob/main/docs/checks.md#pinned-dependencies)
  asks for hashes in Dockerfiles and workflows, and warns that pinning "can
  inhibit software updates", to be mitigated by automated tools and quick
  updates.
  [Dependency-Update-Tool](https://github.com/ossf/scorecard/blob/main/docs/checks.md#dependency-update-tool)
  looks for Dependabot or Renovate. Google Cloud's
  [dependency management](https://docs.cloud.google.com/software-supply-chain-security/docs/dependencies)
  page pairs version pinning with "automated dependency management tools"
  in the same way.
- **Wait before taking a release.** The numbers differ: CISA says
  "at least three hours" in
  [May 2026](https://www.cisa.gov/news-events/alerts/2026/05/28/supply-chain-compromises-impact-nx-console-and-github-repositories)
  and seven days for npm in
  [April 2026](https://www.cisa.gov/news-events/alerts/2026/04/20/supply-chain-compromise-impacts-axios-node-package-manager);
  Google's threat intelligence group says
  [at least 24 hours](https://cloud.google.com/blog/topics/threat-intelligence/mitigation-guidance-for-supply-chain-compromise)
  for npm and pnpm; GitHub's default is three days; zizmor's audit asks for
  [seven](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/audits.md#dependabot-cooldown).
  pulsar's seven days equals the longest of them.
- **Go needs it less, not never.** Builds use only the versions in `go.mod`,
  so a new malicious release reaches nobody "until they explicitly update
  that dependency"
  ([Go blog](https://go.dev/blog/supply-chain)). A cooldown in the `go`
  command itself is
  [on hold](https://github.com/golang/go/issues/76485); the plan is to try it
  through the module proxy first.
- **Cadence.** No source read here prescribes one for version updates.
  GitHub's own cooldown exempts security updates.

One incident shows most of this at once. In March 2026 attackers published a
malicious Trivy release and moved 76 of 77 `trivy-action` tags to
credential-stealing code; each part was live for between about 3 and 12
hours. Images referenced by digest were not affected, nor were workflows
pinned to a safe commit made after 2025-04-09; an older pinned commit still
pulled in a second, unpinned action
([GHSA-69fq-xp46-6x23](https://github.com/advisories/GHSA-69fq-xp46-6x23)).
Pinning, a cooldown longer than a day, and locking transitive actions each
answer a part of it.

## What comparable projects do

| Project                                                                                                                         | Tool       | Cadence                 | Cooldown         | Pull requests                          |
| ------------------------------------------------------------------------------------------------------------------------------- | ---------- | ----------------------- | ---------------- | -------------------------------------- |
| [Pocket ID](https://github.com/pocket-id/pocket-id/blob/90dfdd6d9189145bbb70f8aab4affaacebafd639/.github/dependabot.yml)        | Dependabot | Weekly                  | 7 days           | One, across six ecosystems             |
| [Zitadel](https://github.com/zitadel/zitadel/blob/3ec2edf97e50f207444b6683eb12f51cd48cf41c/.github/dependabot.yml)              | Dependabot | Monthly; Actions weekly | 7 days           | Grouped within an ecosystem            |
| [Dex](https://github.com/dexidp/dex/blob/33928e585a4ca49d9a2e32b6dcee7ba6f591489e/.github/dependabot.yaml)                      | Dependabot | Daily                   | Default          | One per entry; `docker` included       |
| [authentik](https://github.com/goauthentik/authentik/blob/bdde09e144a37a514a1fd034723af282f6fffc98/.github/dependabot.yml)      | Dependabot | Daily                   | 3 to 14 days     | Mostly one per dependency              |
| [Keycloak](https://github.com/keycloak/keycloak/blob/8198a5f295deec23393c861e96e77229e8573c3d/.github/dependabot.yml)           | Dependabot | Weekly                  | Default          | Grouped, minor and patch; Actions, npm |
| [Authelia](https://github.com/authelia/authelia/blob/3cb69bd28e310293883f8103b21b451bcdc7c5db/.renovaterc.json)                 | Renovate   | Renovate's default      | 1 day, npm only  | Mostly one per dependency              |
| [Caddy](https://github.com/caddyserver/caddy/blob/5e8b49ad6fd12e6509f48b92b66b8c1416917f09/.github/dependabot.yml)              | Dependabot | Monthly                 | Default          | One per ecosystem                      |
| [golangci-lint](https://github.com/golangci/golangci-lint/blob/a37ed4eea9f3a48224fb452d3b0342769e785945/.github/dependabot.yml) | Dependabot | Weekly                  | 7 days, not root | Grouped, but not in the root module    |
| [Prometheus](https://github.com/prometheus/prometheus/blob/21d90f7532e3c6e6ad77ef7d89a5fc78af362a83/renovate.json)              | Renovate   | Twice a month           | 3 days, npm only | Grouped by family                      |

Ory Hydra has neither tool's configuration for its root module at
[`4174065`](https://github.com/ory/hydra/tree/4174065ffb052799890f7480f5360a877a67ffc1).

Pocket ID is the closest match: an OpenID Provider in Go whose maintainers
combine `gomod`, `github-actions`, `npm`, `docker`, `docker-compose` and
`devcontainers` in one group with a 7-day cooldown. From September to
November 2026 it received one combined pull request most weeks
([example](https://github.com/pocket-id/pocket-id/pull/1911)). On 2026-12-11
it got four separate ones instead, and the maintainers renamed the group "to
reset its server-side state"
([`4a1a676`](https://github.com/pocket-id/pocket-id/commit/4a1a676d5)); the
next was [combined again](https://github.com/pocket-id/pocket-id/pull/2031),
and they pushed a commit of their own to it before merging.

## Security updates do not wait for the monthly run

Dependabot's security updates are separate and have no cooldown. But a fix in
Go's standard library arrives as a new Go release, which here waits for the
`golang` image and the hand commit. `govulncheck` in `make verify` reports such
a vulnerability when pulsar's code reaches it, but only if it runs with a Go
release that has it: it checks the standard library of "the Go version
specified by the “go” command found on the PATH"
([documentation](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)), not of
the `go` line. On a machine with Go 1.27.5 it reported nothing while the
repository still named 1.27.4, and run with 1.27.4 it reported three
([go-dependencies.md](go-dependencies.md#go-releases)); since #125 the gate
runs it with the release the repository names. CI runs only on a push or a
pull request, so a quiet repository does not hear of one. A weekly scheduled
run of `make govulncheck` would close that; it was not taken up.

## What would change this

- The combined pull request failing to combine in two consecutive months, or
  the hand commit being forgotten repeatedly, would justify Renovate.
- Dependabot gaining
  [service images](https://github.com/dependabot/dependabot-core/issues/17153)
  would shorten the hand commit.
- Scorecard accepting the lockfile would move the actions to it.
- If bumping the Node tools by hand becomes a nuisance, try an `npm` entry
  outside the group once, where a failure cannot disturb the rest.
