# Cobalt Strike

Cobalt Strike is a commercial, closed-source command-and-control (C2) framework sold by Fortra: a
server (the team server) that operators connect to with a desktop client, and an implant (Beacon)
that runs on compromised Windows hosts. Its source is not public, so this page rests on Fortra's
user guide. It has an AI surface: Fortra publishes an open-source Model Context Protocol (MCP)
server, a program that lets an AI agent such as Claude Code or Codex CLI call the team server's
REST API (an HTTP interface that takes the same commands an operator types). The MCP server's
source is read here.

## Source and evidence

No real install. Cobalt Strike itself rests on Fortra's documentation: the user guide's HTML pages
and its PDF, fetched 2026-12-13. Every HTML page opened carries the footer
"4.13 | 202609280255 | September 2026". The PDF is the
[Cobalt Strike user guide PDF](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/cobalt_cobalt-strike_userguide.pdf) (fetched 2026-12-13; 12,488,458 bytes, sha256
`fb74db49b2c00cd35fbd4b0fc18c76556b1937bef3ee8efc4c2b95526f708b33`), read as text with
`pdftotext -layout`; it is cited by section name where the HTML page holding the same sentence was
not opened or refused the fetch (the Aggressor Script hooks page answered HTTP 403). Where a
sentence is on both, the HTML page is cited. No build, Beacon, sample or Malleable C2 profile was
downloaded.

