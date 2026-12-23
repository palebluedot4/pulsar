# README conventions

Surveyed 2026-11-04, extended 2026-11-11 and rechecked 2026-12-23, by
reading the READMEs and docs of widely adopted open-source projects (fetched
with `gh api repos/<owner>/<repo>/readme`). Anything not confirmed is marked
**UNVERIFIED**.

The extension asked what the maintainer needed to restructure `README.md`,
whose opening was then one paragraph of about 100 lines listing behaviors,
error codes and lifetimes. It covers: the structure and length of twelve
READMEs; how OpenID and OAuth projects present the specifications they
support; how projects state that development is paused, finished or in
maintenance; where configuration reference goes; what documentation style
guides say that bears on a README; and reporting conformance. The recheck
added what belongs in a README and what in `AGENTS.md`. READMEs were read on
2026-12-23 at these default-branch commits:

- `kubernetes/kubernetes` `8bee682f9af5b0dfe47a353d6256d6b6231cf65d`
- `etcd-io/etcd` `f85a0b355cd1fc7a80dd6bc58e0ecde7e41262c1`
- `prometheus/prometheus` `21d90f7532e3c6e6ad77ef7d89a5fc78af362a83`
- `caddyserver/caddy` `5e8b49ad6fd12e6509f48b92b66b8c1416917f09`
- `golang/go` `064367fc155b98a87caf3d7b2c421e8caf0519c2`
- `hashicorp/terraform` `ff79b3b490ca06ec4acc0003212f46a0e89c9008`
- `dexidp/dex` `33928e585a4ca49d9a2e32b6dcee7ba6f591489e`
- `ory/hydra` `4174065ffb052799890f7480f5360a877a67ffc1`
- `zitadel/oidc` `a6b6c11668cdb9cf5da787236dc8a9dbe8135dcf`
- `panva/node-oidc-provider` `059f23ee429aacd7d8968462a5ae168410de9d77`
- `luikyv/go-oidc` `0499ba715d4164b37f27d4c96f090789be7ab583`
- `keycloak/keycloak` `8198a5f295deec23393c861e96e77229e8573c3d`

Style guides were read from GitHub's, Google's, Kubernetes's and Diátaxis's
published pages.

## Structure

