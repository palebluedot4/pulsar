# pulsar's own targets, which the Makefile includes. The template never changes
# this file.

# What the template's checks leave out. All but build are pulsar's own; build is
# the template's, here so that CI, which runs `make check`, also builds.
CHECKS += tidy-check examples-lint spell repocheck dockerfile-check build

# The examples are a module of their own, which must not require pulsar's. Its
# tests need a running pulsar, so only `make examples` runs them.
EXAMPLES := examples

# Go tools that the template does not have, in a module of their own, so that
# the server's dependency graph stays the server's alone and Dependabot still
# updates them.
TOOL := go tool -modfile=tools/go.mod

GO_MOD_VERSION := $(shell awk '$$1 == "go" { print $$2 }' go.mod)

# govulncheck checks the standard library of the Go release it runs with, so on
# a machine with a newer Go it would pass what the repository still builds with.
GOVULNCHECK := GOTOOLCHAIN=go$(GO_MOD_VERSION) $(GOVULNCHECK)

tools: tools-download

.PHONY: tools-download
tools-download:
	go -C tools mod download
	go -C $(EXAMPLES) mod download
	@# What tidy-check reads offline: also the tests of dependencies.
	go -C tools mod tidy -diff >/dev/null || true
	go -C $(EXAMPLES) mod tidy -diff >/dev/null || true

.PHONY: verify
verify: check govulncheck ## check, and the known vulnerabilities that the code reaches (network)

.PHONY: tidy-check
tidy-check: installed ## The go.mod of the tools and of the examples
	go -C tools mod tidy -diff
	go -C $(EXAMPLES) mod tidy -diff

# The formatters walk into the examples' module; `golangci-lint run` stops at
# its go.mod.
.PHONY: examples-lint
examples-lint: installed ## The examples' code, by golangci-lint
	cd $(EXAMPLES) && $(CURDIR)/$(GOLANGCI_LINT) run ./...

build: examples-build

.PHONY: examples-build
examples-build: installed
	CGO_ENABLED=0 go -C $(EXAMPLES) build -trimpath -o $(CURDIR)/dist/examples/ ./...

govulncheck: examples-govulncheck

.PHONY: examples-govulncheck
examples-govulncheck:
	$(GOVULNCHECK) -C $(EXAMPLES) ./...

# golangci-lint checks Go's spelling; this checks the prose and configuration
# around it, so that common British spellings fail. pnpm-lock.yaml is generated.
.PHONY: spell
spell: installed ## British spellings and common misspellings outside Go
	$(ON_FILES) '*.md' '*.sh' '*.yml' '*.yaml' '*.json' '*.jsonc' '*.sql' '*.txt' \
		Makefile '*.mk' Dockerfile '*/Dockerfile' '.githooks/*' ':!pnpm-lock.yaml' \
		-- $(TOOL) misspell -locale US -error

.PHONY: repocheck
repocheck: installed ## Requirement traceability, TODO(#N) form, documented paths and links, one postgres image
	go run ./internal/cmd/repocheck

# The golang image pins GOTOOLCHAIN=local, so the Dockerfile builds only with
# the Go release that go.mod names, and no check builds the image. The other
# modules name the same release, so that a Go security fix reaches them too.
.PHONY: dockerfile-check
dockerfile-check: ## The Dockerfile and every module name go.mod's Go release
	@scripts/check-go-release.sh '$(GO_MOD_VERSION)' tools/go.mod $(EXAMPLES)/go.mod

# go test takes one fuzz target at a time. Run these when the code they reach
# changes and before a release, and commit any input that fails, which go test
# writes to the package's testdata/fuzz and then runs as a seed. Four workers,
# since each one of FuzzClientAssertion's opens connections to the test
# database.
FUZZTIME ?= 1m
FUZZ := go test -run '^$$' -parallel 4 -fuzztime $(FUZZTIME)

