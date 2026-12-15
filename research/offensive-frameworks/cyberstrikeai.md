# CyberStrikeAI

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

## Operator host

### The install folder

All state sits under the folder the server runs in, which `run.sh` sets to the install folder, the
place the operator cloned the repository
([run.sh:6-7](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/run.sh#L6-L7)).
That folder has no fixed place, which is why there is no catalog line.

| Path in the install folder | What it holds | Source |
| --- | --- | --- |
| `config.yaml` (mode 0600), `config.yaml.backup` | settings, model API keys included; the backup is written before each save from the console | [config.go:1929](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/config/config.go#L1929), [handler/config.go:2075](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/handler/config.go#L2075) |
| `data/conversations.db` (with `-wal`, `-shm`) | the application database: conversations, messages, tool runs with arguments and output, approvals, C2 sessions and tasks, web shells, projects, users | [app.go:105-112](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L105-L112), [database.go:29-34](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/database/database.go#L29-L34) |
| `data/knowledge.db` | the knowledge base and its retrieval log | [app.go:228-244](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/app/app.go#L228-L244) |
| `data/pi-sessions/<sha256 of conversation id>/<sha256 of agent id, NUL, session key>[-r<n>]/session.jsonl` | one session file per conversation and agent, in the format of [pi.md](../pi.md#record-schema) | [pi_runner.go:270-299](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/internal/multiagent/pi_runner.go#L270-L299) |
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

### Outside the install folder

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

### Logs and processes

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

### Relocation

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

## Victim host

### The implant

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

Where each entry is recorded: [Persistence locations](../os-traces.md#persistence-locations),
[Scheduled tasks](../os-traces.md#scheduled-tasks) and [Process creation](../os-traces.md#process-creation).

### One-liners and the web shell client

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
The User-Agent is in a web server's access log ([Web server access logs](../os-traces.md#web-server-access-logs));
the form fields are in the POST body, which default access logs leave out.

### Scanner defaults and the callback service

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
([DNS queries](../os-traces.md#dns-queries)). There is no interactsh client.

### What the skills steer

The `skills/` prompts are data the model may follow. `redteam-opsec/SKILL.md` tells the model to
keep a small footprint: turn off shell history, remove only its own log lines, copy a neighbor's
timestamps onto a persistence file, stage tools in `/dev/shm` and delete them after use
([SKILL.md:18-19](https://github.com/Sycun/CyberStrikeAI/blob/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836/skills/redteam-opsec/SKILL.md#L18-L19)).
On a victim that shows as history files missing the session, gaps in logs rather than truncated
files, and a persistence file whose modification time matches its neighbors. No code in the server
does any of this: a search of the Go and shell code for `HISTFILE`, `history -c`, `shred`,
`wevtutil`, `touch -r`, `wtmp` and `lastlog` found nothing.

## Attribution

Strongest, each a default an operator can change: the beacon's `X-Implant-Token` and
`X-Session-Token` headers with `POST /check_in` and `GET /tasks?session_id=`, answered by the
fixed 404 page; the TCP preface `CSB1`; the web shell User-Agent naming CyberStrikeAI and the
`echo :OSPROBE_%OS%:END` probe. On the host: `/tmp/.cs_ss.png`, `.cs_<digits>` in the temp folder,
the `# cs` comment in `.bashrc`, `com.apple.systemupdate.plist`, the `SystemUpdate` Run value and
task, and a `beacon_<os>_<arch>_<id>` file. Weaker: `nmap -sT -sV -sC`, `fscan -t 600` and
`hydra -I -f -t 4 -w 16 -W 1` are scanner traces a person can type. Whether a person or the agent
drove a task shows only on the operator host, in the C2 task row's `source` column.

## Confidence

High for the implant and the install folder, which are constants in source; the persistence and
file names are defaults that may have been changed. Not determined: the rest of the hidden
PowerShell screenshot command; where each Linux distribution keeps the user crontab; whether the
`cyberstrike-pi-demo` skill holds recorded runs; and how copies other than the reviewed one differ.

**No catalog line:** the state sits under the install folder, which has no fixed place. The one home
path, `~/.cyberstrike/venvs/<name>`, holds Python packages, not records of what the agent did.