- **Open literally.** Every widely adopted project checked (Kubernetes,
  Istio, etcd, Caddy, Prometheus and others) opens with what it does. A name's
  meaning is carried by the logo and the name itself; where it is explained at
  all, it takes one to three sentences in the docs or at the end of the
  README (Caddy's `## About`), never a leading section.
- **GitHub** ("About READMEs"): what the project does, why it is useful, how
  to start, where to get help, who maintains it; relative links; GitHub
  generates a table of contents from headings. "A README should only contain
  information necessary for developers to get started using and contributing
  to your project. Longer documentation is best suited for wikis."
  <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes>
- **makeareadme.com:** name, description, badges, visuals, installation,
  usage, support, roadmap, contributing, authors, license, project status;
  move depth into other documents. <https://www.makeareadme.com/>
- **Standard Readme:** title, short description, install, usage,
  contributing, license required; a table of contents beyond 100 lines.
  <https://github.com/RichardLitt/standard-readme>
- **Google documentation guide:** a README is "a short summary" that includes
  status ("deprecated, or not for general release") and links to fuller docs.
  <https://google.github.io/styleguide/docguide/READMEs.html>
- **Length:** of the twelve READMEs below, ten run 42–231 lines; the
  outliers are a manual (go-oidc, 1,203 lines) and an adopter list (Hydra,
  707, about 350 of them adopters).
- **Status:** etcd and Harbor warn that `main` may be unstable; a GitHub
  `> [!WARNING]` alert is the current idiom.
- **Diagrams:** at most one Mermaid diagram; depth goes in `docs/`.

## Twelve READMEs compared

"Opening" is the prose before the first `##` heading, leaving out logos and
badges. "Quickstart" is the section where a reader first gets something
running, and the line of its heading.

| Project            | Lines | Opening                                                                                                 | Quickstart                                                       | Depth lives in                                                                   |
| ------------------ | ----- | ------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| Kubernetes         | 100   | Six sentences in three paragraphs: what it is, its lineage (Borg), its host (CNCF)                      | None; "See our documentation on kubernetes.io"; build at line 35 | kubernetes.io; the `community` repository for contributors                       |
| etcd               | 204   | A note that `main` may be broken, one sentence, four bulleted qualities, three short paragraphs         | "Getting started", line 61, after Documentation and Maintainers  | etcd.io/docs; Go package docs                                                    |
| Prometheus         | 231   | A line sending readers to prometheus.io, one sentence, eight bulleted distinguishing features           | "Install", line 40, with a one-line `docker run` at line 60      | prometheus.io                                                                    |
| Caddy              | 225   | A tagline and one sentence, then a menu (table of contents) and a bulleted feature list linking to docs | "Install", line 98; "Quick start", line 164, links out           | caddyserver.com/docs; the name's story in `## About` at the end                  |
| Go                 | 42    | One sentence                                                                                            | None; links to go.dev/dl and the install guide                   | go.dev                                                                           |
| Terraform          | 48    | Five links, two sentences, four bulleted features                                                       | None; links to tutorials                                         | developer.hashicorp.com                                                          |
| Dex                | 127   | Two sentences                                                                                           | None; "Documentation" links to dexidp.io                         | dexidp.io; the README keeps an ID token example and a connector table            |
| Ory Hydra          | 707   | Two sentences, then a generated table of contents                                                       | "Quickstart", line 199, after certification and deployment       | ory.com/docs/hydra; `DEVELOP.md`                                                 |
| zitadel/oidc       | 226   | Three sentences and a `> [!NOTE]` alert                                                                 | "How To Use It", line 49: run the example OP and RP              | The README, `example/` and Go package docs                                       |
| node-oidc-provider | 177   | One sentence, then a table of contents                                                                  | A code sample under "Documentation & Configuration", line 92     | `docs/README.md` (5,389 lines) in the repository                                 |
| go-oidc            | 1,203 | One sentence: "A configurable OpenID Connect Provider for Go."                                          | "Get Started", line 57, after specifications and certification   | The README itself: a table of contents and 31 sections, one per grant or feature |
| Keycloak           | 87    | Two sentences under the heading "Open Source Identity and Access Management"                            | "Getting started", line 37: two commands                         | keycloak.org; `docs/building.md` and `docs/tests.md` for contributors            |

- **Openings are short.** None of the twelve opens with more than six
  sentences of prose; the longest, Kubernetes, is three paragraphs. Where
  there is more to say up front, it is a bulleted list of features (etcd,
  Prometheus, Terraform, Caddy), not a longer paragraph.
- **Order.** What it is; how to get it or run it; where the documentation
  is; how to get help, contribute and report a vulnerability; license. The
  OpenID projects put their specification list and certification before the
  quickstart (node-oidc-provider, go-oidc, Hydra).
- **Depth lives elsewhere.** Ten of the twelve keep behavior and
  configuration out of the README, on a website or in a file under `docs/`;
  only go-oidc and, for its example server, zitadel/oidc keep it in the
  README.

## Presenting supported specifications

- **node-oidc-provider:** a bulleted list headed "Implemented specs &
  features", each item the specification's short name (`RFC7636`) linked to
  its text, marked "(not exhaustive)", with a note that "not all features
  are enabled by default". Experimental features are a separate list that
  names each draft's version.
  <https://github.com/panva/node-oidc-provider#implemented-specs--features>
- **go-oidc:** a bulleted list, "Supported Specifications", each linked to
  its text, with drafts under their own `### Drafts` heading.
  <https://github.com/luikyv/go-oidc#supported-specifications>
- **zitadel/oidc:** a table with one row per feature and columns "Relying
  party", "OpenID Provider" and "Specification", the last linking to the
  section (for example, "OpenID Connect Core 1.0, Section 3.1"). Cells read
  `yes`, `no` or `not yet`; one `no` carries a footnote linking to the issue
  that explains it. <https://github.com/zitadel/oidc#features>
- **Hydra:** two bulleted lists, IETF and OpenID Foundation specifications,
  linked to their texts, with no statement of what is not supported.
  <https://github.com/ory/hydra#oauth2-and-openid-connect-open-standards>
- **Dex:** its connectors in a table with a `status` column (stable, beta,
  alpha), definitions of each status beneath, and a "notes" column that
  carries a warning ("Unmaintained and likely vulnerable to auth bypasses")
  linking to a discussion. <https://github.com/dexidp/dex#connectors>
- So: a list when the only fact is "implemented"; a table when each row
  carries more than one fact (role, status, section). Only zitadel/oidc and
  Dex state in the README what is not supported, each with a reason or a
  link to one. Google's guide agrees: when "Each item is three or more
  pieces of related data", "Use a table."
  <https://developers.google.com/style/tables>

## Stating status

- **GitHub alerts** (`> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`,
  `[!CAUTION]`): "Use alerts only when they are crucial for user success and
  limit them to one or two per article to prevent overloading the reader."
  `[!IMPORTANT]` is "Key information users need to know to achieve their
  goal"; `[!WARNING]`, "Urgent info that needs immediate user attention to
  avoid problems."
  <https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax#alerts>
- **Archiving** makes a repository read-only for all users, issues and pull
  requests included, and can be undone. GitHub recommends that you "update
  the README file and description, before you archive a repository."
  <https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories>
- **repostatus.org** defines eight statuses as badges for a README. The two
  nearest to pulsar: "Inactive – The project has reached a stable, usable
  state but is no longer being actively developed; support/maintenance will
  be provided as time allows", and "Concept – … the repository is only
  intended to be a limited example, demo, or proof-of-concept." None of the
  twelve READMEs above shows one. <https://www.repostatus.org/>
- **Google's docguide** lists, among what a README should include or point
  to, "Status of whether this package or library is deprecated, or not for
  general release, etc."
  <https://google.github.io/styleguide/docguide/READMEs.html>
- **Notices in well-known repositories,** each in the first lines:
  - Logrus (not archived): "**Logrus is in maintenance mode.** The project
    focuses on security, bug fixes, and performance improvements. New
    features are not planned", then why.
    <https://github.com/sirupsen/logrus>
  - Moment.js: "Moment.js is a legacy project, now in **maintenance mode**.
    New features are not being accepted", linking a status update.
    <https://github.com/moment/moment>
  - golang/lint (archived): "**NOTE:** Golint is deprecated and frozen",
    linking the issue that decided it, then what to use instead.
    <https://github.com/golang/lint>
  - golang/mock (archived): "**Update, June 2023**: _This repo and tool are
    no longer maintained._" A dated notice. <https://github.com/golang/mock>
  - IdentityServer4 (archived): "This project is not maintained anymore and
    is now archived", then that it has known vulnerabilities and where the
    successor is. <https://github.com/DuendeArchive/IdentityServer4>
  - zitadel/oidc: a `> [!NOTE]` alert, "We currently have limited
    availability for feature reviews", linking a discussion.
    <https://github.com/zitadel/oidc>
  - Hydra's login and consent app opens "This is a reference implementation
    for the User Login and Consent flow of Ory OAuth2 service (Hydra)".
    <https://github.com/ory/hydra-login-consent-node>
- So: the status comes first, in one or two sentences, says what will and
  will not change (security fixes, features, reviews), and links to the
  record of the decision. Dated notices (golang/mock) and links do not go
  stale the way "currently" does; the Kubernetes guide says to "Avoid words
  like 'currently' and 'new.'"
  <https://kubernetes.io/docs/contribute/style/style-guide/#avoid-statements-that-will-soon-be-out-of-date>

## Where configuration reference goes

- **On the project's website:** etcd ("every flag has a corresponding
  environment variable … prefixed with `ETCD_`"),
  <https://etcd.io/docs/latest/op-guide/configuration/>; Prometheus,
  <https://prometheus.io/docs/prometheus/latest/configuration/configuration/>;
  Terraform's environment variables,
  <https://developer.hashicorp.com/terraform/cli/config/environment-variables>;
  Keycloak's options, each with its `KC_` variable,
  <https://www.keycloak.org/server/all-config>; Dex,
  <https://dexidp.io/docs/configuration/>; Hydra, linked from the README's
  "Documentation" as "Configuration reference",
  <https://www.ory.com/docs/self-hosted/oel/oauth2/configuration>.
- **In a file in the repository:** node-oidc-provider's `docs/README.md`,
  whose "Configuration options" section runs from line 616 to 5,244.
  <https://github.com/panva/node-oidc-provider/blob/main/docs/README.md>
- **In the README:** zitadel/oidc, a three-row table (Name, Format,
  Description) of its example server's variables; go-oidc, per feature in
  its 1,203-line README.
- So: a long reference lives outside the README, and the README links to
  it. A short table sits in a README only when the variables are few and
  serve the quickstart (zitadel/oidc).

## Documentation guidance

- **GitHub:** "A README should only contain information necessary for
  developers to get started using and contributing to your project." It
  generates an outline from headings, and recommends relative links.
  "Helpful topics to classify a repository include the repository's intended
  purpose, subject area, community, or language", at most 20, each at most
  50 characters.
  <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes>,
  <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/classifying-your-repository-with-topics>
- **Google docguide:** "A README is a short summary of the contents of a
  directory"; "At a minimum, your `README.md` file should contain a link to
  your user- and/or team-facing documentation."
  <https://google.github.io/styleguide/docguide/READMEs.html>
- **Google developer documentation style guide:** "Break up walls of text to
  aid in scannability. For example, separate paragraphs, create headings,
  and use lists. Use shorter sentences. Try to use fewer than 26 words per
  sentence." "Place distinguishing and important information of a paragraph
  in the first sentence to aid in scannability."
  <https://developers.google.com/style/accessibility>. "Use descriptive
  headings and titles because they help a reader navigate their browser and
  the page." <https://developers.google.com/style/headings>. "Put conditions
  before instructions, not after."
  <https://developers.google.com/style/highlights>
- **Kubernetes style guide:** "Try to keep paragraphs under 6 sentences."
  Headings at levels 4 to 6 only when necessary: "If your content is that
  detailed, it may need to be broken into separate articles." "Manually wrap
  paragraphs in the Markdown source", since diffs are line by line.
  <https://kubernetes.io/docs/contribute/style/style-guide/>. Its pages are
  of four types, concept, task, tutorial and reference, and it points to
  Diátaxis. <https://kubernetes.io/docs/contribute/style/page-content-types/>
- **Diátaxis:** "there are fundamentally four identifiable kinds of
  documentation, that respond to four different needs": tutorials
  (learning-oriented), how-to guides (goal-oriented), reference
  (information-oriented) and explanation (understanding-oriented). "Crossing
  or blurring the boundaries described in the map is at the heart of a vast
  number of problems in documentation." <https://diataxis.fr/start-here/>.
  Reference "should be **austere**. One hardly _reads_ reference material;
  one _consults_ it", "structured according to the structure of the
  machinery itself". <https://diataxis.fr/reference/>
- So: a README is the entry point (what, status, how to start, where the
  rest is), and an inventory of behavior consulted by endpoint, as pulsar's
  opening was in November, is reference. Paragraphs of six sentences
  or more, and sentences of 26 words or more, are what the guides above
  would break into lists, tables or separate pages.

## Presenting OpenID conformance and certification

- `panva/node-oidc-provider` has a `## Certification` section after its spec
  list, showing the official mark linked to the certification page with the
  Foundation's wording: "Filip Skokan has [certified] that oidc-provider
  conforms to the following profiles of the OpenID Connect™ protocol".
  <https://github.com/panva/node-oidc-provider>
- `luikyv/go-oidc` uses the same wording after a supported-specifications
  list; Hydra notes it was certified on a specific version (v1.0.0) with the
  unmodified reference login app.
- `zitadel/oidc` links **public conformance plan results**
  (`certification.openid.net/plan-detail.html?public=true&plan=…`) and keeps a
  spec table marked yes / no / not yet with links to spec sections. Its
  README calls the RP "certified for the basic and config profile", with the
  plan results as the links.
- The Foundation's page says that "The free suite of conformance tests are
  available to anyone" and that "Certified implementations can use the
  “OpenID Certified” certification mark."
  <https://openid.net/certification/>. The mark "and associated language can
  be used in ways described in Section 3(d) of the OpenID Certification Terms
  and Conditions by organizations that have achieved OpenID Certification."
  <https://openid.net/certification/mark/>
- What is certified is a deployment, by whoever is responsible for it: "Any
  online deployment of a product or service that implements a conformance
  profile" is eligible, "A different protocol endpoint is a different
  deployment and requires a separate certification", and certifications "do
  not expire", but carry their date.
  <https://openid.net/certification/what-is-self-certification-faq/>
- Certifying to the OpenID Connect profiles costs a member $700 and a
  non-member $3,500 per new deployment, within a calendar year.
  <https://openid.net/certification/fees/>. An open source project can ask
  for one fee waiver a year; the requester "must be an OpenID Foundation
  member in good standing", and no primary maintainer may be paid for the
  work. The policy was last updated on 2026-10-29.
  <https://openid.net/certification/open-source-project-certification-policy/>
- So the accurate claim without a certification names the suite's release,
  the plans, the results and their date, and links to the run, as pulsar's
  README does. pulsar is not deployed online, so it has nothing to certify.

## Badges

- **Meaningful:** CI status from a live workflow; OpenSSF Scorecard
  (`https://api.scorecard.dev/projects/github.com/{owner}/{repo}/badge`,
  shown by etcd, Prometheus, Envoy, Jaeger, Vitess); conformance results
  produced by CI; Go Reference only if the module exports packages worth
  importing; coverage only if wired to CI.
- **Noise:** Go Report Card, whose authors have retired it: its repository is
  archived, with a notice that the site would stay up until 2026-07-01, "after
  which the servers will be shut down"
  (<https://github.com/gojp/goreportcard>; its badges still answered on
  2026-12-23, and etcd, Dex, zitadel/oidc and go-oidc still show one);
  license (GitHub's sidebar shows it); release, stars, "PRs welcome"; any
  hand-written static "passing" badge.

## README, `AGENTS.md` and `llms.txt`

- **The split.** The format's own site: "README.md files are for humans:
  quick starts, project descriptions, and contribution guidelines."
  `AGENTS.md` holds "the extra, sometimes detailed context coding agents
  need: build steps, tests, and conventions that might clutter a README or
  aren’t relevant to human contributors." <https://agents.md/>
- **What earns a place in the agent's file.** Anthropic: it "works best when
  it only holds what Claude couldn't work out from the code itself", since
  every line takes attention in every session.
  <https://code.claude.com/docs/en/best-practices>. OpenAI describes "A
  short AGENTS.md (roughly 100 lines)" that "serves primarily as a map, with
  pointers to deeper sources of truth elsewhere".
  <https://openai.com/index/harness-engineering/>
- **In the twelve repositories,** six have a root `AGENTS.md`: Kubernetes
  (39 lines), etcd (37), Prometheus (176), Caddy (241), go-oidc (16) and
  Keycloak (52). They hold commands, constraints, style and contribution
  rules. No README of the twelve mentions its `AGENTS.md`, and none changed
  for agents' sake: eight did not change between 2026-11-11 and 2026-12-23,
  and the other four's edits are listed at the end of this document.
- **`llms.txt`** is a proposed standard file, `/llms.txt`, "to provide
  information to help agents use a website". It is served at a path of a
  website. <https://llmstxt.org/>. None of the twelve
  repositories has one at its root. pulsar has no website, and an agent in
  the repository gets the same curated list of links from `AGENTS.md`, so it
  needs none.
- So: pulsar's README stays written for people. It links to `AGENTS.md` as
  part of how the project was built, which is its subject, and leaves
  commands for agents, conventions and constraints there. The README's
  "Verifying it" repeats four `make` targets, for a person who has just
  cloned it.

## Being open about AI-assisted development

- **Ghostty** keeps a separate `AI_POLICY.md`: "Ghostty is written with plenty
  of AI assistance … Our reason for the strict AI policy is not due to an
  anti-AI stance". <https://github.com/ghostty-org/ghostty/blob/main/AI_POLICY.md>
- **simonw/tools** links a colophon listing commit messages and transcripts
  for every tool: evidence rather than claims.
  <https://github.com/simonw/tools>
- **mitsuhiko/sloppy-xml-py** carries a disclaimer that the library is 100% AI
  generated and its quality cannot be vouched for — a framing to avoid when
  the point is that the method produces verifiable quality.
- OpenAI's harness-engineering post says its repository's knowledge base
  "lives in a structured docs/ directory treated as the system of record".
  <https://openai.com/index/harness-engineering/>

## Outline derived from the above

Written 2026-11-11, and what `README.md` follows since. A README of 100–200
lines, in the range of the comparable projects, with no paragraph of six
sentences or more (Kubernetes) and sentences under 26 words (Google):

1. Title, a few meaningful badges, and an opening of two or three literal
   sentences: an OpenID Provider in Go, built by AI agents under a harness
   whose every control names its evidence. No behavior, error codes or
   lifetimes here (every project surveyed).
2. Status, as one `> [!IMPORTANT]` alert directly after the opening (GitHub:
   one or two alerts per page), in the pattern of Logrus and golang/mock:
   - a reference implementation, not for production use;
   - its scope, linked (the specifications below, and "Deliberately not
     doing" in `AGENTS.md`), is implemented;
   - development paused on a stated date, not "currently" (Kubernetes);
   - what that means: whether issues, pull requests and security reports
     (`SECURITY.md`) are still answered. Only what the maintainer will
     actually do; repostatus.org's "Inactive" wording, "support/maintenance
     will be provided as time allows", fits only if that is so.
3. Evidence at a glance: the latest conformance result in one dated sentence
   with its commit, linked to `conformance/README.md`; requirement-to-test
   traceability; eval results.
4. Quickstart: the minimum to run it, PostgreSQL, the three or four
   variables, `go run`, then `curl` of the discovery document, with links to
   the configuration and operations documents below (Keycloak's first
   command is at line 41, zitadel/oidc's at 56, Prometheus's at 60).
5. What is implemented: a table, one row per specification, linking to its
   text, its `docs/requirements/` file and its document under `docs/`; then
   what is deliberately not implemented, each with its reason or a link to
   one (zitadel/oidc, Dex).
6. Documentation: a list of links to the documents under `docs/`,
   `conformance/README.md`, `examples/README.md`, the ADRs and `GLOSSARY.md`
   (Google docguide: at minimum, link the documentation).
7. How it was built: links into the harness documentation, evals, execution
   plans and transcripts, with measured results and their limits.
8. One architecture diagram.
9. Verifying it: `make setup`, `make verify`, `make conformance`,
   `make examples`, each a line, the detail in the linked READMEs.
10. About the name: 80–150 words at the end (Caddy's `## About`).
11. License.

The repository's description is the opening's first sentence, and its topics
are set. GitHub's advice before archiving is to update both the README and
the description, so the two should agree on the status; the same goes for
unarchiving. On 2026-12-23 the repository is no longer archived, and the
README's status alert still says that it is.

## Where the README's long detail went

Diátaxis's reference, "structured according to the structure of the
machinery itself", suggests austere documents under `docs/`, each fact with
its clause and requirement IDs. The restructuring kept them to three:

- `docs/behavior.md`: what each endpoint does, and the lifetimes, in a table
  (three or more related facts per item is Google's case for one).
- `docs/configuration.md`: every environment variable, and the registry
  format. The README's quickstart shows only the variables it needs, as
  etcd, Prometheus, Keycloak, Hydra and node-oidc-provider do.
- `docs/operations.md`: the how-to guides, one heading per task, conditions
  before instructions (Google).

Conformance and examples keep their detail in `conformance/README.md` and
`examples/README.md`, and reasons stay in the ADRs: explanation is a kind of
its own in Diátaxis.

## Rechecked 2026-12-23

Changed:

- The twelve READMEs, read at 2026-11-11's commits -> at today's. The changes
  are small: Dex's logo; zitadel/oidc's example addresses and a row for RFC
  9207, `yes` for the provider; node-oidc-provider's draft of Client ID
  Metadata Documents, 02 -> 03; go-oidc's ML-DSA algorithms. Line counts,
  node-oidc-provider's documentation and Hydra's configuration link are
  updated.
- Go Report Card, UNVERIFIED -> retired by its authors.
- OpenAI's harness post, UNVERIFIED -> quoted from the post; the claim that
  its repository is not public is dropped, as the post does not settle it.
- Certification: added the fees, the fee waiver's conditions and that a
  certification covers a deployment, from the Foundation's pages; dropped
  "granted only after passing, paying and publication", which the pages read
  do not say in one place and the waiver qualifies.
- New section: README, `AGENTS.md` and `llms.txt`.
- The advice on restructuring the README, now followed, is stated as done.

Confirmed unchanged: the quotations from GitHub's, Google's, Kubernetes's,
Diátaxis's and repostatus.org's pages, and the status notices of the
well-known repositories. Not read: the Certification Terms and Conditions
that govern the mark.
