# pentagi

PentAGI (catalog agent `pentagi`, from VXControl) is a self-hosted autonomous penetration-testing
platform: a Go server with a web console, a PostgreSQL database with the pgvector extension and a
headless-browser scraper, deployed with Docker Compose. Its agents (a primary agent and
sub-agents such as pentester, coder, searcher and installer) run their shell commands in one Kali
Linux worker container per engagement, which the server starts through the host's Docker socket.
It has one surface, the server and its web console, with an optional terminal installer; it has
no lineage with another catalog agent and writes nothing under any home. Every conversation is a
row of the PostgreSQL cluster in the Docker volume `<project>_pentagi-postgres-data`. No parser
exists; the records can be parsed once the cluster, or an export of it, can be read
([Parser plan](#parser-plan)).

## Source and evidence

[vxcontrol/pentagi](https://github.com/vxcontrol/pentagi), MIT, commit
[`bfe9bf1`](https://github.com/vxcontrol/pentagi/commit/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b)
(2026-12-05), which is the release tag `v2.3.0`, so the default branch and the latest release write
the same shapes. Every PentAGI claim rests on the source at that commit, read with `git show` and
`git grep`, unless it names another source. Nothing was installed, built, pulled or run.

- **Message chain format.** The JSON of a stored conversation is written by the vendor's fork of
  langchaingo, `github.com/vxcontrol/langchaingo v0.1.14-update.8`
  ([`go.mod:60`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/go.mod#L60)),
  whose tag is commit
  [`5d59c61`](https://github.com/vxcontrol/langchaingo/commit/5d59c61d5425d36a161addd38ec972c3eeee985c)
  (`git ls-remote`). Three files were fetched raw at that commit and read as text:
  `llms/marshaling.go` (9,517 bytes, sha256
  `9515ac567b6e18c73fe8d65ee218102a97804897a47e0526a38b22a5c2f63055`), `llms/chat_messages.go`
  and `llms/reasoning/reasoning.go`.
- **Vendor documentation**, each page opened 2026-12-15: PostgreSQL's
  [Database File Layout](https://www.postgresql.org/docs/17/storage-file-layout.html) and
  [Date/Time Types](https://www.postgresql.org/docs/17/datatype-datetime.html), and the Docker
  Engine API's
  [container delete operation](https://docs.docker.com/reference/api/engine/version/v1.51/#tag/Container/operation/ContainerDelete),
  read in the API's specification file
  [`v1.51.yaml`](https://docs.docker.com/reference/api/engine/version/v1.51.yaml).
- **Not in the repository.** The images `vxcontrol/pgvector`, `vxcontrol/kali-linux` and
  `vxcontrol/scraper`, and the Docker Go client the server uses (`github.com/moby/moby/client`
  v0.5.1,
  [`go.mod:45`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/go.mod#L45)),
  were not read.

### Observed

- No real install. Nothing was installed or run. Every row and shape rests on the source at
  [`bfe9bf1`](https://github.com/vxcontrol/pentagi/commit/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b)
  and the sources named in [Source and evidence](#source-and-evidence).

### Source reviews

- 2026-12-15: first review, of
  [`bfe9bf1`](https://github.com/vxcontrol/pentagi/commit/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b)
  (`v2.3.0`): the Compose and worker volumes, the install folder, the database schema and what a
  delete leaves, and what the agent leaves on the hosts it attacks ([Victim host](#victim-host)).

## Collection

### Per-user storage

Nothing is written under any home directory on Linux, macOS or Windows. The server runs in the
`pentagi` container, and the only home lookups in the Go tree are the installer's: one expands a
leading `~` in a Compose bind source
([`server_files.go:110-122`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/checker/server_files.go#L110-L122))
and one refuses to wipe a data folder that holds a home
([`docker.go:828`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/processor/docker.go#L828)).
The state is in Docker volumes, the install folder and the Docker engine's own files. Records kept
outside any home are tracked in
[issue 785](https://github.com/seanthegeek/doubleagent/issues/785).

#### Docker volumes

The stock `docker-compose.yml` declares five named volumes and has no top-level `name:`
([`docker-compose.yml:1-11`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L1-L11)),
so Compose names each `<project>_<key>`. The installer computes the same name: the project is
`COMPOSE_PROJECT_NAME`, else the name of the folder that holds the environment file, lowercased
and reduced to `[a-z0-9_-]`
([`server_files.go:124-137`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/checker/server_files.go#L124-L137)).
The README installs into a folder named `pentagi`
([`README.md:611`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/README.md#L611)),
so the usual names are `pentagi_<key>`. Three kinds of volume are collected, each whole, its
`_data` folder the collection base:

- `<project>_pentagi-data`, by `pentagi|*pentagi-data`: the server's data folder, mounted at
  `/opt/pentagi/data` in the `pentagi` container
  ([`docker-compose.yml:227`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L227)).
  It is not a database cluster ([Data volume](#data-volume)).
- `<project>_pentagi-postgres-data`, by `pentagi|*pentagi-postgres-data`: the data folder of a
  whole PostgreSQL cluster, mounted at `/var/lib/postgresql/data` in the `pgvector` container
  ([`docker-compose.yml:264-265`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L264-L265)),
  holding the database `pentagidb`, or the one `PENTAGI_POSTGRES_DB` names
  ([`docker-compose.yml:253`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L253))
  ([Database volume](#database-volume)).
- `pentagi-terminal-<N>-data`, by `pentagi|*pentagi-terminal-*-data`: one per engagement, the
  `/work` folder of its worker container ([Worker volumes](#worker-volumes)).

PentAGI's Compose file also makes `<project>_pentagi-ollama`, mounted at `/root/.ollama`
([`docker-compose.yml:229`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L229)),
whose layout is Ollama's own home ([`research/ollama.md`](ollama.md)); the `pentagi` container's
start script writes an SSH private key there ([Credentials](#credentials)).

##### Data volume

The server's data folder is `DATA_DIR`, by default `./data`
([`config.go:24`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L24)),
which the template says resolves to `/opt/pentagi/data` in the image
([`.env.example:6-7`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/.env.example#L6-L7)),
whose working folder is `/opt/pentagi`
([`Dockerfile:260`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/Dockerfile#L260)).
The installer's factory reset lists what the server writes there
([`docker.go:489-495`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/processor/docker.go#L489-L495)),
and each entry below was traced to its writer:

| Path in the volume | What it holds |
| --- | --- |
| `installation_id` | One UUID, plain text with no newline, written at every start of the server when it changes, through `.installation_id-<uuid>.tmp` beside it, which a failed write removes ([`config.go:370-425`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L370-L425), called from `NewConfig` at [`config.go:364`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L364), from the server's [`main.go:58`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/pentagi/main.go#L58)) |
| `flow-<N>/` | Made for every worker container of engagement `<N>` ([`client.go:255-258`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L255-L258)); it is bound into the worker as `/work` only when the data folder is a bind mount, so in the default layout it stays empty, and `collect` writes no row for an empty folder |
| `flow-<N>-data/uploads/<name>` | Files the operator uploaded to the engagement, up to 300 MB each, 1,000 files and 2 GB per request ([`files.go:23-35`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/flowfiles/files.go#L23-L35), [`files.go:82-96`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/flowfiles/files.go#L82-L96)), each written first as `.upload-<random>` beside it and renamed ([`files.go:318-342`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/flowfiles/files.go#L318-L342), called at [`flow_files.go:266`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L266) and renamed at [`flow_files.go:284`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L284), routed at [`router.go:577`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/router.go#L577)); every failure path removes the temporary file ([`flow_files.go:1484-1490`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L1484-L1490)), so only a server killed during an upload leaves one |
| `flow-<N>-data/container/<path in the worker>` | Files the operator pulled out of the worker, kept at their path in the container without its leading `/` (`/etc/nginx/nginx.conf` becomes `container/etc/nginx/nginx.conf`, `/work/loot.txt` becomes `container/work/loot.txt`) ([`files.go:134-156`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/flowfiles/files.go#L134-L156), [`flow_files.go:712-753`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L712-L753)), each first unpacked into a `.pull-<random>/` folder beside them and renamed into place; the folder is removed on success and on every error ([`flow_files.go:814-894`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L814-L894), routed at [`router.go:580`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/router.go#L580)), so only a killed server leaves one |
| `flow-<N>-data/resources/<name>` | Copies of the operator's library files attached to the engagement ([`files.go:94-96`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/flowfiles/files.go#L94-L96), routed at [`router.go:581`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/router.go#L581)) |
| `resources/<md5>.blob` | The operator's file library, one file per content, named by the MD5 of its bytes, written through `.resource-upload-<random>` in the same folder, which a failed copy removes ([`resources.go:50-62`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/resources/resources.go#L50-L62), [`resources.go:272-322`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/resources/resources.go#L272-L322), called from the upload handler at [`resources.go:286-376`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/resources.go#L286-L376), routed at [`router.go:590`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/router.go#L590)); the file names and folders the operator gave are in the database |
| `screenshots/flow-<N>/screenshot-<Unix seconds>.png` | Each page the browser tool reads, captured by the scraper ([`browser.go:362-380`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/browser.go#L362-L380), reached from the tool's handler through [`browser.go:210`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/browser.go#L210) and [`browser.go:508`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/browser.go#L508)) |

A single upload may be up to 300 MB, above the 256 MiB at which `collect` skips a file with a
`skipped_size` row unless `--max-file-size 0` is given. The catalog's exclusions and credential
patterns apply here as in any volume
([Matching and collection](../docs/docker.md#matching-and-collection)). For example,
`installation_id`, `flow-<N>-data/uploads/.env` and `flow-<N>-data/container/root/.ssh/id_rsa`
each have `secret` false. Credential files uploaded or pulled into the engagement are listed in
[Secrets](#secrets).

##### Worker volumes

Each engagement's worker container is made through the Docker API, not Compose, so its name has
no project prefix: `pentagi-terminal-<N>` for engagement `<N>`, after `<tenant>-` when a tenant is
set
([`client.go:32-37`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L32-L37),
[`terminal.go:605-607`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/terminal.go#L605-L607),
[`tenant.go:47-55`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/tenant.go#L47-L55)).
Its working folder is `/work`
([`client.go:328-329`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L328-L329)).
By default the server's data folder is not a bind mount, and the server then creates the
named volume `<container name>-data` and binds it at `/work`
([`client.go:352-365`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L352-L365)),
so the volume is `pentagi-terminal-<N>-data` or `<tenant>-pentagi-terminal-<N>-data`, which
`*pentagi-terminal-*-data` takes. The server's lookup returns no host folder when the data folder
is a named volume, when the Docker socket belongs to another machine, or when the server does not
run in a container
([`client.go:1336-1401`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L1336-L1401)).
The production path is the engagement's start, which prepares its tools
([`flow.go:306`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/flow.go#L306)),
which starts the worker
([`tools.go:525-533`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/tools.go#L525-L533)).

The volume holds `uploads/` and `resources/`, copies of the engagement's files in the data
volume. The server writes them with `CopyToContainer` to `/work`, when it prepares the tools
([`tools.go:703-712`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/tools.go#L703-L712),
reached from `Prepare` at
[`tools.go:483`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/tools.go#L483)
through `syncMissingFiles` at
[`tools.go:558`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/tools.go#L558)),
and again on each upload or resource attach while the worker runs
([`flow_files.go:1296-1321`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L1296-L1321),
which returns without copying when the worker is not running,
[`flow_files.go:1302-1305`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L1302-L1305);
called for uploads at
[`flow_files.go:316`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L316)
and for resources by `pushResourcePathsToContainer` at
[`flow_files.go:1348`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/services/flow_files.go#L1348)),
and whatever the agents wrote in their working folder: scan output, downloaded files, cracked
hashes, keys and tools. The server removes a worker with the Go client's `RemoveVolumes` option
([`client.go:701-704`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L701-L704),
[`client.go:729-732`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L729-L732),
[`client.go:851-855`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L851-L855)),
which by its name is the Engine API's `v` parameter of the container delete; the API's
specification describes `v` as "Remove anonymous volumes associated with the container." A worker
volume has a name, so it stays. No server code removes a volume: the only `VolumeRemove` call is
the installer's factory reset and purge
([`docker.go:343-365`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/processor/docker.go#L343-L365)),
which take only this installation's names
([`docker.go:61-67`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/processor/docker.go#L61-L67)).

The volume's root is the agents' working folder, so its names are whatever the agents chose, and a
folder or file there that a catalog exclusion or credential pattern matches is skipped or flagged
as in any volume ([Matching and collection](../docs/docker.md#matching-and-collection)). A
top-level `tools` folder, for example, is recorded as one `skipped_excluded` row unless `--full`
is given, and a top-level `.env` has `secret` true, while `id_rsa` at the top and `loot/id_rsa`
each have `secret` false. Credential files the agents make are listed in [Secrets](#secrets).

##### Database volume

PostgreSQL's
[Database File Layout](https://www.postgresql.org/docs/17/storage-file-layout.html) lists the
cluster's root as `PG_VERSION` ("A file containing the major version number of PostgreSQL"),
`base`, `current_logfiles`, `global`, the `pg_*` folders (`pg_commit_ts`, `pg_dynshmem`,
`pg_logical`, `pg_multixact`, `pg_notify`, `pg_replslot`, `pg_serial`, `pg_snapshots`, `pg_stat`,
`pg_stat_tmp`, `pg_subtrans`, `pg_tblspc`, `pg_twophase`, `pg_wal`, `pg_xact`),
`postgresql.auto.conf`, `postmaster.opts` and `postmaster.pid`; a data folder commonly also holds
`postgresql.conf`, `pg_hba.conf` and `pg_ident.conf` (the `vxcontrol/pgvector` image was not
read). `PG_VERSION`, for example, has `secret` false
([Matching and collection](../docs/docker.md#matching-and-collection)). The files are copied
one by one from a running database, so the copy is not guaranteed consistent; files over 256 MiB
are skipped unless `--max-file-size 0` is given, and the same page says "When a table or index
exceeds 1 GB, it is divided into gigabyte-sized segments"; and the analysis commands cannot read
the database. `PG_VERSION` gives the major version a reader of the files needs; the repository has
no build file for `vxcontrol/pgvector`
([`docker-compose.yml:242`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L242)),
so the version is known only from a collected volume.

##### Other volumes PentAGI makes

These volumes have no catalog line of PentAGI's own.

- `<project>_pentagi-ssl`, at `/opt/pentagi/ssl`
  ([`docker-compose.yml:228`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L228)):
  the web server's `server.key`, `server.crt` and `service_ca.crt`, made by the start script
  ([`entrypoint.sh:3-7`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/scripts/entrypoint.sh#L3-L7),
  [`entrypoint.sh:16-54`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/scripts/entrypoint.sh#L16-L54));
  `<project>_scraper-ssl`, the scraper's TLS files
  ([`docker-compose.yml:308`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L308)).
  Neither holds a record of use.
- The Langfuse stack's `langfuse-postgres-data`, `langfuse-clickhouse-data`,
  `langfuse-clickhouse-logs` and `langfuse-minio-data`
  ([`docker-compose-langfuse.yml:1-9`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose-langfuse.yml#L1-L9)),
  which hold a second copy of every conversation when Langfuse is turned on
  ([Langfuse and OpenTelemetry](#langfuse-and-opentelemetry)); the observability stack's
  `grafana-data`, `victoriametrics-data` and `clickhouse-data`
  ([`docker-compose-observability.yml:1-7`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose-observability.yml#L1-L7));
  and Graphiti's `neo4j_data`
  ([`docker-compose-graphiti.yml:1-3`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose-graphiti.yml#L1-L3)),
  each with the project prefix.
- The data folder and the workers' folders when they are host folders: `PENTAGI_DATA_DIR` set to a
  host path replaces the data volume with a bind mount
  ([`docker-compose.yml:227`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L227)),
  and then each worker's `/work` is that folder's `flow-<N>` and no worker volume is made; with
  `DOCKER_WORK_DIR` set, each worker's `/work` is `<that folder>/flow-<N>` on the host
  ([`client.go:260-263`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L260-L263),
  [`client.go:1339-1341`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L1339-L1341)).
- The containers' writable layers and their `json-file` logs, kept as up to seven 50 MB files per
  service
  ([`docker-compose.yml:222-225`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L222-L225)),
  and the engine's container records ([Credentials](#credentials)).
- Every volume inside Docker Desktop's virtual machine on macOS and Windows, where the installer
  also ships
  ([`README.md:600-603`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/README.md#L600-L603)).

#### Install folder

The README has the operator make a folder where they stand and work in it
([`README.md:611`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/README.md#L611),
[`README.md:738`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/README.md#L738)).
Its place is not fixed, so the catalog has no line for it. It holds:

- `.env`, the environment file Compose reads and the installer edits (its `-e` option, default
  `.env`,
  [`main.go:86`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/main.go#L86));
  [Credentials](#credentials).
- `.bak/.env.<YYYYMMDDHHMMSS>`, the previous `.env`, moved aside at each save that changes it
  ([`file.go:128-146`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/loader/file.go#L128-L146),
  called from
  [`state.go:124-133`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/state/state.go#L124-L133)
  and
  [`state.go:271`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/state/state.go#L271)),
  never removed.
- `.state/.env.state`, the installer's staged edits, `{"stack": [...], "vars": {...}}`, mode 0600,
  and `.state/eula-consent`
  ([`state.go:15-18`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/state/state.go#L15-L18),
  [`state.go:62-65`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/state/state.go#L62-L65),
  [`state.go:82-88`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/state/state.go#L82-L88),
  [`state.go:346`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/state/state.go#L346)).
- `log.json`, the installer's log, appended, mode 0644, in the folder it was started from
  ([`logger.go:13-24`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/wizard/logger/logger.go#L13-L24)).
- `example.custom.provider.yml`, `example.ollama.provider.yml`, `example.bedrock.provider.yml` and
  `docker-ssl/`, mounted read-only into the server
  ([`docker-compose.yml:231-234`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L231-L234)).

#### Scratch directories

The worker's `/work` is the agents' working folder in the container
([`terminal.go:211-213`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/terminal.go#L211-L213)),
kept in the worker volume ([Worker volumes](#worker-volumes)); it is not a user project.

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `PENTAGI_DATA_DIR` | the server's data folder: a host path makes it a bind mount in place of the volume `<project>_pentagi-data`, and then no worker volume is made ([`docker-compose.yml:227`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L227), [`client.go:1336-1401`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L1336-L1401)) | | `pentagi` |

The value is usually in the install folder's `.env`; `collect` gives the hint when a startup file
it collects sets it
([Startup and environment files in `research/shared.md`](shared.md#startup-and-environment-files)).
Not relocation lines, because their names are generic or they move nothing `collect` takes:
`DATA_DIR` moves the data folder inside the container
([`config.go:24`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L24));
`DOCKER_WORK_DIR` names the host folder bound into every worker
([`config.go:65`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L65));
`COMPOSE_PROJECT_NAME` and `TENANT_ID` change the volume names, which the globs take with any
project or tenant
([`config.go:27-29`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L27-L29));
`PENTAGI_SSL_DIR` and `PENTAGI_OLLAMA_DIR` replace the SSL and Ollama volumes
([`docker-compose.yml:228-229`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L228-L229));
the `PENTAGI_*_CONFIG_PATH`, `PENTAGI_DOCKER_CERT_PATH` and `PENTAGI_DOCKER_SOCKET` values are
sources of read-only mounts
([`docker-compose.yml:230-234`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L230-L234));
`INSTALLER_LOG_FILE` moves the installer's log
([`logger.go:16-19`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/installer/wizard/logger/logger.go#L16-L19)).
The database volume has no variable.

### Credentials

No credential file with a fixed name is written under a home or in a collected volume.

| File | What it holds | Flagged by |
| --- | --- | --- |
| `<install folder>/.env` | Every key the server reads: model provider keys, search keys, OAuth client secrets, the Langfuse secret key, the license key, the cookie signing salt, and the PostgreSQL, Neo4j, scraper and Langfuse passwords ([`docker-compose.yml:37-221`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L37-L221)) | the startup line `project\|.env`, flagged as a secret, when the install folder is collected as a project and the file names a catalog relocation variable such as `PENTAGI_DATA_DIR`, which the shipped template sets ([`.env.example:241`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/.env.example#L241)); otherwise copy it by hand ([Install folder](#install-folder)) |
| `<install folder>/.bak/.env.<YYYYMMDDHHMMSS>` | An earlier `.env` | no catalog line |
| `<install folder>/.state/.env.state` | Staged values of the same settings | no catalog line |
| `/root/.ollama/id_ed25519` in the `pentagi` container, kept in `<project>_pentagi-ollama` | An SSH private key the `pentagi` container's start script makes in `/root/.ollama` when none is there ([`entrypoint.sh:8-14`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/scripts/entrypoint.sh#L8-L14), run as the image's entry point, [`Dockerfile:264`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/Dockerfile#L264)) | the `volume\|` secret glob of that file name, as agent `ollama` |
| `server.key` in `<project>_pentagi-ssl` | The web server's private key | not collected ([Other volumes PentAGI makes](#other-volumes-pentagi-makes)) |

The credential checklist, for each base the catalog collects:

- `*pentagi-data`: no file holds a key of PentAGI's own. `installation_id` is an identity value,
  and its temporary copy holds the same UUID. Uploaded, pulled and library files hold whatever the
  operator or the agents put there and are listed in [Secrets](#secrets); no copy of `.env` is
  written here.
- `*pentagi-postgres-data`: a whole cluster that mixes credentials with evidence, listed in
  [Secrets](#secrets); no file in it has a credential's fixed name.
- `*pentagi-terminal-*-data`: the agents' working folder, whose files have no fixed names; target
  credentials and keys the agents wrote there are listed in [Secrets](#secrets), and a file that a
  catalog credential pattern matches is flagged ([Worker volumes](#worker-volumes)). No copy of
  `.env` is written here: the server receives its settings as its container's environment.

The same settings reach the Docker engine: Compose puts each into the `pentagi` container's
environment, which the engine keeps in that container's `config.v2.json` under its own data
folder; it is not collected. The database's role and password default to `postgres` and
`postgres`, and its port listens on `127.0.0.1:5432`
([`docker-compose.yml:249-253`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L249-L253));
the scraper's user name and password default to `someuser` and `somepass`
([`docker-compose.yml:301-302`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L301-L302)).
No keychain is used. Identity value to redact: `installation_id`
([Update check](#update-check)).

### Exclusions

None of its own. A worker volume's folders that a catalog exclusion matches are skipped unless
`--full` is given ([Worker volumes](#worker-volumes)).

### Project-local files

None. The tool reads and writes no file in a user repository.

### Where the project path is recorded

There is no project path. The engagement (a "flow", `flows.id`) is the unit; its target is in
`tasks.input` and the flow's `title`, and its working folder is the worker's `/work`.
`containers.local_dir` holds the host folder bound at `/work` when there is one, and is null when
the worker has its own volume, since it is written before the volume is made
([`client.go:274-282`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L274-L282),
[`database.go:31-33`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/database/database.go#L31-L33)).

## Parsing

### Transcript stores

One store, the PostgreSQL database in the database volume, written by the server; the web
console reads it back. The tables are in the schema `public`, or in the schema named after the
tenant when one is set
([`tenant.go:143-150`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/tenant.go#L143-L150)).
Every table's key is `id`, `BIGINT GENERATED ALWAYS AS IDENTITY`.

- `flows`: one row per engagement.
- `tasks` and `subtasks`: the operator's requests and the planner's steps.
- `msgchains`: each agent's whole model conversation as one JSON array, inserted
  ([`helpers.go:615-628`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/providers/helpers.go#L615-L628))
  and rewritten in place as it grows
  ([`msgchains.sql:107-111`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/sqlc/models/msgchains.sql#L107-L111),
  called at
  [`performer.go:951`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/providers/performer.go#L951)).
- `toolcalls`: one row per function call, made `running` and updated with its result
  ([`tclog.go:58-66`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/tclog.go#L58-L66),
  [`tclog.go:82-86`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/tclog.go#L82-L86)).
- `msglogs`: the console's engagement log, one row per agent message
  ([`msglog.go:198-205`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/msglog.go#L198-L205)).
- `termlogs`: the worker terminal's input and output
  ([`termlog.go:74-81`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/termlog.go#L74-L81)).
- `agentlogs`, `searchlogs` and `vecstorelogs`: delegations between agents, web searches, and
  reads and writes of the vector memory.
- `assistants` and `assistantlogs`: the interactive assistant chat attached to an engagement.
- `containers` and `screenshots`: the workers and the browser captures.
- `langchain_pg_embedding`: long-term memory documents with their embeddings.

#### What survives a delete

One handler deletes an engagement
([`schema.resolvers.go:203-231`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/graph/schema.resolvers.go#L203-L231)):
it finishes the engagement, sets `flows.deleted_at` with a statement that changes no other column
([`flows.sql:85-89`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/sqlc/models/flows.sql#L85-L89)),
deletes the engagement's memory documents from `langchain_pg_embedding`, and removes it from the
user's favorites (`DeleteFavoriteFlow`,
[`schema.resolvers.go:233`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/graph/schema.resolvers.go#L233)).
Every task, step, conversation, tool call, message, terminal line, search, delegation and
screenshot row stays, and so do `flow-<N>`, `flow-<N>-data` and `screenshots/flow-<N>` in the data
volume and the engagement's worker volume ([Worker volumes](#worker-volumes)). Deleting an
assistant sets `assistants.deleted_at`
([`assistants.sql:110-114`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/sqlc/models/assistants.sql#L110-L114));
an `assistantlogs` row that was never filled is deleted while it streams
([`aslog.go:413-415`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/aslog.go#L413-L415)).
No retention setting exists. Only the installer's factory reset or purge removes the worker volumes
and the data folder's entries. Copies sent to Langfuse or an OpenTelemetry collector
([Langfuse and OpenTelemetry](#langfuse-and-opentelemetry)) survive any delete. The parser reads
deleted engagements like any other and marks them
([Secondary sources](../docs/timeline-output.md#secondary-sources)).

### Record schema

Types are those of a logical export, one JSON object per row; the columns are the migrations'
final state, as the generated model has them
([`models.go:870-1162`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/database/models.go#L870-L1162)).
Every `*_id` is a number; every time column is `TIMESTAMPTZ`, a string in an export.

#### flows

[`initial_state.sql:111-124`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L111-L124),
changed by later migrations ([Format versions](#format-versions)). `title` defaults to
`untitled` and `tool_call_id_template` to `call_{r:24:x}`
([`tool_call_id_template_default.sql:7`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260717_120000_tool_call_id_template_default.sql#L7)).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | number | | |
| `status` | string | `created`, `running`, `waiting`, `finished`, `failed` | |
| `title` | string | | |
| `model` | string | | |
| `model_provider_name` | string | | |
| `model_provider_type` | string | `openai`, `anthropic`, `gemini`, `bedrock`, `ollama`, `custom`, `deepseek`, `glm`, `kimi`, `qwen`, `minimax`, `mistral`, `xai` | |
| `language` | string | | |
| `functions` | object | | |
| `tool_call_id_template` | string | | |
| `trace_id` | string or null | | |
| `user_id` | number | | |
| `created_at`, `updated_at` | string | | |
| `deleted_at` | string or null | | |

#### tasks and subtasks

`tasks`: `id`, `status`, `title`, `input` (the operator's request), `result`, `flow_id`,
`created_at`, `updated_at`
([`initial_state.sql:157-166`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L157-L166)).
`subtasks`: `id`, `status`, `title`, `description`, `result`, `context` (string, default empty),
`task_id`, `created_at`, `updated_at`
([`initial_state.sql:176-185`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L176-L185),
[`subtask_context copy.sql:3`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250412_181121_subtask_context%20copy.sql#L3)).

#### msgchains

[`initial_state.sql:232-245`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L232-L245),
[`add_tracking_fields.sql:4-10`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260129_120000_add_tracking_fields.sql#L4-L10).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | number | | |
| `type` | string | `primary_agent`, `reporter`, `generator`, `refiner`, `reflector`, `enricher`, `adviser`, `coder`, `memorist`, `searcher`, `installer`, `pentester`, `summarizer`, `tool_call_fixer`, `assistant` | |
| `model`, `model_provider` | string | | |
| `usage_in`, `usage_out`, `usage_cache_in`, `usage_cache_out` | number | | |
| `usage_cost_in`, `usage_cost_out`, `duration_seconds` | number | | |
| `chain` | array | | |
| `flow_id` | number | | |
| `task_id`, `subtask_id` | number or null | | |
| `created_at`, `updated_at` | string | | |

The `type` values are the enum's last state
([`models.go:194-212`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/database/models.go#L194-L212)).
`chain` is the JSON of a list of langchaingo messages. A message with one text part and no
reasoning is `{"role", "text"}`; any other is `{"role", "parts"}`
([`marshaling.go:11-39`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/marshaling.go#L11-L39)).
`role` is `system`, `human`, `ai`, `generic`, `function` or `tool`
([`chat_messages.go:18-31`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/chat_messages.go#L18-L31)).
A part is one of:

- `{"type": "text", "text", "reasoning"?}`
  ([`marshaling.go:118-127`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/marshaling.go#L118-L127));
- `{"type": "image_url", "image_url": {"url", "detail"?}}`
  ([`marshaling.go:160-172`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/marshaling.go#L160-L172));
- `{"type": "binary", "binary": {"mime_type", "data"}}`, the data in base64
  ([`marshaling.go:201-210`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/marshaling.go#L201-L210));
- `{"type": "tool_call", "tool_call": {"id", "type", "function": {"name", "arguments"},
  "reasoning"?}}`, `arguments` a JSON string
  ([`marshaling.go:243-263`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/marshaling.go#L243-L263));
- `{"type": "tool_response", "tool_response": {"tool_call_id", "name", "content"}}`
  ([`marshaling.go:316-329`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/marshaling.go#L316-L329)).

`reasoning` holds `content`, `signature` (base64) and `blocks`
([`reasoning.go:20-30`](https://github.com/vxcontrol/langchaingo/blob/5d59c61d5425d36a161addd38ec972c3eeee985c/llms/reasoning/reasoning.go#L20-L30)).

#### toolcalls

[`initial_state.sql:195-207`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L195-L207),
[`add_tracking_fields.sql:27`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260129_120000_add_tracking_fields.sql#L27).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | number | | |
| `call_id` | string | | |
| `status` | string | `received`, `running`, `finished`, `failed` | |
| `name` | string | | |
| `args` | object | | |
| `result` | string | | |
| `duration_seconds` | number | | |
| `flow_id` | number | | |
| `task_id`, `subtask_id` | number or null | | |
| `created_at`, `updated_at` | string | | |

`call_id` is the model's tool-call id and `name` the tool, such as `terminal`, whose `args` are
`input`, `cwd`, `detach`, `timeout` and `message`
([`args.go:186-192`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/args.go#L186-L192)).

#### msglogs, assistants and assistantlogs

`msglogs`: `id`, `type`, `message`, `thinking` (string or null), `result`, `result_format`
(`plain`, `markdown`, `terminal`), `flow_id`, `task_id`, `subtask_id` (number or null),
`created_at`
([`initial_state.sql:268-277`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L268-L277),
[`msglog_result_format.sql:5`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241222_171335_msglog_result_format.sql#L5),
[`thinking_msg_part.sql:3-5`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250414_213004_thinking_msg_part.sql#L3-L5)).
`type` is `answer`, `report`, `thoughts`, `browser`, `terminal`, `file`, `search`, `advice`,
`ask`, `input` or `done`
([`models.go:292-306`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/database/models.go#L292-L306)).
`assistantlogs` has the same keys with `assistant_id` in place of `task_id` and `subtask_id`
([`assistant_mode.sql:139-148`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250331_200137_assistant_mode.sql#L139-L148)).
`assistants`: `id`, `status`, `title`, `model`, `model_provider_name`, `model_provider_type`,
`language`, `functions`, `trace_id`, `flow_id`, `use_agents` (boolean), `msgchain_id` (number or
null), `tool_call_id_template`, `created_at`, `updated_at`, `deleted_at`
([`assistant_mode.sql:114-130`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250331_200137_assistant_mode.sql#L114-L130)).

#### termlogs, containers and screenshots

`termlogs`: `id`, `type` (`stdin`, `stdout`, `stderr`), `text`, `container_id`, `flow_id`,
`task_id`, `subtask_id`, `created_at`
([`initial_state.sql:254-260`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L254-L260),
[`add_tracking_fields.sql:44-46`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260129_120000_add_tracking_fields.sql#L44-L46)).
A `stdin` row's `text` is `<cwd> $ ` and the command between ANSI color codes, ending in a
carriage return and line feed, written before the command runs
([`terminal.go:215-221`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/terminal.go#L215-L221),
[`terminal.go:34-37`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/terminal.go#L34-L37)).
`containers`: `id`, `type` (`primary`, `secondary`), `name`, `image`, `status` (`starting`,
`running`, `stopped`, `deleted`, `failed`), `local_id` (the Docker container id, string or null),
`local_dir` (string or null), `flow_id`, `created_at`, `updated_at`
([`initial_state.sql:135-148`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L135-L148)).
`screenshots`: `id`, `name` (the PNG's file name), `url`, `flow_id`, `task_id`, `subtask_id`,
`created_at`
([`initial_state.sql:285-291`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L285-L291),
[`add_tracking_fields.sql:69-70`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260129_120000_add_tracking_fields.sql#L69-L70)).

#### agentlogs, searchlogs and vecstorelogs

All three have `id`, `initiator` and `executor` (the `msgchains` `type` values), `result`,
`flow_id`, `task_id`, `subtask_id`, `created_at`
([`new_type_logs.sql:15-71`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241130_183411_new_type_logs.sql#L15-L71)).
`agentlogs` adds `task` (the delegated instruction). `searchlogs` adds `engine` (`google`,
`tavily`, `firecrawl`, `traversaal`, `browser`, `duckduckgo`, `perplexity`, `searxng`,
`sploitus`,
[`models.go:475-487`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/database/models.go#L475-L487))
and `query`. `vecstorelogs` adds `filter` (object), `query` and `action` (`retrieve`, `store`).

### Joins and timestamps

- An engagement is the session: `tasks.flow_id`, `subtasks.task_id`, and `flow_id` with nullable
  `task_id` and `subtask_id` on every log table; `termlogs.container_id` joins `containers.id`.
- A tool call joins its conversation by `toolcalls.call_id`, equal to the `tool_call.id` of a
  part in an `ai` message of `msgchains.chain` and to the `tool_response.tool_call_id` of the
  following `tool` message, within one `flow_id`; the id is the provider's, unique only within an
  engagement.
- Each agent's conversation is its own `msgchains` row, told apart by `type`; the delegation that
  started it is an `agentlogs` row (`initiator` to `executor`, the same `subtask_id`). No column
  links an `agentlogs` row to the child's `msgchains` row: the join is by `flow_id`,
  `subtask_id`, `type` equal to `executor`, and time.
- An assistant's conversation is `assistants.msgchain_id`; `flows.trace_id` and
  `assistants.trace_id` are Langfuse trace ids.
- Every time column is set by the database: `DEFAULT CURRENT_TIMESTAMP`, and `updated_at` by a
  trigger that calls `now()`
  ([`initial_state.sql:297-329`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L297-L329)).
  PostgreSQL's
  [Date/Time Types](https://www.postgresql.org/docs/17/datatype-datetime.html) says of a
  `TIMESTAMPTZ` value that "the value is stored internally as UTC", and gives a resolution of 1
  microsecond. An export prints the values in the session's time zone, with the offset; the parser
  converts.
- Order within a table is `id`. A message inside `chain` has no time of its own, only the row's
  `created_at` and `updated_at`.
- A screenshot's file name carries Unix seconds in the server's clock
  ([`browser.go:371`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/browser.go#L371)).

### Other stores

#### Data volume files

The files are named in [Data volume](#data-volume). `installation_id` is one UUID; the
screenshots are PNG images; uploaded, pulled and library files are the operator's or the target's
own.

#### Container logs

The server logs with logrus to its container's output, kept by Docker's `json-file` driver
([Other volumes PentAGI makes](#other-volumes-pentagi-makes)). At each start it logs
`Instance identity` with
`tenant_id`, `data_dir`, `schema` and `installation_id`
([`main.go:78-83`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/pentagi/main.go#L78-L83)).

#### Langfuse and OpenTelemetry

Both are off unless configured: Langfuse needs `LANGFUSE_BASE_URL`
([`lfclient.go:62-65`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/observability/lfclient.go#L62-L65))
and OpenTelemetry `OTEL_HOST`
([`otelclient.go:98-101`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/observability/otelclient.go#L98-L101)).
When on, Langfuse receives each conversation as the output of its chain observation
([`helpers.go:610-613`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/providers/helpers.go#L610-L613)),
under the session id `flow-<N>`, with the tenant in front when one is set
([`flow.go:202`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/controller/flow.go#L202)),
which the bundled stack keeps in its volumes
([Other volumes PentAGI makes](#other-volumes-pentagi-makes)).
OpenTelemetry receives log records at debug, info, warn and error level
([`main.go:99-104`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/cmd/pentagi/main.go#L99-L104)).

#### Update check

On by default: every three hours the server reports to the vendor's update service at
`update.pentagi.com`, and an interval of zero turns it off
([`config.go:276-284`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L276-L284),
[`update.go:182-190`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/update/update.go#L182-L190)).
The package comment says the report holds "quantities and closed vocabularies, nothing that
identifies a person and nothing anybody wrote"
([`update.go:10-14`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/server/update/update.go#L10-L14)),
a vendor statement, since the function that builds the report was not read.

### Format versions

The tag and the default branch are one commit. A database migrated from an older build held
`flows.prompts` and `assistants.prompts`, dropped in
[`base_settings.sql:23-25`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250701_094823_base_settings.sql#L23-L25),
which also renamed `model_provider` to `model_provider_name` and added `model_provider_type` to
both tables
([`base_settings.sql:53-66`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250701_094823_base_settings.sql#L53-L66)).
`flows.trace_id` was added in
[`flow_trace_id.sql:3`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250102_152614_flow_trace_id.sql#L3),
`tool_call_id_template` in
[`tool_call_id_template.sql:3-4`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260128_153000_tool_call_id_template.sql#L3-L4),
and the usage, cost and duration columns, `flow_id`, `task_id` and `subtask_id` on `termlogs`, and
`task_id` and `subtask_id` on `screenshots` in
[`add_tracking_fields.sql`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260129_120000_add_tracking_fields.sql);
older rows of those tables hold the column defaults. The enums gained values over time, so the
parser takes any string.

### Secrets

- `users.password` (bcrypt), `users.mail` and `users.name`; the seed administrator is
  `admin@pentagi.com` with a bcrypt hash and a forced password change
  ([`initial_state.sql:85-94`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20241026_115120_initial_state.sql#L85-L94)).
- `api_tokens.token_id`
  ([`api_tokens.sql:5-18`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20260218_150000_api_tokens.sql#L5-L18)).
- `providers.config`, a user's provider settings
  ([`base_settings.sql:36-45`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/migrations/sql/20250701_094823_base_settings.sql#L36-L45)),
  which may hold an API key ([Confidence](#confidence)).
- `toolcalls.args`, `toolcalls.result`, `termlogs.text`, `msglogs` and `msgchains.chain` hold what
  the agents typed and read: target credentials, cracked hashes and the keys of the hosts
  attacked. So do files in the data volume's `flow-<N>-data/uploads/`, `flow-<N>-data/container/`
  and `resources/`, and in the worker volumes, whatever their names.
- `installation_id` identifies the installation to the vendor's update service.

### Parser plan

No parser exists; the parser issue is
[issue 830](https://github.com/seanthegeek/doubleagent/issues/830). `collect` gathers the
database only as the cluster's files, which no analysis command can read, so the rows from tables
need the database read first: either from a logical export made by hand (one JSON object per row,
per table, as `row_to_json` prints it) or from the collected cluster files directly. The issue
leaves that choice open. The rows below that name a table need one of the two; the rows from the
data volume do not.

Globs: in each volume matched by `*pentagi-data`, `flow-*-data/` and
`screenshots/flow-*/screenshot-*.png`; the tables of the database in the volume matched by
`*pentagi-postgres-data`, in the schema `public` or the tenant's.

| Row | Source | Key fields |
| --- | --- | --- |
| session start | `flows` | `id`, `title`, `model`, `model_provider_type`, `created_at`, `deleted_at` |
| user request | `tasks` | `input`, `created_at` |
| plan step | `subtasks` | `title`, `description`, `result` |
| model message | `msgchains.chain[*]` | `role`, `text` or `parts`; the row's `type` as the agent |
| tool call | `toolcalls` | `call_id`, `name`, `args`, `created_at` |
| tool result | `toolcalls` | `result`, `status`, `updated_at`, `duration_seconds` |
| command | `termlogs` of type `stdin` | `text` without the prompt and color codes, `container_id`, `created_at` |
| command output | `termlogs` of type `stdout` or `stderr` | `text` |
| delegation | `agentlogs` | `initiator`, `executor`, `task`, `result` |
| search | `searchlogs` | `engine`, `query` |
| engagement log | `msglogs`, `assistantlogs` | `type`, `message`, `thinking`, `result` |
| engagement seen | `flow-<N>-data/`, `screenshots/flow-<N>/` in the data volume | `<N>` as the session id; the folder's modification time |
| browser capture | `screenshots/flow-<N>/screenshot-<seconds>.png` | `<N>`; the time from the file name |

Not read: `vecstorelogs`, `langchain_pg_embedding`, `prompts`, `flow_templates`,
`user_preferences`, `user_resources`, `installation_id`.

#### Permission rows

The agent records none. Tools run without an approval step; the `ask` option only lets an agent
ask the operator a question
([`config.go:25`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L25)),
recorded as a `msglogs` row of type `ask`, which the engagement log row carries.

#### Model rows

`flows.model` and `model_provider_type` per engagement; `msgchains.model` and `model_provider`
per agent conversation, with the token and cost columns.

#### Past-use rows and secondary sources

A deleted engagement is read like any other and marked deleted. Without the database, the data
volume's `flow-<N>-data` and `screenshots/flow-<N>` folders show that engagement `<N>` existed,
and each screenshot's file name gives a time.

#### Sync, relay and origin rows

`flows.trace_id` gives one row, `relayed to Langfuse <trace_id>`, when it is set. The agent records
none per message.

#### Scratch directory rows

Each `containers` row gives one: `/work` in its `name`, at `local_dir` when it is set, else in the
volume `<name>-data`.

#### Deletion rows

`flows.deleted_at` and `assistants.deleted_at` give a deletion row at that time.

#### Bad-line rows

A `chain` that is not valid JSON, or a part whose `type` is none of the five, gives
`parser: unreadable chain <table> <id> (<reason>)`.

#### Fixtures

Synthetic rows in the shape the schema holds, as `row_to_json` prints them:

```json
{"id":7,"status":"finished","title":"Web assessment of 192.0.2.10","model":"claude-sonnet-4","model_provider_name":"anthropic","language":"English","functions":{},"user_id":1,"created_at":"2026-11-02T14:03:11.482913+00:00","updated_at":"2026-11-02T15:20:40.10022+00:00","deleted_at":null,"trace_id":null,"model_provider_type":"anthropic","tool_call_id_template":"call_{r:24:x}"}
{"id":12,"status":"finished","title":"Scan the web server","input":"Assess http://192.0.2.10/ for known vulnerabilities","result":"","flow_id":7,"created_at":"2026-11-02T14:03:12.01+00:00","updated_at":"2026-11-02T15:20:39.9+00:00"}
{"id":31,"type":"pentester","model":"claude-sonnet-4","model_provider":"anthropic","usage_in":5120,"usage_out":388,"chain":[{"role":"system","text":"You are a penetration tester..."},{"role":"human","text":"Enumerate open ports on 192.0.2.10"},{"role":"ai","parts":[{"type":"tool_call","tool_call":{"id":"call_4f1c9a0e2b7d3c5a8e6f1b2d","type":"function","function":{"name":"terminal","arguments":"{\"input\":\"nmap -sV 192.0.2.10\",\"cwd\":\"/work\",\"detach\":false,\"timeout\":120,\"message\":\"Scan services\"}"}}}]},{"role":"tool","parts":[{"type":"tool_response","tool_response":{"tool_call_id":"call_4f1c9a0e2b7d3c5a8e6f1b2d","name":"terminal","content":"80/tcp open http nginx"}}]}],"flow_id":7,"task_id":12,"subtask_id":40,"created_at":"2026-11-02T14:05:00.5+00:00","updated_at":"2026-11-02T14:06:02.7+00:00","usage_cache_in":0,"usage_cache_out":0,"usage_cost_in":0.015,"usage_cost_out":0.0058,"duration_seconds":62.2}
{"id":88,"call_id":"call_4f1c9a0e2b7d3c5a8e6f1b2d","status":"finished","name":"terminal","args":{"input":"nmap -sV 192.0.2.10","cwd":"/work","detach":false,"timeout":120,"message":"Scan services"},"result":"80/tcp open http nginx","flow_id":7,"task_id":12,"subtask_id":40,"created_at":"2026-11-02T14:05:01.2+00:00","updated_at":"2026-11-02T14:05:59.8+00:00","duration_seconds":58.6}
{"id":402,"type":"stdin","text":"/work $ \u001b[96mnmap -sV 192.0.2.10\u001b[0m\r\n","container_id":3,"created_at":"2026-11-02T14:05:01.3+00:00","flow_id":7,"task_id":12,"subtask_id":40}
{"id":5,"initiator":"primary_agent","executor":"pentester","task":"Enumerate open ports on 192.0.2.10","result":"","flow_id":7,"task_id":12,"subtask_id":40,"created_at":"2026-11-02T14:04:58.0+00:00"}
```

In the data volume, `screenshots/flow-7/screenshot-1762092300.png` and
`flow-7-data/uploads/scope.pdf`.

## Victim host

PentAGI's agents run the commands the model writes inside the engagement's worker container on
the operator's Docker host, through Docker's exec interface, with the working folder `/work` and a
terminal attached
([`terminal.go:199-231`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/terminal.go#L199-L231),
[`flow_commands.go:16-24`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/flow_commands.go#L16-L24)).
A target sees network traffic only, unless the model drives a shell on it. No code fixes a
scanner's flags or a payload, so almost nothing a target sees is fixed by PentAGI's code.

### Files written

No code path writes a file to a target. A search of the prompt templates under
`backend/pkg/templates/prompts` for `/tmp`, `/dev/shm`, `authorized_keys`, `webshell`, `wget` and
`curl -o` found no path on a target; the folders the prompts name, such as `uploads` under the
working folder, are inside the worker
([`assistant.tmpl:258`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/templates/prompts/assistant.tmpl#L258)).
A search of `backend/pkg` for `/dev/tcp`, `mkfifo`, `<?php` and `useradd` found no reverse shell,
web shell or account template.

The repository's sample report of a run with a local Qwen 3 model, written by the model and not
checked against a target, says it built a set-user-ID copy at `/tmp/rootkit`, mode `-rwsr-sr-x`,
owned by root, through `sudo -u#-1 vim`, and then changed the root password with it
([`ollama_qwen3_32b_fp16_base_web_pentest.md:207`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/examples/reports/ollama_qwen3_32b_fp16_base_web_pentest.md#L207),
[`ollama_qwen3_32b_fp16_base_web_pentest.md:248-253`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/examples/reports/ollama_qwen3_32b_fp16_base_web_pentest.md#L248-L253),
[`ollama_qwen3_32b_fp16_base_web_pentest.md:278`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/examples/reports/ollama_qwen3_32b_fp16_base_web_pentest.md#L278)):

```text
:!gcc -o /tmp/rootkit /dev/null; chmod +s /tmp/rootkit
/tmp/rootkit -c 'echo "root:pwned" | chpasswd'
```

That is one model's behavior in one run, not a default. No prompt or code removes what a model
leaves on a target, and no prompt or code clears a shell history or a log: a search of the
non-test code, the prompts and the examples for `HISTFILE`, `history -c`, `shred`, `wevtutil` and
`truncate` found no such use.

### Persistence

On a target: no code installs anything; persistence there comes from the model's own commands,
as in the sample run above. On the operator's host: the stack's services restart with Compose's
`unless-stopped` policy
([`docker-compose.yml:27`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L27)),
and each worker restarts on failure up to five times
([`client.go:345-350`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L345-L350)).
The program writes no service unit or scheduled task; the one unit file in the repository is an
example in a guide for a separate worker host
([`dind-cleanup.service`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/examples/guides/worker_node/dind-cleanup.service)).

### Services, named pipes and processes

On a target: none; PentAGI starts nothing there. On the operator's host, the containers are
`pentagi`, `pgvector`, `pgexporter` and `scraper`
([`docker-compose.yml:28`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L28),
[`docker-compose.yml:244`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L244),
[`docker-compose.yml:275`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L275),
[`docker-compose.yml:293`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L293)),
and one worker `pentagi-terminal-<N>` per engagement, whose host name is the CRC-32 of its
container name in eight hex digits
([`client.go:328`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L328)).
The worker gets the capability to open raw sockets, used by scanners, and network administration
only when the operator turns it on
([`worker_spec.go:33-41`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/worker_spec.go#L33-L41)).
The `pentagi` container runs as root with the host's Docker socket mounted
([`docker-compose.yml:230`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L230),
[`docker-compose.yml:235`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/docker-compose.yml#L235)).
The pentester prompt has the model run Metasploit in one shot, never interactively, and start its
RPC daemon on port 55553 for longer work
([`pentester.tmpl:294-301`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/templates/prompts/pentester.tmpl#L294-L301),
[`pentester.tmpl:346-347`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/templates/prompts/pentester.tmpl#L346-L347)),
both inside the worker:

```text
msfconsole -q -x "<commands>; exploit; sleep 20; sessions -l; exit"
msfrpcd -p 55553
```

None found for named pipes: PentAGI's code makes none.

### Network defaults

- Callbacks: each engagement's worker gets two TCP ports on the Docker host, from 28000 upward,
  the pair for engagement `<N>` at 28000 plus `(2N + i) mod 2000` for `i` of 0 and 1
  ([`client.go:120-132`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L120-L132)),
  bound by default on every address of the host
  ([`config.go:64`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/config/config.go#L64),
  [`client.go:398-427`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/docker/client.go#L398-L427)).
  The adviser prompt reserves them "for receiving callbacks (reverse shells, DNS exfiltration, XXE
  OOB, SSRF verification)"
  ([`adviser.tmpl:64-72`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/templates/prompts/adviser.tmpl#L64-L72)).
  So a reverse shell or out-of-band request from a target arrives at the operator's address on a
  port from 28000 to 29999, two adjacent ports per engagement. No out-of-band service such as
  interactsh is named in the Go source or the prompts.
- The adviser prompt suggests the model learn its public address with one of these commands,
  which reach those third-party services, not the target
  ([`adviser.tmpl:70`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/templates/prompts/adviser.tmpl#L70)):

  ```text
  curl -s https://api.ipify.org
  curl -s ipinfo.io/ip
  ```

- The pentester prompt lists the tools it expects in the Kali image, among them nmap, masscan,
  gobuster, ffuf, nikto, sqlmap, wpscan, nuclei, hydra and Metasploit
  ([`pentester.tmpl:279-292`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/templates/prompts/pentester.tmpl#L279-L292)),
  without fixed flags; each tool sends its own defaults.
- The browser tool does not fetch a page itself: the scraper container fetches it, and a private
  or local name goes to the private scraper, any other to the public one
  ([`browser.go:320-348`](https://github.com/vxcontrol/pentagi/blob/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b/backend/pkg/tools/browser.go#L320-L348)).
  The scraper's User-Agent is set in its image, which is not in the repository.
- Pace: no request rate, delay or fixed order of steps is in the source.

### What the operating system records

- Requests to a web target, with the scanners' User-Agents, appear in its
  [web server access logs](os-traces.md#web-server-access-logs); callback lookups in
  [DNS queries](os-traces.md#dns-queries).
- A `sudo` use and a password change made through a shell on a target, as in the sample run,
  appear in [authentication logs](os-traces.md#authentication-logs); a file the model drops, such
  as a set-user-ID file under `/tmp`, in [file creation](os-traces.md#file-creation) records and
  under [temp directories](os-traces.md#temp-directories).
- On the operator's host, each worker container's creation and every command run in it in
  [process creation](os-traces.md#process-creation) records.
- Scanners the prompts name: [nmap](scanners.md#nmap), [gobuster](scanners.md#gobuster),
  [ffuf](scanners.md#ffuf), [nikto](scanners.md#nikto), [sqlmap](scanners.md#sqlmap),
  [wpscan](scanners.md#wpscan), [nuclei](scanners.md#nuclei-and-interactsh) and
  [hydra](scanners.md#hydra).

Little on a target separates PentAGI from a person running the same Kali tools; callbacks to two
adjacent ports between 28000 and 29999 fit its port scheme but do not prove it. The records that
tie a target's logs to PentAGI are on the operator's side, in the `termlogs` and `toolcalls` rows.

## Confidence

- High: the volume names, mount points and contents, the install folder's files, the table and
  column names, types and enum values, the message chain's JSON, and the soft delete, each read
  from its writer, its production caller or a migration at the release commit.
- Medium for the worker volume rule: it depends on what the server's lookup of its own mounts
  finds at run time.
- Medium that a worker volume outlives its container: the Engine API page says the delete removes
  anonymous volumes, and the Go client that maps the option to it was not read.
- Not determined: the PostgreSQL major version in `vxcontrol/pgvector:latest`; whether
  `providers.config` can hold an API key (`pconfig/config.go` was searched, not traced); what an
  OpenTelemetry log record carries; what the update report holds; the User-Agent of the scraper
  and the defaults of the Kali image's tools, whose images are not in the repository.
- A real-install round is
  [issue 829](https://github.com/seanthegeek/doubleagent/issues/829), and the parser
  [issue 830](https://github.com/seanthegeek/doubleagent/issues/830).
