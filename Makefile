# One entry point for every check. From the template; changes belong there, and
# this project's own targets in project.mk.
#
# `make check` is the definition of done. It is fast and offline, so it runs
# every time Claude stops, and it installs nothing: `make setup` does.
#
# macOS ships GNU Make 3.81, which ignores .SHELLFLAGS and .ONESHELL, so a
# recipe line is one command and logic goes in scripts/.

SHELL := /bin/bash

# The pinned tools, called directly: `pnpm run` may try to repair the install
# first, which the agent sandbox refuses.
NODE := node_modules/.bin/node
# These find no files themselves: on-files.sh says why.
ON_FILES := scripts/harness/on-files.sh
PRETTIER := $(ON_FILES) -- node_modules/.bin/prettier --log-level warn --ignore-unknown
SHELL_FILES := $(ON_FILES) '*.sh' '.githooks/*'
# A colon makes markdownlint take a name as it is, not as a pattern.
MARKDOWNLINT := $(ON_FILES) --prefix=: '*.md' -- node_modules/.bin/markdownlint-cli2 --no-globs
GOLANGCI_LINT := bin/golangci-lint
# It checks the standard library of the Go that it finds, so that has to be the
# release in go.mod. A line without one, such as `go 1.27`, leaves the installed Go.
# With +auto, Go takes the `go` line where that is newer than the `toolchain` line.
# Only the run gets it, since govulncheck itself can need a newer one to build.
GO_RELEASE = $(shell awk '$$1 == "go" { v = "go" $$2 } $$1 == "toolchain" { v = $$2 } END { if (v ~ /^go[0-9]+\.[0-9]+\.[0-9]+$$/) print v }' go.mod)
GOVULNCHECK = go run $(if $(GO_RELEASE),-exec 'env GOTOOLCHAIN=$(GO_RELEASE)+auto') golang.org/x/vuln/cmd/govulncheck@v1.11.0
SQLC := bin/sqlc

# The PostgreSQL for the tests, unless the variable names another one.
DB_COMPOSE := docker compose --file internal/postgres/postgrestest/compose.yaml
DB_URL := postgres://postgres@127.0.0.1:5433/postgres?sslmode=disable
DB_VARIABLE := TEST_DATABASE_URL

# The parts of `make check`. project.mk may add to them.
CHECKS := format-check markdown-lint shell-lint
CHECKS += lint test
CHECKS += sqlc-check
CHECKS += workflow-lint
CHECKS += harness-check

.DEFAULT_GOAL := help

include project.mk

.PHONY: help
help: ## Show the targets
	@awk 'BEGIN { FS = ":.*## " } /^[a-z-]+:.*## / { printf "  %-16s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: setup
setup: tools hooks ## Once per clone, and after a pin changes: tools and git hooks

.PHONY: tools
tools: unshare ## Install the pinned tools (network)
	pnpm install
	go mod download
	@# What the same command in `lint` reads offline: also the tests of dependencies.
	go mod tidy -diff >/dev/null || true
	$(NODE) scripts/harness/tools.ts install

# A worktree that Claude Code makes has links to the main checkout's tools. An
# installation would change those, so it starts with directories of its own.
.PHONY: unshare
unshare:
	find . -maxdepth 1 -type l \( -name node_modules -o -name bin -o -name .venv \) -delete

.PHONY: hooks
hooks:
	git config core.hooksPath .githooks

.PHONY: check
check: $(CHECKS) ## The definition of done

.PHONY: fmt
fmt: installed ## Format and fix everything in place
	@# The fixes come before the layout, which they can spoil. The dash goes on
	@# after a problem that has no fix: `make check` reports it.
	-$(MARKDOWNLINT) --fix
	$(PRETTIER) --write
	-$(GOLANGCI_LINT) run --fix ./...
	$(GOLANGCI_LINT) fmt ./...
	$(SHELL_FILES) -- bin/shfmt -w

.PHONY: format-check
format-check: installed ## Formatting
	$(PRETTIER) --check
	$(GOLANGCI_LINT) fmt --diff ./...

.PHONY: markdown-lint
markdown-lint: installed ## Markdown, by markdownlint
	$(MARKDOWNLINT)

.PHONY: shell-lint
shell-lint: installed ## Shell scripts, by ShellCheck, shfmt and this system's Bash
	$(SHELL_FILES) -- bin/shellcheck
	$(SHELL_FILES) -- bin/shfmt -d
	$(SHELL_FILES) --each -- /bin/bash -n

.PHONY: lint
lint: installed ## Code, by each language's linter
	go mod tidy -diff
	$(GOLANGCI_LINT) run ./...

.PHONY: test
test: installed ## Tests
	go test -race -shuffle=on ./...
	@$(if $($(DB_VARIABLE)),,echo "The tests that need PostgreSQL were skipped: make db" >&2)

.PHONY: build
build: installed ## What the project ships, into dist/
	CGO_ENABLED=0 go build -trimpath -o dist/ ./...

.PHONY: sqlc
sqlc: installed ## Write the Go code for the queries
	$(SQLC) generate

# Neither knows PostgreSQL's types and functions: a test has to run the query.
.PHONY: sqlc-check
sqlc-check: installed ## The queries' Go code is current, and no query has a known mistake
	$(SQLC) diff
	$(SQLC) vet

.PHONY: db
db: db-stop ## Start an empty PostgreSQL for the tests (Docker)
	$(DB_COMPOSE) up --detach --wait
	@echo "For the tests, until make db-stop: export $(DB_VARIABLE)='$(DB_URL)'"

.PHONY: db-stop
db-stop: ## Stop it, and delete its data
	$(DB_COMPOSE) down --volumes --remove-orphans --timeout 0

# actionlint skips the shell in a workflow without a word if it finds no
# ShellCheck, so it is given the pinned one. zizmor is offline unless CI sets
# ZIZMOR_GITHUB_TOKEN, and then also runs the audits that ask GitHub.
.PHONY: workflow-lint
workflow-lint: installed ## GitHub Actions, by actionlint and zizmor
	bin/actionlint -shellcheck=bin/shellcheck
	bin/zizmor --quiet --strict-collection $(if $(ZIZMOR_GITHUB_TOKEN),,--offline) .github

.PHONY: harness-check
harness-check: installed ## The hooks still refuse, and AGENTS.md names files that exist
	$(NODE) scripts/harness/self-check.ts

.PHONY: outdated
outdated: ## Updates; for Go with their dates, the others have waited 7 days (network)
	pnpm outdated --long --include-github-actions || true
	go list -m -u -f '{{if and .Update (not .Indirect)}}{{.Path}} {{.Version}} -> {{.Update.Version}} ({{.Update.Time.Format "2006-01-02"}}){{end}}' all
	uvx copier@9.19.3 check-update --quiet \
		|| echo "The template has a newer version, or could not be read. Its notes: https://github.com/palebluedot4/nebula/releases"

.PHONY: audit
audit: govulncheck ## Known vulnerabilities in what is locked (network)
	pnpm audit

.PHONY: govulncheck
govulncheck: ## Known vulnerabilities that the Go code reaches (network)
	$(GOVULNCHECK) ./...

.PHONY: template-update
template-update: installed ## Take the template's changes, on a branch, after reading its notes (network)
	$(NODE) scripts/harness/template-update.ts

# The first line's message is for a clone where nothing is installed yet.
.PHONY: installed
installed:
	@[[ -x $(NODE) ]] || { echo "The tools are not installed. The maintainer runs: make setup" >&2; exit 1; }
	@$(NODE) scripts/harness/tools.ts check
