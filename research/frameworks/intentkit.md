# IntentKit

[crestalnetwork/intentkit](https://github.com/crestalnetwork/intentkit) at
[`afc8cc44255210db6352f7437e569ed8b88ed5e1`](https://github.com/crestalnetwork/intentkit/commit/afc8cc44255210db6352f7437e569ed8b88ed5e1)
(2026-09-16), MIT. A self-hosted "cloud agent cluster" (FastAPI,
PostgreSQL, Redis, RustFS) with crypto, social and web tools.

No default path under the home: a grep for `Path.home`, `expanduser`,
`platformdirs`, `XDG`, `APPDATA` in `intentkit/`, `app/`, `integrations/`
and `scripts/` finds nothing. State lives in PostgreSQL, with in-memory
SQLite only as an import fallback
([db.py:100-106](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/intentkit/config/db.py#L100-L106));
secrets (`CDP_WALLET_SECRET`, `master_wallet_private_key`, Privy keys) come
from `.env` in the repository checkout
([config.py:27-28](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/intentkit/config/config.py#L27-L28),
[120-148](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/intentkit/config/config.py#L120-L148)).

Docker named volumes: `postgres_data` at `/var/lib/postgresql`,
`rustfs_data` at `/data` and `redis_data` at `/data`
([docker-compose.yml:1-46](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/docker-compose.yml#L1-L46));
the production compose adds `caddy_data` and `caddy_config`
([deployment/docker-compose.yml:1-6](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/deployment/docker-compose.yml#L1-L6)).
Compose prefixes them with the project directory name (for example
`intentkit_postgres_data`). The suffixes are generic and the content is a
raw database cluster and object storage, so only a project-prefixed glob
would be safe, and the analysis commands could not read it.

IntentKit does not execute on the host: there is no `subprocess` in
`intentkit/` or `app/`, MCP is SSE or streamable HTTP only
([client.py:13-14](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/intentkit/clients/mcp/client.py#L13-L14),
[69-73](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/intentkit/clients/mcp/client.py#L69-L73)),
and the README says "Agents are fundamentally unable to access any of your
secret keys"
([README.md:30](https://github.com/crestalnetwork/intentkit/blob/afc8cc44255210db6352f7437e569ed8b88ed5e1/README.md#L30)).
It does act on-chain and on social accounts.

**No catalog line:** it fails the catalog criterion (no tool or shell
execution on the host) and has no state under the home; its volumes hold
a PostgreSQL cluster. The volumes are noted as a manual step in
[coverage.md](../../docs/coverage.md). Confidence high for paths and volumes;
medium for "no host execution", which is grep-based (more than 60 tool
packages were not read one by one).