Fortra's MCP server is source at a commit:
[Cobalt-Strike/cobaltstrike-mcp-server](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server)
at [`267a9ca`](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/commit/267a9cad5af0219764a0761d690aca47d51785b6),
whose [README](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L1-L3) calls it "Version 0.2 of the official Cobalt Strike MCP".
It reaches the REST API through the client library it pins in
[pyproject.toml](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/pyproject.toml#L12),
[outflanknl/cs-sdk-python](https://github.com/outflanknl/cs-sdk-python) at
[`19b755b`](https://github.com/outflanknl/cs-sdk-python/commit/19b755bca18db6a157955fd4fd7d17a3243ef2b4),
also read as source. Neither repository holds an agent instruction file (`CLAUDE.md`,
`AGENTS.md`, `.claude/` or `.mcp.json`). The team server's settings file is documented in Fortra's
[Cobalt-Strike/teamserver-prop](https://github.com/Cobalt-Strike/teamserver-prop) repository at
[`c5e7ad9`](https://github.com/Cobalt-Strike/teamserver-prop/commit/c5e7ad9fa303eda19d462d9cdff47b5d65084a22),
a vendor documentation repository and not product source.

Third-party detection write-ups describe further default values (a post-exploitation pipe name
pattern, the URIs of the built-in HTTP profile). None was opened, and this page states no value
from them: they are leads, not confirmed from the vendor.

## Operator host

### Server and client state

The team server runs on Linux only: [Starting a Cobalt Strike Team Server](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/welcome_starting-cs-team-server.htm)
(fetched 2026-12-13) says "The Cobalt Strike Team Server must run on a supported Linux system" and
that it "is located in the "server" folder" of the install. Its state is kept relative to the
folder it was started from, not under a home:

| Path (relative to the team server's start folder) | What it holds | Source |
| --- | --- | --- |
| `data/` | The data model: "Cobalt Strike's data model keeps all of its state and state metadata in the data/ folder. This folder exists in the folder you ran the Cobalt Strike Team Server from." File names and format inside: not documented | [Maintenance](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/data-mgmnt_maintenance.htm) (fetched 2026-12-13) |
| `logs/<YYMMDD>/` | One folder per day: "In the logs/ folder you'll see folders with a YYMMDD format." | [Everything Logs](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/blog_let-the-logs-out.htm) (fetched 2026-12-13) |
| `logs/<YYMMDD>/<target>/beacon_<session ID>.log` | The transcript of one Beacon session (see [Logs and temp files](#logs-and-temp-files)) | Everything Logs |
| `logs/<YYMMDD>/events.log` | The team server's event log, "essentially an operator chat and a central place to push notices to members of your team" | Everything Logs |
| `logs/<YYMMDD>/<target>/keystrokes/keystrokes_<Session ID>.txt` | Keystrokes captured by Beacon | Everything Logs |
| `logs/<YYMMDD>/<target>/screenshots/screen_HHMMSS_SessionID.jpg` | Screenshots taken by Beacon; "The HHMMSS represents the time the screenshot was reported by your Beacon" | Everything Logs |
| `logs/<YYMMDD>/screenshots/<operator name>/HHMMSS_<screenshot title>.png` | Screenshots of the client window that the client pushes to the team server | Everything Logs |
| `logs/<YYMMDD>/phishes/campaign_<unique ID>.log` | One file per phishing campaign: recipients, times, and whether the mail server accepted each message | Everything Logs |
| `logs/<YYMMDD>/weblog.log` | Hits on Cobalt Strike's web server; "This file follows Apache's logging conventions." | Everything Logs |
| `logs/<YYMMDD>/webkeystrokes.log` | Keystrokes logged by the website clone tool | Everything Logs |
| `logs/<YYMMDD>/downloads.log`, `logs/<YYMMDD>/<target-ip>/screenshots.log`, and `weblog_<port>.log` | Named only in the comment that lists the log files the timestamp settings affect, which also spells the web log `weblog_[port].log` and the keystroke file `keystrokes_[bid].[desktop-id].txt` | [TeamServer.prop](https://github.com/Cobalt-Strike/teamserver-prop/blob/c5e7ad9fa303eda19d462d9cdff47b5d65084a22/TeamServer.prop#L80-L89) |
| downloads, screenshots and uploads folders | Files downloaded from targets ("Downloaded files are stored on the Team Server"); the clear script below tries to delete "downloads, screenshots or uploads folders". Their parent folder and file names: not documented | [Upload and Download Files](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/post-exploitation_upload-download-files.htm) (fetched 2026-12-13); Maintenance |

The guide's Everything Logs page is an older blog post kept in the 4.13 guide (its example folder
is `logs/160629/`), and it names the web log `weblog.log`; Fortra's `TeamServer.prop` names
`weblog_[port].log`. Which build changed the name is not determined, so an investigator should
expect either.

Clearing: the Maintenance page says to stop the team server and delete `data/`, which "Cobalt
Strike will recreate ... when you start the Team Server next", or to run the `clearteamserverdata`
script, which tries to delete the downloads, screenshots and uploads folders. Whether either
removes `logs/` is not stated, so not determined.

Install folders hold the licence files: "The authorization files are cobaltstrike.auth.client for
the client and cobaltstrike.auth.server for the Team Server. The update program always locates
these files into the client and server folder respectively." (PDF, "Installation and Updates").

The REST API server lives in the install too. [Starting the REST API Server](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/welcome_starting-rest-server.htm)
(fetched 2026-12-13) runs it from `cobaltstrike/server/rest-server` and lists the folders it
creates under `rest-server/restapi/`: `cna_scripts.config` (the Aggressor scripts it loads),
`artifacts/generated` ("reserved for payloads generated by the Cobalt Strike REST API service"),
`artifacts/assemblies`, `artifacts/sleepmasks` and `artifacts/udrls`. It "requires the Team Server
to be started with the --experimental-db flag", which "Enables the task tracking feature required
for the Cobalt Strike REST API server" (Starting a Cobalt Strike Team Server). Where that task
store is kept is not documented.

The client runs on Windows, macOS and Linux from the install's `cobaltstrike/client` folder.
[Starting a Cobalt Strike Client](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/welcome_starting-cs-client.htm) (fetched 2026-12-13) says
"Cobalt Strike keeps track of the Team Servers you connect to and remembers your information" and
"Cobalt Strike will also remember this SHA256 hash for future connections", managed under
Cobalt Strike -> Preferences -> Fingerprints, but names no file. The PDF ("Malleable Profile
Override Dialog") says "Saved .mpo files are stored in an application-specific folder under the
operating system user's data folder", without a path. So the client keeps per-user files whose
paths Fortra does not document on any platform; the `~/.cobaltstrike.prop` path given in some
write-ups rests on no Fortra page and is not confirmed. Report exports (Reporting -> Export
Report, MS Word or PDF) and Reporting -> Export Data (TSV and XML) go wherever the operator picks
in the dialog; Sync Files, from View -> Downloads, copies downloads "to a folder of your choosing
on your system" (Upload and Download Files).

### AI and MCP surfaces

Fortra's MCP server is an HTTP service that "Must run on the team server host", needs "Cobalt
Strike 4.13+" and is "Optimized for Codex CLI and Claude Code"
([README.md](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L24-L30)). It listens only on `127.0.0.1`, port `50051`, path `/mcp`
([config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L46-L48)), and logs in to the REST API at
`https://localhost:50443` as the user `mcp` by default
([config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L41-L42)).

What it keeps on disk:

| Item | Default | Source |
| --- | --- | --- |
| Settings file | `config.yml` in the working folder, read only if it is there; `--config` or `CS_MCP_CONFIG` names another, which must end `.yml` or `.yaml` | [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L386-L412) |
| Artifacts folder | `../server/rest-server/restapi/artifacts`, made absolute against the working folder when read; `cs_upload_artifact` stores files there under their final names | [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L45), [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L234-L240) |
| Partial uploads | `.<16 hex digits>.part` in the artifacts folder while a file is written, then renamed; removed on error | [artifact_upload.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/artifact_upload.py#L150-L157) |
| One-time links | A temporary folder `cs-mcp-transfer-<random>` for downloads and screenshots served by link (see [Logs and temp files](#logs-and-temp-files)) | [file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L82-L84) |

It keeps no transcript, approval record or log file of its own: `src/` opens no log file, and the
web server starts with `log_config=None`
([server.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/server.py#L1240-L1244)); a search of `src/` for `expanduser`,
`Path.home`, `telemetry`, `sentry` and `posthog` finds no home path and no telemetry call (the
`expanduser` hits are on paths the operator supplies). The conversation that chose each command,
and the MCP server entry itself, live in the AI client: the README registers it with
`codex mcp add cobaltstrike --url http://teamserver:50051/mcp` and
`claude mcp add --transport http cobaltstrike http://teamserver:50051/mcp`
([README.md](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L70-L86)), so the evidence is in that client's own store, described
in [Claude Code](../claude-code.md) and [Codex CLI](../codex-cli.md). The README also recommends
the third-party SpecterOps `c2-cobaltstrike` plugin ([README.md](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L88-L104)), which
was not read.

Its tools are `cs_list_beacons`, `cs_list_commands`, `cs_execute_command`,
`cs_list_command_executions`, `cs_read_command_output`, `cs_list_artifacts`,
`cs_upload_artifact`, `cs_list_credentials`, `cs_add_credential`, `cs_list_downloads`,
`cs_fetch_download`, `cs_list_screenshots`, `cs_fetch_screenshot` and `cs_get_team_server`
([README.md](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L7-L22), defined in
[server.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/server.py#L730-L1197)). Only `cs_execute_command` acts on a
Beacon (`"impact": "execute_on_beacon"`, [server.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/server.py#L391));
`cs_add_credential` and `cs_upload_artifact` write to the team server.

How a command travels: the server logs in with `POST /api/auth/login`
([client.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/client.py#L191-L199),
[security_api.py](https://github.com/outflanknl/cs-sdk-python/blob/19b755bca18db6a157955fd4fd7d17a3243ef2b4/src/cs_sdk_python/api_client/api/security_api.py#L257)) and sends each
command as `POST /api/v1/beacons/{bid}/consoleCommand` with a body of `command` and one
`arguments` string ([client.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/client.py#L327-L334),
[console_command_api.py](https://github.com/outflanknl/cs-sdk-python/blob/19b755bca18db6a157955fd4fd7d17a3243ef2b4/src/cs_sdk_python/api_client/api/console_command_api.py#L279)),
the same console command an operator would type. The model chooses the command and arguments;
the server only joins the argument list into one string, adding quotes for command layouts it
knows ([command_lifecycle.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/command_lifecycle.py#L699-L711)), and
refuses a fixed list of console commands (`!`, `clear`, `file_browser`, `process_browser`,
`help`, `history`, `variables`, `windows_error_code`, `downloads`, `data-store`,
`kerberos_ccache_use`; [command_lifecycle.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/command_lifecycle.py#L46-L60)).
Every request carries the User-Agent `cobaltstrike-mcp-server/<version>`
([client.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/client.py#L146)), in place of the library's own
`OpenAPI-Generator/0.1.0/python` ([api_client.py](https://github.com/outflanknl/cs-sdk-python/blob/19b755bca18db6a157955fd4fd7d17a3243ef2b4/src/cs_sdk_python/api_client/api_client.py#L89)).

Approval: the command policy defaults to `ask` for every command
([command_policy.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/command_policy.py#L35),
[config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L161)), and an `ask` command waits for the person
at the AI client to accept a prompt ([approval.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/approval.py#L109-L139)).
The shipped example settings allow the groups `housekeeping`, `native`, `bof` and `userdefined`
and the command `screenshot` without asking, ask for `execute-assembly`, and deny the group
`postexdll` and the commands `exit` and `shell`
([config.example.yml](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/config.example.yml#L15-L28)). Which commands ran without a person's
click therefore depends on the `config.yml` in force, and nothing records the answer to a prompt
on the team server host.

The user guide itself documents no MCP or AI operator feature. It mentions AI in these places: a
note that the C Script headers repository includes "a skills.md file and a quick demo that can
help AI tools generate C Script examples" (PDF, "Aggressor Script"), and a blog page,
[AI-augmented post-exploitation](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/blog_ai_post_exploration.htm) (fetched 2026-12-13), which
presents "two proof-of-concept implementations for AI-augmented post-exploitation capabilities"
using Windows machine-learning APIs on the target. That is code run on a compromised host, not an
AI operator, and only its opening was read.

### Credentials and secrets

- **Team server password**: the second mandatory argument of
  `./teamserver <ip_address> <password> [<malleableC2profile> <kill_date> --experimental-db]`
  (Starting a Cobalt Strike Team Server), so it is in the process's arguments while it runs and in
  the shell history or service unit that started it. No file holding it is documented.
- **REST API server password**:
  `./csrestapi --pass <password> [--user <username>] [--host <host>] [--port <port>]`, "The shared
  password for the Team Server", with user default `csrestapi` (Starting the REST API Server); same
  places.
- **Saved client profiles**: the client remembers the team servers it connects to (Alias, Host,
  Port, User and Password in the Connect dialog). The PDF ("Team Server access security") says
  "Treat saved connection profiles and client configuration files as sensitive" and to "remove
  stored credentials when they are no longer needed". Where they are stored: not documented.
- **Malleable C2 profile and keystore**: the profile is passed by path, and an HTTPS keystore it
  names must be a "Keystore file in the same folder as your Malleable C2 profile" (PDF, Malleable
  C2 "HTTPS certificates"), with its password in the profile; the folder is the operator's choice.
- **MCP server password**: read from `CS_MCP_PASSWORD` or the file at `password_path`, default
  `/run/secrets/cs_password` ([config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L44),
  [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L415-L430)). A password in the YAML file is
  refused ([config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L337-L342)), so it sits in that secrets
  file, in a service unit or shell profile, or in the environment block of whatever starts the
  server. The REST token it obtains lasts 86,400,000 ms (one day) by default
  ([config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L39)) and is held in memory.
- **Identity values**: the connecting user's "nickname on the Team Server" (Starting a Cobalt
  Strike Client) names the `screenshots/<operator name>` folder and appears as the operator in
  Beacon log input entries; each target's address names a `<target>` folder under `logs/`.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Start folder | the folder `./teamserver` is run from | `data/` and `logs/`, both created in the start folder; a service unit's `WorkingDirectory=` or the shell history shows it | none (not under a home) | Maintenance; [Logging](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/reports-logs_logs.htm) (fetched 2026-12-13): "These logs are located in the logs/ folder in the same directory where you started your Team Server." |
| Settings file | `TeamServer.prop` in "the Cobalt Strike installation directory" | No store: it holds `logfile.*`, `limits.*` and `payloadstore.*` settings and no path setting, but `logfile.timezone` changes the date in each `logs/<date>/` folder name | none | Starting a Cobalt Strike Team Server; [Logging](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/reports-logs_logs.htm); [TeamServer.prop](https://github.com/Cobalt-Strike/teamserver-prop/blob/c5e7ad9fa303eda19d462d9cdff47b5d65084a22/TeamServer.prop#L80-L89), [TeamServer.prop:103-118](https://github.com/Cobalt-Strike/teamserver-prop/blob/c5e7ad9fa303eda19d462d9cdff47b5d65084a22/TeamServer.prop#L103-L118) |
| Client settings | not documented | The client's saved profiles, fingerprints and `.mpo` files; no variable or flag is documented | not determined | Starting a Cobalt Strike Client; PDF "Malleable Profile Override Dialog" |
| MCP flag and variable | `--config`, `CS_MCP_CONFIG` | The MCP server's settings file | `config.yml` in the working folder | [`__main__.py`](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/__main__.py#L16-L18), [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L400-L412) |
| MCP variable | `CS_MCP_ARTIFACTS_DIRECTORY` (key `artifacts.directory`) | The artifacts folder | `../server/rest-server/restapi/artifacts` against the working folder | [README.md](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L44-L61), [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L269) |
| MCP variable | `CS_MCP_PASSWORD_PATH` (key `cobalt_strike.password_path`) | The file read for the REST password | `/run/secrets/cs_password` | [README.md](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L44-L61) |
| Temporary folder | the system temporary folder Python's `tempfile` picks | The `cs-mcp-transfer-*` folder | the system temporary folder | [file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L82) |

The other `CS_MCP_*` variables in the [README](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/README.md#L44-L61) change the login, limits
and command policy, and `--port`, `--mcp-path`, `CS_MCP_PORT` and `CS_MCP_PATH` change the
listener ([`__main__.py`](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/__main__.py#L19-L22),
[app.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/app.py#L26-L30)); none moves a store. The MCP repository ships no Docker or Compose file;
whether Fortra ships one elsewhere was not checked.

### Logs and temp files

Beacon logs "capture everything that occurred during a Beacon session. Each item in the log
includes a date and timestamp, an entry type, and the information Cobalt Strike knows about the
item", and "Beacon's logs surround the entry type with square brackets" (Everything Logs). The
entry types it names are `metadata` (who the session ran as, its process, computer name and IP
address), `input` ("the command, its arguments, and the operator that issued the command"),
`task` (how Cobalt Strike interpreted the command), `checkin` (when Beacon called home for queued
tasks), `output`, and `indicator` (for example the MD5 hash of an uploaded file). The exact line
layout is not documented.

Time basis: `logfile.timezone` "controls the timezone of timestamps used in logging" and "how the
date is determined for the file system path used for daily log files"; "The default is UTC", and
`*default` takes the system's zone. The timestamp pattern defaults to "MM/dd HH:mm:ss zzz",
seconds with no year (Logging). Both can be changed in `TeamServer.prop`, which the logs do not
record, so the file in force must be read beside them. The time in screenshot file names is the
time "the screenshot was reported by your Beacon" (Everything Logs); its zone is not stated.

Temp files, all from the MCP server; Fortra documents none for the team server or client:

- `cs-mcp-transfer-<random>` in the system temporary folder
  ([file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L82)), holding files named by 32 hex
  digits ([file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L91)), created with mode
  `0600` ([file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L233)) and deleted after one
  fetch or on failure ([file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L124-L125),
  [file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L268)). The folder is removed when
  the process releases it ([file_transfer.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/file_transfer.py#L84)), so a
  killed server leaves it and its files behind.
- The `.part` files described under [AI and MCP surfaces](#ai-and-mcp-surfaces).

## Victim host

Beacon is a Windows payload. The guide documents no Linux or macOS implant: "Cobalt Strike
controls UNIX targets with a built-in SSH client. This SSH client receives tasks from and routes
its output through a parent Beacon." (PDF, "SSH Sessions"). A Linux or macOS target therefore sees
an SSH login from a host where Beacon runs, and the commands run in that session.

### Files written

- **Service executable for lateral movement and elevation**: `elevate svc-exe`, `jump psexec`,
  `jump psexec64`, `jump psexec_psh` and `remote-exec psexec` create a service, and "Each of these
  commands (excepting jump psexec_psh and remote-exec psexec) generate a service EXE and upload it
  to the target." The built-in one "spawns rundll32.exe \[with no arguments\], injects a payload
  into it, and exits. This is done to allow immediate cleanup of the executable."
  ([Beacon Command Behavior and OPSEC Considerations](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/appendix-a_beacon-opsec-considerations.htm),
  fetched 2026-12-13). Its default file name and the share it is copied to are not documented; the
  Artifact Kit changes the executable.
- **Other payload files**: the executables and DLLs an operator generates take names the operator
  chooses; no default file name is documented.
- **Temp files**: the guide documents one case: "Covert VPN will remove its temporary files on
  reboot and it automatically undoes any system changes right away." (PDF, "Covert VPN", under
  "Manage Interfaces"). It gives no names or folder for those files. Whether Beacon itself writes
  any is not determined.

### Persistence

The guide documents no built-in persistence command, so it gives no default Run key, scheduled
task, service or WMI subscription. Its one example is an Aggressor script named `persist` that
uploads `evil.exe` and runs `sc create evil binpath= "c:\\windows\\system32\\evil.exe"` (PDF,
"Aggressor Script", `btimestomp`): an example for operators to adapt, not a default.

### Services, named pipes and processes

| Artifact | Default the guide states | Set by | Source |
| --- | --- | --- | --- |
| Process for post-exploitation jobs (the "spawn-to" or sacrificial process Beacon starts and injects into) | "The default is rundll32.exe (you probably don't want that)." | `spawnto` command; Malleable C2 `post-ex` block `spawnto_x86`, `spawnto_x64` | Beacon Command Behavior and OPSEC Considerations |
| Session spawn | "By default, the spawn command will spawn a session in rundll32.exe. An alert administrator may find it strange that rundll32.exe is periodically making connections to the internet." | `spawnto` | PDF, "Alternate Parent Processes" |
| Jobs that use that process | `covertvpn`, `execute-assembly` and `powerpick` always; `chromedump`, `dcsync`, `desktop`, `hashdump`, `keylogger`, `logonpasswords`, `mimikatz`, `net`, `portscan`, `printscreen`, `pth`, `screenshot`, `screenwatch`, `ssh` and `ssh-key` unless given a target process | `ppid` sets the parent process | Beacon Command Behavior and OPSEC Considerations |
| Service name for the service commands above | "a service name that consists of random letters and numbers by default" | Aggressor `PSEXEC_SERVICE` hook | Beacon Command Behavior and OPSEC Considerations |
| PowerShell | `jump winrm`, `jump winrm64` and `powershell` with an imported script start `powershell.exe` and fetch large scripts from "a self-contained web server within your Beacon session" | `POWERSHELL_COMMAND`, `POWERSHELL_DOWNLOAD_CRADLE` hooks | Beacon Command Behavior and OPSEC Considerations |
| `cmd.exe` | `shell` runs through it, and `pth` "relies on cmd.exe to pass a token to Beacon via a named pipe" | `run` avoids it | Beacon Command Behavior and OPSEC Considerations |
| SMB Beacon pipe | `msagent_##`, "Each # is replaced with a random hex value" | profile `pipename`; the SMB listener's "Pipename (C2)" field | [Profile Language](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2_profile-language.htm) (fetched 2026-12-13); [Beacon SMB](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/listener-infrastructure_beacon-smb.htm) (fetched 2026-12-13) |
| SMB stager pipe | `status_##` | `pipename_stager` | Profile Language |
| SSH session pipe | `postex_ssh_####` | `ssh_pipename` | Profile Language |
| Post-exploitation output pipes | No default stated; the setting takes a list, and "Each # in the pipename is replaced with a valid hex character" | `post-ex` block `pipename` | [Controlling Post Exploitation](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2-extend_controll-post-exploitation.htm) (fetched 2026-12-13) |
| In-memory loader traits | `stage` block defaults `sleep_mask true`, `stomppe true`, `userwx false`, `obfuscate false`, `syscall_method None` | `stage` block | [PE and Memory Indicators](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2-extend_pe-memory-indicators.htm) (fetched 2026-12-13) |

### Network defaults

| Value | Default | Set by | Source |
| --- | --- | --- | --- |
| HTTP User-Agent | "Internet Explorer (Random)" | `useragent` | Profile Language |
| HTTP URIs | `uri` is a "\[required option\]" with no default; `uri_x86` and `uri_x64` (staging) state none | profile | Profile Language |
| Sleep and jitter | `sleeptime` 60000 ms, `jitter` 0 | `sleeptime`, `jitter`, `sleep` | Profile Language |
| Staging | `host_stage true`; "With staging on, anyone can connect to your server, request a payload, and analyze its contents" | `host_stage` | Profile Language; [Payload Staging](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/listener-infrastructure_payload-staging.htm) (fetched 2026-12-13) |
| HTTP library | `wininet`, "the only type of beacon prior to version 4.9" | `http-beacon` block `library` | [HTTP Beacons](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2_http-beacons.htm) (fetched 2026-12-13) |
| C2 web server | "By default, requests from user agents that start with curl, lynx, or wget are all blocked" with a 404 | `block_useragents`, `allow_useragents` | [HTTP Server Config](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2_http-server-config.htm) (fetched 2026-12-13) |
| DNS Beacon | subhost prefixes `cdn.` (A), `www6.` (AAAA), `api.` (TXT), `www.` (metadata), `post.` (output); stager subhost `.stage.123456.`; `dns_idle` `0.0.0.0`; `dns_max_txt` 252; `maxdns` 255; `dns_ttl` 1; `ns_response` `drop` | `dns-beacon` options | [DNS Beacons](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2_dns-beacons.htm) (fetched 2026-12-13) |
| SSH client banner | `Cobalt Strike 4.2` | `ssh_banner` | Profile Language |
| TCP Beacon port | `4444` | `tcp_port` | Profile Language |
| HTTPS certificate | Settable fields C, CN, L, O, OU, ST and `validity`; the guide's values (CN `beacon.cobaltstrike.com`, O `Fortra, LLC`) are in an Example column. The default certificate's subject: not determined | `https-certificate` block or a keystore | [Self-signed SSL Certificates](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2_self-signed-ssl-certificates.htm) (fetched 2026-12-13) |
| Operator ports | team server `50050` for clients; REST API `50443`, user `csrestapi`; MCP server `127.0.0.1:50051` | command line; MCP settings | Starting a Cobalt Strike Client; Starting the REST API Server; [config.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/config.py#L46-L48) |

### What the operating system records

- The service commands ("These commands use Win32 APIs to create and manipulate services") leave
  a service install: [Service install](../offensive-frameworks.md#service-install).
- The service executable starting `rundll32.exe` with no arguments, spawn-to processes,
  `powershell.exe` and `cmd.exe`: [Process creation](../offensive-frameworks.md#process-creation).
- PowerShell content: [Script execution](../offensive-frameworks.md#script-execution).
- The pipes above: [Named pipes](../offensive-frameworks.md#named-pipes).
- The uploaded service executable: [File creation](../offensive-frameworks.md#file-creation) and
  [Execution records](../offensive-frameworks.md#execution-records).
- DNS Beacon labels: [DNS queries](../offensive-frameworks.md#dns-queries).
- HTTP Beacon requests through a proxy or web server:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs).
- SSH sessions to a Linux or macOS target:
  [Authentication logs](../offensive-frameworks.md#authentication-logs). Whether the target's SSH
  server records the client banner depends on its own logging settings.

### When the server runs on a compromised host

The team server leaves `data/` and `logs/` in its start folder, the install's `server/` folder
with `cobaltstrike.auth.server`, `TeamServer.prop` if the operator added one, and the REST API
server's `rest-server/restapi/` tree, all listed under
[Server and client state](#server-and-client-state). Its password is in the shell history or
service unit that started it. If the MCP server ran there too, its `config.yml`, the artifacts
folder, any `.part` files, a leftover `cs-mcp-transfer-*` folder, and the password file at
`/run/secrets/cs_password` or wherever `password_path` points may remain. Logs and `data/` sit
wherever the team server was started, so a search for `logs/` folders holding `YYMMDD` subfolders
with `beacon_*.log` and `events.log` beside a `data/` folder finds them on any path.

## Attribution

Framework attribution:

| Artifact | Side | How distinctive | How often changed |
| --- | --- | --- | --- |
| `logs/<YYMMDD>/` with `beacon_<id>.log` and `events.log`, beside `data/`, `TeamServer.prop` and `cobaltstrike.auth.server` | operator | High: names specific to the product | Not settable apart from the date zone |
| Pipes `msagent_##`, `status_##`, `postex_ssh_####` | victim | High while the default is kept | Each is a documented setting; how often operators keep the default is not known |
| `rundll32.exe` with no arguments as a spawned, injected or network-connecting process | victim | Moderate: other tools use `rundll32.exe` too | The guide itself tells operators to change it, so (inference) the default is often replaced |
| A service with a random name whose executable starts `rundll32.exe` and exits | victim | Moderate | `PSEXEC_SERVICE` hook; frequency not known |
| DNS labels `cdn.`, `www6.`, `api.`, `www.`, `post.` and `.stage.123456.` together | network | High together | Settable per profile |
| SSH banner `Cobalt Strike 4.2` | network | High, only on SSH sessions | Settable |
| TCP port `4444` | network | Low: common to many tools | Settable |
| Customer ID: "a 4-byte number associated with a Cobalt Strike license key", which "Cobalt Strike 3.9 and later embed ... into the payload stagers and stages"; it is "the last 4-bytes of a Cobalt Strike payload stager", "The trial has a Customer ID value of 0", and in a stage it is there "but it's more steps to recover" | victim (delivered stagers and stages) | High, except for the trial: "The trial has a Customer ID value of 0", and a value of 0 links nothing. Otherwise the guide says "Each authorization file has a unique ID" and "Cobalt Strike only propagates the Team Server's ID", so a shared value other than 0 links artifacts to one team server's authorization file (inference: not by itself to a named customer). "Cobalt Strike does not use the Customer ID value in its network traffic or other parts of the tool." | "Cobalt Strike's update server generates a new authorization file each time the update program is run", so the value changes with each new authorization file (PDF, "License Authorization Files": "What is the Customer ID value?" and the two questions after it) |

AI-driven operation. On the team server, a command sent through the MCP server enters the same
console path as one an operator types. That it then lands in the same `beacon_<id>.log` input
entries is an inference: no Fortra page read says how REST-issued commands are logged, or which
name is written as their operator. The REST API server logs in to the team server with its own
user (default `csrestapi`), so (inference) such commands may show that user rather than the MCP
server's REST account `mcp`. Other possible markers, all inferences: the
`cobaltstrike-mcp-server/<version>` User-Agent, if anything on the operator side records it
(not determined); credential `source` or `note` values written by `cs_add_credential`
([client.py](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/src/cs_server_mcp/client.py#L367-L390)); and an MCP server installed beside
the team server with its `config.yml`. A person scripting the REST API directly would produce the
same console commands, so none of these proves an AI chose them; the AI client's transcript (see
[AI and MCP surfaces](#ai-and-mcp-surfaces)) does. On a victim host nothing distinguishes the
AI from a person: the MCP server sends ordinary console commands and adds nothing of its own to
what reaches Beacon.

## Confidence

- High for the documented defaults and paths quoted above, each found as a sentence on the cited
  Fortra page; vendor documentation, not a build, so a release can differ from its guide.
- High for the MCP server's behavior at its commit; a later version may log or store more.
- Not determined: the client's settings and saved-profile paths on any platform; the files inside
  `data/`; the parent folder and names of downloaded files; the line layout of each log; whether
  clearing data removes `logs/`; where the `--experimental-db` task store lives; the default
  post-exploitation pipe names, HTTP URIs and HTTPS certificate subject; the default file name and
  share of the service executable; the names and folder of Covert VPN's temporary files; whether
  Beacon itself writes temp files; how REST-issued commands are attributed in the logs; whether
  any operator-side log records the MCP server's User-Agent; which build renamed `weblog.log` to
  `weblog_<port>.log`.
