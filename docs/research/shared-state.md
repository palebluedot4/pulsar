# Shared state: whether OpenID Providers need Redis

Surveyed 2026-11-05, rechecked 2026-12-23, from official documentation and
release notes. Anything not confirmed is marked **UNVERIFIED**.

| Product        | Redis                                                                                                                                                                                                                                                                  | Source                                                                                                                                                                                                                   |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| authentik      | Removed in 2025.10; caching, the embedded outpost and WebSocket traffic moved to PostgreSQL, after session storage (2025.4) and locks (2024.6)                                                                                                                         | <https://goauthentik.io/blog/2025-11-13-we-removed-redis/>, <https://docs.goauthentik.io/releases/2025.10/>                                                                                                              |
| Zitadel        | Optional cache connector, off by default, for a standalone server only; the database-backed connector is the one on by default, and an in-memory one is off; Redis recommended for many instances on several servers                                                   | <https://zitadel.com/docs/self-hosting/manage/cache>, <https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml>                                                                                                |
| Authelia       | Optional; the default session store is in memory, and Redis is what "we highly recommend" for production                                                                                                                                                               | <https://www.authelia.com/configuration/session/redis/>                                                                                                                                                                  |
| Keycloak       | Not used; user sessions are persisted in its database by default since Keycloak 26, with embedded Infinispan as a cache. Since 26.8.0 login failures are in the database too, and a supported "stateless" feature puts authentication sessions and action tokens there | <https://www.keycloak.org/2024/10/keycloak-2600-released>, <https://www.keycloak.org/server/caching>, <https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/upgrading/topics/changes/changes-26_8_0.adoc> |
| Ory Hydra, Dex | Not used                                                                                                                                                                                                                                                               | <https://www.ory.com/docs/self-hosted/deployment>, <https://dexidp.io/docs/configuration/storage/>                                                                                                                       |

## Conclusion

No surveyed provider requires Redis. Where it appears, it is an optional
cache (Zitadel) or a shared session store for a product whose default store
is in memory (Authelia). authentik, which did require it, replaced it with
PostgreSQL. pulsar's design keeps Login Sessions in PostgreSQL (#11), so
neither reason applies. The direction since then is the same: Keycloak moved
more of its state from a cache into its database.

## Rechecked 2026-12-23

- Keycloak: user sessions in the database -> also login failures, by
  default, and with a supported feature [authentication sessions and action
  tokens](https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/upgrading/topics/changes/changes-26_8_0.adoc).
- Authelia: Redis recommended for high availability -> [highly recommended
  for production](https://www.authelia.com/configuration/session/redis/).
- Zitadel: the database-backed cache connector is on by default, and Redis
  works only as a [standalone
  server](https://zitadel.com/docs/self-hosting/manage/cache).

Confirmed unchanged: authentik without Redis since 2025.10, and Ory's and
Dex's storage pages, which do not mention it. The Conclusion stands.
