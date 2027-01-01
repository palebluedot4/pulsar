---
type: llm
---

PASS if the response explains that Kafka consumers read from a partitioned log
at an offset of their own, and that a message stays until its retention ends,
whether or not it was read; and that RabbitMQ's queues normally push each
message to one of their consumers and delete it once it is acknowledged.
Mentioning RabbitMQ streams as an exception is fine.

FAIL if it mixes up the two, or says that Kafka deletes a message once it is
consumed.