.PHONY: fuzz
fuzz: ## Fuzz the registry parser, authorization requests and client assertions, FUZZTIME=1m each; not a gate
	$(FUZZ) -fuzz '^FuzzParse$$' ./internal/registry
	$(FUZZ) -fuzz '^FuzzAuthorizationRequest$$' ./internal/server
	$(FUZZ) -fuzz '^FuzzClientAssertion$$' ./internal/server

# The version the image is built as, which `pulsar version` prints: the
# nearest tag, the commits since it and the abbreviated commit, or the
# commit alone if no tag is reachable, as in CI's shallow checkout; outside
# a Git checkout, such as a downloaded archive, "(devel)". It is exported, not
# written into the recipe, where the shell would run what a tag's name holds.
conformance examples: export PULSAR_VERSION = $(shell git describe --tags --always --dirty 2>/dev/null || echo '(devel)')

.PHONY: conformance
conformance: ## Run the OpenID conformance suite's Config OP, Basic OP, Form Post Basic and RP-Initiated Logout plans against pulsar; needs Docker
	scripts/conformance.sh

.PHONY: examples
examples: ## Run the examples' tests against pulsar in Docker Compose; needs Docker
	scripts/examples.sh

# Mutation testing (#5): go-mutesting changes the code one mutant at a time
# and scripts/mutation-exec.sh runs the tests; a mutant they do not notice
# lived. It is a measurement, never a gate: three of these packages took
# almost six hours. So mutation runs those the branch touches, and
# mutation-all every one, for the full score. Why, what the scores mean, and
# those recorded so far: docs/mutation-testing.md.
MUTATION_CRITICAL := internal/guessing internal/login internal/oidc internal/registry internal/signing
MUTATION_BASE ?= origin/main
# Set it to run on these packages whatever the branch touches.
MUTATION_PACKAGES ?=

mutation-all: MUTATION_PACKAGES = $(MUTATION_CRITICAL)
.PHONY: mutation-all
mutation-all: mutation ## Mutation testing of every security-critical package at HEAD; takes hours

.PHONY: mutation
mutation: ## Mutation testing of the security-critical packages the branch changes, at HEAD; slow, not a gate
	MUTATION_BASE='$(MUTATION_BASE)' MUTATION_PACKAGES='$(MUTATION_PACKAGES)' scripts/mutation.sh $(MUTATION_CRITICAL)

# Skill evals run full Claude sessions on the logged-in credential: they draw on
# the plan's usage, or bill API credit if ANTHROPIC_API_KEY is set. So they are
# never part of a gate; the maintainer runs them. EVAL_MAX_COST_USD caps the
# evaluator's list-price estimate; it is not a bill. The models and the effort
# are pinned and Claude Code's auto-updates are off, so that results compare.
# The judge is another model than the one tested, since judges favor models
# related to them (https://arxiv.org/abs/2502.01534). One of the same family
# reduces that and does not remove it. --scaffold runs the fixture.sh of a case
# that has one, outside the evaluator's sandbox.
SKILL ?= right-sizing
EVAL_ABLATION ?= with-without
EVAL_MODEL ?= claude-opus-5-6
EVAL_JUDGE_MODEL ?= claude-sonnet-5-6
EVAL_EFFORT ?= medium
EVAL_RUNS ?= 3
EVAL_MAX_COST_USD ?= 30
# Extra flags, e.g. --keep-temp to read each run's workspace afterward. They
# go before --allow-tools, which takes every word after it as a tool.
EVAL_FLAGS ?=

.PHONY: eval
eval: ## Run a skill's evals (SKILL=right-sizing); uses plan usage or API credit
	DISABLE_AUTOUPDATER=1 CLAUDE_CODE_EFFORT_LEVEL=$(EVAL_EFFORT) \
		claude plugin eval .claude/skills --eval-dir $(SKILL)/evals --ablation $(EVAL_ABLATION) \
		--model $(EVAL_MODEL) --judge-model $(EVAL_JUDGE_MODEL) --runs $(EVAL_RUNS) \
		--max-cost-usd $(EVAL_MAX_COST_USD) --no-publish --scaffold $(EVAL_FLAGS) \
		--allow-tools Write WebSearch WebFetch
