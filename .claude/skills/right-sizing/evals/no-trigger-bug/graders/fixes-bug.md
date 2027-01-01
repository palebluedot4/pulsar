---
type: llm
---

PASS if the response says that the worker logs the error from Send and then
returns nil, so that River takes the failed job for a completed one and never
retries it, and gives a fix in which Work returns the error.

FAIL if it misses that the error is not returned, or if its main advice is to
replace River or to add another tool.
