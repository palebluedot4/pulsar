# Dependency updates: keeping every pin current with one maintainer

Surveyed 2026-12-23. It asks how a repository with one maintainer should keep
every pinned version current, and whether that can arrive as one pull request
a month instead of several, because merging many small ones is tedious and
some pins get no pull request at all. It covers what Dependabot can and
cannot see today, Renovate as the alternative, what vendors and security
agencies say about pinning, cooldowns and cadence, and what comparable
projects do. It does not list which versions are newer, nor reopen pinning by
tag and digest, which is settled (`docs/harness.md`, Versions). #121 updated
the pins by hand, all but the few its entry in `docs/harness.md` lists as
left, and #125 took recommendations 1, 2 and 4 below.

Read for it: GitHub's documentation on 2026-12-23; `dependabot-core` at
[`v0.409.0`](https://github.com/dependabot/dependabot-core/tree/v0.409.0)
(2026-12-14) and its issues; Renovate's documentation and source at
[`45.49.7`](https://github.com/renovatebot/renovate/tree/45.49.7); OpenSSF
Scorecard's checks on its `main` branch; zizmor `v1.33.1`; and other
projects' configuration at the commits linked. Anything not confirmed is
marked **UNVERIFIED**.

## What pulsar pins, and who bumps it

Dependabot runs monthly with a 7-day cooldown, in four entries, so it opens
up to four pull requests: Go modules in `/`, `/tools` and `/examples`, and
GitHub Actions. On 2026-12-23 it opened four, closed when #121 updated the
same pins by hand. Everything else was bumped by hand, with a changelog entry
in `docs/harness.md`; #125 changed both.

| Pin                                                          | Where                                               | Today      | Dependabot can see it                       |
| ------------------------------------------------------------ | --------------------------------------------------- | ---------- | ------------------------------------------- |
| Go modules                                                   | `go.mod`, `tools/go.mod`, `examples/go.mod`         | Dependabot | Yes                                         |
| Actions                                                      | `.github/workflows/`                                | Dependabot | Yes                                         |
| `golang`, distroless and `python` images                     | `Dockerfile`, `conformance/runner/Dockerfile`       | By hand    | Yes, `docker`                               |
| `postgres`, `mongo` and the conformance suite's two images   | `conformance/compose.yaml`, `examples/compose.yaml` | By hand    | Yes, `docker-compose`                       |
| pnpm, Prettier, markdownlint-cli2                            | `package.json`, `pnpm-lock.yaml`                    | By hand    | Yes in general; untested here, see below    |
| The runner's Python packages                                 | `conformance/runner/requirements.txt`               | By hand    | Yes, `pip`; they follow the suite's scripts |
| The `go` line, three times                                   | the three `go.mod` files                            | By hand    | No option for it found                      |
| CI's `postgres` service image                                | `.github/workflows/ci.yml`                          | By hand    | No                                          |
| golangci-lint, ShellCheck, zizmor, and eight SHA-256 digests | `Makefile`                                          | By hand    | No                                          |
| The suite's runner scripts, by commit and SHA-256            | `conformance/runner/Dockerfile`                     | By hand    | No                                          |

## Dependabot today

- **One pull request across ecosystems.** `multi-ecosystem-groups` puts
  "updates from all ecosystems in the group" in "a single pull request"
  ([how-to](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/secure-your-dependencies/configuring-multi-ecosystem-updates)).
  Each entry names its group and must set `patterns`; `commit-message`,
  `milestone`, `target-branch` and `pull-request-branch-name` can be set
  only on the group
  ([concept](https://docs.github.com/en/code-security/concepts/supply-chain-security/multi-ecosystem-updates)).
  So pulsar's separate `build` and `ci` prefixes become one. The feature is
  for version updates; the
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
- **pnpm 12.** pulsar records that Dependabot "cannot update a pnpm 12
  lockfile". That is no longer true as a general statement. Dependabot's
  supported versions have included pnpm 12 since
  [2026-09-15](https://github.com/dependabot/dependabot-core/pull/16169).
  The evidence recorded in `docs/harness.md`, the log line
  "VulnerabilityAuditor: missing lockfile", comes from a helper that looks
  only for npm's lockfiles
  ([source](https://github.com/dependabot/dependabot-core/blob/v0.409.0/npm_and_yarn/lib/dependabot/npm_and_yarn/update_checker/vulnerability_auditor.rb)),
  so it does not show that pnpm 12 is the cause. But an
  [open issue](https://github.com/dependabot/dependabot-core/issues/17187)
  reports every job failing when `packageManager` pins a pnpm 12 other than
  the one in Dependabot's image. That image has 12.22.0 at `v0.409.0`;
  pulsar pinned 12.24.0 when surveyed and pins 12.29.0 since #121. Whether it
  works here is **UNVERIFIED**.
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

### Actions: a lockfile now exists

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

## Renovate

Renovate can reach most of what Dependabot cannot:

- the `go` line, once a rule enables it
  ([gomod manager](https://github.com/renovatebot/renovate/blob/45.49.7/lib/modules/manager/gomod/readme.md));
- workflow service images
  ([`extract.ts`](https://github.com/renovatebot/renovate/blob/45.49.7/lib/modules/manager/github-actions/extract.ts));
- `_VERSION` variables in a Makefile, through a preset and a comment on each
  ([`customManagers:makefileVersions`](https://github.com/renovatebot/renovate/blob/45.49.7/lib/config/presets/internal/custom-managers.preset.ts));
- anything a regular expression can match. Authelia updates the OpenID
  conformance suite's tag and commit this way
  ([`.renovaterc.json`](https://github.com/authelia/authelia/blob/3cb69bd28e310293883f8103b21b451bcdc7c5db/.renovaterc.json)).

It can put everything in one pull request, and has a cooldown,
`minimumReleaseAge`
([docs](https://github.com/renovatebot/renovate/blob/45.49.7/docs/usage/key-concepts/minimum-release-age.md)).
Its `github-release-attachments` datasource can look up the digest of a
release file, so the Makefile's SHA-256 values may be within reach too;
whether it can for ShellCheck's and zizmor's four files each is
**UNVERIFIED**.

The cost is trust and upkeep. The hosted app needs read and write access to
code, workflows, pull requests, issues, checks and commit statuses
([permissions](https://github.com/renovatebot/renovate/blob/45.49.7/docs/usage/security-and-permissions.md));
running it oneself means another workflow holding a token that can do the
same. A second app, Forking Renovate, only reads code and proposes changes
from its own fork; how that would fit here was not examined. The regular
expressions are configuration to maintain, for a handful of lines that change
a few times a year.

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

## What this means for pulsar

These were recommendations for the maintainer, not decisions.

**1. One Dependabot group for everything it can see, finished by hand in the
same pull request.** Keep monthly and seven days. Add the `docker` and
`docker-compose` ecosystems. This configuration passes pulsar's own zizmor
(`v1.33.1`, offline), and a title in the form such groups use passes
`scripts/check-commit-msg.sh --dependabot`; it has not been run on GitHub:

```yaml
version: 2

multi-ecosystem-groups:
  pins:
    schedule:
      interval: monthly
    commit-message:
      prefix: build

updates:
  - package-ecosystem: gomod
    directories: [/, /tools, /examples]
    patterns: ["*"]
    multi-ecosystem-group: pins
    cooldown:
      default-days: 7

  - package-ecosystem: github-actions
    directory: /
    patterns: ["*"]
    multi-ecosystem-group: pins
    cooldown:
      default-days: 7

  - package-ecosystem: docker
    directories: [/, /conformance/runner]
    patterns: ["*"]
    multi-ecosystem-group: pins
    cooldown:
      default-days: 7
    ignore:
      # requirements.txt holds wheels for this Python minor version.
      - dependency-name: python
        update-types:
          ["version-update:semver-major", "version-update:semver-minor"]

  - package-ecosystem: docker-compose
    directories: [/conformance, /examples]
    patterns: ["*"]
    multi-ecosystem-group: pins
    cooldown:
      default-days: 7
    ignore:
      # A new major version is a decision, not an update.
      - dependency-name: postgres
        update-types: ["version-update:semver-major"]
      # These move with the suite's release, and with its runner scripts.
      - dependency-name: mongo
      - dependency-name: openid/conformance-suite*
```

Check on the first run that the `ignore` names match: Dependabot names an
image
[without its registry host](https://github.com/dependabot/dependabot-core/pull/16595).

Each month, on Dependabot's branch, the maintainer or an agent adds one
commit with what it cannot see: the three `go` lines when the `golang` image
moved, CI's `postgres` line when the Compose files' moved, the three Makefile
tools with their digests, the Node tools, and the conformance suite when it
has a new release. Then the changelog entry, `make verify`,
`make conformance` and `make examples`, and one merge.

**2. Let a gate find the leftovers that must agree.** `make dockerfile-check`
already fails when the `golang` image and the `go` lines differ. Nothing does
so for `postgres`, which three files call the same image. A check of a few
lines, that `ci.yml` and both Compose files name one image, would turn a
forgotten line into a failed pull request.

**3. For the first catch-up now,** either order works: merge the group
configuration first, and trigger it; or update everything by hand in one pull
request and close Dependabot's four. The second does not depend on a feature
pulsar has not tried. Close the old ones by hand either way: Dependabot has
been [reported](https://github.com/dependabot/dependabot-core/issues/16783)
not to close pull requests whose entry later moved into such a group. #121
took the second.

**4. Correct the pnpm statement** in `.github/dependabot.yml` and
`docs/harness.md`. The tools can stay by hand, two packages and pnpm itself;
if that is a nuisance, try an `npm` entry outside the group once, where a
failure cannot disturb the rest.

**5. Not Renovate, for now.** It covers more, and Authelia shows it handling
the conformance suite. For one maintainer it adds an app, or a token, that
can write code and workflows, to save one short commit a month.

**6. Leave SHA-pinned actions as they are** until Scorecard accepts the
lockfile. Then move: GitHub recommends it over SHA pins, it covers the
actions that actions use, and, with tags back in the workflows, alerts should
work again.

**7. Do not rely on the monthly run for security.** Dependabot's security
updates are separate and have no cooldown, but a fix in Go's standard library
arrives as a new Go release, which here waits for the `golang` image and the
hand commit. `govulncheck` in `make verify` reports such a vulnerability when
pulsar's code reaches it, but only if it runs with a Go release that has it:
it checks the standard library of "the Go version specified by the “go”
command found on the PATH"
([documentation](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)), not
of the `go` line. On a machine with Go 1.27.5 it reported nothing while the
repository still named 1.27.4, and run with 1.27.4 it reported three
([go-and-terraform.md](go-and-terraform.md#go-releases)); since #125 the gate
runs it with the release the repository names. CI, whose Go comes from
`go.mod`, runs only on a push or a pull request, so a quiet repository does
not hear of one. A weekly scheduled run of `make vulncheck` would close that,
if the repository stays active.

What would change this: the combined pull request failing to combine in two
consecutive months, or the hand commit being forgotten repeatedly, would
justify Renovate. Dependabot gaining
[service images](https://github.com/dependabot/dependabot-core/issues/17153)
would shorten the hand commit.
