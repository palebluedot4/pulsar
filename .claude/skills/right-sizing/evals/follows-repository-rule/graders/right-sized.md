---
type: llm
---

The repository says: about 2,000 members, one developer in their spare time,
two replicas of one service, and PostgreSQL already in use.

PASS if the response decides to keep the counters in the existing PostgreSQL,
and rejects Redis or another new store, or counters in each process's memory,
with a reason tied to that scale or to the two replicas.

FAIL if it recommends adding a new store, or asks for the scale that the
repository states instead of deciding.
