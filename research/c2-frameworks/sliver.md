# Sliver

Sliver is Bishop Fox's open-source command-and-control (C2) framework, licensed GPL-3.0: a server
that builds and controls implants (the programs planted on compromised hosts) and a client console
that operators connect to the server with. A Sliver implant is either a session (a live connection)
or a beacon (an implant that checks in on a timer and picks up queued tasks). Sliver has AI
surfaces of its own: the client can run a Model Context Protocol (MCP) server, the protocol through
which an outside AI agent such as Claude Code or Codex calls tools, so that agent can drive Sliver
implants; and the server has a built-in AI agent that sends the conversation to a model provider
and runs tools on implants itself, keeping every conversation in the server database.

## Source and evidence

No real install. Every claim rests on the source of
[BishopFox/sliver](https://github.com/BishopFox/sliver) at
[`3811cd8`](https://github.com/BishopFox/sliver/commit/3811cd819c475ef0f76d080721e9c0129b77e78e)
(default branch, 2026-12-13), read with `git grep` and `git show` only, with the repository's own
`vendor/` folder for the formats of its dependencies (GORM, the `glebarez` SQLite driver,
`openai-go`, `mcp-go`, `lumberjack` and `logrus`, at the versions `vendor/modules.txt` pins).
Nothing was built or run. Where a sentence says "inference", it follows from reading the code
path, not from a run.

The latest release tag is `v1.7.9` (2026-10-25). The paths modules, configuration and log writers,
the AI models and handlers, the MCP server files and the victim-side defaults cited here were
compared with the tag's copies and are the same; the files that differ (one more command registered
in `client/command/generate/commands.go`, one panic string in the implant's WireGuard transport, and
the DNS canary lookup in `server/db/helpers.go`) change nothing this page describes. A host running
`v1.7.9` writes what this page describes.

Go standard-library formats rest on the Go documentation: the
[Go log package constants](https://pkg.go.dev/log#pkg-constants) and
[log/slog JSONHandler](https://pkg.go.dev/log/slog#JSONHandler.Handle) (both fetched 2026-12-13).
SQLite behavior on delete rests on
[SQLite PRAGMA secure_delete](https://www.sqlite.org/pragma.html#pragma_secure_delete) (fetched 2026-12-13).

## Operator host

### Server and client state

Both trees are the account's home folder (from Go's `user.Current()`) joined with a fixed name, with
no platform branching, so the same home-relative paths hold on Linux, macOS and Windows; each
folder is created with mode `0700`
([server/assets/assets.go:46-64](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/assets/assets.go#L46-L64),
[client/assets/assets.go:32-57](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/assets.go#L32-L57)).
The server is `sliver-server`, the client `sliver-client` (installed as `sliver` by the Linux
install script).

Server, `~/.sliver/`:

- `sliver.db`, with `sliver.db-wal` and `sliver.db-shm` beside it: the SQLite database, the default
  dialect, in WAL mode (write-ahead logging, where recent writes sit in the `-wal` file before they
  reach the main file)
  ([server/configs/database.go:56-61](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/database.go#L56-L61),
  [97-102](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/database.go#L97-L102),
  [258-267](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/database.go#L258-L267)).
  It holds the whole record of the operation: beacons and `beacon_tasks` (each task's request and
  response as serialized blobs), hosts, loot metadata, captured credentials, implant builds and
  configurations, listeners, operators, certificate authorities, WireGuard keys, canaries and the AI
  tables ([server/db/sql.go:53-107](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/sql.go#L53-L107),
  [server/db/models/beacon.go:125-136](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/beacon.go#L125-L136)).
  A beacon task row has no operator column; its `description` is the request's message name
  ([server/rpc/rpc.go:247-249](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc.go#L247-L249)).
  The schemas of the tables other than the AI tables were not tabled.
- `configs/`: `server.yaml`, `database.yaml`, `crack.yaml` and `ai.yaml`, each written through a
  hidden temporary file `.<name>.tmp-*` in the same folder, mode `0600`, renamed over the target
  ([server/configs/write.go:15-40](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/write.go#L15-L40)).
  Older `server.json`, `database.json` and `crack.json` are read once and renamed
  `.<name>.json-old`
  ([server/configs/legacy.go:9-27](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/legacy.go#L9-L27)).
- `logs/`: `sliver.json` (logrus JSON), `sliver.log` (text) and `audit.json`, each rotated at
  50 MB, 20 backups and 90 days, compressed, unless `server.yaml` changes the limits
  ([server/log/log.go:93-170](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/log/log.go#L93-L170),
  [server/log/audit.go:32-39](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/log/audit.go#L32-L39));
  `console.log`, the server process's Go standard log
  ([server/cli/cli.go:63-75](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/cli/cli.go#L63-L75));
  and `clients/<operator>/`, copies of every connected client's console logs, which each client
  streams to the server, split at 50 MB into gzipped `.partN` files
  ([server/rpc/rpc-client-logs.go:53-161](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-client-logs.go#L53-L161)).
- `loot/<id>`: the content of each loot item, named by its database id
  ([server/loot/backend.go:71-76](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/loot/backend.go#L71-L76)).
- `builds/<build id>`: every implant the server built
  ([server/generate/implants.go:51-61](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/generate/implants.go#L51-L61));
  `slivers/<GOOS>/<GOARCH>/<name>/` with `src/` and `bin/`, the source tree of each build
  ([server/generate/binaries.go:854-866](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/generate/binaries.go#L854-L866)).
- `go/` (the Go toolchain, with the build cache in `go/cache` and the module cache in
  `go/modcache`), `zig/`, `traffic-encoders/`, `nouns.txt`, `adjectives.txt` and `version`,
  unpacked at first start; these are large and are tools, not evidence of use
  ([server/assets/assets.go:33-40](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/assets/assets.go#L33-L40),
  [server/gogo/go.go:63-80](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/gogo/go.go#L63-L80)).
- `certs/`, read only to import certificate authorities into the database when present
  ([server/certs/ca.go:40-67](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/ca.go#L40-L67));
  `acme/` (Let's Encrypt certificates,
  [server/certs/acme.go:39-51](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/acme.go#L39-L51));
  `web/` (content of websites the server hosts,
  [server/website/website.go:34-35](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/website/website.go#L34-L35));
  `tsnet/` (Tailscale node state,
  [server/transport/tailscale.go:59](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/transport/tailscale.go#L59));
  `crack/chunks/`
  ([server/assets/assets.go:76-87](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/assets/assets.go#L76-L87)).
- `ai/`: see [AI and MCP surfaces](#ai-and-mcp-surfaces).

Client, `~/.sliver-client/`:

- `history`: the console's command history, one JSON object per line,
  `{"datetime":<RFC 3339 time>,"block":<command line>}`
  ([client/console/console.go:217](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/console/console.go#L217),
  [vendor/github.com/reeflective/readline/internal/history/file.go:68-105](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/github.com/reeflective/readline/internal/history/file.go#L68-L105)).
- `logs/console/<YYYY-MM-DD_HH-MM-SS>.log`: JSON lines from Go's `log/slog`, one per command (key
  `type` `command`, with the active implant's `id`, `name`, `hostname` and `username`) and one per
  message the console prints; and `logs/console/asciicast_<...>.log`, an asciicast version 2
  recording (a replayable capture of the terminal screen). Both are on by default
  (`console_logs: true`) and are also streamed to the server's `logs/clients/`
  ([client/console/console.go:262-277](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/console/console.go#L262-L277),
  [client/console/log.go:187-229](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/console/log.go#L187-L229),
  [client/assets/settings.go:130-142](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/settings.go#L130-L142)).
- `sliver-client.log`: the client process's Go standard log, in the client root
  ([client/cli/cli.go:35-49](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/cli/cli.go#L35-L49)).
- `configs/<operator>_<host>.cfg`: operator configurations, one per server (see
  [Credentials and secrets](#credentials-and-secrets))
  ([client/assets/config.go:33-57](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/config.go#L33-L57)).
- Settings and add-ons: `tui-settings.yaml`, `armories.json`, `aliases/`, `extensions/`,
  `spoof-metadata.yaml`, `aka-aliases.json`, `reactions.json`, `theme.yaml`, `last_update_check`,
  `version`
  ([client/assets/settings.go:31-32](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/settings.go#L31-L32),
  [client/assets/armories.go:30](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/armories.go#L30),
  [client/assets/aliases.go:28](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/aliases.go#L28),
  [client/assets/extensions.go:29](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/extensions.go#L29)).
- `logs/mcp/` and `mcp.yaml`: see [AI and MCP surfaces](#ai-and-mcp-surfaces).

Files written to the working folder rather than a home: the client's `generate` commands save the
implant to the current folder unless `--save` is given
([client/command/generate/generate.go:130-132](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/generate.go#L130-L132)),
and the server's `new-operator` console command and `sliver-server operator` write
`<name>_<lhost>.cfg` there too
([server/console/console-admin.go:82-107](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/console/console-admin.go#L82-L107),
[server/cli/operator.go:82](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/cli/operator.go#L82)).

Install layouts. The project's Linux install script installs the server to `/root/sliver-server`,
runs it as root under systemd (`ExecStart=/root/sliver-server daemon`), installs the client to
`/usr/local/bin/sliver`, and generates operator configurations for every account with a `/home`
folder, so the server tree is `/root/.sliver` and those accounts hold `.sliver-client/configs/`
([Linux Install Script.md:15-39](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/docs/sliver-docs/pages/docs/md/Linux%20Install%20Script.md#L15-L39)).
The page shows the unit's contents but not its file name or folder, and the script itself is not in
the repository. The `Dockerfile` runs the server as user `sliver` and declares an anonymous volume
at `/home/sliver/.sliver`; its comment shows a bind mount of `$HOME/.sliver` instead. No Compose
file exists, and an anonymous volume gets a random name
([Dockerfile:1-5](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/Dockerfile#L1-L5),
[86-94](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/Dockerfile#L86-L94),
[117-124](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/Dockerfile#L117-L124)).

### AI and MCP surfaces

#### The client's MCP server

`sliver-client mcp` runs the MCP server over standard input and output (stdio), the form an AI
agent's settings launch; `mcp start` in a console runs it over HTTP or SSE (server-sent events),
listening on `127.0.0.1:8080` with transport `sse` by default
([client/mcp/mcp.go:69-89](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/mcp.go#L69-L89),
[client/mcp/config.go:28-36](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/config.go#L28-L36),
[client/command/mcp/commands.go:36-41](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/mcp/commands.go#L36-L41)).
It offers the tools `list_sessions_and_beacons`, `fs_ls`, `fs_cd`, `fs_cat`, `fs_pwd`, `fs_rm`,
`fs_mv`, `fs_cp`, `fs_mkdir`, `fs_chmod` and `fs_chown`
([client/mcp/server.go:160-170](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/server.go#L160-L170),
[client/mcp/filesystem.go:19-31](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L19-L31)).

- `~/.sliver-client/logs/mcp/<YYYY-MM-DD_HH-MM-SS>.log`: one file per MCP server start, named by
  the client host's local time at start, opened for append with mode `0600`, so two starts in the
  same second share a file; both the stdio and the HTTP or SSE server write one
  ([client/mcp/log.go:14-25](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/log.go#L14-L25),
  [client/assets/assets.go:83-93](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/assets.go#L83-L93)).
  Sliver never rotates or deletes these files.
- `~/.sliver-client/mcp.yaml`: one key, `token`, the bearer token the HTTP and SSE transports
  require in the `Authorization` header; created on the first HTTP or SSE start and never by the
  stdio server
  ([client/mcp/auth.go:18-46](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/auth.go#L18-L46),
  [117-131](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/auth.go#L117-L131)).
- The operator configuration the stdio server connects with is `--config` or, when exactly one
  exists, the only file in `configs/`
  ([client/cli/mcp.go:87-110](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/cli/mcp.go#L87-L110)).
  The listen address, transport and server name are flags; nothing stores them.

The project's documentation shows the entries an operator adds to Codex (`[mcp_servers.sliver]`
with `args = ["mcp", "--config", ...]`) and to Claude Code
(`claude mcp add sliver -- /path/to/sliver-client mcp --config ...`)
([MCP.md:10-22](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/docs/sliver-docs/pages/docs/md/MCP.md#L10-L22)),
so an AI agent's MCP settings naming `sliver-client` and a `.cfg` path point here. The same page
says `mcp start` also works from the `sliver-server` console
([MCP.md:26](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/docs/sliver-docs/pages/docs/md/MCP.md#L26));
the MCP package imports only the client paths module
([client/mcp/log.go:11](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/log.go#L11)),
so such a log lands in the server account's `.sliver-client/logs/mcp/` (an inference from the
import).

Each log line is Go's standard log format with date, time and the source file and line of the call
that wrote it, `<YYYY/MM/DD> <HH:MM:SS> <file.go>:<line>: <message>`
([client/mcp/log.go:23](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/log.go#L23)),
in the client host's local time with no offset, to the second. The messages:

| Message | Written at | Meaning |
| --- | --- | --- |
| `starting mcp stdio server` | `mcp.go:80` | stdio start |
| `mcp stdio server stopped`, `mcp stdio server error: <err>` | `mcp.go:84`, `mcp.go:86` | stdio end |
| `starting mcp server transport=<http or sse> listen=<host:port> auth_header=Authorization auth_config=<path of mcp.yaml>` | `mcp.go:157` | HTTP or SSE start |
| `mcp server error: <err>`, `mcp server stopped`, `mcp server shutdown requested` | `log.go:35` | HTTP or SSE end |
| `mcp tool=<name>` | `log.go:63` | tool call with no target or arguments |
| `mcp tool=<name> [session_id=<id>] [beacon_id=<id>] <key>=<value> ...` | `log.go:66` | tool call with a target or arguments |

Sources:
[client/mcp/mcp.go:80-86](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/mcp.go#L80-L86),
[157](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/mcp.go#L157),
[162-170](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/mcp.go#L162-L170),
[200](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/mcp.go#L200),
[client/mcp/log.go:27-67](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/log.go#L27-L67).
The log records which tool was called, on which implant, with which arguments; it never records the
result. The pairs after the target, with string values quoted Go-style (double quotes, backslash
escapes):

| Tool | Pairs | Source |
| --- | --- | --- |
| `list_sessions_and_beacons` | none | [server.go:179](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/server.go#L179) |
| `fs_ls`, `fs_cd`, `fs_mkdir` | `path` | [filesystem.go:330](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L330), [401](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L401), [742](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L742) |
| `fs_cat` | `path`, then `max_bytes` and `max_lines` when above 0 | [filesystem.go:448-455](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L448-L455) |
| `fs_pwd` | none | [filesystem.go:510](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L510) |
| `fs_rm` | `path`, `recursive`, `force` | [filesystem.go:554-561](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L554-L561) |
| `fs_mv`, `fs_cp` | `src`, `dst` | [filesystem.go:614-620](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L614-L620), [676-682](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L676-L682) |
| `fs_chmod` | `path`, `file_mode`, `recursive` | [filesystem.go:793-800](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L793-L800) |
| `fs_chown` | `path`, `uid`, `gid`, `recursive` | [filesystem.go:853-861](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/filesystem.go#L853-L861) |

A synthetic example for an SSE server (paths and ids invented):

```text
2026/12/13 09:50:02 mcp.go:157: starting mcp server transport=sse listen=127.0.0.1:8080 auth_header=Authorization auth_config=/home/operator1/.sliver-client/mcp.yaml
2026/12/13 09:50:41 log.go:63: mcp tool=list_sessions_and_beacons
2026/12/13 09:50:44 log.go:66: mcp tool=fs_ls beacon_id=5c2a8e1f-9d3b-4f6a-8b7c-2e1d0f9a3b4c path="/tmp"
2026/12/13 09:50:52 log.go:66: mcp tool=fs_rm beacon_id=5c2a8e1f-9d3b-4f6a-8b7c-2e1d0f9a3b4c path="/tmp/notes.txt" recursive=false force=false
```

Each MCP tool call reaches the Sliver server as an ordinary gRPC call (the remote-procedure protocol
the client and server speak) made with the operator's certificate, so it also appears in the
server's `audit.json` (see [Logs and temp files](#logs-and-temp-files)); nothing in that entry
marks it as coming from MCP.

#### The server's AI agent

The operator configures a provider and model in `~/.sliver/configs/ai.yaml` (keys under
[Credentials and secrets](#credentials-and-secrets)) and talks to the agent from the client's `ai`
console command, which loads and saves conversations over gRPC and keeps no AI file on the client
([client/command/ai/README.md:3-5](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/ai/README.md#L3-L5)).
`ai.yaml` is rewritten each time the server loads it, which fills in missing fields
([server/configs/ai.go:162-196](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/ai.go#L162-L196));
its default system prompt opens "You are Sliver's AI copilot for authorized security testing"
([server/configs/ai.go:39](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/ai.go#L39)).
`~/.sliver/ai/aliases/<name>/alias.json` and `~/.sliver/ai/extensions/<name>/extension.json`, with
the files each manifest names, are packages the operator puts there for the agent's
`execute_alias` and `execute_extension` tools; Sliver creates the folders and only reads them
([server/assets/ai.go:8-41](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/assets/ai.go#L8-L41),
[server/rpc/aitools/packages.go:16-18](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/packages.go#L16-L18),
[127-133](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/packages.go#L127-L133)).

Only one driver exists, built on `openai-go`, serving the providers `openai`, `openai-compat` and
`openrouter`; a conversation set to `anthropic` or `google` ends in a failure row naming the missing
driver
([server/ai/driver.go:19-37](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/driver.go#L19-L37)).
With a provider that uses OpenAI's Responses API, the agent runs a loop of at most 100 model steps
([server/ai/agentic_loop.go:16](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/agentic_loop.go#L16))
and calls tools; otherwise it makes one plain completion with no tools
([server/rpc/rpc-ai.go:212-223](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-ai.go#L212-L223)).
Its tools act on implants and on the server's stores: `list_sessions_and_beacons`, `fs_ls`,
`fs_cat`, `fs_pwd`
([server/rpc/aitools/executor.go:172-210](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/executor.go#L172-L210)),
`fs_mv`, `fs_cp`, `fs_rm`, `fs_mkdir`, `fs_cd`, `fs_head`, `fs_tail`, `fs_chmod`, `fs_chown`,
`fs_chtimes`, `fs_mount`
([filesystem_tools.go:114-248](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/filesystem_tools.go#L114-L248)),
`exec_command`, `ifconfig`, `netstat`, `ps`, `env`, `getpid`, `getuid`, `info`, `ping`,
`screenshot`
([system_tools.go:181-294](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/system_tools.go#L181-L294)),
`loot_list`, `loot_read`, `loot_add`, `loot_delete`, `credentials_list`, `credentials_read`,
`credentials_add`, `credentials_delete`
([store_tools.go:137-227](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/store_tools.go#L137-L227)),
`search_aliases`, `search_extensions`, `execute_alias`, `execute_extension`
([package_tools.go:207-258](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/package_tools.go#L207-L258)),
and `hex_encode`, `hex_decode`, `gzip_encode`, `gzip_decode`
([encoding_tools.go:107-144](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/encoding_tools.go#L107-L144)).
With the `openai` provider, the provider's own web search tool is added
([server/ai/openai_driver.go:119-140](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/openai_driver.go#L119-L140)).
The tools call the server's handlers directly, not over gRPC
([server/rpc/aitools/executor.go:24-53](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/aitools/executor.go#L24-L53),
[server/rpc/rpc-ai.go:214-220](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-ai.go#L214-L220)),
so, by inference from that call path, they skip the gRPC middleware that writes `audit.json`.

The conversations live in `sliver.db` (or in the PostgreSQL or MySQL database `database.yaml`
names), in tables the server creates first on every start
([server/db/sql.go:53-56](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/sql.go#L53-L56),
[111-116](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/sql.go#L111-L116)).
The names `ai_conversations` and `ai_conversation_messages` follow from GORM's default naming
(snake case, plural) applied to the model names
([vendor/gorm.io/gorm/schema/naming.go:44-49](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/gorm.io/gorm/schema/naming.go#L44-L49),
[131-180](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/gorm.io/gorm/schema/naming.go#L131-L180));
they are derived from the code, not read from a database.

`ai_conversations`, one row per conversation
([server/db/models/ai.go:29-51](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/ai.go#L29-L51);
enum values from
[protobuf/clientpb/client.proto:2185-2206](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/protobuf/clientpb/client.proto#L2185-L2206)):

| Column | Holds |
| --- | --- |
| `id` | UUID, primary key |
| `created_at`, `updated_at` | time; `updated_at` is also bumped by every message save |
| `operator_name` | common name of the operator's client certificate, or empty |
| `provider`, `model`, `thinking_level` | provider (`openai`, `openai-compat`, `openrouter`, `anthropic`, `google`), model, reasoning setting |
| `title` | `New conversation` or the prompt's first non-empty line cut to 48 characters |
| `summary`, `system_prompt` | text |
| `active_turn_id`, `turn_state` | UUID of the running turn; `0` idle, `1` in progress, `2` failed |
| `target_session_id`, `target_beacon_id` | the Sliver session or beacon the conversation is about |
| `context_input_tokens`, `context_output_tokens`, `context_total_tokens`, `context_window_tokens`, `context_window_tokens_estimated` | token usage of the last turn |

`ai_conversation_messages`, joined to the conversation by `conversation_id`
([server/db/models/ai.go:138-162](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/ai.go#L138-L162)):

| Column | Holds |
| --- | --- |
| `id`, `conversation_id` | UUIDs |
| `created_at`, `updated_at` | time; on a tool call, start and finish |
| `operator_name`, `provider`, `model` | as on the conversation |
| `sequence` | 1, 2, ... within the conversation |
| `role` | `user`, `assistant`, `system` |
| `content` | prompt, reply or reasoning text |
| `provider_message_id`, `finish_reason` | provider's response id and status, on the final reply |
| `kind` | `0` chat, `1` reasoning, `2` tool call |
| `visibility` | `0` sent to the model, `1` shown only |
| `state` | `0` completed, `1` in progress, `2` failed |
| `turn_id`, `item_id`, `tool_call_id` | turn UUID, provider item id, provider call id |
| `tool_name`, `tool_arguments`, `tool_result`, `error_text` | the tool, its JSON arguments, its JSON result, the error |
| `include_in_context` | `0`, `1`, or null on `user` rows |

How a turn is written
([server/rpc/rpc-ai.go:158-272](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-ai.go#L158-L272),
[server/ai/agentic_loop.go:164-234](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/agentic_loop.go#L164-L234)):
saving a new `user` row starts the turn in the background; each reasoning item becomes a `kind` 1
row; each tool call is a `kind` 2 row written in state 1 before the tool runs and rewritten in place
with `tool_result` when it ends, found again by `conversation_id` and `item_id`
([server/db/helpers.go:1636-1648](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/helpers.go#L1636-L1648));
assistant text that comes with tool calls is kept with `visibility` 1; the final reply is a new
`assistant` row with `include_in_context` 1. A failure writes a `system` row whose content opens
`AI request failed`
([server/rpc/rpc-ai.go:344-357](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-ai.go#L344-L357)).
A conversation left with `turn_state` 1 and a tool-call row in state 1 is a turn the server never
finished, as after a crash.

Times: the model hooks set `created_at` and `updated_at` from the server clock
([server/db/models/ai.go:53-60](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/ai.go#L53-L60),
[164-171](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/ai.go#L164-L171)),
and the default build's SQLite driver (selected by the `go_sqlite` build tag,
[Makefile:10](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/Makefile#L10))
stores them as text in the layout `2006-01-02 15:04:05.999999999-07:00`, the server's local time
with its offset, to the nanosecond with trailing zeros dropped
([vendor/github.com/glebarez/go-sqlite/sqlite.go:295-296](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/github.com/glebarez/go-sqlite/sqlite.go#L295-L296),
[348-354](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/github.com/glebarez/go-sqlite/sqlite.go#L348-L354)).

Deleting a conversation runs hard `DELETE`s, messages first, then the conversation
([server/db/helpers.go:1573-1594](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/helpers.go#L1573-L1594)).
Sliver sets no `secure_delete` pragma, so freed database pages and the `-wal` file can still hold
the rows. What survives elsewhere: `audit.json` keeps the full request of every
`SaveAIConversationMessage` call from a client, so the operator's prompts survive, and the
`DeleteAIConversation` call itself; the implant tasks the agent ran stay in `beacon_tasks` and the
loot and credential tables.

Each completion sends the conversation to the configured provider, `https://openrouter.ai/api/v1`
for `openrouter` unless a base URL is set
([server/ai/openai_driver.go:15-18](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/openai_driver.go#L15-L18),
[105-117](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/openai_driver.go#L105-L117));
the provider's own retention of that copy was not checked.

### Credentials and secrets

- `~/.sliver-client/configs/*.cfg`: JSON with `operator`, `lhost`, `lport`, `token`,
  `ca_certificate`, `private_key`, `certificate`, and `wg` with `client_private_key`, enough to
  connect to the server as that operator
  ([client/assets/config.go:38-57](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/config.go#L38-L57)).
  The file name holds the operator name and the server address.
- `~/.sliver-client/mcp.yaml`: `token`, 32 hex characters from 16 random bytes
  ([client/mcp/auth.go:125-131](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/mcp/auth.go#L125-L131)).
  `mcp start` also prints the token, so it reaches the console JSON log and its server copy
  ([client/command/mcp/start.go:52-54](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/mcp/start.go#L52-L54)).
- `~/.sliver-client/armories.json`: armory authorization values in plaintext
  ([Private Armories.md:44](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/docs/sliver-docs/pages/docs/md/Private%20Armories.md#L44)).
- `~/.sliver/configs/ai.yaml`: `api_key`, `headers` values, `organization` and `project` under each
  of `anthropic`, `google`, `openai`, `openai_compat` and `openrouter`; the only place the model API
  key is stored
  ([server/configs/ai.go:74-106](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/ai.go#L74-L106)).
- `~/.sliver/configs/database.yaml`: `password` for a PostgreSQL or MySQL database
  ([server/configs/database.go:77-93](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/database.go#L77-L93)).
- `~/.sliver/configs/server.yaml`: `vt_api_key`, `xforce_api_key` and `xforce_api_password` under
  `watch_tower`, and the `cert` and `key` of persistent HTTPS listeners
  ([server/configs/server.go:111-117](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/server.go#L111-L117),
  [153-175](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/server.go#L153-L175)).
- `~/.sliver/sliver.db`: certificate authority private keys, operator token hashes
  ([server/db/models/operator.go:31-39](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/operator.go#L31-L39)),
  WireGuard keys and captured credentials, mixed with the operation record. The AI tables'
  `tool_result` can hold whatever a tool read (captured credentials, loot, file contents,
  environment variables), and `tool_arguments` of `credentials_add` and `exec_command` can hold
  passwords.
- `~/.sliver/certs/*-ca-key.pem`, `~/.sliver/acme/` and `~/.sliver/tsnet/`: private keys and node
  state.

Identity values: operator names in `.cfg` names, `logs/clients/<operator>/` and every AI row's
`operator_name` (the client certificate's common name,
[server/rpc/rpc.go:260-276](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc.go#L260-L276));
target host names, user names and addresses throughout the logs and the database.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Environment variable | `SLIVER_ROOT_DIR` | The whole server tree, `sliver.db`, `configs/`, `logs/`, `ai/` and `go/` included; the value is the folder itself | `~/.sliver` | [server/assets/assets.go:39-55](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/assets/assets.go#L39-L55), [server/log/log.go:33-63](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/log/log.go#L33-L63), [Environment Variables.md:3](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/docs/sliver-docs/pages/docs/md/Environment%20Variables.md#L3) |
| Environment variable | `SLIVER_CLIENT_ROOT_DIR` | The whole client tree, the MCP logs and `mcp.yaml` included; the value is the folder itself | `~/.sliver-client` | [client/assets/assets.go:37-49](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/assets/assets.go#L37-L49), [Private Armories.md:44](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/docs/sliver-docs/pages/docs/md/Private%20Armories.md#L44) |
| Config-file key | `dialect`, `host`, `port`, `database` in `configs/database.yaml` | The server database, to a PostgreSQL or MySQL server; with the default `sqlite3` the file is always `sliver.db` in the server tree | `~/.sliver/sliver.db` | [server/configs/database.go:38-48](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/database.go#L38-L48), [97-102](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/database.go#L97-L102), [server/db/sql.go:42-51](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/sql.go#L42-L51) |
| Command-line flag | `--config` (client root command, read by `console` and `mcp`) | Which operator configuration is read; moves no store | `~/.sliver-client/configs/*.cfg` | [client/cli/cli.go:57](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/cli/cli.go#L57), [client/cli/mcp.go:51](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/cli/mcp.go#L51) |
| Command-line flags | `--config`, `--config-dir` of `sliver-server builder` | The operator configuration a separate build server connects with | `~/.sliver-client/configs/` | [server/cli/builder.go:52-53](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/cli/builder.go#L52-L53), [88-94](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/cli/builder.go#L88-L94) |
| Command-line flag | `--save` of `generate`, `operator` and `new-operator` | Where a built implant or operator configuration is written; without it, the working folder | the working folder | [client/command/generate/generate.go:130-132](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/generate.go#L130-L132), [server/cli/operator.go:82](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/cli/operator.go#L82) |
| Docker volume | `/home/sliver/.sliver` | The server tree inside the container; an anonymous volume unless a bind mount replaces it | `~/.sliver` | [Dockerfile:89-93](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/Dockerfile#L89-L93) |
| Environment variable | `SSLKEYLOGFILE` | Not a store: makes the server append its TLS session keys to the named file, mode `0600` | none | [server/certs/tlskeys.go:30-39](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/tlskeys.go#L30-L39) |

The value in effect is found in the shell startup files and history of the account that ran
`sliver-server` or the client, in a systemd unit's `Environment=` line (the install script's unit
sets none), or in a container's run record. `SLIVER_CLIENT_DIR`, set by the test scripts, is read by
no Go code
([go-tests.sh:137-139](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/go-tests.sh#L137-L139)).
The provider SDK's `OPENAI_API_KEY` and `OPENAI_BASE_URL` do not apply: Sliver builds its clients
without the SDK's environment defaults
([server/ai/openai_driver.go:64-69](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/ai/openai_driver.go#L64-L69),
[vendor/github.com/openai/openai-go/v2/client.go:48-62](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/github.com/openai/openai-go/v2/client.go#L48-L62)).

### Logs and temp files

`~/.sliver/logs/audit.json` is the server's record of every gRPC call from any client, the server's
own console included: one logrus JSON line with `level`, `msg` and `time`, where `msg` is itself a
JSON string with `request` (the full request), `method`, `session`, `beacon`, `remote_ip` and `user`
(the operator certificate's common name)
([server/transport/middleware.go:315-322](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/transport/middleware.go#L315-L322),
[429-462](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/transport/middleware.go#L429-L462)).
`time` is RFC 3339 in the server's local zone, to the second. Each new session or beacon adds a
`warning` line holding its registration
([server/handlers/sessions.go:105-120](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/handlers/sessions.go#L105-L120)).
Rotated copies are `audit-<YYYY-MM-DDTHH-MM-SS.mmm>.json.gz`, the stamp in UTC
([vendor/gopkg.in/natefinch/lumberjack.v2/lumberjack.go:247-259](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/vendor/gopkg.in/natefinch/lumberjack.v2/lumberjack.go#L247-L259)).
`sliver.json` and `sliver.log` carry warnings when an AI completion cannot load, save or finish,
with the conversation id
([server/rpc/rpc-ai.go:178-201](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-ai.go#L178-L201)).

Temporary files on the operator side:

| Host | Name | Holds | Removed |
| --- | --- | --- | --- |
| Client, system temp folder | `<command>_<hostname>_<UTC yyyymmddhhmmss><random>.log` | saved output of `execute` | No ([client/command/exec/execute.go:301-305](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/execute.go#L301-L305)) |
| Client, system temp folder | `<alias>_<hostname><random>.log` | alias output | No ([client/command/alias/load.go:433-434](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/alias/load.go#L433-L434)) |
| Client, system temp folder | `sliver-armory-<random>` | a downloaded armory package | After install ([client/command/armory/install.go:744-770](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/armory/install.go#L744-L770)) |
| Client, system temp folder | process dump and screenshot saves with no save path | the dump or image | No ([client/command/processes/procdump.go:114](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/processes/procdump.go#L114), [client/command/screenshot/screenshot.go:107](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/screenshot/screenshot.go#L107)) |
| Server, system temp folder | `sliver-envelope-<random>` | a large message body from an implant | Yes, when read ([server/c2/envelope_reader.go:27-35](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/c2/envelope_reader.go#L27-L35)) |
| Server, system temp folder | `sliver-*.so`, `sliver-*.dylib` | shellcode build output | Yes ([server/generate/binaries.go:405-410](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/generate/binaries.go#L405-L410)) |
| Server, `~/.sliver/` | `tmp-spoof-metadata-*`, `tmp-external-build-*` | a build being changed; an external builder's upload | Yes, unless the server dies mid-call ([server/rpc/rpc-generate.go:203](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-generate.go#L203), [652](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-generate.go#L652)) |
| Server, `~/.sliver/configs/` | `.<file>.tmp-*` | a configuration being written | Yes; left after a crash ([server/configs/write.go:31-38](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/write.go#L31-L38)) |

Copies that leave the host: every client streams its console log and asciicast to the server's
`logs/clients/`; the client's `update` command queries GitHub releases (set
`SLIVER_NO_UPDATE_CHECK` to any value to turn the check off,
[client/version/updates.go:15](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/version/updates.go#L15));
with VirusTotal or IBM X-Force keys in `server.yaml`, built implants are checked against those
services
([server/watchtower/watchtower.go:65-85](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/watchtower/watchtower.go#L65-L85));
and the AI agent's conversations go to the model provider. No telemetry library is imported outside
`vendor/`.

## Victim host

### Files written

The implant is one file that the operator places by any means; Sliver fixes no folder for it.

- Implant file name: by default a codename of two random words in upper case joined by `_`, such as
  `ADJECTIVE_NOUN`, with the extension of the build format (`.exe`, `.dll`, `.dylib`, `.so`, `.a`,
  `.bin`); changeable with `--name`
  ([server/codenames/codenames.go:91-101](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/codenames/codenames.go#L91-L101),
  [server/rpc/rpc-generate.go:67-68](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-generate.go#L67-L68),
  [client/command/generate/commands.go:326](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L326)).
  Build defaults are Windows, `amd64`, format `exe` and the HTTP C2 profile `default`
  ([client/command/generate/commands.go:324-325](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L324-L325),
  [361](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L361),
  [372](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L372)).
  A DLL build exports `StartW`, `VoidFunc`, `DllInstall`, `DllRegisterServer` and
  `DllUnregisterServer` unless `--exports` changes them
  ([client/command/generate/commands.go:332](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L332)).
- `psexec` (Windows lateral movement to another host): uploads a service build, gzip-compressed for
  transfer, to `\\<host>\C$\windows\temp\<random>.exe` (the `--binpath` default `c:\windows\temp`)
  ([client/command/exec/commands.go:263-268](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L263-L268),
  [client/command/exec/psexec.go:57](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/psexec.go#L57),
  [104-115](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/psexec.go#L104-L115)).
  The name is an optional prefix of up to two letters or digits, a separator (most often none,
  otherwise `.`, `-`, `_`, `--` or `__`), a random run of up to eight letters and digits in lower,
  upper or title case, the same separator, and up to six more letters or digits
  ([client/command/exec/psexec.go:175-208](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/psexec.go#L175-L208)).
  The command removes the service afterwards but has no step that removes the uploaded file, so the
  file stays (read from that function only).
- `backdoor` downloads a file from the victim, patches it and uploads it back over the original
  path, leaving a changed file whose size and hash differ from the vendor's
  ([server/rpc/rpc-backdoor.go:40-133](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/rpc/rpc-backdoor.go#L40-L133)).
- `upload` and `execute -o` write wherever the operator names; there is no default path.
- Debug builds only: an implant built with `--debug` and `--debug-file` appends its log to that
  path, and honors `SSLKEYLOGFILE` by appending TLS keys to it; release builds contain neither
  ([implant/sliver/runner/runner.go:102-111](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/runner/runner.go#L102-L111),
  [implant/sliver/cryptography/tlskeys.go:30-38](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/cryptography/tlskeys.go#L30-L38)).

Temporary files on the victim:

| System | Path and name | Holds | Removed |
| --- | --- | --- | --- |
| Windows | `%TEMP%\<8 letters or digits>.tmp` (Go's `os.TempDir()`) | a registry hive saved for the registry hive-read command | After it is read ([implant/sliver/registry/registry_windows.go:215-222](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/registry/registry_windows.go#L215-L222), [250](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/registry/registry_windows.go#L250), [288](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/registry/registry_windows.go#L288)); left if the read fails or the implant dies first |
| macOS | `/tmp/.<10 random characters>`, mode `0755` | the library `sideload` injects through `DYLD_INSERT_LIBRARIES` | After the child process ends ([implant/sliver/taskrunner/task_darwin.go:107-134](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/taskrunner/task_darwin.go#L107-L134)); left if the implant is killed first |
| Linux | no file: an in-memory file from `memfd_create` with a random 8-character name, used as `LD_PRELOAD=/proc/<pid>/fd/<n>` | the `sideload` library | Memory only ([implant/sliver/taskrunner/task_linux.go:108-134](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/taskrunner/task_linux.go#L108-L134)) |

On Linux and macOS, the `sideload` child also gets an `LD_PARAMS` variable holding its arguments, in
its environment while it runs (same files).

### Persistence

The implant has no persistence code of its own; a search of `implant/sliver/` found none, which is
absence of evidence, not proof. What lands on disk comes from operator commands. The one default is
the `psexec` service: named `Sliver` with description `Sliver implant` unless `--service-name` and
`--service-description` change them (the client warns when either is left at its default), created
with the display name equal to the name, type own-process, start type manual and error control
normal, then started and removed
([client/command/exec/psexec.go:59-65](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/psexec.go#L59-L65),
[153-172](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/psexec.go#L153-L172),
[implant/sliver/service/service_windows.go:39-62](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/service/service_windows.go#L39-L62)).
A `--format service` build passes the name compiled into it to the service dispatcher
([implant/sliver/runner/runner.go:121-122](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/runner/runner.go#L121-L122),
[client/command/generate/commands.go:373](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L373)).
For a service installed as own-process, Microsoft says that name "is ignored, but cannot be NULL"
([SERVICE_TABLE_ENTRYW](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_table_entryw), 2026-12-13).
Go's `svc` package also passes the name to `RegisterServiceCtrlHandlerEx`
([service.go:212](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/vendor/golang.org/x/sys/windows/svc/service.go#L212)),
and that function's page gives no own-process exception: it says only "This is the service name
that the service control program specified in the CreateService function"
([RegisterServiceCtrlHandlerExA](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-registerservicectrlhandlerexa), 2026-12-13).
The older `RegisterServiceCtrlHandler` page says that for an own-process service the function "does
not verify that the specified name is valid"
([RegisterServiceCtrlHandlerA](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-registerservicectrlhandlera), 2026-12-13),
so the installed service probably need not carry the compiled name, but Microsoft does not say so
for the call Sliver makes (inference).
No Run key, scheduled task, WMI subscription (a Windows Management Instrumentation event trigger),
cron job, systemd unit or launchd plist code was found in the implant or the `exec` commands.

### Services, named pipes and processes

Processes the implant starts to inject code into (the "spawn-to" process), all flags in
[client/command/exec/commands.go](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L76):

| Command | Flag | Default | Source |
| --- | --- | --- | --- |
| `execute-assembly` | `--process` | `notepad.exe` | [commands.go:76](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L76) |
| `execute-assembly` | `--arch` | `x84` (as spelled in the source, meaning x86 and x64) | [commands.go:80](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L80) |
| `execute-shellcode` | `--process` | `c:\windows\system32\notepad.exe` | [commands.go:112](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L112) |
| `sideload` | `--process` | `c:\windows\system32\notepad.exe` | [commands.go:146](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L146) |
| `spawndll` | `--process`, `--export` | `c:\windows\system32\notepad.exe`, `ReflectiveLoader` | [commands.go:175-176](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L175-L176) |
| `getsystem` | `--process` | `spoolsv.exe` | [privilege/commands.go:80](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/privilege/commands.go#L80) |
| `msf`, `msf-inject` | `--payload`, `--lport` | `meterpreter_reverse_https`, 4444 | [commands.go:223-225](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L223-L225), [243-245](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/exec/commands.go#L243-L245) |

The `msf` commands inject a Metasploit payload; see [Metasploit](metasploit.md). The server turns a
.NET assembly into shellcode with Donut, a converter that wraps a program so it can run from memory
([server/generate/donut.go:113-135](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/generate/donut.go#L113-L135)).
The implant starts the child with a hidden window, optionally under a spoofed parent process, and
injects with `VirtualAllocEx` and `CreateRemoteThread`
([implant/sliver/taskrunner/task_windows.go:80-123](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/taskrunner/task_windows.go#L80-L123),
[438-469](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/taskrunner/task_windows.go#L438-L469)).
The shape this gives, by inference: a `notepad.exe` or `spoolsv.exe` whose parent is the implant
process, with no command-line arguments unless `--process-arguments` was given.

The `shell` command starts, on Windows,
`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe -NoExit -Command [Console]::OutputEncoding=[Text.UTF8Encoding]::UTF8`,
or `C:\Windows\System32\cmd.exe` when PowerShell is missing
([implant/sliver/shell/shell_windows.go:33-53](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/shell/shell_windows.go#L33-L53));
on Linux, macOS and the BSDs, `/bin/bash`, or `/bin/sh` when bash is missing, under a
pseudo-terminal
([implant/sliver/shell/shell-pty.go:39-40](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/shell/shell-pty.go#L39-L40),
[221-230](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/shell/shell-pty.go#L221-L230)).

Named pipes: there is no default pipe name. A Windows pivot listener listens on `\\.\pipe\` plus the
name the operator gives with `--bind`, whose default is empty; `--allow-all` sets the security
descriptor `D:(A;;0x1f019f;;;WD)`, open to everyone
([implant/sliver/pivots/named-pipe_windows.go:41-53](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/pivots/named-pipe_windows.go#L41-L53),
[client/command/pivots/commands.go:40-41](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/pivots/commands.go#L40-L41)).
`getsystem` injects into a process and uses no pipe.

### Network defaults

Default ports in the build flags: mTLS 8888, HTTP 80, HTTPS 443, DNS 53, WireGuard UDP 53 with
tunnel port 8888 and key-exchange port 1337, TCP pivot 9898; reconnect every 60 seconds, poll
timeout 360 seconds, beacon interval 60 seconds with 30 seconds of jitter
([client/command/generate/generate.go:50-71](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/generate.go#L50-L71),
[client/command/generate/commands.go:466-467](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/client/command/generate/commands.go#L466-L467)).
On the operator side, the multiplayer listener that clients connect to defaults to TCP 31337
([server/configs/server.go:345](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/server.go#L345)).
Each value below is changeable per build, per listener or in the HTTP C2 profile.

- HTTP and HTTPS: with the `default` profile, each build draws 2 to 4 path words and 2 to 4 file
  words from built-in lists of common web names (`js`, `assets`, `static`, `jquery.min`, `bootstrap`
  and the like). A request path is 2 to 4 of those path words, then `<file word>.js` or
  `<file word>.php`, or no file name when the empty extension is picked; there is no fixed URI,
  because the server routes by an encoded nonce carried in a query argument whose name is one
  lowercase letter
  ([server/configs/http-c2.go:141-194](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/http-c2.go#L141-L194),
  [server/configs/http-c2.go:319-497](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/http-c2.go#L319-L497),
  [server/db/models/http-c2.go:428-449](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/http-c2.go#L428-L449),
  [implant/sliver/transports/httpclient/httpclient.go:653-675](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/transports/httpclient/httpclient.go#L653-L675),
  [server/c2/http.go:566-590](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/c2/http.go#L566-L590)).
  The User-Agent is generated per build:
  `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<106 to 108>.0.<1000 to 9998>.<0 to 998> Safari/537.36`,
  with `(X11; Linux x86_64)` for Linux amd64 and `(Macintosh; Intel Mac OS X 10_15_7)` for macOS;
  any other system and architecture gets the Windows form
  ([server/db/models/http-c2.go:379-418](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/models/http-c2.go#L379-L418)).
  Plain HTTP requests add `Upgrade-Insecure-Requests: 1`
  ([implant/sliver/transports/httpclient/httpclient.go:254-256](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/transports/httpclient/httpclient.go#L254-L256)).
  The server answers GET with `Cache-Control: no-store, no-cache, must-revalidate`, sets session
  cookies named from a built-in list of common names such as `JSESSIONID`, `PHPSESSID` and
  `AWSALBCORS`
  ([server/configs/http-c2.go:236-318](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/configs/http-c2.go#L236-L318)),
  and sends a `Server:` header (`Apache/2.4.<n> (Unix)` or `nginx/1.<n>.<n> (Ubuntu)`) only when
  `RandomVersionHeaders` is on, which it is not by default
  ([server/c2/http.go:158-168](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/c2/http.go#L158-L168)).
  The default HTTPS certificate is RSA with a random subject (organization, country, province,
  locality, street and postal code) and the host as common name
  ([server/certs/https.go:32-48](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/https.go#L32-L48),
  [server/certs/subject.go:256-267](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/subject.go#L256-L267)).
- mTLS: TLS 1.3 with certificates on both sides; keys are elliptic-curve, P-521, P-384 or P-256 at
  random; the subject is a common name only; the start date is backdated by up to a year and the
  serial is 128 random bits
  ([server/certs/certs.go:138-162](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/certs.go#L138-L162),
  [187-194](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/certs.go#L187-L194)).
  The implant's client certificate's common name is its codename
  ([server/certs/mtls.go:27-39](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/mtls.go#L27-L39)).
  Inside the encrypted channel the implant first sends the bytes `MUX/1`
  ([implant/sliver/transports/mtls/mtls.go:53-54](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/transports/mtls/mtls.go#L53-L54)).
  The operator certificate authority's common name is `operators`
  ([server/certs/ca.go:44](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/certs/ca.go#L44)).
- WireGuard: the implant talks to the fixed tunnel address `100.64.0.1`, and implants get addresses
  in `100.64.0.0/16` (`100.65.0.0/16` for operators)
  ([implant/sliver/transports/wireguard/wireguard.go:60](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/transports/wireguard/wireguard.go#L60),
  [server/db/wgips.go:13-22](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/db/wgips.go#L13-L22)).
  These addresses live inside the tunnel, not on the wire.
- DNS: queries are `<data labels>.<parent domain>`, such as
  `<labels>.c2.example`, with data in base32 over the alphabet `ab1c2d3e4f5g6h7j8k9m0npqrtuvwxyz`,
  no padding, labels of at most 63 characters; TXT queries by default, AAAA when the C2 address has
  `notxt=true`
  ([implant/sliver/encoders/base32.go:27](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/encoders/base32.go#L27),
  [implant/sliver/transports/dnsclient/dnsclient.go:396-399](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/transports/dnsclient/dnsclient.go#L396-L399),
  [895-913](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/implant/sliver/transports/dnsclient/dnsclient.go#L895-L913)).
  With canaries on (the default; `--no-canaries` turns them off), the server answers names that are
  not C2 with NXDOMAIN
  ([server/c2/dns.go:591-610](https://github.com/BishopFox/sliver/blob/3811cd819c475ef0f76d080721e9c0129b77e78e/server/c2/dns.go#L591-L610)).

### What the operating system records

| Action | Where it is recorded |
| --- | --- |
| `psexec` service create and start | [Service install](../offensive-frameworks.md#service-install) |
| `psexec` upload over the `C$` share | [File creation](../offensive-frameworks.md#file-creation) |
| `notepad.exe` or `spoolsv.exe` started by the implant; `shell` starting PowerShell or `cmd.exe` | [Process creation](../offensive-frameworks.md#process-creation) |
| PowerShell from `shell` | [Script execution](../offensive-frameworks.md#script-execution), only where PowerShell logging is on |
| Named-pipe pivot | [Named pipes](../offensive-frameworks.md#named-pipes) |
| First run of the implant or an uploaded tool | [Execution records](../offensive-frameworks.md#execution-records) |
| `shell` on Linux or macOS | [Shells](../offensive-frameworks.md#shells); a shell started this way writes history only if the shell itself does |
| HTTP C2 requests through a web proxy or redirector | [Web server access logs](../offensive-frameworks.md#web-server-access-logs) |
| DNS C2 queries | [DNS queries](../offensive-frameworks.md#dns-queries) |
| Temp files above | [Temp directories](../offensive-frameworks.md#temp-directories) |

### When the server runs on a compromised host

If an intruder runs `sliver-server` or the client on a host they took over (an inference about use;
the source does not say who runs it), everything under [Operator host](#operator-host) sits in the
running account's home on that host, or where `SLIVER_ROOT_DIR` and `SLIVER_CLIENT_ROOT_DIR` point:
`~/.sliver/` with `sliver.db`, `logs/audit.json`, `builds/`, `loot/` and the large `go/` toolchain,
and `~/.sliver-client/` with `history`, `logs/console/`, `logs/mcp/` and the `.cfg` files. Implants
and operator configurations generated without `--save` land in the folder the command ran from, and
the client's temp files in the system temp folder. A server installed by the project's script runs
as root from `/root/sliver-server` and keeps its tree in `/root/.sliver`.

## Attribution

Framework attribution. The values most specific to Sliver, an assessment rather than a measurement:
the `psexec` service named `Sliver` with description `Sliver implant` when left at its defaults; an
implant file named with two upper-case words joined by `_`; the `MUX/1` bytes at the start of an
mTLS or WireGuard stream (visible only to something that can see inside the TLS); DNS labels drawn
from the custom base32 alphabet; and on the operator host the `~/.sliver` and `~/.sliver-client`
trees, `sliver.db` and `audit.json`. Weaker pointers, shared with many tools and benign sites: a
`notepad.exe` or `spoolsv.exe` child of an unknown process; HTTP paths built from common web words,
ending `.js` or `.php`, with a one-letter query argument; a Chrome-like User-Agent stuck at a Chrome
version near
106. The source says nothing about how often operators change these defaults, and this page makes no
claim about it.

AI-driven operation. On the operator side, the record that an AI issued the actions is:

- for the MCP server, the client's `~/.sliver-client/logs/mcp/*.log`, one line per tool call with
  its target and arguments; an MCP entry naming `sliver-client` in another agent's settings; and the
  calling agent's own transcripts. The server's `audit.json` records the same calls as ordinary gRPC
  calls from the operator's certificate, with nothing that marks them as MCP; matching a log line to
  an audit entry by tool, target and time is the only join, within the two hosts' clock difference;
- for the server's AI agent, the `ai_conversations` and `ai_conversation_messages` rows, which name
  the operator, provider and model and hold every prompt, reasoning summary, tool call, argument and
  result; `ai.yaml` with a provider key shows it was set up. By inference from the call path, the
  agent's own tool calls do not reach `audit.json`, so the conversation tables are their only
  record, and a deleted conversation leaves only the operator's prompts in `audit.json` and the
  tasks in `beacon_tasks`, which carry no operator column.

On the victim host nothing distinguishes an AI-issued task from a person's: MCP and agent calls
become the same implant requests. Timing and order, such as a fast burst of file-system calls with
no pause, may hint at automation; that is an inference, not a marker the source fixes.

## Confidence

- Operator-side paths, file names, relocation variables, `ai.yaml` keys, MCP log lines and the
  victim-side defaults: high, read from the writers at the cited commit and the same at `v1.7.9`.
- AI table names: high but derived from GORM's naming rules; no database file was read.
- Stored time text: high for the default `go_sqlite` build; not determined for a `cgo_sqlite` build
  (`mattn/go-sqlite3`, not traced) or for PostgreSQL and MySQL.
- That the server AI agent's tool calls skip `audit.json`: medium, from the call path in
  `server/rpc/aitools/executor.go` and `server/rpc/rpc-ai.go`, not from a run.
- That a server-console `mcp start` logs under the server account's `.sliver-client`: medium, from
  the import in `client/mcp/log.go`; the server binary's start-up was not traced.
- The schemas of the non-AI tables of `sliver.db` and the per-tool result shapes in `tool_result`
  (defined in `server/rpc/aitools/`): not tabled.
- Where the install script writes its systemd unit and the operator configurations it makes: not
  determined; the script is served from the project's site and is not in the repository.
- Files the armory and BOF extension loaders write on a victim (`implant/sliver/extension/` not
  read), the `backdoor` patch content, and make-token and runas defaults: not determined.
- When the AI tables and the MCP log first shipped: not determined; only `v1.7.9` was compared.
- The model provider's retention of conversations: not checked.
