# Mythic

Mythic is an open-source command-and-control (C2) framework under the BSD 3-Clause license: a
server that operators reach through a web console, and separate implants ("agents", the programs
that run on a compromised host) and C2 profiles (the network transports between agent and
server), each kept in its own repository and installed into the server. A Go command-line manager,
`mythic-cli`, writes a Docker Compose file and runs the server, PostgreSQL, RabbitMQ, a Hasura
GraphQL layer, nginx and a React web console as containers. Mythic has no AI feature of its own; an
outside MCP server (Model Context Protocol, the interface an AI client uses to call tools),
`xpn/mythic_mcp`, lets an AI assistant issue Mythic tasks, and this page covers it. The victim-side
sections describe the Windows agent Apollo, the Linux and macOS agent Poseidon and the `http` C2
profile, a few of the many agents and profiles.

## Source and evidence

No real install. Every claim rests on source at a commit, read with `git grep` and `git show`;
nothing was built, installed or run.

- Server: [its-a-feature/Mythic](https://github.com/its-a-feature/Mythic) at
  [`94fc3df`](https://github.com/its-a-feature/Mythic/commit/94fc3df4dbfe78c7e8208099d157f48c9723b5d8)
  (2026-11-20, "Bump Mythic Dockerfile tag to match release 'v3.4.0.62'"), which carries the
  release tag `v3.4.0.62`; the repository's `VERSION` file reads `3.4.36`
  ([VERSION:1](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/VERSION#L1)), which nothing in the tree explains. The remote also has a
  `Mythic-v4.0.0` branch and `v4.0.0rc` pre-release tags, which were not read.
- Agents and profile, which Mythic does not pin (each is installed from its own repository's
  default branch), read at their default-branch heads on 2026-12-13:
  [MythicAgents/Apollo](https://github.com/MythicAgents/Apollo) at
  [`4c12956`](https://github.com/MythicAgents/Apollo/commit/4c129568414e0c11000b04cac1c8c019742253bc)
  (tag `v0.0.1.22`), [MythicAgents/poseidon](https://github.com/MythicAgents/poseidon) at
  [`3bb49c6`](https://github.com/MythicAgents/poseidon/commit/3bb49c6491e9099abfac3df96155effc1eb3b87b)
  (tag `v0.0.3.19`), and the `http` profile
  [MythicC2Profiles/http](https://github.com/MythicC2Profiles/http) at
  [`b1e7ed1`](https://github.com/MythicC2Profiles/http/commit/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8)
  (no tag). A host runs whatever head was current when the operator installed the agent, so its
  defaults may differ from these.
- MCP server: [xpn/mythic_mcp](https://github.com/xpn/mythic_mcp) at
  [`7c24b6b`](https://github.com/xpn/mythic_mcp/commit/7c24b6b57100fd918203f947f3f7c1f5d44917e2)
  (2025-03-20), and the scripting library it pins, `mythic` 0.2.5
  ([uv.lock:518-519](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/uv.lock#L518-L519)), read as
  [MythicMeta/Mythic_Scripting](https://github.com/MythicMeta/Mythic_Scripting) at tag `v0.2.5`,
  [`ab92ad9`](https://github.com/MythicMeta/Mythic_Scripting/commit/ab92ad917515654831cdd87f0b8ad7438720e336).
  Whether the PyPI package equals that tag was not checked.

Not read: Mythic's other agents, the `smb`, `tcp`, `websocket`, `httpx`, `dns`, `dynamichttp` and
`webshell` profiles, the `mythic_sync` service, and the `mcp` library the MCP server pins.

## Operator host

### Server and client state

Mythic keeps nothing under a home directory. A search of `Mythic_CLI` and `mythic-docker` for
`UserHomeDir`, `HomeDir`, `Getwd`, `XDG` and `os.Getenv` finds no use. Every store is in the install
folder, in a Docker named volume, or in the database.

The install folder is the folder that holds the `mythic-cli` executable, not the working folder
([utils.go:29-35](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/utils/utils.go#L29-L35)). The repository's `Makefile`
builds the executable and moves it to the repository root
([Makefile:4-5](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Makefile#L4-L5)), so by default the install folder is wherever the
repository was cloned. Its contents:

| Path under the install folder | Holds | Source |
| --- | --- | --- |
| `.env` | every setting and generated secret, created empty when missing and rewritten with keys in upper case and values in double quotes | [env.go:474-483](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L474-L483), [env.go:537-560](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L537-L560) |
| `build.env` | optional build arguments for the images | [env.go:642-652](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L642-L652) |
| `docker-compose.yml` | the generated Compose file: every service, volume, bind mount and build folder | [dockerComposeManager.go:1433-1443](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L1433-L1443) |
| `postgres-docker/database/` | the PostgreSQL data folder (the default bind mount) | [serviceMetadata.go:88-100](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L88-L100) |
| `mythic-docker/src/files/<UUID>` | every uploaded, downloaded, screenshot and payload file, named by a random UUID; the real name is in the database | [utils.go:1224-1246](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/utils.go#L1224-L1246), [serviceMetadata.go:739-743](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L739-L743), [Dockerfile:19](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/Dockerfile#L19) |
| `mythic-docker/src/static/<name>_light.svg`, `<name>_dark.svg` | icons written when an agent or profile registers | [recv_pt_sync.go:398-416](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/recv_pt_sync.go#L398-L416) |
| `nginx-docker/ssl/mythic-cert.crt`, `mythic-ssl.key` | the web console's self-signed certificate and key | [utils.go:35-50](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/utils.go#L35-L50) |
| `nginx-docker/config/` | nginx configuration, including `blockips.conf` | [serviceMetadata.go:354-358](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L354-L358) |
| `rabbitmq-docker/storage/` | RabbitMQ queue data | [serviceMetadata.go:432-437](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L432-L437) |
| `hasura-docker/metadata/` | GraphQL roles and permissions | [serviceMetadata.go:240-243](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L240-L243) |
| `jupyter-docker/jupyter/` | the Jupyter notebook projects folder | [serviceMetadata.go:632-635](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L632-L635) |
| `documentation-docker/` | the documentation site, with each installed agent's and profile's pages copied under `content/` | [serviceMetadata.go:154-158](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L154-L158), [installservice.go:196](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/installservice.go#L196) |
| `InstalledServices/<agent or profile>/` | each installed agent and C2 profile repository, mounted at `/Mythic/` in its container | [managerInterface.go:97-100](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/managerInterface.go#L97-L100), [serviceMetadata.go:921-926](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L921-L926) |
| `saved_images/mythic_save.tar` | image archive written by `mythic-cli save` | [dockerComposeManager.go:201](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L201) |

The bind mounts above apply while each service's `*_use_volume` setting is `false`, the default
for every built-in service
([env.go:283](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L283),
[env.go:228](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L228)) and, by the manager's changelog, for an
installed service too ([Changelog.md:132](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/Changelog.md#L132)). With the setting
`true`, the Compose file mounts a named volume instead. Each volume is declared with an explicit
`name:` equal to its key, so the names below are the names Docker shows; the Compose project name,
`mythic` ([env.go:364](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L364)), is not added to them
(Compose's documentation on a volume's `name`: "The name is used as is and is not scoped with the
stack name."; [Volumes top-level element](https://docs.docker.com/reference/compose-file/volumes/#name),
fetched 2026-12-13).

| Volume | Mount in the container | Source | Replaces |
| --- | --- | --- | --- |
| `mythic_postgres_volume` | `/var/lib/postgresql/data` | [serviceMetadata.go:101-111](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L101-L111) | `postgres-docker/database/` |
| `mythic_server_volume` | `/usr/src/app/files` | [serviceMetadata.go:744-754](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L744-L754) | `mythic-docker/src/files/` (with the volume off, the whole `mythic-docker/src/` folder is mounted) |
| `mythic_rabbitmq_volume` | `/var/lib/rabbitmq` | [serviceMetadata.go:438-447](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L438-L447) | `rabbitmq-docker/storage/` |
| `mythic_nginx_volume_config`, `mythic_nginx_volume_ssl` | `/etc/nginx`, `/etc/ssl/private` | [serviceMetadata.go:359-373](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L359-L373) | `nginx-docker/config/`, `nginx-docker/ssl/` |
| `mythic_documentation_volume` | `/src` | [serviceMetadata.go:159-168](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L159-L168) | `documentation-docker/` |
| `mythic_react_volume_config`, `mythic_react_volume_public` | `/etc/nginx`, `/mythic/new` | [serviceMetadata.go:507-520](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L507-L520) | the web console's bundled files |
| `mythic_jupyter_volume` | `/projects` | [serviceMetadata.go:636-645](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L636-L645) | `jupyter-docker/jupyter/` |
| `<installed service name>_volume` | `/Mythic/` | [serviceMetadata.go:868-885](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L868-L885) | `InstalledServices/<name>/` |

Hasura has no named volume: with `hasura_use_volume` true its mount is removed
([serviceMetadata.go:240-246](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L240-L246)).
Where Docker keeps a named volume's data on the host is Docker's default and is not determined
here.

The record of an operation is the PostgreSQL 15 database
([Dockerfile:1](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/postgres-docker/Dockerfile#L1)), named `mythic_db` with user `mythic_user`
([env.go:265-268](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L265-L268)). Its base schema is one SQL
string in `schema.go`; later columns come from the migrations in
`mythic-docker/src/database/migrations/`. The tables an investigator reads first:

| Table | What a row is | Key columns | Source |
| --- | --- | --- | --- |
| `callback` | one agent check-in session on a victim | `display_id`, `agent_callback_id`, `init_callback`, `last_checkin`, `user`, `host`, `pid`, `ip`, `external_ip`, `process_name`, `domain`, `os`, `architecture`, `integrity_level`, `operator_id`, `registered_payload_id`, `operation_id`, `dec_key`, `enc_key` | [schema.go:102-131](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L102-L131) |
| `task` | one command sent to an agent | `agent_task_id`, `display_id`, `command_name`, `params`, `original_params`, `display_params`, `callback_id`, `operator_id`, `status`, `stdout`, `stderr`, `completed`, `parent_task_id`, `tasking_location`, `token_id`, `timestamp`, `status_timestamp_preprocessing`, `status_timestamp_submitted`, `status_timestamp_processing`, `status_timestamp_processed` | [schema.go:1983-2028](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L1983-L2028) |
| `response` | output an agent returned for a task (`response` is `bytea`) | `task_id`, `sequence_number`, `timestamp` | [schema.go:444-451](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L444-L451) |
| `filemeta` | one file under `files/` | `agent_file_id` (the UUID file name), `path`, `filename`, `full_remote_path`, `host`, `task_id`, `is_payload`, `is_screenshot`, `is_download_from_agent`, `md5`, `sha1`, `deleted`, `operator_id`, `timestamp` | [schema.go:221-245](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L221-L245) |
| `taskartifact` | an artifact a command reported (process created, file written) | `task_id`, `artifact`, `base_artifact`, `host`, `timestamp` | [schema.go:585-592](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L585-L592) |
| `mythictree` | file browser and process tree entries | `task_id`, `host`, `full_path`, `tree_type`, `os`, `timestamp` | [schema.go:333-349](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L333-L349) |
| `credential`, `keylog` | harvested credentials and keystrokes | `credential`, `account`, `realm`; `keystrokes`, `window`, `user` | [schema.go:160-173](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L160-L173), [schema.go:307-315](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L307-L315) |
| `payload` | one built implant | `uuid`, `operator_id`, `creation_time`, `build_message`, `os`, `file_id`, `deleted` | [schema.go:1595-1616](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L1595-L1616) |
| `operator`, `apitokens` | console accounts and their API tokens | `username`, `creation_time`, `last_login`, `failed_login_count`, `account_type` (added by migration); `token_type`, `token_value`, `creation_time`, `name` (added by migration) | [schema.go:1520-1534](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L1520-L1534), [schema.go:701-708](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L701-L708), [003003000_3.3.0.sql:151](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/migrations/003003000_3.3.0.sql#L151), [003003000_3.3.0.sql:187](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/migrations/003003000_3.3.0.sql#L187) |
| `operation`, `operationeventlog` | the operation, and its event log (logins, API token use, warnings) | `name`, `webhook`, `channel`; `message`, `level`, `source`, `timestamp`, `count` | [schema.go:1446-1455](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L1446-L1455), [schema.go:1482-1493](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L1482-L1493) |

Joins: `task.callback_id` to `callback.id`; `response.task_id`, `taskartifact.task_id`,
`filemeta.task_id` and `mythictree.task_id` to `task.id`; `task.operator_id` to `operator.id`. The
time columns are `timestamp without time zone`. The server writes `time.Now().UTC()` almost
everywhere, and column defaults use PostgreSQL's `now()` in the session's time zone; the shipped
`postgres.conf` leaves `timezone` commented out
([postgres.conf:515](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/postgres-docker/postgres.conf#L515)), so the zone of default-filled
columns is the container's and is not determined from source. An operator setting,
`view_utc_time`, only changes how the console shows times
([schema.go:1531](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/schema.go#L1531)).

What a delete leaves: deleting a file in the console removes it from `files/` and sets
`filemeta.deleted`, and for a payload `payload.deleted`; the rows stay
([file_delete_webhook.go:91-120](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/webserver/controllers/file_delete_webhook.go#L91-L120)).
`mythic-cli database reset` deletes `postgres-docker/database/` or removes
`mythic_postgres_volume`, and does not touch `files/`, so uploaded and downloaded files outlive a
reset ([dockerComposeManager.go:918-934](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L918-L934)).
A backup goes to a path the operator names: a copy of the database folder, or with a volume a
`pg_dump` archive named `<YYYY-MM-DD-HHMMSS>-mythic_postgres.tar`, which is written inside the
PostgreSQL volume, copied out, and not removed from the volume
([dockerComposeManager.go:991-1016](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L991-L1016)).

### AI and MCP surfaces

Mythic itself has none: a search of the server tree for `openai`, `anthropic`, `langchain`,
`ollama`, `llm`, `mcp` and `claude` finds no code. The surface is the separate
[xpn/mythic_mcp](https://github.com/xpn/mythic_mcp), which its README calls "A quick MCP demo for
Mythic" ([README.md:3](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/README.md#L3)). It is a FastMCP server named `mythic_mcp` that talks to
its client over standard input and output
([main.py:9](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L9), [main.py:115-117](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L115-L117)) and logs in to Mythic
with a username, password, host and port given as positional command-line arguments
([main.py:120-132](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L120-L132)).

It keeps no files: its source files open no file and set up no logging, and the record of what
it did is Mythic's database. Its tools and the task each one creates, through the scripting
library's `issue_task`, which stores `tasking_location` `command_line` when the parameters are a
string and `scripting` when they are a dictionary
([mythic.py:598-615](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic.py#L598-L615)):

| MCP tool | `command_name` | `params` | `tasking_location` | Source |
| --- | --- | --- | --- | --- |
| `run_as_user` | `make_token` | JSON `{"username": ..., "password": ...}` | `scripting` | [main.py:24-35](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L24-L35), [mythic_api.py:45-57](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/lib/mythic_api.py#L45-L57) |
| `execute_mimikatz` | `mimikatz` | JSON `{"commands": ...}` | `scripting` | [main.py:38-48](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L38-L48), [mythic_api.py:59-71](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/lib/mythic_api.py#L59-L71) |
| `read_file` | `cat` | JSON `{"path": ...}` | `scripting` | [main.py:51-62](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L51-L62), [mythic_api.py:31-43](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/lib/mythic_api.py#L31-L43) |
| `run_shell_command` | `shell` | the command line as plain text | `command_line` | [main.py:65-76](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L65-L76), [mythic_api.py:19-29](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/lib/mythic_api.py#L19-L29) |
| `upload_file` | `upload`, after registering the file | JSON `{"remote_path": ..., "file": <file id>}` | `scripting` | [main.py:95-112](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L95-L112), [mythic_api.py:93-113](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/lib/mythic_api.py#L93-L113) |
| `get_all_agents` | no task; a GraphQL query for active callbacks | | | [main.py:79-92](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L79-L92), [mythic_api.py:73-79](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/lib/mythic_api.py#L73-L79) |

The server stores `params` as sent, copies it into `original_params` when the client sends none,
and stores `tasking_location` as sent
([util_create_task.go:389-402](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/util_create_task.go#L389-L402),
[util_create_task.go:440-444](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/util_create_task.go#L440-L444));
`operator_id` is the account that logged in
([task_create_webhook.go:85-95](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/webserver/controllers/task_create_webhook.go#L85-L95)).
Registering a file for `upload_file` posts it to `/api/v1.4/task_upload_file_webhook`
([mythic.py:1638-1653](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic.py#L1638-L1653)), which adds a `filemeta` row and a
file under `files/`. The plain-text password `run_as_user` passes to `make_token` is therefore kept
in that task's `params`. The MCP server also offers the prompts `start_pentest` and `start_recon`,
whose text ("You are an automated pentester ...") exists only in the MCP client's conversation
([main.py:14-21](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L14-L21)). The tool parameter names match Apollo's commands
([make_token.py:23-43](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/make_token.py#L23-L43),
[upload.py:14-46](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/upload.py#L14-L46)),
while Poseidon's `upload` takes `file_id`
([upload.go:23-24](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/upload.go#L23-L24)) and
Poseidon has no `make_token` or `mimikatz` command; that the tool set was written for Apollo is an
inference.

On the machine that runs the MCP server, the Mythic credentials sit in the MCP client's server
entry. The README's example is Claude Desktop's `claude_desktop_config.json`, with `args` ending in
the username, password, `localhost` and `7443`
([README.md:13-31](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/README.md#L13-L31)); 7443 is Mythic's default web console port
([env.go:117](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L117)). The password is also visible in the
process's command line while it runs. The conversation, the prompts and the model's reasoning are
in that client's own transcripts, not in Mythic. The scripting library can also read, or fetch and
write, `mythic_schema.graphql` in the process's working folder
([mythic_utilities.py:213-240](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic_utilities.py#L213-L240)), but nothing in the
library or the MCP server calls that function.

### Credentials and secrets

`.env` holds the generated secrets, each 30 random letters and digits
([utils.go:17-28](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/utils/utils.go#L17-L28)):

- `MYTHIC_ADMIN_USER` (default `mythic_admin`) and `MYTHIC_ADMIN_PASSWORD`
  ([env.go:384-388](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L384-L388));
- `POSTGRES_PASSWORD` ([env.go:271](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L271)), `RABBITMQ_USER`
  (`mythic_user`) and `RABBITMQ_PASSWORD`
  ([env.go:305-308](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L305-L308));
- `JWT_SECRET` ([env.go:331](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L331)), `HASURA_SECRET`
  ([env.go:344](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L344)) and `JUPYTER_TOKEN`
  ([env.go:418](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L418));
- `GHOSTWRITER_API_KEY`, `GHOSTWRITER_URL`, `GHOSTWRITER_OPLOG_ID` and `MYTHIC_API_KEY`, asked for
  and written when the `mythic_sync` service is added; that service also receives the admin
  username and password
  ([serviceMetadata.go:778-800](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L778-L800),
  [env.go:717-731](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L717-L731));
- webhook URLs, which for Slack-style services are secrets
  ([env.go:400-404](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L400-L404),
  [env.go:454-469](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L454-L469)).

Other secrets: `nginx-docker/ssl/mythic-ssl.key`; in the database, `operator.password` and `salt`,
`apitokens.token_value`, the per-callback keys `callback.dec_key` and `enc_key`,
`credential.credential` and `keylog.keystrokes` (tables above); and the PostgreSQL password, which
the backup command passes on the `pg_dump` command line inside the container
([dockerComposeManager.go:994-995](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L994-L995)).
Identity values: operator user names, the operation name (default `Operation Chimera`,
[env.go:392](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L392)), and each callback's `user`, `host`,
`ip`, `external_ip` and `domain`.

### Relocation

Nothing in Mythic reads a home or XDG variable. These move its stores:

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Executable's folder | where `mythic-cli` sits | the whole install folder: `.env`, `docker-compose.yml`, every bind-mounted store and `InstalledServices/`; Docker commands run with that folder as their working folder | the cloned repository | [utils.go:29-35](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/utils/utils.go#L29-L35), [dockerComposeManager.go:1326-1328](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L1326-L1328) |
| Working folder | `os.Create("docker-compose.yml")` | when no Compose file exists, an empty one is created in the working folder rather than the install folder; the full file is still written to the install folder | none | [dockerComposeManager.go:49-60](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/manager/dockerComposeManager.go#L49-L60) |
| Settings file and environment | `POSTGRES_USE_VOLUME`, `MYTHIC_SERVER_USE_VOLUME`, `RABBITMQ_USE_VOLUME`, `NGINX_USE_VOLUME`, `MYTHIC_REACT_USE_VOLUME`, `DOCUMENTATION_USE_VOLUME`, `JUPYTER_USE_VOLUME`, `HASURA_USE_VOLUME`, `<service>_use_volume` | each store from its bind-mounted folder to a named volume; every `.env` key is also read from the process environment | the install-folder bind mounts | [env.go:477](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L477), [env.go:283](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L283), [serviceMetadata.go:868-885](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L868-L885) |
| Compose variables | `COMPOSE_PROJECT_NAME` (default `mythic`), `COMPOSE_FILE` (default `docker-compose.yml`) | the container name prefix and the Compose file used; not the volume names | none | [env.go:364-379](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L364-L379) |
| Command-line arguments | `mythic_mcp`'s `username`, `password`, `host`, `port` | which Mythic server the MCP server tasks; no store | none | [main.py:120-132](https://github.com/xpn/mythic_mcp/blob/7c24b6b57100fd918203f947f3f7c1f5d44917e2/main.py#L120-L132) |

On a disk image the values in effect are in the install folder's `.env`, the shell history or
service unit that started `mythic-cli`, and for `mythic_mcp` the MCP client's configuration.

### Logs and temp files

- The server logs to standard output only, in zerolog's console format with RFC 3339 times, at
  `DEBUG_LEVEL` (default `warning`)
  ([initialize.go:28-51](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/logging/initialize.go#L28-L51),
  [env.go:101](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L101)). Every container uses Docker's
  `json-file` log driver with `max-size` `10m` and `max-file` `1`, so at most 10 MB per container is
  kept ([serviceMetadata.go:26-31](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/serviceMetadata.go#L26-L31)).
- The server's per-request log line, which records `source`, `user_id` and `username`, is written at
  info level, below the default, so it is absent unless `DEBUG_LEVEL` was raised
  ([initialize.go:124-137](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/webserver/initialize.go#L124-L137)).
- The web console's nginx writes an access log in the combined format with the user agent and
  `X-Forwarded-For` to `/var/log/nginx/access.log` inside its container
  ([nginx.conf:17-22](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/nginx-docker/config/nginx.conf#L17-L22)); the image is
  `nginx:1.31-alpine` ([Dockerfile:1](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/nginx-docker/Dockerfile#L1)). Whether that path is a file
  or the container's output in that image is not determined here.
- PostgreSQL's `logging_collector` is `off`
  ([postgres.conf:605](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/postgres-docker/postgres.conf#L605)).
- `mythic-cli install` clones an agent or profile into `<install folder>/tmp`, with TLS checks off
  (`http.sslVerify=false`), and removes that folder afterwards, so an interrupted install leaves it
  ([installservice.go:344-365](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/installservice.go#L344-L365)).
- Inside the Apollo build container, a build works in a temporary folder whose name ends with the
  payload UUID, removed when the build ends
  ([builder.py:550](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/builder.py#L550)); the
  `Source` output also writes `source.zip` beside it
  ([builder.py:658-676](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/builder.py#L658-L676)).
  A killed container keeps them in its writable layer.

## Victim host

Mythic's server, profile containers and build containers run on the operator's side; what reaches
a victim comes from the agent and the C2 profile it was built with. Every default below is a field
the operator can change in the payload build form or the command's parameters.

### Files written

| Origin | Default path and name | Source |
| --- | --- | --- |
| Apollo build | output type `WinExe`, with `.exe` added when `adjust_filename` is on; `Service` gives `.exe`, `Source` `.zip`, shellcode `.bin` or a script extension by format. The file name itself is the operator's | [builder.py:174-181](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/builder.py#L174-L181), [builder.py:983-1011](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/builder.py#L983-L1011) |
| Apollo `Service` output | a .NET service executable built as `WindowsService1.exe` (`net451`), carrying the agent as donut shellcode (donut turns a .NET program into position-independent code) | [builder.py:755-801](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/builder.py#L755-L801) |
| Apollo `jump_psexec` | uploads over the administrative share to `ADMIN$\apollo.exe`, which is `C:\Windows\apollo.exe` on the target; the payload it generates is named `apollo_service.exe` | [jump_psexec.py:44-99](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_psexec.py#L44-L99), [jump_psexec.py:298-310](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_psexec.py#L298-L310) |
| Apollo `jump_wmi` | `ADMIN$\apollo.exe`, run as `C:\Windows\apollo.exe`; payload named `apollo.exe` | [jump_wmi.py:46-70](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_wmi.py#L46-L70), [jump_wmi.py:224-232](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_wmi.py#L224-L232) |
| Apollo `jump_msbuild` | `ADMIN$\apollo.xml` (`C:\Windows\apollo.xml`), an MSBuild project whose target is `Apollo` and task class `ApolloTask`; removed with `rm` after it runs | [jump_msbuild.py:8-10](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_msbuild.py#L8-L10), [jump_msbuild.py:73-118](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_msbuild.py#L73-L118), [jump_msbuild.py:291-320](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_msbuild.py#L291-L320) |
| Apollo debug builds only | appends to `C:\Windows\System32\Tasks\ApolloInteropLog.txt` | [DebugHelp.cs:15-30](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/ApolloInterop/Utils/DebugHelp.cs#L15-L30) |
| Apollo `upload` | the path the operator names, else the agent's working folder | [upload.cs:88](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/Tasks/upload.cs#L88) |
| Poseidon build | a Go executable (or `c-shared`, `c-archive`) with extension `.bin`, linked with `-s -w` and with the payload UUID and profile settings set as link-time strings | [builder.go:36-41](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/builder.go#L36-L41), [builder.go:48-129](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/builder.go#L48-L129), [builder.go:453-470](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/builder.go#L453-L470) |
| Poseidon `execute_library` (macOS) | writes a dylib to the path given, then loads it | [execute_library.go:98](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agent_code/execute_library/execute_library.go#L98) |

Poseidon's changelog says the command it replaced wrote
`/private/tmp/NSCreateObjectFileImageFromMemory-XXXX`
([CHANGELOG.MD:526-527](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agent_code/CHANGELOG.MD#L526-L527)); an
older Poseidon build may leave such a file. A search of Apollo's and Poseidon's agent code for
temp-file calls (`GetTempPath`, `GetTempFileName`, `/tmp`, `TempDir`, `CreateTemp`) found no other
temp file. Apollo's `execute_assembly`, `execute_pe`, `powerpick` and `spawn` inject into a
sacrificial process and write no file for the agent.

### Persistence

- Apollo has no command named or described as persistence (a search for `persist` in its command
  folder finds no file). Persistence is built from `sc` (create, start, delete a service), the
  registry command `reg_write_value` and `shell`, whose names are all operator input
  ([sc.py:107-151](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/sc.py#L107-L151)).
- Apollo `jump_psexec` creates a service whose binary path is the uploaded file, starts it, and
  deletes it only when the start fails; after a successful start the service entry and
  `C:\Windows\apollo.exe` remain. The service name is a random UUID when left empty, and the display
  name equals it
  ([jump_psexec.py:165-183](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_psexec.py#L165-L183),
  [jump_psexec.py:336-350](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_psexec.py#L336-L350),
  [jump_psexec.py:221-232](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_psexec.py#L221-L232)).
  The service executable's own name is not fixed: the line that would set it is commented out
  ([Service1.Designer.cs:32](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/Service/WindowsService1/Service1.Designer.cs#L32)).
- Poseidon `persist_launchd` (macOS only; the Linux build answers "Not implemented") writes a
  property list to the path the operator gives, which the command describes as
  `~/Library/LaunchAgents` or `/Library/LaunchDaemons`, with `Label` default
  `com.apple.mdmupdateagent`, `KeepAlive` true and `RunAtLoad` false
  ([persist_launchd.go:13-83](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/persist_launchd.go#L13-L83),
  [persist_launchd_darwin.go:93-120](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agent_code/persist_launchd/persist_launchd_darwin.go#L93-L120),
  [persist_launchd_linux.go:8-14](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agent_code/persist_launchd/persist_launchd_linux.go#L8-L14)).
- Poseidon `persist_loginitem` (macOS only) adds a login item for the user, or for all users with
  `global`, through `LSSharedFileListInsertItemURL`
  ([persist_loginitem.go:12-83](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/persist_loginitem.go#L12-L83)).
- On Linux Poseidon has no persistence command: a search of its payload folder for `crontab`,
  `systemctl`, `.bashrc` and `rc.local` finds nothing.

### Services, named pipes and processes

| Item | Default | Operator change | Source |
| --- | --- | --- | --- |
| Apollo sacrificial process (the process it starts to inject post-exploitation code into) | `C:\Windows\System32\rundll32.exe` for 64-bit and `C:\Windows\SysWOW64\rundll32.exe` for 32-bit, with no arguments; the `spawnto_x86` command's form default is the `System32` path, unlike the agent's own 32-bit default | `spawnto_x64`, `spawnto_x86` | [ProcessManager.cs:10-11](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/Process/ProcessManager.cs#L10-L11), [spawnto_x86.py:10](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/spawnto_x86.py#L10) |
| Its parent | the agent's own process; DLL blocking off | `ppid`, `blockdlls` | [ProcessManager.cs:8-9](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/Process/ProcessManager.cs#L8-L9) |
| Injection technique | `CreateRemoteThread` | `set_injection_technique` | [InjectionManager.cs:13](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/Injection/InjectionManager.cs#L13) |
| Pipe for post-exploitation output | a new random UUID per task, as the named-pipe name (`execute_assembly`, `execute_pe`, `powerpick` and others) | none | [execute_assembly.py:196](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/execute_assembly.py#L196) |
| Apollo SMB peer-to-peer pipe | a build parameter; Apollo's documentation recommends the random UUID the profile offers | build form | [SMB.md:37-38](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/documentation-payload/apollo/c2_profiles/SMB.md#L37-L38) |
| Apollo `shell` | `cmd.exe` with the arguments `/S /c <command line>` | none | [shell.py:28-41](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/shell.py#L28-L41) |
| Apollo `getsystem` | opens and duplicates the `winlogon` process token | none | [IdentityManager.cs:289-310](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/Apollo/Management/Identity/IdentityManager.cs#L289-L310) |
| Apollo `jump_msbuild` | `C:\Windows\Microsoft.NET\Framework64\v4.0.30319\MSBuild.exe` started through WMI | `MSBuild Path` | [jump_msbuild.py:10](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/jump_msbuild.py#L10) |
| Poseidon `shell` | starts `/bin/bash` with no arguments and writes the command line to its standard input; the artifact it reports to Mythic says `/bin/sh -c <command line>`, which is not what runs | `shell_config` | [shell.go:25-33](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agent_code/shell/shell.go#L25-L33), [shell.go:25-37](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agentfunctions/shell.go#L25-L37) |

Apollo's repository also carries helper binaries in its agent folder (`donut.exe`,
`mimikatz_x64.exe`, `PrintSpoofer_x64.exe`, `COFFLoader.dll`); which of them reach a victim, and
how, was not traced.

### Network defaults

The `http` profile's build parameters set what the agent sends; the profile container's
`config.json` sets what the listener answers.

| Value | Default | Source |
| --- | --- | --- |
| Callback host, port | `https://domain[.]com` (defanged here; the profile refuses to build with it), port 80 | [builder.go:419-425](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L419-L425), [builder.go:479-485](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L479-L485), [builder.go:267-271](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L267-L271) |
| POST path | `data`, so `POST /data`; Apollo and Poseidon send only POST, and Apollo marks the GET path (`index`) and query name (`q`) unsupported | [builder.go:487-509](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L487-L509), [builder.py:157-168](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/mythic/agent_functions/builder.py#L157-L168) |
| User-Agent | `Mozilla/5.0 (Windows NT 6.3; Trident/7.0; rv:11.0) like Gecko`, with an optional `Host` header | [builder.go:449-465](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L449-L465) |
| Body | base64 of the 36-character payload or callback UUID followed by the encrypted message (Poseidon's code; Apollo's layout was not traced); up to 5 attempts per message | [http.go:521-598](https://github.com/MythicAgents/poseidon/blob/3bb49c6491e9099abfac3df96155effc1eb3b87b/Payload_Type/poseidon/poseidon/agent_code/pkg/profiles/http.go#L521-L598) |
| Interval, jitter, kill date | 10 seconds, 23 percent, 365 days after the build | [builder.go:541-547](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L541-L547), [builder.go:441-447](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L441-L447), [builder.go:427-432](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L427-L432) |
| Encryption | key exchange on, `aes256_hmac`; Apollo makes an RSA 4096 key pair for the exchange and turns off certificate checks | [builder.go:434-439](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L434-L439), [builder.go:467-477](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2functions/builder.go#L467-L477), [HttpProfile.cs:59-75](https://github.com/MythicAgents/Apollo/blob/4c129568414e0c11000b04cac1c8c019742253bc/Payload_Type/apollo/apollo/agent_code/HttpProfile/HttpProfile.cs#L59-L75) |
| Listener | port 80, TLS off, debug on | [config.json:2-8](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/config.json#L2-L8) |
| Listener reply headers | `Server: NetDNA-cache/2.2`, `Content-Type: application/javascript; charset=utf-8`, `Cache-Control: max-age=0, no-cache`, `Pragma: no-cache`, `Connection: keep-alive` | [config.json:9-15](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/config.json#L9-L15), [initialize.go:240-248](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/webserver/initialize.go#L240-L248) |
| Rejected request | status 404 (`error_status_code`), body from `error_file_path` (empty by default) | [config.json:16-17](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/config.json#L16-L17) |
| Routes | every GET and POST path, the root included, is passed to the server's `/agent_message`; hosted payloads get their own GET paths | [initialize.go:182-220](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/webserver/initialize.go#L182-L220) |
| Listener certificate when TLS is on and none is given | self-signed, subject `O=Mythic C2` only, ECDSA P-384, valid one year | [initialize.go:53-60](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/webserver/initialize.go#L53-L60), [initialize.go:280-300](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/webserver/initialize.go#L280-L300) |

On its hop to the server the listener adds `mythic: http`, `X-forwarded-user-agent`,
`x-forwarded-url`, `x-forwarded-for` and `x-forwarded-host`
([initialize.go:132-143](https://github.com/MythicC2Profiles/http/blob/b1e7ed17719ed123ddc1a99d9802b3b9d85849f8/C2_Profiles/http/http/c2_code/webserver/initialize.go#L132-L143));
those appear on the operator's side or a redirector, not on the victim. The web console itself
listens on 7443 with a self-signed certificate whose subject is `O=Mythic`
([env.go:117](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/config/env.go#L117),
[utils.go:50-67](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/Mythic_CLI/src/cmd/internal/utils.go#L50-L67)).

### What the operating system records

- `jump_psexec`'s service creation and start:
  [Service install](../offensive-frameworks.md#service-install).
- Copies over `ADMIN$`, the MSBuild project and `persist_launchd`'s property list:
  [File creation](../offensive-frameworks.md#file-creation).
- The `rundll32.exe` sacrificial process, `cmd.exe /S /c`, MSBuild started through WMI, and
  Poseidon's `/bin/bash`: [Process creation](../offensive-frameworks.md#process-creation); a bash
  reading commands on standard input is not an interactive shell, see
  [Shells](../offensive-frameworks.md#shells).
- UUID-named pipes: [Named pipes](../offensive-frameworks.md#named-pipes).
- Launch agents, launch daemons and services:
  [Persistence locations](../offensive-frameworks.md#persistence-locations).
- `POST /data` with the default user agent, through a proxy or web server in front of the
  listener: [Web server access logs](../offensive-frameworks.md#web-server-access-logs).

### When the server runs on a compromised host

The host then holds the install folder (by default the cloned repository) with `.env` and its
secrets, `docker-compose.yml`, `postgres-docker/database/`, `mythic-docker/src/files/`,
`nginx-docker/ssl/` and `InstalledServices/`, or, where volumes were turned on, the named volumes
above; the container logs; and, if an install was interrupted, `<install folder>/tmp`. A host that
ran `mythic_mcp` holds the MCP client's configuration with the Mythic password and that client's
transcripts.

## Attribution

Framework attribution. How often operators change a value is inference throughout; the source
shows only what is a default and where it is set.

| Artifact | Where seen | How distinctive (inference) | Changeable |
| --- | --- | --- | --- |
| `Server: NetDNA-cache/2.2` with `Content-Type: application/javascript; charset=utf-8` on a C2 listener | network | medium to high | `ServerHeaders` in the profile's `config.json` |
| Certificate subject `O=Mythic C2` (listener) or `O=Mythic` (web console on 7443) | TLS | high while unchanged | operator certificate files |
| `POST /data` with the Windows 8.1 Internet Explorer 11 user agent and a base64 body starting with a UUID | network | medium | `post_uri`, `headers` |
| `ADMIN$\apollo.exe`, `C:\Windows\apollo.exe`, `apollo_service.exe`, `C:\Windows\apollo.xml`, `ApolloTask` | victim files | high while unchanged | command parameters |
| A service whose name is a UUID, with the display name equal to it | victim services | medium | command parameters |
| `rundll32.exe` with no arguments, its parent the agent, and UUID-named pipes | victim processes | medium; argument-less `rundll32.exe` is also a default elsewhere (not checked) | `spawnto_*`, `ppid`; pipes not changeable |
| Launch agent label `com.apple.mdmupdateagent` | macOS | high while unchanged; it imitates an Apple name | `Label` |
| `/bin/bash` started with no arguments and fed commands on standard input | Linux, macOS | low to medium | `shell_config` |
| The install folder's layout, `mythic_*` volumes, the `mythic_db` database and the operation name `Operation Chimera` | operator host | high | names other than the operation's are fixed |

AI-driven operation. Source facts first, then inference.

- A person in the web console sends `tasking_location` `parsed_cli`, `modal`, `modal_modified` or
  `browserscript_modified`, and a typed command with parameters keeps what was typed in
  `original_params` while `params` holds the parsed JSON
  ([CallbacksTabsTasking.js:280-357](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/MythicReactUI/src/components/pages/Callbacks/CallbacksTabsTasking.js#L280-L357));
  the dialog for several callbacks falls back to `command_line`
  ([CallbacksTabsTaskMultipleDialog.js:313](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/MythicReactUI/src/components/pages/Callbacks/CallbacksTabsTaskMultipleDialog.js#L313)).
  Mythic's own subtasks use `mythic_rpc` and `mythic_eventing`
  ([recv_mythic_rpc_task_create.go:47-53](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/recv_mythic_rpc_task_create.go#L47-L53),
  [eventing.go:1234-1242](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/eventing.go#L1234-L1242)). The scripting
  library, and so `mythic_mcp`, sends `scripting` or `command_line`.
- A scripting-library login sends `scripting_version` (`0.2.5`)
  ([mythic_classes.py:38](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic_classes.py#L38),
  [mythic.py:58-67](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic.py#L58-L67)), and the server writes the event-log message
  `<user> connected via Mythic Scripting (v<version>) from <address>` at level `auth`, where a
  console login writes `<user> logged in from <address>`
  ([ValidateLogin.go:75-79](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/authentication/ValidateLogin.go#L75-L79)).
- The library then reuses or creates an API token of type `User` and sends it in an `apitoken`
  header ([mythic.py:83-101](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic.py#L83-L101),
  [mythic_utilities.py:53-58](https://github.com/MythicMeta/Mythic_Scripting/blob/ab92ad917515654831cdd87f0b8ad7438720e336/mythic/mythic_utilities.py#L53-L58)). For each GraphQL webhook
  call made with a token, task creation among them, the server writes the event-log message
  `APIToken, <name>, for user <user> (<account type>) just used for <operation>` at level `api`,
  with the token's value as the row's `source`
  ([initialize.go:105-122](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/webserver/initialize.go#L105-L122),
  [utils.go:1329-1331](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/utils.go#L1329-L1331),
  [utils.go:1436-1439](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/rabbitmq/utils.go#L1436-L1439)). That insert sets no
  `operator_id`; the user name is only in the message text.
- Only `user` accounts can log in with a password
  ([ValidateLogin.go:29-31](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/authentication/ValidateLogin.go#L29-L31)). Mythic
  creates a `bot` account per operation, named from the operation name in lower case with hyphens
  for spaces and `-bot` added (so `operation-chimera-bot` by default)
  ([createBotForOperation.go:11-33](https://github.com/its-a-feature/Mythic/blob/94fc3df4dbfe78c7e8208099d157f48c9723b5d8/mythic-docker/src/database/createBotForOperation.go#L11-L33)),
  but `mythic_mcp` cannot use it, so its tasks carry a `user` account.
- Inference: a task with `tasking_location` `scripting`, or `command_line` with `original_params`
  equal to `params`, outside the multi-callback dialog, was created by a program, not typed in the
  console. That covers `mythic_mcp` and any person's script alike; nothing in Mythic's tables names
  the MCP server, the model or the prompt. A run of `make_token`, `mimikatz`, `cat`, `shell` and
  `upload` tasks from one account, after a `connected via Mythic Scripting (v0.2.5)` login, matches
  this MCP server's fixed tool set; so would a script doing the same. If the AI shares a person's
  account, `operator_id` cannot separate them.
- A victim host shows nothing different: the agent runs the same commands whoever issued them,
  such as Apollo's `cmd.exe /S /c <command line>` for `shell`.

## Confidence

- High for the install folder, volumes, schema and settings, read at the pinned commit; medium for
  the agent and profile defaults, because a host runs whatever head of each repository was current
  at install time.
- Not determined: where Docker keeps volumes and container logs on the host; the time zone of
  default-filled database columns; the `smb`, `tcp` and other profiles' defaults; Apollo's message
  layout on the wire; what `mythic_sync` sends to Ghostwriter; whether nginx's access log is a file
  in its image; the name the server gives a token the scripting library creates; the user agent the
  scripting library sends (its HTTP client, `aiohttp`, was not read); Mythic 4.0.
- No Windows event is named on this page; the operating-system records are linked to the shared
  map.
