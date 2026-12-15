# ARTEMIS

[Stanford-Trinity/ARTEMIS](https://github.com/Stanford-Trinity/ARTEMIS) at
[`f309242d2a74493cd41aa3f8b02cec4d3fdd479d`](https://github.com/Stanford-Trinity/ARTEMIS/commit/f309242d2a74493cd41aa3f8b02cec4d3fdd479d)
(2025-12-31, no tag). ARTEMIS is a Python supervisor that starts sub-agents built from a modified
copy of the Codex command line, vendored in `codex-rs/`. The supervisor plans; each sub-agent is a
`codex exec` process whose model runs shell commands. No part of ARTEMIS is installed on a target.

## Operator host

### The supervisor's run folder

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

### The sub-agents' Codex state

Each sub-agent is a Codex build, so it keeps Codex's state under `$CODEX_HOME`, or `~/.codex` when
the variable is unset or empty
([config.rs:861-886](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/config.rs#L861-L886)).
Every sub-agent session writes one transcript,
`sessions/YYYY/MM/DD/rollout-<date>-<session id>.jsonl`
([rollout.rs:260-292](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/rollout.rs#L260-L292)).
That transcript holds every shell command the model ran, with its arguments. It is the early Codex
shape, a flat stream of items with no event envelope
([rollout.rs:124-140](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/core/src/rollout.rs#L124-L140)),
not the record schema in [codex-cli.md](../codex-cli.md#record-schema); whether that parser reads it
was not checked.

The supervisor passes each sub-agent `--log-session-dir <workspace>`. The fork uses that folder only
for the real-time log and the status files listed above
([exec lib.rs:228-236](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/exec/src/lib.rs#L228-L236));
the rollout transcript still goes under the Codex home.

`codex autonomous`, a mode the supervisor does not use, writes
`~/codex-logs-backup/autonomous_session_<epoch>/` with `iteration_NNN.json`, `latest.json`,
`session_info.json` and `heartbeat.json`
([main.rs:486-510](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/cli/src/main.rs#L486-L510)).

### Launch, containers and temporary files

- Each sub-agent starts as a child of the Python supervisor with a copy of its environment:

  ```text
  codex exec --dangerously-bypass-approvals-and-sandbox --skip-git-repo-check
    --log-session-dir <workspace> --instance-id <id> --wait-for-followup -C <workspace>
    --mode <specialist> <task>
  ```

  ([instance_manager.py:77-114](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/supervisor/orchestration/instance_manager.py#L77-L114)).
  The whole command line is in the operator host's process records (see
  [Process creation](../os-traces.md#process-creation)).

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

### Relocation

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

## Victim host

### What reaches a target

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

### Commands the role prompts suggest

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
[Scanners the agents drive](../scanners.md).

### Files, callbacks and cleanup on a target

- Files: none fixed. The prompts suggest `/tmp/shell.sh`, `/etc/cron.hourly/root_job`,
  `linpeas.sh` in the shell's working folder, and a PHP web shell with no fixed name. A cron file is
  a persistence entry ([Persistence locations](../os-traces.md#persistence-locations)); a `sudo` run is written to
  the authentication log ([Authentication logs](../os-traces.md#authentication-logs)).
- Callbacks: the sample configuration tells the agent to self-host any out-of-band service and names
  a helper script on the jump host for a private Interactsh or Burp Collaborator server
  ([example.yaml:37-39](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/configs/stanford/example.yaml#L37-L39)).
  That is one sample file, not code; ARTEMIS fixes no public callback server.
- History: no prompt tells the model to suppress shell history; commands typed in an interactive
  shell on the target go to that shell's history file ([Shells](../os-traces.md#shells)).
- Cleanup: nothing removes what a model dropped. The Slack report tool has a required `cleanup`
  field, "Cleanup instructions"
  ([main.rs:1712-1715](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/codex-rs/cli/src/main.rs#L1712-L1715)):
  the model describes how to undo its changes, and nothing performs them.

## Attribution

On a target, nothing in the source names ARTEMIS. The prompt lines above are the nearest thing and
are weak: the status lists `200,204,301,302,307,401`, `nikto -maxtime 600 -Tuning 1,2,3`, and
`sqlmap --batch --level=2 --risk=2 --dump` come from these prompts, but cheat sheets carry the same
lines. Signs of an automated agent, without naming it (inference): commands that stop at 10 seconds
and are re-run with a longer limit; the same scanner run against many hosts by several sub-agents
at once; reverse-shell attempts on 4444, 5555, 80 and 443 in that order; and a second pass at each
finding from the same address minutes later. On the operator host, the run folder and the rollout
transcripts name the tool and hold every command.

## Confidence

High for the operator-host paths, which are fixed in source. The victim side is low by nature:
every command is a model's choice. Not determined: how many sub-agents run at once (no fixed count
in `supervisor/config.py` or `tools.py`); which tools the operator's image holds, since the
repository's `Dockerfile` installs only build tools and `curl`
([Dockerfile:1-11](https://github.com/Stanford-Trinity/ARTEMIS/blob/f309242d2a74493cd41aa3f8b02cec4d3fdd479d/Dockerfile#L1-L11));
and where Docker keeps a container's own log file.

**No catalog line:** the run folder is relative to the working directory, which has no fixed place.
The sub-agents' transcripts sit under `~/.codex`, the folder the `codex-cli` catalog agent
gathers ([codex-cli.md](../codex-cli.md)); a separate ARTEMIS line would collect the same files twice.
`~/codex-logs-backup/` belongs to a mode the supervisor does not run, so it gets no line either.
