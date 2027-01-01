#!/bin/bash
#
# Fills the empty working directory of this case with a repository that states
# its scale and has a rule for surveys. `claude plugin eval --scaffold` runs it.
# No decision in it is a real project's.
#
# Exit status: 0 if every file was written; otherwise not.

set -euo pipefail

mkdir -p .claude/rules docs/surveys

cat >AGENTS.md <<'EOF'
# AGENTS.md

A members' site for a local club, in Go, with PostgreSQL.

- **Scale:** about 2,000 members, one developer in their spare time, two
  replicas of one service behind a load balancer. Nobody is on call.
- Surveys are in `docs/surveys/`. Read `.claude/rules/research.md` before you
  write one.
EOF

cat >.claude/rules/research.md <<'EOF'
# Surveys

- One subject is one file in `docs/surveys/`.
- It starts with a header of two fields: `checked`, the day on which the sources
  were opened, and `decides`, a list of the files that carry the answer, or `[]`.
- The first section is `## Answer`. The evidence comes after it.
EOF

cat >docs/surveys/session-storage.md <<'EOF'
---
checked: 2026-11-20
decides: []
---

# Where sessions are kept

## Answer

In a PostgreSQL table, which both replicas already share.
EOF
