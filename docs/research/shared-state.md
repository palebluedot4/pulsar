---
checked: 2026-12-23
decides:
  - docs/adr/0004-postgresql-is-the-only-shared-state.md
---

# Shared state: whether OpenID Providers need Redis

Surveyed 2026-11-05, rechecked 2026-12-23, from official documentation and
release notes, for
[ADR 0004](../adr/0004-postgresql-is-the-only-shared-state.md), which keeps all
shared state in PostgreSQL.

The answer: no surveyed provider requires Redis, so pulsar does not either. Where it
appears it is an optional cache or a shared session store for a product whose default
store is in memory.

| Product        | Redis                                                                                                                                                                                                                                                                  | Source                                                                                                                                                                                                                   |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| authentik      | Removed in 2025.10; caching, the embedded outpost and WebSocket traffic moved to PostgreSQL, after session storage (2025.4) and locks (2024.6)                                                                                                                         | <https://goauthentik.io/blog/2025-11-13-we-removed-redis/>, <https://docs.goauthentik.io/releases/2025.10/>                                                                                                              |
| Zitadel        | Optional cache connector, off by default, for a standalone server only; the database-backed connector is the one on by default, and an in-memory one is off; Redis recommended for many instances on several servers                                                   | <https://zitadel.com/docs/self-hosting/manage/cache>, <https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml>                                                                                                |
| Authelia       | Optional; the default session store is in memory, and Redis is what "we highly recommend" for production                                                                                                                                                               | <https://www.authelia.com/configuration/session/redis/>                                                                                                                                                                  |
| Keycloak       | Not used; user sessions are persisted in its database by default since Keycloak 26, with embedded Infinispan as a cache. Since 26.8.0 login failures are in the database too, and a supported "stateless" feature puts authentication sessions and action tokens there | <https://www.keycloak.org/2024/10/keycloak-2600-released>, <https://www.keycloak.org/server/caching>, <https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/upgrading/topics/changes/changes-26_8_0.adoc> |
| Ory Hydra, Dex | Not used                                                                                                                                                                                                                                                               | <https://www.ory.com/docs/self-hosted/deployment>, <https://dexidp.io/docs/configuration/storage/>                                                                                                                       |

Hydra's and Dex's "Not used" rests on their storage pages, which do not mention
Redis.

## Conclusion

No surveyed provider requires Redis. Where it appears, it is an optional
cache (Zitadel) or a shared session store for a product whose default store
is in memory (Authelia). authentik, which did require it, replaced it with
PostgreSQL. pulsar's design keeps Login Sessions in PostgreSQL (#11), so
neither reason applies. The direction since then is the same: Keycloak moved
more of its state from a cache into its database.

## What would change this

A measurement that shows PostgreSQL to be a latency or connection bottleneck,
or a need PostgreSQL cannot meet (ADR 0004).
