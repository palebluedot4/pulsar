---
checked: 2026-12-23
decides:
  - docs/scope.md
  - docs/harness.md
---

# Releases: versions, tags and what a release workflow would need

Surveyed 2026-12-23, when pulsar had one tag, `v0.1.0`, and no GitHub Release.
It publishes no binary or image. The survey asks four things: whether a tag can
be deleted and its version used again; what `git describe` needs in CI; whether
to protect tags and enable immutable releases; and what a workflow that
publishes an image should do if one is ever added. Build flags and the version
stamp are in [`go-build.md`](go-build.md), and the image itself in
[`containers.md`](containers.md); neither is repeated here.

**What was carried out**, on 2026-12-24 (#133): recommendations 1 to 4 below.
`v0.1.0` was kept, and later versions have tags of their own. A ruleset now
protects `v*` tags (`docs/harness.md`), and release immutability was turned on
before the first GitHub Release. The checkout that builds the images, now in
`integration.yml`, is unchanged, and there
is no release workflow. Recommendation 5 still waits for a consumer. Since January
2027 the template's skill `release` picks the number and writes the notes, where
recommendation 1 left the number open and 4 called a GitHub Release optional. The rest
of this survey describes 2026-12-23.

Read for it: Semantic Versioning 2.0.0, the Go modules reference and the
module mirror's own page, GitHub's and Docker's documentation, all on
2026-12-23; `actions/checkout` at
[`v7.0.1`](https://github.com/actions/checkout/tree/v7.0.1), which pulsar
pins; and other providers' release workflows at the tags linked. Anything not
confirmed is marked **UNVERIFIED**.

## Reusing or deleting a version

**The rules agree: never reuse one.**

- "Once a versioned package has been released, the contents of that version
  MUST NOT be modified. Any modifications MUST be released as a new version"
  ([Semantic Versioning, item 3](https://semver.org/#spec-item-3)).
- "Don't change a tagged version of a module after publishing it. For
  developers using the module, Go tools authenticate a downloaded module
  against the first downloaded copy. If the two differ, Go tools will return
  a security error"
  ([Publishing a module](https://go.dev/doc/modules/publishing)).
- Moving a tag after the mirror has cached it is also a known attack. The
  backdoored `boltdb-go/bolt` was cached, its tag was then rewritten to clean
  code, and the mirror went on serving the malicious copy
  ([Socket](https://socket.dev/blog/malicious-package-exploits-go-module-proxy-caching-for-persistence)).
  A moved tag looks the same from outside, whatever the reason.

**`v0.1.0` is already in the public mirror.** Both checks were made on
2026-12-23 without requesting the version, which could have made the mirror
fetch it:

- <https://proxy.golang.org/github.com/palebluedot4/pulsar/@v/list> returns
  `v0.1.0`.
- The mirror's index, which records "the time it was first cached by
  proxy.golang.org" ([proxy.golang.org](https://proxy.golang.org/)), lists
  `v0.1.0` at `2026-12-04T18:32:19Z`, about 16 hours after the tag was made.
  It also lists pseudo-versions of commit `452d652` for the root module and
  for `examples/`, a minute or two earlier. Who asked for them is unknown.

So the version is public and used up, whether or not anyone depends on it:

- Deleting the tag withdraws nothing. The mirror's operators "do not accept
  requests to remove cached modules or versions", and suggest "creating a new
  version" ([proxy.golang.org](https://proxy.golang.org/), FAQ). The cached
  copy expires only where the license does not permit keeping it; pulsar's is
  Apache-2.0.
- Tagging another commit `v0.1.0` would leave GitHub and the mirror
  disagreeing about what it contains.
- Whether `sum.golang.org` has recorded its hash is **UNVERIFIED**: looking
  it up names the version, and would add the record if there were none. It
  does not change the answer.

`retract` in `go.mod` is the supported way to withdraw a version, for one
"published prematurely" or with "a severe problem"
([Go modules reference](https://go.dev/ref/mod#go-mod-file-retract)).
`v0.1.0` is neither: it marks what was archived on 2026-12-04, and
`go-build.md` records it.

Two smaller facts about pulsar's tags:

- A tag at the root versions the root module only. `examples/` and `tools/`
  are modules of their own and would need tags with their directory as a
  prefix ([reference](https://go.dev/ref/mod#vcs-version)); nothing imports
  them, so they need none.
- `go install` of a tagged version runs no Makefile, so nothing sets
  `main.version`, and `pulsar version` prints the version that Go records,
  the tag (`cmd/pulsar/main.go`). This is read from the source, not run.

## `git describe` in CI

`make conformance` and `make examples` stamp their images with
`git describe --tags --always --dirty`. `integration.yml` runs on pushes to `main` and
on pull requests, with `actions/checkout` at its defaults: one commit, no
tags. Its fetches were reproduced from the action's source
([`ref-helper.ts`](https://github.com/actions/checkout/blob/v7.0.1/src/ref-helper.ts))
on a throwaway repository with git 2.56.0. The branch's head was one commit
after an annotated `v0.2.0`:

| Checkout                                        | `git describe --tags --always` |
| ----------------------------------------------- | ------------------------------ |
| Branch, defaults (what `integration.yml` does)  | `9327ec2`                      |
| Branch, `fetch-tags: true`, depth 1             | `9327ec2`                      |
| Branch, `fetch-depth: 0`                        | `v0.2.0-1-g9327ec2`            |
| Workflow triggered by pushing the tag, defaults | `v0.2.0`                       |

- In CI today the version is the bare commit. That is accurate, it is what
  the comment in `project.mk` says, and those images are thrown away.
- `fetch-tags` alone does not help on a branch: with one commit of history,
  Git cannot see that the tag is an ancestor. Only `fetch-depth: 0` does.
- A workflow triggered by a tag needs neither. Since `v6.0.2` the action
  fetches the tag itself and keeps its annotation
  ([changelog](https://github.com/actions/checkout/blob/v7.0.1/CHANGELOG.md)).
  Older advice, to fetch all history or to force-fetch tags, predates that.

## Protecting tags

- **Rulesets.** A ruleset can target tags by pattern and restrict creations,
  updates and deletions, and block force pushes
  ([available rules](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets)).
  On 2026-12-23 pulsar's only ruleset targeted the default branch, so any
  credential that could push could move or delete `v0.1.0`.
- **Immutable releases** go further, for a tag that has a GitHub Release: the
  tag "cannot be changed, and cannot be deleted while the release exists";
  afterward "you cannot reuse the same tag name", even in a new repository
  of the same name. Publishing one also creates a signed attestation of the
  tag, commit and assets
  ([docs](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)).
  It is a repository setting, off in pulsar on 2026-12-23, and applies only "to
  future releases"
  ([how-to](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/establish-provenance-and-integrity/prevent-release-changes)).
- **Evidence that it works.** When attackers moved 76 of 77 `trivy-action`
  tags in March 2026, the one left alone, `0.35.0`, was protected by an
  immutable release
  ([GHSA-69fq-xp46-6x23](https://github.com/advisories/GHSA-69fq-xp46-6x23)).

## If pulsar ever publishes an image

GitHub's guidance on attestations sets the threshold: sign software "you
expect people to run `gh attestation verify ...` on", and do not sign
"Frequent builds that are just for automated testing"
([artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations)).
Every image pulsar builds today is the second kind.

What other providers do at their latest releases:

- **Dex** [`v2.46.1`](https://github.com/dexidp/dex/blob/v2.46.1/.github/workflows/artifacts.yaml):
  `docker/build-push-action`, a keyless `cosign sign` on the digest, and a
  GitHub provenance attestation pushed to the registry. Its SBOM step is
  commented out.
- **authentik** [`2026.11.1`](https://github.com/goauthentik/authentik/blob/version/2026.11.1/.github/workflows/release-publish.yml):
  `actions/attest`, and `gh attestation verify` on the image archives before
  they are pushed.
- **Authelia** [`v4.39.28`](https://github.com/authelia/authelia/blob/v4.39.28/.goreleaser.yml):
  GoReleaser with CycloneDX and SPDX SBOMs, and a GPG signature on the
  checksum file.

The mechanisms overlap, so a small project can take one of each:

- **Provenance.** `docker/build-push-action` adds it by default, at
  `mode=max` in a public repository. That mode records the values of build
  arguments ([Docker](https://docs.docker.com/build/ci/github-actions/attestations/));
  pulsar's only one, `VERSION`, is not secret.
- **SBOM.** `sbom: true` on the same action; BuildKit scans the final stage
  unless told otherwise
  ([Docker](https://docs.docker.com/build/metadata/attestations/sbom/)).
- **Signature.** `actions/attest` signs a provenance statement about the
  image's digest with a short-lived Sigstore certificate, so there is no key
  to keep, and `gh attestation verify` checks it. GitHub says attestations by
  themselves provide "SLSA v1.0 Build Level 2" (artifact attestations, above).
  A separate `cosign sign` would add a second signature by the same workflow
  identity; it is worth it only for consumers whose tooling expects one.

## What this means for pulsar

These were recommendations for the maintainer, not decisions; what became of
them is at the top.

**1. Keep `v0.1.0`; tag a new version next time.** Do not delete it: the
mirror keeps it, and the tag is what explains that copy. When pulsar is next
archived or reaches a milestone, tag the commit that is then on `main`, for
example `v0.2.0`. Below 1.0.0 "Anything MAY change at any time"
([item 4](https://semver.org/#spec-item-4)), so the number needs no more
thought than that. `go-build.md`'s statement that `v0.1.0` was the first tag
then stays true. If the maintainer still prefers to delete it, the number
must not be used again.

**2. Add a tag ruleset** for `v*` that restricts updates and deletions and
blocks force pushes, with no bypass. It takes a minute, has no upkeep, and
makes the first recommendation hold against a mistake, or a stolen token that
cannot change the repository's settings.

**3. Leave `integration.yml`'s checkout as it is.** The commit is the more useful name
for an image built from an untagged commit.

**4. Add no release workflow now.** Nobody would pull the image, pulsar must
not run in production, and unverified signatures protect no one. A GitHub
Release for a tag is optional, and useful only as a page of notes; if one is
ever published, turn on release immutability first.

**5. If a consumer ever needs a published image,** one workflow is enough:

- Trigger on tags matching `v*`. Refuse a tag that is not a plain version or
  whose commit is not on `main`: the malicious Trivy release above was built
  by its own pipeline from a commit that was never on `main`.
- Give only that job `packages: write`, `id-token: write` and
  `attestations: write`, behind an environment that needs the maintainer's
  approval.
- Take the version from the tag, passed through an environment variable and
  never interpolated into a script. The default checkout is enough for that;
  the check against `main` needs `fetch-depth: 0` or GitHub's compare API.
- Build from the existing `Dockerfile` without restoring a CI cache, which
  zizmor's
  [`cache-poisoning`](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/audits.md#cache-poisoning)
  audit flags in release workflows. Push to GitHub's own registry, which
  needs no stored secret.
- Set `sbom: true`, keep the default provenance, attest the pushed digest
  with `actions/attest`, and document the `gh attestation verify` command.
- Publish the release immutable, as a draft first when it has assets.

What would change this: an example or another repository that has to run
pulsar without building it. That consumer, not the tag, is the reason to
publish.
