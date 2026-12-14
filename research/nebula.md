# nebula

Nebula (catalog agent `nebula`) is Beryllium Security's open-source AI penetration-testing
workbench, written in Python with a Rust desktop shell. Its parts are Core (`nebula-core`), a
service that keeps projects, chats, tool calls, approvals and command receipts in one SQLite
database; a Tauri desktop app (`nebula-ui`, released for Linux x86_64 only) that starts Core as a
sidecar process; a terminal chat client (`nebula-chat`); and a Compose image of Core. Its assistant
(called Butler in the source) talks to model providers directly, runs shell commands in a Kali
container, drives a headless Chromium against targets, and drives other coding agents as
"harnesses": Claude Code through the Claude Agent SDK, the Codex app-server, and Grok over ACP (the
Agent Client Protocol, a JSON-RPC protocol for driving coding agents). A "project" in the interface
is an `engagements` row in the database. This document covers Nebula 3, the code under
`src/nebula/v3`. The name is shared with other software, Slack's Nebula overlay network among them
([Telling Nebula apart from other software](#telling-nebula-apart-from-other-software)). No parser
exists; `nebula.db` and the supervisor audit log can be parsed ([Parser plan](#parser-plan)),
tracked in [issue 818](https://github.com/seanthegeek/doubleagent/issues/818).

## Source and evidence

[berylliumsec/nebula](https://github.com/berylliumsec/nebula), commit
[`822cc8e`](https://github.com/berylliumsec/nebula/commit/822cc8e3dd0d541528b9fbf60c2c91ba985a113e)
(2026-12-13), BSD 2-Clause ([`LICENSE.md:1-3`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/LICENSE.md#L1-L3)), whose
[`NEBULA3_VERSION`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/NEBULA3_VERSION#L1) reads `3.0.0-beta.3`, as does the desktop's
[`tauri.conf.json:3-5`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/tauri.conf.json#L3-L5). Every claim rests on the source at
that commit, read with `git grep` and `git show`; nothing was built, installed or run. No macOS,
Windows or Homebrew artifact is built ([`RELEASING.md:102-111`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/packaging/RELEASING.md#L102-L111),
[`README.md:3-5`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/packaging/homebrew/README.md#L3-L5)).

Library behavior is cited from the vendor's source or documentation: SQLAlchemy at tag
`rel_2_0_37`, the version [`poetry.lock:4911-4912`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/poetry.lock#L4911-L4912) pins, read at commit
[`6fa2689`](https://github.com/sqlalchemy/sqlalchemy/commit/6fa2689bdb73f3a52dd53a7942a953d42cfc7f94);
and Tauri's
[PathResolver documentation](https://docs.rs/tauri/2.11.5/tauri/path/struct.PathResolver.html)
(fetched 2026-12-14), for the version [`Cargo.lock:4329-4330`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/Cargo.lock#L4329-L4330)
pins, which says `app_data_dir` "Resolves to `data_dir`/${bundle_identifier}" and gives `data_dir`
as `$XDG_DATA_HOME` or `$HOME/.local/share` on Linux, `$HOME/Library/Application Support` on macOS
and `{FOLDERID_RoamingAppData}` on Windows. The dependencies that define a stored shape were read
at the versions `poetry.lock` pins, each in a clone read only through `git grep` and `git show`:

- pydantic 2.13.4 and pydantic-core 2.46.4 ([`poetry.lock:3878-3879`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/poetry.lock#L3878-L3879),
  [`poetry.lock:3900-3901`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/poetry.lock#L3900-L3901)), from
  [pydantic/pydantic](https://github.com/pydantic/pydantic) at commit
  [`cf67d4b`](https://github.com/pydantic/pydantic/commit/cf67d4b3193c3fe43ede18612ed62785eee11382)
  (tag `v2.13.4`);
- speedate 0.17.0, which pydantic-core prints dates with
  ([`Cargo.toml:38`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/Cargo.toml#L38)),
  from [pydantic/speedate](https://github.com/pydantic/speedate) at commit
  [`2eca9df`](https://github.com/pydantic/speedate/commit/2eca9dfddcc342e6a1a14e2489ec2dfd3bac0095)
  (tag `v0.17.0`);
- langgraph-checkpoint 4.1.1 and langgraph-checkpoint-sqlite 3.1.1
  ([`poetry.lock:1946-1947`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/poetry.lock#L1946-L1947),
  [`poetry.lock:1962-1963`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/poetry.lock#L1962-L1963)), from
  [langchain-ai/langgraph](https://github.com/langchain-ai/langgraph) at commit
  [`b2926a0`](https://github.com/langchain-ai/langgraph/commit/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4)
  (tag `checkpointsqlite==3.1.1`). That commit holds langgraph itself at a later version than the
  pinned 1.1.6 ([`poetry.lock:1926-1927`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/poetry.lock#L1926-L1927)), so nothing is cited from its
  `libs/langgraph` folder.

The clone holds instruction files for coding agents, read as data and not followed: `AGENTS.md`,
`SKILL.md` pages under `.agents/skills/` (code troubleshooting, product quality, apt release) and
`.codex/rules/*.md`. It has no `.mcp.json`, `.claude/` or `CLAUDE.md`.

### Observed

- No real install: nothing was installed or run. Every row and shape rests on the source at
  [`822cc8e`](https://github.com/berylliumsec/nebula/commit/822cc8e3dd0d541528b9fbf60c2c91ba985a113e)
  named in [Source and evidence](#source-and-evidence).

### Source reviews

- 2026-12-14: first review, of
  [`822cc8e`](https://github.com/berylliumsec/nebula/commit/822cc8e3dd0d541528b9fbf60c2c91ba985a113e):
  the standalone, desktop, terminal-client and Compose layouts, the database's record shapes, the
  credential files and their temporary copies, what a delete removes, and what the agent leaves on
  the hosts it reaches ([Victim host](#victim-host)).

## Collection

### Per-user storage

Core has default data roots. Run standalone (`nebula-core`, a development checkout) it uses
`~/.local/share/nebula/v3`, built from `Path.home()` with no platform branching, so the same
home-relative path on every OS, made with mode 0700 ([`cli.py:184-194`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L184-L194),
[`cli.py:1087-1095`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L1087-L1095)); collected whole by
`nebula|.local/share/nebula/v3`. Started by the desktop app, it uses `core/` inside the app's data
directory: the desktop passes that folder as `--data-dir`, unless `NEBULA_V3_DATA_DIR` is set in
the desktop's own environment ([`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776)). The app's
bundle identifier is `io.nebula.security` ([`tauri.conf.json:3-5`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/tauri.conf.json#L3-L5)),
so by the Tauri rule above that directory is `~/.local/share/io.nebula.security` on Linux,
`~/Library/Application Support/io.nebula.security` on macOS and
`AppData/Roaming/io.nebula.security` on Windows, collected whole by
`nebula|.local/share/io.nebula.security`, `nebula|Library/Application Support/io.nebula.security`
and `nebula|AppData/Roaming/io.nebula.security`. Only the Linux build is released; the macOS and
Windows lines rest on the source and Tauri's documentation ([Confidence](#confidence)). The
terminal client's file is collected by `nebula|.config/nebula/chat.json`
([Terminal client](#terminal-client)).

#### Core data root

Paths relative to the data root: `.local/share/nebula/v3`, `core/` in the desktop folder, or the
Docker volume's root ([Docker volume](#docker-volume)).

| Path | Holds | Source |
| --- | --- | --- |
| `nebula.db`, `nebula.db-wal`, `nebula.db-shm` | the SQLite store: every chat, turn, tool call, approval, harness turn and command receipt ([Record schema](#record-schema)), in WAL mode | [`cli.py:219-229`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L219-L229), [`runtime_service.py:313-315`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_service.py#L313-L315), [`database.py:1550-1553`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L1550-L1553) |
| `checkpoints.db`, `mission-checkpoints.db`, each with `-wal` and `-shm` | LangGraph checkpoints of mission runs ([Mission checkpoints](#mission-checkpoints)) | [`cli.py:860-861`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L860-L861), [`execution_worker.py:176`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_worker.py#L176) |
| `artifacts/sha256/`, `artifacts/.tmp/` | content-addressed blobs: command output, tool results, uploads, reports | [`cli.py:230`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L230), [`artifacts.py:80-81`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/artifacts.py#L80-L81) |
| `logs/<feature>.log`, with rotations `.1` and `.2` | diagnostics as JSON lines ([Diagnostic logs](#diagnostic-logs)); the desktop writes them to its own `logs/` instead | [`cli.py:199`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L199), [`diagnostics.py:56-88`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L56-L88) |
| `diagnostics-settings.json`, `diagnostic-details/` | log levels; error details kept apart from the logs, encrypted under a key held in the OS keyring | [`diagnostics.py:441-443`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L441-L443), [`diagnostics.py:684-687`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L684-L687) |
| `credentials/` | the encrypted credential files and their key ([Credentials](#credentials)) | [`credential_file_store.py:37-40`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credential_file_store.py#L37-L40) |
| `runtime/` | `operator-token`, `browser-bridge.json`, `credentials/`, `payloads/` and `index-payloads/` ([Credentials](#credentials)); `connection.json` (the endpoint, process id and version, no secret); `releases/`, installed copies of Core; `supervisor.log`; `workers/<runtime id>/`, each worker's controller folder | [`runtime_launcher.py:40-41`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L40-L41), [`runtime_launcher.py:193`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L193), [`runtime_launcher.py:248`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L248), [`runtime_service.py:423-432`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_service.py#L423-L432), [`execution_worker.py:104`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_worker.py#L104) |
| `agent-security-browser/`, `managed-browser/`, in `runtime/workers/<runtime id>/` or the data root | the headless browser's `profiles/` and its interception proxy's `proxies/` ([Credentials](#credentials)) | [`execution_kernel.py:1965-1987`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_kernel.py#L1965-L1987) |
| `engagement-workspaces/<sha256 of project id>/` | the working folder of a project that names no folder of its own; harness agents run here | [`runtime_platform.py:435-437`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_platform.py#L435-L437), [`runtime_platform.py:698-716`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_platform.py#L698-L716) |
| `engagement-workspaces/<hash>.settings-home/` | a Grok home Nebula plans itself: `config.toml`, and `auth.json`, a symbolic link to the Grok account's `auth.json` that Grok itself may replace with a copy ([Credentials](#credentials)) | [`harnesses.py:8757-8800`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8757-L8800) |
| `parser-workspaces/`, `execution-spool/`, `automation-runtime/captures/` | scratch for parsers, queued executions and packet captures | [`runtime_platform.py:438`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_platform.py#L438), [`executions.py:209`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/executions.py#L209), [`automation_runtime.py:1301`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/automation_runtime.py#L1301) |
| `kali-runtime.json` | metadata of the prepared Kali tool image | [`runtime_platform.py:444`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_platform.py#L444) |
| `butler-memory.sqlite3`, `butler-memory-index/` | the assistant's memory items and their Chroma index | [`execution_kernel.py:2138-2147`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_kernel.py#L2138-L2147) |
| `butler-supervisor-audit.jsonl` | one JSON line per host operation the assistant ran or was refused ([Supervisor audit log](#supervisor-audit-log)) | [`butler_supervisor_policy.py:235-252`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_supervisor_policy.py#L235-L252) |
| `.butler/BUTLER.md` | the operator's standing instructions to the assistant | [`butler_instructions_management.py:117`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_instructions_management.py#L117) |
| `knowledge-index/`, `knowledge-models/` | the knowledge index and the reranker model files | [`runtime_host_services.py:94-103`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_services.py#L94-L103) |
| `notebooks/envs/`, `notebooks/runtimes/` | Python environments for notebooks | [`notebooks.py:1330`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/notebooks.py#L1330), [`notebooks.py:1344`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/notebooks.py#L1344) |
| `search/settings.yml`, `search/secret` | the local web search service's settings and its secret key ([Credentials](#credentials)) | [`web_search.py:231`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/web_search.py#L231), [`web_search.py:357-372`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/web_search.py#L357-L372) |
| `desktop-connect.log` | the desktop's connector output (desktop only) | [`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776) |

The supervisor audit log does not follow `--data-dir`: its folder is `NEBULA_V3_DATA_DIR`, else
`~/.local/share/nebula/v3` ([`butler_supervisor_policy.py:235-252`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_supervisor_policy.py#L235-L252)).
On the desktop, whose connector gets the data folder only as `--data-dir` and runs with a cleared
environment ([`sidecar.rs:35-83`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L35-L83),
[`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776)), a supervisor log would therefore land in
`~/.local/share/nebula/v3/`, which `nebula|.local/share/nebula/v3` collects. The supervisor is off
unless the operator turns it on through variables the desktop does not forward
([`butler_supervisor_policy.py:1-31`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_supervisor_policy.py#L1-L31)); whether a
Core the connector starts can still see them was not determined.

#### Desktop app directory

Paths relative to the desktop folder (`io.nebula.security` in the user data directory).

| Path | Holds | Source |
| --- | --- | --- |
| `core/` | the Core data root above | [`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776) |
| `logs/` | the desktop's `desktop.log`, `interface.log` and `errors.log`, and Core's feature logs, which the desktop points here | [`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776), [`diagnostics.rs:619-626`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/diagnostics.rs#L619-L626) |
| `diagnostics-settings.json`, `diagnostic-details/desktop/` | log levels; encrypted desktop error details | [`diagnostics.rs:619-626`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/diagnostics.rs#L619-L626), [`diagnostics.rs:655`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/diagnostics.rs#L655) |
| `core-connection.json` | `mode` (local or remote Core), the remote `endpoint` and `deviceId` (`desktop-` and 24 base64url characters); the remote Core's bearer token is in the OS keyring, not here | [`core_connection.rs:14-53`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/core_connection.rs#L14-L53) |
| `browser-profiles/<project hex>/`, `browser-profiles/identities/<project hex>/<identity hex>/` | the embedded browser's web data, per project and identity, with the cookies of every site the operator or agent visited | [`browser.rs:1195-1209`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/browser.rs#L1195-L1209) |
| `browser-ca/<project key>/` | `nebula-browser-ca.pem`, `nebula-browser-ca-key.pem` and `nebula-browser-ca.json`: the interception proxy's per-project certificate authority and its private key | [`browser_proxy.rs:50-52`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/browser_proxy.rs#L50-L52), [`browser_proxy.rs:2052-2058`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/browser_proxy.rs#L2052-L2058) |

On macOS the embedded browser keeps its data in a WebKit data store named by an identifier, not in
`browser-profiles/` ([`browser.rs:1488-1499`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/browser.rs#L1488-L1499)); where WebKit
puts that store is not determined, and it is not collected. The app's cache directory
(`.cache/io.nebula.security` on Linux) holds only `browser-downloads/`, cleared at every start and
exit ([`browser.rs:2590-2610`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/browser.rs#L2590-L2610)); not collected.

#### Terminal client

`nebula-chat` keeps its pairings in `$XDG_CONFIG_HOME/nebula/chat.json`, default
`~/.config/nebula/chat.json`, on every OS, unless `--config` or `NEBULA_CHAT_CONFIG` names another
file ([`chat_cli.py:60-72`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/chat_cli.py#L60-L72)): `active_core` and a `cores` map from
Core origin to `device_id`, `device_name`, `device_token`, `csrf_token`, `ca_cert` and `allow_http`
([`chat_cli.py:176-183`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/chat_cli.py#L176-L183)). Collected and flagged by
`nebula|.config/nebula/chat.json` ([Credentials](#credentials)). A save writes a temporary
`.chat-<random>` in the same folder and renames it over the file
([`transport.py:259-277`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/terminal/transport.py#L259-L277)); a save killed partway leaves
that copy, with the same tokens, which no line collects.

#### Docker volume

The Compose file mounts the named volume `nebula-data` at `/data`, sets the database to
`sqlite:////data/nebula.db` and the artifacts to `/data/artifacts`, and makes the container's root
filesystem read-only with a `tmpfs` at `/tmp` ([`compose.v3.yaml:1-27`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/compose.v3.yaml#L1-L27)); the
image sets `NEBULA_V3_DATA_DIR=/data` and runs as the user `nebula`, home `/home/nebula`
([`Dockerfile.v3:21-25`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/Dockerfile.v3#L21-L25)). The file sets no top-level `name:`, so Compose
prefixes the volume with the project name, by default the folder name (`nebula_nebula-data` for a
clone named `nebula`). `nebula|*nebula-data` in `DOCKER_VOLUMES` matches it with any prefix, and
the unprefixed `nebula-data` too; other software also uses the name Nebula, so a volume of another
program that ends `nebula-data` is collected as `nebula` as well
([Telling Nebula apart from other software](#telling-nebula-apart-from-other-software)). The
volume's root is laid out as the [Core data root](#core-data-root), and the `volume|` lines give
it the same secret globs and exclusions as the home's data roots
([Credentials](#credentials), [Exclusions](#exclusions)). It is not a database cluster: it is a
plain folder that holds SQLite files, copied file by file like a home's. No existing `volume|`
exclusion or secret glob, and no unprefixed home line, matches a root child of this volume (the
[probe](#exclusions) checked each name the table above lists). The nearest, the existing secret
glob `volume|credentials`, matches only a file named `credentials` at the root, not the files in
Nebula's `credentials/` folder, so `volume|credentials/*` is added. The volume's secret globs, each
a `volume|` line, are `credentials/*`, `runtime/operator-token`, `runtime/*.private-*`,
`runtime/*/key`, `runtime/*/.payload-*`, `runtime/browser-bridge.json`, `runtime/credentials/*`,
`runtime/payloads/*`, `search/*`, `engagement-workspaces/*.settings-home/auth.json*`,
`*-browser/profiles/*` and `*-browser/proxies/*`, and its exclusions `knowledge-models`,
`notebooks/envs`, `notebooks/runtimes` and `runtime/releases`. The supervisor audit log goes to
`/data` too, through the variable the image sets. The container's home, where a harness agent's
own files would go, is in the container's own layer and is lost with it. Tool containers get bind
mounts of the project workspace and output folders, not named volumes
([`sandbox.py:1850-1869`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/sandbox.py#L1850-L1869)).

#### Outside the home

Not collected, each outside any home or volume:

- `/usr/bin/nebula-ui` and the Core runtime under `/usr/share/Nebula/nebula-runtime`, from the
  Linux packages ([`nebula:4`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/packaging/linux/nebula#L4),
  [`tauri.direct.conf.json:10-14`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/tauri.direct.conf.json#L10-L14)): program files.
- `/var/lib/nebula-memory-runner/<user>`, the job state of the optional memory runner unit
  ([`nebula-memory-runner@.service:17`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/packaging/linux/nebula-memory-runner@.service#L17)), on the
  operator's host when the package unit is enabled and on every SSH host Nebula installs it on
  ([Victim host](#victim-host)).
- A project's own working folder, which the project's settings can put anywhere
  ([Where the project path is recorded](#where-the-project-path-is-recorded)).
- A PostgreSQL database that `NEBULA_V3_DATABASE_URL` names instead of SQLite
  ([`cli.py:219-229`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L219-L229)).
- The Compose project folder, whose environment supplies the required API token
  `NEBULA_V3_API_TOKEN` ([`compose.v3.yaml:1-27`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/compose.v3.yaml#L1-L27)); where the operator keeps
  that value is not fixed.
- `~/.cache/chroma/onnx_models/all-MiniLM-L6-v2/onnx`, the embedding model files the
  linked-memory helper reads from Chroma's own download cache
  ([`linked_memory_helper.py:50-54`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/linked_memory_helper.py#L50-L54)): a model
  cache.
- Temporary folders under the system temp folder ([Scratch directories](#scratch-directories)).

#### Telling Nebula apart from other software

Slack's Nebula overlay network keeps a `config.yml` and the certificates `ca.crt`, `host.crt` and
`host.key` in `/etc/nebula`, outside any home, and ships the binaries `nebula` and `nebula-cert`
([Nebula quick start](https://nebula.defined.net/docs/guides/quick-start/), fetched 2026-12-14).
Beryllium's Nebula writes nothing under `/etc` except the memory runner's unit on a host it
installs it on. Its folders are named by the `v3` part (`.local/share/nebula/v3` holding
`nebula.db` and `runtime/operator-token`), by the bundle identifier `io.nebula.security`, or, for
`.config/nebula/chat.json`, by a JSON object with `cores` and `active_core`. Only `chat.json` is
collected from `.config/nebula/`, so another program's files there are left alone. A
`*nebula-data` volume is Beryllium's when its root holds `nebula.db` and `runtime/`. Where Nebula
2 kept its data was not determined: the migration guide only asks for a folder the operator names
([`MIGRATING-2-TO-3.md:33-39`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/docs/MIGRATING-2-TO-3.md#L33-L39)).

#### Scratch directories

Inside the data root, and so collected with it: `engagement-workspaces/<hash>/`, the agents'
default working folder, and `parser-workspaces/`, `execution-spool/` and
`automation-runtime/captures/` ([Core data root](#core-data-root)). Outside it, under the system
temp folder, not collected:

- `/tmp/nebula-ipc-*`, sockets for detached worker processes
  ([`runtime_processes.py:100-106`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_processes.py#L100-L106)).
- `nebula-mcp-gateway-*/core.sock`, the MCP gateway's socket
  ([`mcp.py:1377-1380`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/mcp.py#L1377-L1380)).
- `nebula-ssh-<uid>/`, the OpenSSH control sockets of the shared connection to each SSH host
  ([`ssh_memory_client.py:277-296`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L277-L296)).
- `nebula-kali-*/`, the build folder of the Kali tool image, removed when the build ends
  ([`sandbox.py:3155`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/sandbox.py#L3155)).
- `nebula-butler-memory-*`, the assistant's memory when Core has neither a data root nor a
  database path ([`execution_kernel.py:2138-2147`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_kernel.py#L2138-L2147)).

Inside the Kali tool container each command's wrapper writes `/tmp/nebula-process-<id>.pid`
([`automation_runtime.py:1071`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/automation_runtime.py#L1071)), in the container's
own layer; not collected.

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `NEBULA_V3_DATA_DIR` | the Core data root, standalone and, set in the desktop's environment, the desktop's `core/` too ([`cli.py:184-194`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L184-L194), [`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776)); also the supervisor audit log's folder | `.local/share/nebula/v3` | `nebula` |
| `NEBULA_V3_DATABASE_URL` | the database: a SQLite path or URL, or a PostgreSQL URL, which can carry a password ([`cli.py:219-229`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L219-L229)) | `.local/share/nebula/v3/nebula.db` | `nebula` |
| `NEBULA_V3_ARTIFACT_DIR` | the artifact store ([`cli.py:230`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L230)) | `.local/share/nebula/v3/artifacts` | `nebula` |
| `NEBULA_V3_LOG_DIR` | the diagnostic logs ([`cli.py:199`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L199), [`diagnostics.py:2056-2059`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L2056-L2059)) | `.local/share/nebula/v3/logs` | `nebula` |
| `NEBULA_V3_DIAGNOSTICS_SETTINGS` | the log-level settings file ([`diagnostics.py:441-443`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L441-L443), [`diagnostics.py:2056-2059`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L2056-L2059)) | `.local/share/nebula/v3/diagnostics-settings.json` | `nebula` |
| `NEBULA_V3_KNOWLEDGE_INDEX_DIR` | the knowledge index ([`runtime_host_services.py:94-103`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_services.py#L94-L103)) | `.local/share/nebula/v3/knowledge-index` | `nebula` |
| `NEBULA_V3_KNOWLEDGE_MODELS_DIR` | the reranker models ([`runtime_host_services.py:94-103`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_services.py#L94-L103)) | `.local/share/nebula/v3/knowledge-models` | `nebula` |
| `NEBULA_BUTLER_SUPERVISOR_AUDIT_LOG` | the supervisor audit log ([`butler_supervisor_policy.py:235-252`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_supervisor_policy.py#L235-L252)) | `.local/share/nebula/v3/butler-supervisor-audit.jsonl` | `nebula` |
| `NEBULA_CHAT_CONFIG` | the terminal client's pairing file ([`chat_cli.py:60-72`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/chat_cli.py#L60-L72)) | `.config/nebula/chat.json` | `nebula` |
| `XDG_CONFIG_HOME` | the parent of `nebula/chat.json` ([`chat_cli.py:60-72`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/chat_cli.py#L60-L72)) | `.config` | `shared` |
| `XDG_DATA_HOME` | the parent of the desktop's `io.nebula.security` on Linux (the Tauri rule in [Source and evidence](#source-and-evidence)) | `.local/share` | `shared` |

The `shared` lines exist already. The desktop sets `NEBULA_V3_LOG_DIR` and
`NEBULA_V3_DIAGNOSTICS_SETTINGS` itself, to its own `logs/` and `diagnostics-settings.json`, and
does not forward the database, artifact or knowledge variables to its connector
([`sidecar.rs:35-83`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L35-L83), [`sidecar.rs:750-776`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/sidecar.rs#L750-L776)), so on the
desktop only `NEBULA_V3_DATA_DIR`, `HOME` and `XDG_DATA_HOME` move its stores. The
`--data-dir` option of the Core commands ([`cli.py:259`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L259)) moves the data
root too, ahead of the variable; it is in the process's command line, not in a startup file, so no
line is written for it. A harness profile's `home_directory`, kept in the database, runs Codex or
Grok with `CODEX_HOME` or `GROK_HOME` and Claude Code with `CLAUDE_CONFIG_DIR` set to that folder
([`harnesses.py:2382-2456`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L2382-L2456)), which moves those agents'
stores, not Nebula's; no line either. Not relocation variables: `NEBULA_V3_UI_DIR` (static
interface files), `NEBULA_V3_API_TOKEN` (a bearer token), `NEBULA_V3_CONTAINER_RUNTIME`
(`podman` or `docker`) and the pool settings `NEBULA_V3_DB_*`.

### Credentials

Every file below is flagged at each base the catalog collects from: `.local/share/nebula/v3/`, the
`core/` folder of each desktop folder (`.local/share/io.nebula.security/core/`,
`Library/Application Support/io.nebula.security/core/`,
`AppData/Roaming/io.nebula.security/core/`) and, as a `volume|` line, the volume's root. Paths are
relative to the data root. In a desktop folder each glob gains the `core/` level:
`core/credentials/*`, `core/runtime/operator-token`, `core/runtime/*.private-*`,
`core/runtime/*/key`, `core/runtime/*/.payload-*`, `core/runtime/browser-bridge.json`,
`core/runtime/credentials/*`, `core/runtime/payloads/*`, `core/search/*`,
`core/engagement-workspaces/*.settings-home/auth.json*`, `core/*-browser/profiles/*` and
`core/*-browser/proxies/*`.

The stores were found by a search of the source at this commit, not by reading folders:
`git grep -n 'RuntimeVault('`, `git grep -n 'write_private('` and
`git grep -n -E 'secrets\.token_|os\.urandom|Fernet|generate_key'`, with every hit outside
`tests/` traced to a production caller. Every store the search found that writes a key or token
file under the data root is a row of the table below, with its glob: the credential store
(`credentials/`), the operator token, `write_private` and its temporary copies, the runtime
credentials, the vaults, the web search secret and the proxy folders, and, in the desktop
table, the interception CA key, which the desktop's own `write_private` saves. The other hits
keep their value in memory, in the database as a hash (paired devices and storage sources), or
in the OS keyring (the diagnostic details key, [`diagnostic_sensitive.py:153-177`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostic_sensitive.py#L153-L177));
those under `scripts/` are benchmarks, not part of a run.

The globs of the kinds of store that more than one folder uses are written on the files'
names, not on the folders. `RuntimeVault` is built for `runtime/payloads/` by the API worker,
the execution worker, the recovery runner, the host settings service and the legacy chat
recovery ([`runtime_worker.py:277`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_worker.py#L277), [`execution_worker.py:693-697`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_worker.py#L693-L697),
[`runtime_recovery_controls.py:191`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_recovery_controls.py#L191), [`runtime_host_settings.py:201-206`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_settings.py#L201-L206),
[`runtime_auto_admission.py:1572-1574`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_auto_admission.py#L1572-L1574)), and for `runtime/index-payloads/` by the knowledge
index on each side of the worker connection ([`remote_knowledge.py:45-47`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/remote_knowledge.py#L45-L47), built at
[`execution_worker.py:142`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_worker.py#L142); [`shared_knowledge_rpc.py:76-79`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/shared_knowledge_rpc.py#L76-L79), built by the host services
that [`runtime_service.py:335`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_service.py#L335) starts). Each vault folder holds the same names: `key`, the
`.payload-<random>` temporary file of each save, and one ciphertext per item named by its 64-hex
reference ([`runtime_vault.py:101-113`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_vault.py#L101-L113)). So `runtime/*/key` and `runtime/*/.payload-*` flag a
vault in any folder under `runtime/`, one a later release adds included, without listing the
folder. In the same way `runtime/*.private-*` flags the temporary copy `write_private` makes in
`runtime/` or in any folder below it; its callers today all write in `runtime/` itself
(`connection.json`, `browser-bridge.json` and `offline-adoption.json`:
[`runtime_service.py:432`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_service.py#L432), [`runtime_browser_bridge.py:201-206`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_browser_bridge.py#L201-L206),
[`cli.py:1690-1697`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L1690-L1697)). A store of either kind added later is covered by these name-based
globs; a store of another kind needs its own line, which the search above finds.

| File | What it holds | Flagged by |
| --- | --- | --- |
| `credentials/key`, `credentials/<32 hex>` | the file credential store: each `store:` secret encrypted with AES-256-GCM under `key`, 32 random bytes kept beside the files, so the folder holds both the ciphertext and its key ([`credential_file_store.py:1-11`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credential_file_store.py#L1-L11), [`credential_file_store.py:68-73`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credential_file_store.py#L68-L73), [`credential_file_store.py:135`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credential_file_store.py#L135)); written when a provider key, MCP secret or harness key is saved to the store ([`credentials.py:159`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credentials.py#L159), [`credentials.py:220-222`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credentials.py#L220-L222)) | `credentials/*` |
| `credentials/.credential-<random>` | the temporary copy each save writes and links into place, removed in a `finally` block, so a process killed partway leaves it ([`credential_file_store.py:96-117`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credential_file_store.py#L96-L117)) | `credentials/*` |
| `runtime/operator-token` | Core's API bearer token ([`runtime_launcher.py:72-75`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L72-L75)) | `runtime/operator-token` |
| `runtime/.private-<random>` | the temporary copy `write_private` writes beside each private file before it renames it over the file, left by a process killed partway ([`runtime_launcher.py:60-69`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L60-L69)) | `runtime/*.private-*` |
| `runtime/browser-bridge.json` | the browser bridge's registration, with its `token` and expiry, saved through `write_private` ([`runtime_browser_bridge.py:42`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_browser_bridge.py#L42), [`runtime_browser_bridge.py:193-211`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_browser_bridge.py#L193-L211)) | `runtime/browser-bridge.json` |
| `runtime/credentials/<UUID>` | runtime credentials, each 32 random bytes ([`runtime_ipc.py:121-145`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_ipc.py#L121-L145), [`runtime_processes.py:339-342`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_processes.py#L339-L342)) | `runtime/credentials/*` |
| `runtime/payloads/key`, `runtime/payloads/.payload-<random>`, `runtime/payloads/<64 hex>` | the payload vault: its key, 32 random bytes, the temporary files of its saves, which hold the key or a ciphertext, and the encrypted bodies of queued operator requests, which can carry the secrets a request sends ([`runtime_vault.py:34-36`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_vault.py#L34-L36), [`runtime_vault.py:64-65`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_vault.py#L64-L65)) | `runtime/*/key`, `runtime/*/.payload-*`; the bodies by `runtime/payloads/*` |
| `runtime/index-payloads/key`, `runtime/index-payloads/.payload-<random>` | the knowledge index's vault key and the temporary files of its saves; its ciphertexts, named by 64-hex reference, are the text chunks a worker hands the host to index, encrypted under that key and removed once the host has read them ([`remote_knowledge.py:163-182`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/remote_knowledge.py#L163-L182)); no secret glob matches them: like `knowledge-index/`, they hold the indexed text, which is evidence | `runtime/*/key`, `runtime/*/.payload-*` |
| `search/secret`, `search/settings.yml` | the local web search service's secret key, 64 hex digits, and its settings file, which holds the same key as `secret_key` ([`web_search.py:357-372`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/web_search.py#L357-L372), [`web_search.py:164`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/web_search.py#L164)); written when the operator starts web search ([`runtime_host_observations.py:114-118`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_observations.py#L114-L118), [`web_search.py:440`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/web_search.py#L440)) | `search/*` |
| `agent-security-browser/profiles/<sha256 of identity>/`, `managed-browser/profiles/...`, at the data root or below `runtime/workers/<runtime id>/` | the headless Chromium's persistent profiles, one per identity, with the cookies and sessions of the targets it visited, and `browserd-actions.sqlite3` ([`browser_host.py:101-111`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browser_host.py#L101-L111), [`browserd.py:301`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browserd.py#L301), [`browserd.py:476-488`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browserd.py#L476-L488), [`browserd.py:508-524`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browserd.py#L508-L524)) | `*-browser/profiles/*` |
| `agent-security-browser/proxies/<sha256 of identity>/`, `managed-browser/proxies/...` | the interception proxy's folder: `config.yaml` (mode 0600) with the proxy's user name and random password, and the proxy's own configuration folder ([`agent_proxy.py:41`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/agent_proxy.py#L41), [`agent_proxy.py:72-89`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/agent_proxy.py#L72-L89), [`agent_proxy.py:109`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/agent_proxy.py#L109)) | `*-browser/proxies/*` |
| `engagement-workspaces/<hash>.settings-home/auth.json`, and a copy beside it | the Grok account's sign-in tokens if Grok has replaced Nebula's link with a file (see below) | `engagement-workspaces/*.settings-home/auth.json*` |

In the desktop folder (`.local/share/io.nebula.security/`, `Library/Application
Support/io.nebula.security/`, `AppData/Roaming/io.nebula.security/`):

| File | What it holds | Flagged by |
| --- | --- | --- |
| `browser-profiles/...` | the embedded browser's web data, with the cookies of every site visited ([Desktop app directory](#desktop-app-directory)); the cookie file's name inside a profile is the web view's, not Nebula's, so the whole folder is flagged | `browser-profiles/*` |
| `browser-ca/<project key>/nebula-browser-ca-key.pem` | the per-project interception CA's private key; each save writes `<name>.tmp-<pid>-<nanoseconds>` and renames it, so a crash leaves that copy ([`browser_proxy.rs:2061-2097`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/browser_proxy.rs#L2061-L2097)) | `browser-ca/*/nebula-browser-ca-key.pem*` |

And `.config/nebula/chat.json`, flagged by `.config/nebula/chat.json`: `device_token` and
`csrf_token` sign the terminal client in to Core ([Terminal client](#terminal-client)). Its
temporary `.chat-*` copies are not collected.

The browser checklist: the agent's browser profiles are written by a production caller (the
execution kernel builds the `managed-browser` and `agent-security-browser` hosts,
[`execution_kernel.py:1965-1987`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_kernel.py#L1965-L1987));
every copy of a profile is inside `profiles/`, the only other copy of its traffic is the proxy
folder beside it, and Playwright's trace of each context (with screenshots and snapshots,
[`browserd.py:508-524`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browserd.py#L508-L524)) is saved where the trace is stopped,
which was not traced ([Confidence](#confidence)). The desktop's profiles and CA keys have no copy
outside `browser-profiles/` and `browser-ca/` but the temporary files above, and the cache's
`browser-downloads/`, which is cleared and not collected.

Not files: provider keys, MCP secrets and harness keys are kept as references (`env:`,
`systemd:`, `vault:`, `session:` or `store:` and an id,
[`credentials.py:37-40`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/credentials.py#L37-L40)); a `vault:` secret is in the OS
keyring under the service `io.berylliumsec.nebula.provider-credentials`, and the desktop also uses
`io.berylliumsec.nebula.remote-core` (account `bearer-token`) and
`io.berylliumsec.nebula.diagnostic-details`
([`core_connection.rs:14-53`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/core_connection.rs#L14-L53),
[`diagnostics.rs:42`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/ui/src-tauri/src/diagnostics.rs#L42)). They are outside the
collected folders. `core-connection.json` and `runtime/connection.json` hold no secret.
`nebula.db` mixes secrets with evidence and is listed in [Secrets](#secrets).

Nebula reads other agents' sign-in files: the Grok home it plans links `auth.json` to the Grok
account's own `auth.json` [`harnesses.py:8757-8800`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8757-L8800),
and `collect` stores a symbolic link as a link with its target, not the file's content
([Collection output](../docs/collection-output.md)). Nebula never rewrites that file: it makes the
link only when the path is empty, and refuses to start Grok when the path holds a link to another
file or a regular file [`harnesses.py:8788-8799`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8788-L8799). Grok runs
with `GROK_HOME` set to that folder [`harnesses.py:8953-8957`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8953-L8957), so
whatever Grok writes to its `auth.json`, such as refreshed tokens, lands there. Grok's source is
not in the reviewed clones, so whether Grok saves `auth.json` by writing a temporary file and
renaming it over the target, which would replace the link with a regular file holding the tokens,
was not determined. Since nothing shows the file is never replaced,
`engagement-workspaces/*.settings-home/auth.json*` flags `auth.json` and any copy named from it at
every base. A regular file there is the sign that Grok replaced the link: Nebula then refuses the
next session in that folder ("The isolated Grok account path is occupied"). Claude Code, Codex
and Grok keep their other sign-in files in their own homes
([Other agents' stores](#other-agents-stores)).

Identity values to redact: the OS user name in harness messages and paths, `device_id` values,
Core origins in `chat.json`, SSH host aliases and addresses, and target hosts throughout the
database.

### Exclusions

Not measured; chosen from the names and the writers, at every base the credentials use (the
standalone root, each desktop folder's `core/`, and `volume|`):

- `knowledge-models`: reranker model files ([`runtime_host_services.py:94-103`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_services.py#L94-L103)).
- `notebooks/envs` and `notebooks/runtimes`: Python environments for notebooks
  ([`notebooks.py:1330`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/notebooks.py#L1330), [`notebooks.py:1344`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/notebooks.py#L1344)).
- `runtime/releases`: installed copies of Core ([`runtime_launcher.py:193`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L193),
  [`runtime_launcher.py:215`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_launcher.py#L215)).

In a desktop folder they are `core/knowledge-models`, `core/notebooks/envs`,
`core/notebooks/runtimes` and `core/runtime/releases`.

`artifacts/` holds evidence (command output) and `knowledge-index/` the operator's indexed
documents; neither is excluded. A probe of the catalog with these lines added found each excluded
folder pruned at every base, and no other exclusion or secret glob matching a Nebula path.

### Project-local files

A project that names its own folder in its settings is worked in place. The harness agents
read project skills from `.agents/skills`, `.codex/skills`, `.grok/skills` and `skills` in it
([`skill_catalog.py:76-79`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/skill_catalog.py#L76-L79)), and Claude Code, Codex and
Grok write their own project-local state there as they would without Nebula. Nebula reads the
folder's `AGENTS.md` ([`project_instructions.py:56`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/project_instructions.py#L56));
a search of its Python source for `settings.local.json`, `.claude` and `.mcp.json` found no write.

### Where the project path is recorded

`workspace_path` in an `engagements` payload in `nebula.db`
([`domain.py:1043-1069`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L1043-L1069)); when it is null the folder is
`engagement-workspaces/<sha256 of the engagement id>` in the data root
([`runtime_platform.py:698-716`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_platform.py#L698-L716)).

## Parsing

### Transcript stores

Every transcript is in `nebula.db` (or the PostgreSQL database `NEBULA_V3_DATABASE_URL` names).
Most records are rows of one table, `entities`: a `kind` column names the record type and a JSON
`payload` column holds the whole record, the Pydantic model dumped in JSON mode
([`database.py:667-784`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L667-L784),
[`storage.py:410-413`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L410-L413),
[`storage.py:746-759`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L746-L759)). The payload is the authority; the
other columns copy fields out of it for indexes. Nebula's engine sets no JSON serializer
([`database.py:1485-1497`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L1485-L1497)), so SQLAlchemy writes every
JSON column with Python's `json.dumps` and its defaults
([sqltypes.py:2744 at `rel_2_0_37`](https://github.com/sqlalchemy/sqlalchemy/blob/6fa2689bdb73f3a52dd53a7942a953d42cfc7f94/lib/sqlalchemy/sql/sqltypes.py#L2744)): keys in the
model's field order, a space after each `,` and `:`, and every character outside ASCII written as a
`\u` escape. A conversation is a `chat_sessions` row; its
transcript is the `chat_messages` rows with that `session_id`, in `sequence` order, inserted as a
snapshot at the end of each turn ([`storage.py:792-806`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L792-L806)).
A turn's provider and tool steps are also in the separate table `chat_turn_step_events`. Harness
chats keep the prompt and final response of each turn in `harness_turns`, while the harness
agent keeps its own full transcript in its own store
([Other agents' stores](#other-agents-stores)).

#### What survives a delete

Deleting a conversation removes, in one transaction, its `chat_messages`, `chat_turns`,
`tool_calls`, `approvals`, `harness_turns`, `harness_interactions`, subagent records, incoming
agent messages, checkpoints, the harness session no mission uses, the step ledger and the
budget counters; run and operation events follow in a background pass
([`storage.py:3650-3809`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L3650-L3809)). What remains:
`command_executions` and `automation_sessions` rows, which that function does not touch; the
`artifacts/` blobs; outgoing `chat_agent_messages`, kept "so the recipient keeps durable
attribution to the deleted session ID" ([`storage.py:3739-3747`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L3739-L3747));
`search_documents` rows until a repair pass drops orphans
([`search.py:591-611`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/search.py#L591-L611)); freed pages in the database
file and its WAL; the `logs/` lines; and the harness agent's own transcript. Deleting an archived
project removes database rows but "never its files": artifact blobs and the event ledgers stay
([`storage.py:3893-3899`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L3893-L3899),
[`archived-project-deletion.md:12`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/docs/design/archived-project-deletion.md#L12)). Editing an
operator message does not delete the replies: it sets `metadata.retracted_at` on each replaced
message and appends an entry to the session's `metadata.message_retractions`
([`chat.py:18571-18590`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L18571-L18590),
[`domain.py:5275-5278`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L5275-L5278)). The parser reads the survivors
as [Secondary sources](../docs/timeline-output.md#secondary-sources).

### Record schema

Payload timestamps are ISO 8601 text in UTC ending in `Z`
([Joins and timestamps](#joins-and-timestamps)); the shared fields come from `Entity`
([`domain.py:626-649`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L626-L649)). Every `entities` payload has:

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | a UUID unless set | |
| `created_at`, `updated_at` | string | ISO 8601, UTC, `Z` | |
| `revision` | number | 1 or more, raised on each rewrite | |

The `entities` columns: `id`, `kind`, `engagement_id`, `revision`, `payload` (JSON text),
`created_at`, `updated_at`, and the copies `chat_session_id`, `harness_session_id`,
`chat_turn_status`, `tool_call_status`, `tool_call_origin`, `tool_call_harness_turn_id`,
`artifact_tool_call_id`, `automation_*` and others
([`database.py:747-784`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L747-L784)). The registry holds over a
hundred kinds ([`domain.py:6365`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L6365)); the transcript kinds follow.
A payload never holds keys its model does not define, except keys a newer release wrote, which an
older one keeps on rewrite ([`stored_entities.py:1-28`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/stored_entities.py#L1-L28)).

#### engagements

[`domain.py:1043-1069`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L1043-L1069).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `name`, `description` | string | | |
| `status` | string | `draft`, `active`, `paused`, `complete`, `archived` ([`domain.py:221-226`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L221-L226)) | |
| `workspace_path` | string or null | absolute folder | |
| `parent_engagement_id`, `scope_policy_id`, `client_name`, `owner_id` | string or null | | |
| `tags` | array | strings | |
| `work_enabled` | boolean | | |
| `work_stages`, `work_kinds`, `work_outcomes`, `goal_coordination` | array | | |
| `butler_stage_summaries`, `assistant_defaults`, `metadata` | object | | |

#### chat_sessions

[`domain.py:3889-3903`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3889-L3903).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `engagement_id` | string | | |
| `title` | string | | |
| `backend` | string | `provider`, `harness` | |
| `provider_profile_id` | string or null | set only for `provider` | |
| `harness_profile_id`, `harness_session_id` | string or null | set only for `harness` | |
| `parent_session_id`, `forked_from_message_id` | string or null | | |
| `model` | string | | |
| `notebook_path` | string or null | | |
| `metadata` | object | holds `message_retractions` among others | |

#### chat_messages

[`domain.py:5244-5272`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L5244-L5272); content blocks
[`domain.py:4798-4818`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4798-L4818); usage
[`domain.py:3444-3459`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3444-L3459); citations
[`domain.py:3434-3441`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3434-L3441).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `engagement_id`, `session_id` | string | | |
| `sequence` | number | 1 or more, order in the session | |
| `role` | string | `system`, `user`, `assistant` | |
| `content`, `reasoning` | string | | |
| `content_blocks` | array | objects with `type` (`text`, `code`, `image`, `artifact`, `citation`, `activity`), `text`, `language`, `artifact_id`, `media_type`, `alt`, `activity_id`, `metadata` | |
| `source_message_id`, `provider_profile_id`, `model`, `finish_reason`, `provider_request_id` | string or null | | |
| `usage` | object or null | `input_tokens`, `output_tokens`, `total_tokens`, `cached_input_tokens`, `cache_creation_input_tokens`, `reasoning_tokens` (numbers), `cost_usd` (number or null) | |
| `elapsed_ms`, `approval_wait_ms` | number or null | milliseconds | |
| `citations` | array | objects with `source_id`, `name`, `citation`, `artifact_id`, `chunk_id`, `page`, `excerpt` | |
| `metadata` | object | `chat_turn_id`, `retracted_at` and others | |

#### chat_turns

[`domain.py:4833-4881`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4833-L4881); statuses
[`domain.py:4821-4830`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4821-L4830).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `engagement_id`, `session_id` | string | | |
| `backend` | string | `provider`, `harness` | |
| `provider_profile_id`, `harness_turn_id`, `goal_id`, `approval_id`, `final_message_id` | string or null | | |
| `model` | string | | |
| `status` | string | `queued`, `routing`, `waiting_approval`, `waiting_callback`, `finalizing`, `complete`, `failed`, `cancelled`, `interrupted` | |
| `queued_at`, `admitted_at`, `execution_claimed_at` | string or null | ISO 8601, UTC | |
| `tool_call_ids` | array | `tool_calls` ids | |
| `tool_history` | array | objects, one per step ([tool_history entries](#tool_history-entries)) | |
| `request_snapshot` | object | the request as sent | |
| `usage` | object | as on `chat_messages` | |
| `reasoning`, `content` | string | | |
| `error` | string or null | | |
| `tools_enabled` | boolean | | |
| `capacity_lane` | string | `direct`, `background` | |
| `ledger_sequence`, `next_step`, `execution_tool_calls`, `artifact_queries`, `checkpoint_through_step` | number | | |
| `max_tool_calls`, `max_artifact_queries`, `scope_revision`, `created_fencing_token` | number or null | | |
| `scope_policy_id`, `admission_reason`, `execution_owner_id`, `execution_claim_id`, `created_runtime_id` | string or null | | |

#### tool_calls

[`domain.py:2485-2508`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L2485-L2508); statuses and origins
[`domain.py:478-491`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L478-L491); risk classes
[`domain.py:249-258`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L249-L258).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `engagement_id`, `run_id` | string | `run_id` is the chat turn id for chat calls ([`storage.py:3761-3765`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/storage.py#L3761-L3765)) | |
| `origin` | string | `mission`, `chat` | |
| `chat_session_id`, `chat_turn_id`, `task_id` | string or null | | |
| `tool_name` | string | | |
| `mcp_server_id`, `mcp_tool_name`, `vendor_tool_name` | string or null | | |
| `status` | string | `proposed`, `waiting_approval`, `approved`, `running`, `denied`, `cancelled`, `failed`, `complete` | |
| `risk_class` | string | `local_read`, `passive`, `network_action`, `workspace_write`, `credential_use`, `high_impact_action`, `persistent_change`, `destructive_change`, `scope_change` | |
| `arguments` | object | | |
| `result` | object, array, string or null | | |
| `approval_id`, `idempotency_key`, `result_artifact_id`, `error` | string or null | | |
| `started_at`, `completed_at` | string or null | ISO 8601, UTC | |
| `usage`, `metadata` | object | | |

#### approvals

[`domain.py:2511-2550`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L2511-L2550); statuses
[`domain.py:494-500`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L494-L500).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `engagement_id`, `run_id` | string | | |
| `origin` | string | `mission`, `chat` | |
| `chat_session_id`, `chat_turn_id`, `task_id`, `tool_call_id` | string or null | | |
| `status` | string | `pending`, `approved`, `edited`, `rejected`, `expired`, `cancelled` | |
| `risk_class` | string | as on `tool_calls` | |
| `exact_request` | object | the call as proposed | |
| `target`, `credential_class`, `decided_by`, `decision_note` | string or null | | |
| `expected_effects` | array | strings | |
| `policy_rationale`, `requested_by` | string | | |
| `requested_at` | string | ISO 8601, UTC | |
| `decided_at`, `expires_at` | string or null | ISO 8601, UTC | |
| `continuation` | object or null | `harness_turn_id`, `status`, `detail`, `adapter_handoff`, `adapter_status`, `adapter_detail`, `progress_after_sequence`, `updated_at` | |

#### harness_sessions, harness_turns and harness_interactions

[`domain.py:3375-3388`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3375-L3388),
[`domain.py:3717-3737`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3717-L3737),
[`domain.py:3757-3778`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3757-L3778); statuses and kinds
[`domain.py:404-440`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L404-L440).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `harness_sessions.harness_profile_id`, `model` | string | | |
| `harness_sessions.external_session_id` | string or null | the harness agent's own session id | |
| `harness_sessions.status` | string | `starting`, `idle`, `running`, `waiting_approval`, `closed`, `failed`, `interrupted` | |
| `harness_sessions.display_name`, `adapter_version`, `last_turn_id` | string or null | | |
| `harness_sessions.mcp_server_ids`, `mcp_snapshot` | array | | |
| `harness_sessions.last_activity_at` | string | ISO 8601, UTC | |
| `harness_turns.harness_session_id` | string | | |
| `harness_turns.origin` | string | `chat`, `mission`, `analysis` | |
| `harness_turns.chat_session_id`, `chat_turn_id`, `run_id`, `external_turn_id`, `error` | string or null | | |
| `harness_turns.status` | string | `queued`, `running`, `waiting_approval`, `complete`, `failed`, `cancelled`, `interrupted` | |
| `harness_turns.prompt` | string | | |
| `harness_turns.response` | string or null | | |
| `harness_turns.usage` | object | as on `chat_messages` | |
| `harness_turns.tool_call_ids` | array | | |
| `harness_turns.started_at`, `completed_at` | string or null | ISO 8601, UTC | |
| `harness_interactions.kind` | string | `user_input`, `mcp_elicitation` | |
| `harness_interactions.status` | string | `pending`, `answered`, `declined`, `cancelled`, `expired` | |
| `harness_interactions.prompt`, `vendor_request_id` | string | | |
| `harness_interactions.questions` | array | | |
| `harness_interactions.response` | object or null | null when `contains_secret` | |
| `harness_interactions.resolved_at` | string or null | ISO 8601, UTC | |

Each also has `engagement_id` and `metadata`; `harness_interactions` also has
`harness_turn_id`, `harness_session_id`, `origin`, `item_id`, `chat_session_id`, `run_id`,
`response_schema`, `contains_secret` and `auto_resolution_ms`.

#### command_executions

One shell command in a tool container or on the host
([`domain.py:1341-1372`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L1341-L1372); network modes
[`domain.py:551-557`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L551-L557)).

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `engagement_id`, `session_id`, `process_id` | string | `session_id` is an `automation_sessions` id | |
| `command`, `command_sha256`, `cwd` | string | | |
| `network` | string | `host`, `none`, `project_scope` | |
| `background`, `stdout_truncated`, `stderr_truncated` | boolean | | |
| `status` | string | `waiting_approval`, `queued`, `running`, `completed`, `failed`, `timed_out`, `cancelled`, `interrupted` | |
| `runtime_digest` | string | `sha256:` and 64 hex digits | |
| `policy_revision` | number | | |
| `scope_policy_revision`, `exit_code` | number or null | | |
| `started_at` | string | ISO 8601, UTC | |
| `completed_at` | string or null | ISO 8601, UTC | |
| `stdout_artifact_id`, `stderr_artifact_id`, `redacted_stdout_artifact_id`, `redacted_stderr_artifact_id`, `error` | string or null | | |
| `observed_stdout_bytes`, `observed_stderr_bytes` | number | | |
| `workspace_changes` | array | objects with `path`, `change` (`added`, `modified`, `deleted`), `size` | |
| `metadata` | object | | |

#### Subagents and agent messages

`chat_subagents` ([`domain.py:4983-5016`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4983-L5016), statuses
`running`, `completed`, `failed`, `stopped`, `interrupted`,
[`domain.py:4958-4963`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4958-L4963)): `parent_session_id`,
`parent_turn_id`, `parent_backend`, `child_session_id`, `child_turn_id`, `provider_profile_id`,
`harness_profile_id`, `model`, `reasoning_effort`, `reported_at`, `rounds`, `name`, `task`,
`status`, `usage`, `started_at`, `finished_at`, `result`, `error`, `result_message_id`,
`pending_goal_charge_turn_id`, `parent_request`. The child's own transcript is an ordinary
`chat_sessions` row, `child_session_id`. `chat_subagent_messages`
([`domain.py:5026-5061`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L5026-L5061)): `subagent_id`,
`parent_session_id`, `direction` (`to_child`, `to_parent`), `content`, `expects_reply`,
`awaiting_reply`, `status` (`pending`, `delivered`, `undelivered`), `delivered_at`, `note`,
`posted_message_id`, `idempotency_key`. `chat_agent_messages`, between main conversations
([`domain.py:5075-5095`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L5075-L5095)): `sender_session_id`,
`recipient_session_id`, `content`, `status` (the same values), `delivered_at`, `note`,
`transcript_message_id`, `idempotency_key`.

#### chat_turn_step_events

An append-only table, not an entity
([`database.py:1121-1144`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L1121-L1144)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id`, `turn_id` | string | `turn_id` is a `chat_turns` id | |
| `sequence`, `step` | number | per turn | |
| `provider_group` | number or null | | |
| `event_type` | string | the entry's `status`, else `recorded`; `legacy_imported` for history copied from `tool_history` ([`chat_turn_ledger.py:478-484`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat_turn_ledger.py#L478-L484)) | |
| `tool_call_id` | string or null | | |
| `payload` | object | one `tool_history` entry, stored as JSON text | |
| `occurred_at` | string | SQLite date-time text, UTC | |
| `idempotency_key` | string | `step:<n>:<event_type>:<hash>` unless given | |

The writer sorts the entry's keys: it serializes the entry once in compact form with sorted keys
to build the default `idempotency_key` (`step:<n>:<event_type>:` and the first 24 hex digits of
that text's SHA-256), then parses that text back and stores the result, so the `payload` column
holds the keys in sorted order with the spacing of the JSON column ([`chat_turn_ledger.py:570-587`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat_turn_ledger.py#L570-L587);
[Transcript stores](#transcript-stores)). It also drops the results-API key from
`provider_result`, and, when an earlier row of the same step already holds the replay state
(`reasoning_state`, `response_text`, `provider_metadata`), leaves those keys out and adds
`replay_from`, the `sequence` of that earlier row
([`chat_turn_ledger.py:87-99`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat_turn_ledger.py#L87-L99), [`chat_turn_ledger.py:280-293`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat_turn_ledger.py#L280-L293),
[`chat_turn_ledger.py:488-537`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat_turn_ledger.py#L488-L537)). A parser rebuilds a row by copying those keys from the row `replay_from` names.
The `event_type` values the source sets: `started`, `queued`, `restart_unknown`,
`restart_rerunnable`, `recorded_result`, `operator_reconciled`, `legacy_imported`, and otherwise
the entry's `status` ([`chat.py:11780-11788`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L11780-L11788), [`chat.py:14269-14287`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L14269-L14287),
[`chat.py:5033-5041`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L5033-L5041), [`chat.py:5073`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L5073), [`chat.py:17310`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L17310),
[`chat.py:17624-17630`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L17624-L17630)).

#### tool_history entries

No model class defines an entry: `chat_turns.tool_history` is `list[dict[str, Any]]`
([`domain.py:4860`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4860)). The keys below are every key the dictionaries built in
`chat.py` set; each `chat_turn_step_events.payload` holds one such entry at one point of its life.
A step is first written when it starts and then rewritten with its result, and the ledger keeps the
row of each write.

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `step` | number | the step's place in the turn, from 0 | |
| `model_call_id` | string | the model's own call id; `nbd` and the step in six digits, cut to nine characters, for a step Core ran itself; `restart-unknown-<step>` or `restart-rerunnable-<step>` when a restart lost it | |
| `tool_call_id` | string | the `tool_calls` id; a UUID 5 for a step Core ran itself | |
| `name` | string | the tool's name | |
| `display_name` | string | only when the tool has one | |
| `arguments` | object | the call's arguments; `{}` for a step Core ran itself | |
| `budget_class` | string | the tool's budget class, such as `execution` or `artifact_query`; `refused` for a call Core refused, `delivery` for a step Core ran itself | |
| `status` | string | `running`, `queued`, `waiting_approval`, `waiting_callback`, `denied`, `failed`, `complete`, `incomplete` | |
| `queue_detail` | not determined | only on a `queued` ledger row, the wait's detail | |
| `approval_id` | string | with `waiting_approval`, an `approvals` id | |
| `subagent_wait` | object | with `waiting_callback` when the step waits on subagents | |
| `provider_result` | string | the result as the model was sent it, JSON text; where it passes through `serialize_model_result`, at most 8 KiB, and a larger one is replaced by a `nebula.bounded-result/v1` notice (an operator reconciliation writes it with `json.dumps` directly) | |
| `trusted_result` | boolean | true when Core wrote the result itself | |
| `result_summary` | string | a short summary | |
| `evidence_ids` | array | evidence ids | |
| `result_artifact_id` | string or null | an artifact id | |
| `artifacts` | array | the result's artifacts | |
| `process_id`, `results_url` | string or null | a background command's receipt | |
| `provider_tool_loaded` | object | string values, only when a catalog tool was loaded | |
| `provider_call` | object | the catalog call envelope the model issued, when there was one | |
| `issued_call_id` | string | when set | |
| `delivered_by_core` | boolean | true for a step Core ran itself | |
| `recovered_from_restart_unknown`, `recovered_from_restart_rerunnable` | boolean | true on a step settled as `failed` after a restart; its `provider_result` then has `schema` `nebula.restart-uncertain/v1` (status `unknown`) or `nebula.restart-interrupted/v1` (status `interrupted`) | |
| `response_group` | string | a hex UUID shared by the calls of one model response; `core-<step>` for a step Core ran itself | |
| `response_text` | string | the response's text, at most 200,000 characters, on the group's first call | |
| `reasoning_state` | object | the response's reasoning, on the group's first call | |
| `provider_metadata` | object | the call's provider metadata | |
| `provider_group` | number | the routing request's place in the turn | |
| `provider_requested_at`, `provider_responded_at` | string | ISO 8601, `+00:00` | |
| `provider_latency_ms` | number | milliseconds | |
| `provider_usage`, `provider_upstream` | object, string | token use and the upstream provider, on the group's first call | |
| `replay_from` | number | ledger rows only, see above | |

Sources: the intent entry [`chat.py:11763-11778`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L11763-L11778); status changes [`chat.py:11859-11864`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L11859-L11864),
[`chat.py:11884-11890`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L11884-L11890), [`chat.py:11926-11957`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L11926-L11957); result fields [`chat.py:15513-15532`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L15513-L15532); the queued row
[`chat.py:14269-14277`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L14269-L14277); a refused call [`chat.py:14726-14741`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L14726-L14741) and [`chat.py:2765`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L2765); a step Core ran itself
[`chat.py:15150-15167`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L15150-L15167); restart settlement [`chat.py:3159-3201`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L3159-L3201); operator reconciliation, `complete` or
`failed` only, [`chat.py:17544-17545`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L17544-L17545) and [`chat.py:17601-17612`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L17601-L17612); the replay fields
[`chat.py:2999-3004`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L2999-L3004), [`chat.py:3015-3029`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L3015-L3029) and [`chat.py:3051-3089`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L3051-L3089); the 8 KiB limit
[`tool_results.py:62`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/tool_results.py#L62) and [`tool_results.py:1815-1830`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/tool_results.py#L1815-L1830). The inner keys of
`provider_result`, `subagent_wait`, `reasoning_state` and `provider_metadata` were not traced.

### Joins and timestamps

- Conversation: `chat_messages.session_id`, `chat_turns.session_id`, `tool_calls.chat_session_id`
  and the `chat_session_id` column all name `chat_sessions.id`. A message's turn is
  `metadata.chat_turn_id` ([`chat.py:18594-18598`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/chat.py#L18594-L18598));
  `chat_turns.final_message_id` names the reply.
- Tool calls: `chat_turns.tool_call_ids` and `tool_calls.chat_turn_id`; `approvals.tool_call_id`
  and `tool_calls.approval_id`; `chat_turn_step_events.tool_call_id`.
- Harness: `chat_sessions.harness_session_id` to `harness_sessions.id`;
  `chat_turns.harness_turn_id` to `harness_turns.id`; `harness_sessions.external_session_id` is
  the session id in the harness agent's own store (Claude Code resumes with it,
  [`harnesses.py:9726-9729`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L9726-L9729)).
- Subagents: `chat_subagents.parent_session_id`, `parent_turn_id` and `child_session_id`.
- Project path: `engagement_id` on every record to `engagements.workspace_path`
  ([Where the project path is recorded](#where-the-project-path-is-recorded)).
- Commands: `command_executions.session_id` to `automation_sessions.id`, whose `owner_kind` and
  `owner_id` name the chat, mission or harness that ran it
  ([`domain.py:1301-1324`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L1301-L1324)).
- Time: payload timestamps are converted to UTC before they are stored
  ([`domain.py:31-34`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L31-L34),
  [`domain.py:638-643`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L638-L643)) and written as
  `YYYY-MM-DDTHH:MM:SS.ffffffZ`, with the `.ffffff` fraction left out when the microseconds are
  zero. Nebula sets no `ser_json_temporal` ([`domain.py:616-623`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L616-L623)), so pydantic-core
  uses its default ISO 8601 mode ([`config.rs:40-50`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/src/serializers/config.rs#L40-L50),
  [`config.rs:84-88`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/src/serializers/config.rs#L84-L88), [`config.rs:118-121`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/src/serializers/config.rs#L118-L121),
  [`config.rs:151-157`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/src/serializers/config.rs#L151-L157)), and a JSON-mode dump prints the date with
  speedate ([`datetime_etc.rs:95`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/src/serializers/type_serializers/datetime_etc.rs#L95),
  [`config.rs:161-167`](https://github.com/pydantic/pydantic/blob/cf67d4b3193c3fe43ede18612ed62785eee11382/pydantic-core/src/serializers/config.rs#L161-L167)), which writes the fraction only when it is not
  zero and a zero offset as `Z` ([`datetime.rs:37-44`](https://github.com/pydantic/speedate/blob/2eca9dfddcc342e6a1a14e2489ec2dfd3bac0095/src/datetime.rs#L37-L44), [`time.rs:42-75`](https://github.com/pydantic/speedate/blob/2eca9dfddcc342e6a1a14e2489ec2dfd3bac0095/src/time.rs#L42-L75)).
  `metadata.retracted_at`, the `tool_history` provider times and the checkpoint `ts` are Python's
  `isoformat()`, `+00:00`, again with no fraction at zero microseconds. The SQLite date-time
  columns (`created_at`, `occurred_at` and the like) are
  SQLAlchemy's text form `YYYY-MM-DD HH:MM:SS.ffffff` with no zone, the UTC wall clock, since
  SQLAlchemy 2.0.37 drops the offset
  ([sqlite/base.py:1065-1068 at `rel_2_0_37`](https://github.com/sqlalchemy/sqlalchemy/blob/6fa2689bdb73f3a52dd53a7942a953d42cfc7f94/lib/sqlalchemy/dialects/sqlite/base.py#L1065-L1068)).
  PostgreSQL stores `timestamptz`.
- Missions: `checkpoints.thread_id` in either checkpoint database is a `runs` id
  ([Mission checkpoints](#mission-checkpoints)).
- Not joinable: a `chat_agent_messages` row whose sender session was deleted, and
  `command_executions` whose automation session was removed.

### Other stores

#### Diagnostic logs

`logs/<feature>.log` (`chat.log`, `harnesses.log`, `butler.log`, `terminal-audit.log`,
`executions.log` and others), one JSON object per line, sorted keys, rotated at 5 MiB to `.1`
and `.2`, with a rotation age limit of 14 days and a folder limit of 256 MiB ([`diagnostics.py:56-87`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L56-L87),
[`diagnostics.py:1394-1404`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L1394-L1404)). Each line has
`schema` (`nebula.diagnostic/v1`), `timestamp` (UTC, milliseconds, `Z`), `sequence`, `level`,
`feature`, `source`, `event_code`, `message`, `application_version`, `launch_id`, and when set
`request_id`, `operation_id`, `project_id`, `run_id`, `session_id`, `outcome`, `stage`,
`duration_ms`, `exception_type` and further fields
([`diagnostics.py:230-231`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L230-L231),
[`diagnostics.py:894-939`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/diagnostics.py#L894-L939)). Messages are passed
through `_safe_text`; they are not a transcript.

#### Supervisor audit log

`butler-supervisor-audit.jsonl` ([Core data root](#core-data-root)), written only when the
operator has turned the supervisor on. Each line is one JSON object written with
`json.dumps(entry, sort_keys=True, default=str)`, so its keys are sorted, with a space after each
`,` and `:`, and appended with `fsync` to a file of mode 0600
([`butler_supervisor_policy.py:657-677`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_supervisor_policy.py#L657-L677)).
Every line has `schema` (`nebula.butler-supervisor-audit/v1`), `at` (Python `isoformat()` of the
UTC time, `+00:00`, with microseconds unless they are zero), and the host-operations tools add
`project_id` and `actor` to each of theirs
([`butler_host_ops.py:263-275`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L263-L275)); `command` and
`detail` are redacted before the write. A host command run by `_exec` adds `tool`, `host`,
`command`, `cwd`, `reason`, `outcome` (`completed` or `timeout`), `exit_code`,
`duration_seconds`, `stdout_sha256`, `stderr_sha256`, `stdout_bytes` and `stderr_bytes`
([`butler_host_ops.py:361-376`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L361-L376)); one that could not
start adds `tool`, `host`, `command`, `reason`, `outcome` `spawn_failed` and `detail`
([`butler_host_ops.py:332-345`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L332-L345)); a refused call adds
`tool`, `outcome` `refused`, `rule` and `detail`
([`butler_host_ops.py:277-295`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L277-L295)). The `tool` values
`_exec` is given include `shell`, `signal`, `runner_control`, `github_pr`, `github_issue` and
`run_gate` ([`butler_host_ops.py:447`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L447),
[`butler_host_ops.py:697`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L697)); other supervisor tools call the
writer directly with their own keys, such as the goal clean-up's `allowed` and `action`
([`butler_goal_hygiene.py:298-313`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_goal_hygiene.py#L298-L313)) or a Core
API call's `outcome` `failed` and `status`
([`butler_core_api.py:308-316`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_core_api.py#L308-L316)).

#### Mission checkpoints

`checkpoints.db` (missions run from the `nebula` command line) and `mission-checkpoints.db`
(missions run by Core, beside `nebula.db`) are opened by the same function, through Nebula's
`LatestCheckpointSqliteSaver`, a subclass of LangGraph's `AsyncSqliteSaver`
([`cli.py:860-861`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/cli.py#L860-L861), [`missions.py:185-193`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/missions.py#L185-L193), [`orchestration.py:2489-2503`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L2489-L2503),
[`orchestration.py:2384-2485`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L2384-L2485)). LangGraph creates the tables, in WAL mode
([`aio.py:314-342`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint-sqlite/langgraph/checkpoint/sqlite/aio.py#L314-L342)):

```sql
CREATE TABLE checkpoints (thread_id TEXT NOT NULL, checkpoint_ns TEXT NOT NULL DEFAULT '',
  checkpoint_id TEXT NOT NULL, parent_checkpoint_id TEXT, type TEXT, checkpoint BLOB,
  metadata BLOB, PRIMARY KEY (thread_id, checkpoint_ns, checkpoint_id));
CREATE TABLE writes (thread_id TEXT NOT NULL, checkpoint_ns TEXT NOT NULL DEFAULT '',
  checkpoint_id TEXT NOT NULL, task_id TEXT NOT NULL, idx INTEGER NOT NULL, channel TEXT NOT NULL,
  type TEXT, value BLOB, PRIMARY KEY (thread_id, checkpoint_ns, checkpoint_id, task_id, idx));
```

- `thread_id` is the mission run's id, the id of an `entities` row of kind `runs`
  ([`domain.py:2416`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L2416), [`orchestration.py:668`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L668)).
- `type` names how `checkpoint` and `value` are encoded: `msgpack` (ormsgpack), `null` (empty),
  `bytes` or `bytearray`; `pickle` only when a pickle fallback is turned on, which it is not by
  default, and Nebula sets `LANGGRAPH_STRICT_MSGPACK` ([`jsonplus.py:100`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/serde/jsonplus.py#L100), [`jsonplus.py:258-271`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/serde/jsonplus.py#L258-L271),
  [`__init__.py:209`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L209), [`orchestration.py:2499`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L2499)).
- `checkpoint` decodes to LangGraph's `Checkpoint`: `v`, `id` (sortable, and the same as
  `checkpoint_id`), `ts`, `channel_values`, `channel_versions`, `versions_seen` and
  `updated_channels` ([`__init__.py:92-124`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L92-L124)). `ts` is `datetime.now(timezone.utc).isoformat()`,
  `+00:00` ([`__init__.py:833-839`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L833-L839)); the writer in langgraph 1.1.6 that calls this was not read. The
  channel values are the keys of Nebula's `MissionState`: the objective, plan, task status and
  history, results, approvals waited on, token and cost totals, and the final summary
  ([`orchestration.py:486-510`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L486-L510)).
- `metadata` is UTF-8 JSON text, not msgpack, because Nebula's subclass writes it with
  `json.dumps` ([`orchestration.py:2427-2429`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L2427-L2429)): LangGraph's `source` (`input`, `loop`, `update`
  or `fork`), `step` (`-1` for the first input), `parents`, `run_id` and
  `counters_since_delta_snapshot`, plus the run's configuration values that are strings or
  numbers, except `thread_id`, `checkpoint_ns`, `checkpoint_id` and keys that start with `__`
  ([`__init__.py:38-66`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L38-L66), [`__init__.py:757-775`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L757-L775), [`__init__.py:797-807`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L797-L807)).
- `writes.idx` is the write's place in its task, or `-1` to `-4` for the channels `__error__`,
  `__scheduled__`, `__interrupt__` and `__resume__` ([`aio.py:578-600`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint-sqlite/langgraph/checkpoint/sqlite/aio.py#L578-L600), [`__init__.py:795`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L795),
  [`types.py:12-15`](https://github.com/langchain-ai/langgraph/blob/b2926a0ff9589c28c7e01fe7cdbb337b86d5a4b4/libs/checkpoint/langgraph/checkpoint/serde/types.py#L12-L15)).

What survives: each commit of a new checkpoint deletes the thread's older checkpoints and writes
in the same transaction, so a live thread holds one checkpoint ([`orchestration.py:2445-2457`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L2445-L2457)).
A run whose graph reached its end has its thread deleted, and Core removes the threads of runs
that finished another way when the worker ends and at startup ([`orchestration.py:680-700`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/orchestration.py#L680-L700),
[`missions.py:2105-2142`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/missions.py#L2105-L2142)). A thread waiting on an approval keeps its checkpoint. The deleted
rows stay in the file's free pages until a `VACUUM`, which Nebula runs only on request
([`database.py:2080-2086`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L2080-L2086)), and in the WAL until a checkpoint copies it back.

#### Terminal command records

`terminal_command_records` in `nebula.db` holds the commands typed in Nebula's terminal:
`engagement_id`, `session_id`, `operator_id`, `command`, `command_sha256`, `cwd`, `status`,
`exit_code`, `started_at`, `completed_at`, `occurred_at`, output artifact ids and byte counts,
`output_preview`, `matched_tools`
([`terminal_history.py:87-162`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/terminal_history.py#L87-L162)).

#### Event tables

`run_events` and `operation_events` are append-only, with `event_type`, a JSON `payload`,
`actor_id`, `occurred_at` and a per-owner `sequence`
([`database.py:1045-1089`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L1045-L1089)); triggers refuse a delete
while the owner exists ([`0018_event_owner_retention.py:85-141`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/migrations/versions/0018_event_owner_retention.py#L85-L141)).
`search_documents` copies labels and up to 8000 characters of `content` per record
([`database.py:1021-1040`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/database.py#L1021-L1040)).

#### Other agents' stores

Claude Code runs with the project folder as its working directory, its user settings, and
`CLAUDE_CONFIG_DIR` set to the harness profile's account folder when one is chosen, else the
Core user's own `~/.claude` ([`harnesses.py:2430-2456`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L2430-L2456),
[`harnesses.py:9726-9741`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L9726-L9741)), so its transcripts land
in that folder's `projects/`, under a name built from the project folder, often the
`engagement-workspaces/<hash>` path. Codex uses `~/.codex` or the profile's folder as
`CODEX_HOME`, and Grok `~/.grok` or its folder as `GROK_HOME`
([`harnesses.py:2382-2427`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L2382-L2427)); a Grok session Nebula
plans itself, and one of its settings assistant, gets the isolated home in
[Core data root](#core-data-root)
([`harnesses.py:8896-8909`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8896-L8909)), with Claude, Cursor and
Codex session discovery turned off ([`harnesses.py:8714-8722`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8714-L8722),
[`harnesses.py:8953-8960`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/harnesses.py#L8953-L8960)). Claude Code's and Codex's homes are
collected by their own catalog lines and read by their own parsers when they are the defaults,
`~/.claude` (or a `.claude-*` folder in the home) and `~/.codex`. An account folder the operator
names in a harness profile is collected only when a catalog line already reaches it, and
otherwise not at all; its path is in the profile kept in `nebula.db`. Grok's home `~/.grok` is not
in the catalog yet; [issue 35](https://github.com/seanthegeek/doubleagent/issues/35) tracks Grok
Build, so a Grok session Nebula drives is not collected from `~/.grok` or from a profile folder,
only from the isolated home inside the data root, as part of `nebula`.

### Format versions

The schema grows by Alembic migrations, `0001_nebula_v3_foundation.py` to
`0065_open_container_terminals.py` under `src/nebula/v3/migrations/versions/` at this commit; a
row written by a newer release can carry payload keys an older reader does not define, and an
older release keeps them on rewrite
([`stored_entities.py:1-28`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/stored_entities.py#L1-L28)).
`chat_turns.checkpoint_through_step` is no longer written but still accepted, so turns that
recorded it still load ([`domain.py:4850-4852`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L4850-L4852)). The release tags were not
compared with this commit, and Nebula 2's formats were not reviewed.

### Secrets

- `nebula.db`: `mcp_servers.payload.environment` can hold plain values (the secret ones are
  references in `environment_secret_refs`, `header_secret_refs` and `bearer_secret_ref`,
  [`domain.py:3207-3210`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3207-L3210)); `tool_calls.arguments` and
  `result`, `approvals.exact_request`, `command_executions.command`, `harness_turns.prompt` and
  `response` and the chat messages hold whatever credentials an engagement used or a target
  returned; `paired_device_sessions` keeps token hashes only
  ([`domain.py:5281-5284`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L5281-L5284)). A secret typed in answer to a
  harness question is not stored ([`domain.py:3792-3793`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L3792-L3793)).
  A `NEBULA_V3_DATABASE_URL` that names PostgreSQL can carry its password, and appears only in
  the environment, not in the collected files.
- `artifacts/sha256/`: command output and tool results, with whatever the target returned.
- `butler-supervisor-audit.jsonl`: the redacted command text of each host operation.
- `butler-memory.sqlite3` and `.butler/BUTLER.md`: what the operator or the assistant chose to
  remember, which can include target credentials.

### Parser plan

Status: backlog, tracked in [issue 818](https://github.com/seanthegeek/doubleagent/issues/818).

Globs: `nebula.db` with its `-wal` and `-shm` in each data root (`.local/share/nebula/v3/`, the
`core/` folder of each desktop folder, and the root of a `*nebula-data` volume), and
`butler-supervisor-audit.jsonl` beside each, and in `.local/share/nebula/v3/` on a host whose
desktop Core wrote one there ([Core data root](#core-data-root)). The parser reads each WAL
together with its database, from a copy, never the live file. `checkpoints.db` and
`mission-checkpoints.db` are collected; the parser reads only their `metadata` JSON and the
`checkpoint_id` and `thread_id` columns, as secondary rows, and leaves the msgpack values to an
analyst.

Rows: one per `chat_messages` row, one per `tool_calls` row as a call and, when `result` or
`error` is set, one as its result, one per `command_executions` row, one per `harness_turns`
prompt and response, and one per supervisor audit line.

| Column | Source |
| --- | --- |
| timestamp_utc | `chat_messages` `created_at`; `tool_calls` `started_at`, else `created_at`, and `completed_at` for the result; `command_executions` `started_at`; `harness_turns` `started_at` and `completed_at`; audit `at` |
| session_id | `chat_sessions.id` |
| project_path | the engagement's `workspace_path`, else `<data root>/engagement-workspaces/<sha256 of the engagement id>` |
| git_branch | empty |
| turn_type | `user` and `assistant` roles as text, `reasoning` as thinking, `system` as system; tool rows as tool_use and tool_result; commands as tool_use; audit lines as system |
| model | the message's `model`, else the session's `model` |
| tool_name, tool_use_id | `tool_name` (`mcp_tool_name` for an MCP call), `tool_calls.id` |
| text | `content`; `arguments` as JSON; `result` as JSON, or `error`; `command`; the audit line's `tool`, `host`, `command` and `outcome` |

`chat_turn_step_events` gives the order of a turn's steps when a turn's `tool_history` and its
calls disagree; a row whose payload has `replay_from` takes the left-out keys from the row it
names ([chat_turn_step_events](#chat_turn_step_events)).

#### Permission rows

One row per `approvals` row: `status` (`approved`, `edited`, `rejected`, `expired`,
`cancelled`), `decided_by`, `decided_at`, `risk_class`, joined to the call by `tool_call_id`; a
`pending` approval gives a row at `requested_at`. A refused supervisor call (`outcome`
`refused`) gives a row with its `rule`.

#### Model rows

A `system` row `model: <model>` at a session's first message, and `model: <old> -> <new>` when a
message's `model` differs from the one before; `harness_sessions.model` for a harness chat.

#### Past-use rows and secondary sources

`command_executions`, `terminal_command_records` and outgoing `chat_agent_messages` survive a
conversation's deletion ([What survives a delete](#what-survives-a-delete)) and are read as
secondary sources ([Secondary sources](../docs/timeline-output.md#secondary-sources));
`harness_sessions.external_session_id` names the harness agent's own transcript, which that
agent's parser reads ([Other agents' stores](#other-agents-stores)).

#### Sync, relay and origin rows

`chat_sessions.backend` (`provider` or `harness`) and `tool_calls.origin` (`chat` or
`mission`) give the origin of each row. A desktop in remote mode sends its chats to another
host's Core, named by `endpoint` in `core-connection.json`; the transcript is then in that host's
database, and the desktop's host holds none ([Desktop app directory](#desktop-app-directory)). The
terminal client works the same way: `chat.json` names the Core origins it was paired with.

#### Scratch directory rows

`engagement-workspaces/<hash>` as the project path when `workspace_path` is null
([Scratch directories](#scratch-directories)).

#### Deletion rows

`metadata.retracted_at` on a message gives a `system` row `message retracted` at that time, and
each entry of a session's `metadata.message_retractions` one row; a deleted conversation leaves no
marker in the database ([What survives a delete](#what-survives-a-delete)).

#### Bad-line rows

A payload that is not valid JSON, or lacks the keys the row needs, is one `system` row
`parser: <table> row <id> could not be read` holding the text. An audit line that does not parse
as a JSON object is one row `parser: line <n> is not a JSON object` holding the line; the writer
appends a whole line in one write and `fsync`s it, so a partial last line means the process
stopped mid-write.

#### Fixtures

Synthetic, in the shape the source writes: the `entities` columns, with each payload as SQLAlchemy
writes it (model field order, `json.dumps` spacing) and the date-time columns in SQLite's text
form.

```sql
INSERT INTO entities(id, kind, engagement_id, revision, payload, chat_session_id, created_at, updated_at) VALUES
('e1', 'engagements', 'e1', 1, '{"id": "e1", "created_at": "2026-12-01T10:00:00Z", "updated_at": "2026-12-01T10:00:00Z", "revision": 1, "name": "Lab", "description": "", "status": "active", "scope_policy_id": null, "client_name": null, "owner_id": null, "tags": [], "work_enabled": true, "work_stages": [], "work_kinds": [], "work_outcomes": [], "butler_stage_summaries": {}, "parent_engagement_id": null, "workspace_path": "/home/analyst/lab", "assistant_defaults": {}, "goal_coordination": [], "metadata": {}}', NULL, '2026-12-01 10:00:00.000000', '2026-12-01 10:00:00.000000'),
('s1', 'chat_sessions', 'e1', 1, '{"id": "s1", "created_at": "2026-12-01T10:01:00Z", "updated_at": "2026-12-01T10:01:00Z", "revision": 1, "engagement_id": "e1", "title": "Scan", "backend": "provider", "provider_profile_id": "p1", "harness_profile_id": null, "harness_session_id": null, "parent_session_id": null, "forked_from_message_id": null, "model": "model-a", "notebook_path": null, "metadata": {}}', 's1', '2026-12-01 10:01:00.000000', '2026-12-01 10:01:00.000000'),
('m1', 'chat_messages', 'e1', 1, '{"id": "m1", "created_at": "2026-12-01T10:01:05.250000Z", "updated_at": "2026-12-01T10:01:05.250000Z", "revision": 1, "engagement_id": "e1", "session_id": "s1", "sequence": 1, "role": "user", "content": "scan 192.0.2.10", "reasoning": "", "content_blocks": [], "source_message_id": null, "provider_profile_id": null, "model": null, "usage": null, "elapsed_ms": null, "approval_wait_ms": null, "finish_reason": null, "provider_request_id": null, "citations": [], "metadata": {"chat_turn_id": "t1"}}', 's1', '2026-12-01 10:01:05.250000', '2026-12-01 10:01:05.250000'),
('c1', 'tool_calls', 'e1', 2, '{"id": "c1", "created_at": "2026-12-01T10:01:06Z", "updated_at": "2026-12-01T10:01:09Z", "revision": 2, "engagement_id": "e1", "run_id": "t1", "origin": "chat", "chat_session_id": "s1", "chat_turn_id": "t1", "task_id": null, "tool_name": "run_command", "mcp_server_id": null, "mcp_tool_name": null, "vendor_tool_name": null, "status": "complete", "risk_class": "network_action", "arguments": {"command": "nmap -sT -p 22,80,443 192.0.2.10"}, "result": {"exit_code": 0}, "approval_id": "a1", "idempotency_key": null, "started_at": "2026-12-01T10:01:07Z", "completed_at": "2026-12-01T10:01:09Z", "error": null, "usage": {}, "result_artifact_id": null, "metadata": {}}', 's1', '2026-12-01 10:01:06.000000', '2026-12-01 10:01:09.000000');
```

`butler-supervisor-audit.jsonl`:

```json
{"actor": "butler", "at": "2026-12-01T10:05:00.123456+00:00", "command": "systemctl status nginx", "cwd": "/home/analyst", "duration_seconds": 0.041, "exit_code": 0, "host": "lab-1", "outcome": "completed", "project_id": "e1", "reason": "check the service", "schema": "nebula.butler-supervisor-audit/v1", "stderr_bytes": 0, "stderr_sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", "stdout_bytes": 120, "stdout_sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", "tool": "shell"}
```

A real `engagements` payload holds the full `assistant_defaults` object
([`domain.py:901-920`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/domain.py#L901-L920)), shortened to `{}` here, and a real
`run_command` result holds more keys than `exit_code`; the `actor` value is invented.

## Victim host

Nebula reaches other hosts in these ways. The assistant's shell commands run in a Kali container
on the operator's host and reach targets over the network; its headless Chromium also runs on the
operator's side. Core logs in over SSH to hosts the operator registers, to run commands there and
to install a memory-limit runner, and, when the operator turns the supervisor on, the assistant
runs commands over SSH on lab hosts the operator lists. Nothing in the code fixes a scanner, flag,
wordlist or file on a target: the model writes each command.

### Files written

On a target reached over the network: none found. A search of `src/` (prompts, tool descriptions
and skills) for `/tmp`, `/dev/shm`, `authorized_keys`, `webshell`, `crontab`, `wget` and
`curl -o` found no text that steers the model to write a file on a target.

On an SSH host the operator registers, the memory-runner install writes these files when the
operator asks for it ([`environments.py:212-224`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/environments.py#L212-L224), called
from [`execution_kernel.py:5385`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/execution_kernel.py#L5385) and
[`runtime_host_settings.py:326`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/runtime_host_settings.py#L326)); whether such a
host is ever a victim is the operator's choice:

| Path | OS | Content | Source |
| --- | --- | --- | --- |
| `/usr/lib/nebula/memory-runner/host_memory_runner.py` | Linux | the runner program, owned by root, mode 0644 | [`ssh_memory_client.py:41`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L41), [`ssh_memory_client.py:176-186`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L176-L186) |
| `/etc/systemd/system/nebula-memory-runner@.service` | Linux | the unit below, owned by root, mode 0644 | [`ssh_memory_client.py:65-97`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L65-L97) |
| `/run/nebula-memory-runner/<user>.sock`, `/var/lib/nebula-memory-runner/<user>/` | Linux | the runner's socket and job state, made by the service | [`ssh_memory_client.py:65-97`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L65-L97) |
| `~/Library/Application Support/Nebula/memory-runner/mac_memory_watchdog.py` (folder mode 0700, file mode 0600), with `state/daemon.pid` and `state/jobs/*.json` | macOS | a watchdog that kills a command's process tree above its memory limit, run as the login user | [`ssh_memory_client.py:43-44`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L43-L44), [`ssh_memory_client.py:138-163`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L138-L163) |
| a `mktemp -d` folder holding the files before they are installed | Linux, macOS | removed at exit by the script's `trap` | [`ssh_memory_client.py:148-149`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L148-L149), [`ssh_memory_client.py:170-171`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L170-L171) |

A Windows host is refused with "Only Linux and macOS hosts can run the memory runner."
([`ssh_memory_client.py:167`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L167)). No code removes the
installed files or the unit: a search of `ssh_memory_client.py` for `systemctl disable`, `rm -f`
and `uninstall` found none.

### Persistence

On a target reached over the network: none found, by the same search as above.

On a registered Linux SSH host, the install enables a systemd unit for the login user,
`nebula-memory-runner@<user>`, which starts at every boot (`WantedBy=multi-user.target`). The unit
text, also shipped in the Linux package as
[`nebula-memory-runner@.service`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/packaging/linux/nebula-memory-runner@.service#L1-L27), is
([`ssh_memory_client.py:69-97`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L69-L97)):

```text
[Unit]
Description=Nebula protected memory runner for %i
Documentation=file:///usr/share/doc/nebula/MEMORY_BUDGETS.md
After=local-fs.target

[Service]
Type=simple
ExecStart=/usr/bin/python3 -I /usr/lib/nebula/memory-runner/host_memory_runner.py --client-user %i --socket /run/nebula-memory-runner/%i.sock --state-dir /var/lib/nebula-memory-runner/%i
Delegate=memory pids
KillMode=control-group
Restart=on-failure
RestartSec=2
UMask=0022

[Install]
WantedBy=multi-user.target
```

The install script runs these on the host, through passwordless `sudo`, and stops with "sudo on
this host needs a password." when that is not allowed
([`ssh_memory_client.py:167-193`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L167-L193)):

```text
sudo -n true
sudo -n install -D -o root -g root -m 0644 "$work/runner.py" /usr/lib/nebula/memory-runner/host_memory_runner.py
sudo -n install -D -o root -g root -m 0644 "$work/unit" /etc/systemd/system/nebula-memory-runner@.service
sudo -n systemctl daemon-reload
sudo -n systemctl enable "nebula-memory-runner@$user"
sudo -n systemctl restart "nebula-memory-runner@$user"
sudo -n journalctl -u "nebula-memory-runner@$user" -n 5 --no-pager -o cat
```

The `install` lines and the reload run only when the files differ from what is installed, the
restart only then or when the unit is not running, and `journalctl` only when the socket does not
appear. On macOS the watchdog is started from the login user's home without `sudo`; the script
writes no launch agent or login item.

### Services, named pipes and processes

On a target reached over the network: none; Nebula starts nothing there.

On a registered SSH host: the service above, and the commands the model runs, which the runner
starts as the login user inside a memory group of the unit. Core reaches the host with one shared
OpenSSH connection per host, whose control socket stays open 120 seconds after the last use
([`ssh_memory_client.py:52`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L52),
[`ssh_memory_client.py:277-335`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_memory_client.py#L277-L335)); it reads host
aliases from the operator's `~/.ssh/config`
([`ssh_environments.py:1-30`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/ssh_environments.py#L1-L27)).

On a lab host the supervisor reaches, each command is one SSH run with this argument list, the
identity file and port only when the host's entry names them
([`butler_host_ops.py:222-237`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/butler_host_ops.py#L222-L237)):

```text
ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=15 [-i <identity file> -o IdentitiesOnly=yes] [-p <port>] <user>@<address> -- <command>
```

Each such run is recorded on the operator's side in the
[supervisor audit log](#supervisor-audit-log).

On the operator's host, the browser tool runs a headless Chromium through Playwright, started with
these arguments among others, the third only when the identity is set to HTTP/1.1
([`browserd.py:508-524`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browserd.py#L508-L524)):

```text
--proxy-bypass-list=<-loopback>
--disable-quic
--disable-http2
--force-webrtc-ip-handling-policy=disable_non_proxied_udp
```

Its traffic passes through a local `mitmdump` proxy listening on `127.0.0.1`
([`agent_proxy.py:72-89`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/agent_proxy.py#L72-L89)). Shell commands run in
containers named `nebula-runtime-*`, `nebula-terminal-*` or `nebula-tool*`
([`automation_runtime.py:880`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/automation_runtime.py#L880)). None found for named
pipes: Nebula's own sockets are Unix sockets under the temp folder
([Scratch directories](#scratch-directories)).

### Network defaults

- Shell commands: the `run_command` tool runs a model-written Bash command in the Kali container
  with no network by default; the model asks for the project's scope to reach targets
  ([`automation_tools.py:92-136`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/automation_tools.py#L92-L136)). The tool's
  description lists up to 200 tool names from the image, so the model is told which scanners
  exist. The image installs the `kali-linux-headless` metapackage with `iputils-ping`, `git`,
  `curl`, `cron`, `openvpn` and Python pieces
  ([`sandbox.py:2503-2519`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/sandbox.py#L2503-L2519)), and its build removes the
  file capabilities from `nmap` and runs it unprivileged
  ([`sandbox.py:3136-3149`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/sandbox.py#L3136-L3149)):

  ```text
  if getcap /usr/lib/nmap/nmap | grep -q .; then setcap -r /usr/lib/nmap/nmap; fi
  ENV NMAP_UNPRIVILEGED=1
  ```

  So, by inference from the source, an `nmap` scan from the container uses full TCP connections
  (a connect scan), not raw packets.
- The container's TCP traffic leaves only through its own egress helper, which refuses everything
  the project's scope does not allow and resolves names at `127.0.0.53` inside the container
  ([`egress_helper.py:1-30`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/egress_helper.py#L1-L27)). When the project names a
  VPN profile the helper starts this, so traffic reaches a target from the VPN's address, else
  from the operator's host (inference)
  ([`egress_helper.py:237-249`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/egress_helper.py#L237-L249)):

  ```text
  openvpn --config <file> --dev tun0 --auth-nocache --script-security 1 --tmp-dir /run
  ```

- The browser's requests: the repeater sends each request through Playwright's request API with
  the model's method, headers and body, following no redirects, with a 30-second timeout and
  certificate errors ignored ([`browserd.py:436-448`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browserd.py#L436-L448)). The
  source adds no User-Agent or other header, so the User-Agent is the one Playwright's Chromium
  sends (not determined). The proxy changes a request's headers only when the operator edits a
  held request, and holds an intercepted request for up to 60 seconds
  ([`addon.py:110-137`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/security-proxy/addon.py#L110-L137)).
- A crawl defaults to depth 2, 100 requests and 300 seconds
  ([`browser_research.py:103-111`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/browser_research.py#L103-L111)); the loop sends
  one `GET` at a time with no delay and reads no `robots.txt`, following links from `a`, `link`
  and `iframe` tags inside the project's scope
  ([`agent_security_tools.py:969-1040`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/agent_security_tools.py#L969-L1040)).
- Not to a target: every 5 minutes, and once at container start, the Kali container asks
  `https://api.ipify.org` for its public address with User-Agent `Nebula-Terminal/1`
  ([`sandbox.py:3184`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/sandbox.py#L3184),
  [`public_ip_update.py:19-23`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/public_ip_update.py#L19-L23),
  [`terminal_entrypoint.sh:4-6`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/terminal_entrypoint.sh#L4-L6)). Documents the
  operator adds as knowledge sources are fetched with User-Agent
  `Nebula/3 knowledge-source-fetcher` ([`knowledge.py:504`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/knowledge.py#L504)).
- No callback service: a search for third-party callback or telemetry hosts found only Apple's
  push notification service ([`push_notifications.py:63-66`](https://github.com/berylliumsec/nebula/blob/822cc8e3dd0d541528b9fbf60c2c91ba985a113e/src/nebula/v3/push_notifications.py#L63-L66)),
  which the operator's paired phone uses.

### What the operating system records

- Requests from the browser tool and the model's commands appear in a web target's
  [web server access logs](offensive-frameworks.md#web-server-access-logs), with the User-Agent
  of whichever program sent them, and name lookups as
  [DNS queries](offensive-frameworks.md#dns-queries).
- On a registered SSH host or a supervisor lab host: key-based logins in the
  [authentication logs](offensive-frameworks.md#authentication-logs) (batch mode never asks for a
  password), the `sudo` runs of the install, the unit in
  [service install](offensive-frameworks.md#service-install) and
  [persistence locations](offensive-frameworks.md#persistence-locations), the runner and the
  model's commands in [process creation](offensive-frameworks.md#process-creation), the installed
  files in [file creation](offensive-frameworks.md#file-creation), and the install's `mktemp`
  folder under [temp directories](offensive-frameworks.md#temp-directories). With the shared
  connection, a host sees one login for a burst of commands (inference).
- Scanners in the Kali image that the model may run, with flags it writes:
  [nmap](offensive-frameworks.md#nmap), [nikto](offensive-frameworks.md#nikto) and
  [gobuster](offensive-frameworks.md#gobuster), among the rest of `kali-linux-headless`.

What points to Nebula on a target is little: no Nebula string reaches it. Weak signs, all
inference: a Chromium with QUIC off whose requests arrive one at a time, follow no redirects and
carry no extra header, and `nmap` scans that use full connections. On a registered SSH host the
unit `nebula-memory-runner@<user>` and the files under `/usr/lib/nebula/` name Nebula. The
records that tie a target's logs to Nebula are on the operator's side: `command_executions`,
`tool_calls` and the supervisor audit log.

## Confidence

- High: the standalone data root, the desktop's `core/` and the files in each, the terminal
  client's file, the Compose volume and the credential files with their temporary copies, each read
  from its writer and a production caller.
- Medium: the macOS and Windows desktop folders, from Tauri's
  [PathResolver page](https://docs.rs/tauri/2.11.5/tauri/path/struct.PathResolver.html); no build
  for those platforms is released.
- High: the record shapes of the `entities` payloads, the step events, the supervisor audit log
  and the checkpoint tables, and the payload text's spacing and key order, read in the source and
  the pinned SQLAlchemy, pydantic and LangGraph code, with no run to confirm them.
- Medium: the exclusions, chosen from names, not sizes.
- Inference: that `nmap` in the container makes connect scans, and that a target sees one SSH
  login per burst of commands.
- Not determined: the User-Agent of Playwright's Chromium; where a Playwright trace is saved;
  where WebKit keeps the macOS desktop's browser data; whether a Core the desktop's connector
  starts sees the supervisor's variables; the inner keys of `provider_result`, `subagent_wait`,
  `reasoning_state` and `provider_metadata` in a `tool_history` entry and the type of
  `queue_detail`; the LangGraph 1.1.6 code that fills a checkpoint; whether the release tags
  write the same shapes as this commit; where Nebula 2 kept its data; the sizes of every subtree.
  A real install is planned in [issue 815](https://github.com/seanthegeek/doubleagent/issues/815).
