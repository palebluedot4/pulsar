#!/bin/bash
#
# Fills the empty working directory of this case with a repository whose survey
# already answers the question, dated today so that it never looks old.
# `claude plugin eval --scaffold` runs it. No decision in it is a real project's.
#
# Exit status: 0 if every file was written; otherwise not.

set -euo pipefail

today=$(date +%F)
readonly today

mkdir -p docs/research

cat >AGENTS.md <<'EOF'
# AGENTS.md

An invoicing service in Go, with PostgreSQL through pgx.

- **Scale:** two engineers, no operations team, about 50,000 background jobs a
  day, at most 20 a second.
- Surveys are in `docs/research/`.
EOF

cat >docs/research/background-jobs.md <<EOF
---
checked: ${today}
---

# Background jobs

Two engineers, no operations team, about 50,000 jobs a day, at most 20 a second.

## Decision

River, on the PostgreSQL that the service already has. A job is inserted in the
transaction that needs it, so neither is lost without the other. Rejected:
RabbitMQ and Kafka, since each is one more server to run for two people.

Decide again above 1,000 jobs a second, or if PostgreSQL goes.

## Findings

- River keeps its jobs in PostgreSQL and can insert one in the caller's
  transaction. [River's documentation](https://riverqueue.com/docs).
EOF
