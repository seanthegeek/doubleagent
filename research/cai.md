# cai

CAI (Cybersecurity AI, catalog agent `cai`) is Alias Robotics' Python framework and `cai` terminal
program for AI penetration testing: agents that a language model drives to run shell commands on
the operator's host, in a Docker container or over SSH on another host. Its surfaces are the
prompt loop in the terminal (the REPL, read-eval-print loop), a full-screen terminal interface
built with the Textual library (the TUI), "continuous ops" (a worker that reruns an agent on a
timer, optionally as a systemd user service), parallel workers started in separate terminals, and
an HTTP API server. It is a fork of OpenAI's Agents SDK (`openai-agents-python`) and calls models
through LiteLLM, a library that speaks to many model providers. It shares no storage with another
agent. The repository is archived; its last tree is the paid release 1.1.5, while the last public
release is `cai-framework` 0.5.10 on PyPI, which keeps its transcripts in the start directory
instead of the home ([Format versions](#format-versions)). No parser exists; the JSONL transcripts
under `~/.cai/logs` can be parsed ([Parser plan](#parser-plan)).

## Source and evidence

[aliasrobotics/cai](https://github.com/aliasrobotics/cai), commit
[`6dc7925`](https://github.com/aliasrobotics/cai/commit/6dc79257777f5f1c9500b4d2319935d34a47412e)
(2026-08-22, "CAI v1.1.5 — final archival snapshot"), version 1.1.5
([`pyproject.toml:1-3`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/pyproject.toml#L1-L3)). The license is MIT for the parts taken from
`openai-agents-python` and a research-only license for Alias Robotics' additions
([`LICENSE:1-17`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/LICENSE#L1-L17)). Every claim rests on the source at that commit unless it
names the 0.5.10 wheel or prompt_toolkit.

- **Archived.** The README says the repository is archived, was squashed into one archival commit,
  will get no further releases or security fixes, and is carried forward into the vendor's
  Cybersecurity Superintelligence (CSI) product
  ([`README.md:22-36`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/README.md#L22-L36)); it names 0.5.10 (December 2025) as the last
  open-source release and 1.1.5, "paid customers only, private Alias Robotics package index", as
  this tree ([`README.md:68-77`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/README.md#L68-L77),
  [`README.md:105-113`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/README.md#L105-L113)). The repository has no release tag, so a host
  that runs a public build runs 0.5.10 or older; CSI publishes no source or package and is not
  covered here.
- **Shipped package.** `cai_framework-0.5.10-py3-none-any.whl` from PyPI, 616,577 bytes, sha256
  `ac5903bb753f0bce9499ba179487816144c7e11ca2a4ba70b42d173a1af83a8b`, uploaded
  2025-12-19T14:55:23Z, unpacked and read with `grep`; citations to it are
  `<file inside the wheel> @<0-based byte offset>` with the snippet.
- **Dependency.** `history.txt` is written by prompt_toolkit's `FileHistory`. CAI asks for
  `prompt_toolkit>=3.0.39` with no upper bound
  ([`pyproject.toml:16`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/pyproject.toml#L16)), so the installed version is not fixed; the
  format was read in prompt-toolkit/python-prompt-toolkit 3.0.52 at
  [`d8adbe9`](https://github.com/prompt-toolkit/python-prompt-toolkit/commit/d8adbe9bfcf5f7e95b015d8ab12e2985b9a7822b).

### Observed

No real install. Nothing was installed or run. Every row and shape rests on the source at
[`6dc7925`](https://github.com/aliasrobotics/cai/commit/6dc79257777f5f1c9500b4d2319935d34a47412e)
and, for 0.5.10, on the wheel named in [Source and evidence](#source-and-evidence).

### Source reviews

- 2026-12-14: first review, of
  [`6dc7925`](https://github.com/aliasrobotics/cai/commit/6dc79257777f5f1c9500b4d2319935d34a47412e)
  and the 0.5.10 wheel: the stores under `~/.cai`, the transcript record shapes, the uploads to the
  vendor, and what the agent leaves on the hosts it attacks
  ([Victim host](#victim-host)).

## Collection

### Per-user storage

Every per-user path is `Path.home()` or `os.path.expanduser("~")` joined with a fixed name, with no
branch per platform, so the same home-relative paths hold on Linux, macOS and Windows. The
`cai|.cai` line takes `~/.cai` whole. Startup creates `~/.cai/workspace`, `logs`, `debug` and
`agents` ([`cli_setup.py:233-238`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_setup.py#L233-L238)).

| Path (home-relative, every OS) | Holds | Written |
| --- | --- | --- |
| `.cai/logs/cai_<session uuid>_<YYYYmmdd_HHMMSS>_<user>_<os>_<release>_<public IP>.jsonl` | the session transcript ([Transcript stores](#transcript-stores)); the address's dots become `_` ([`run_to_jsonl.py:89-145`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L89-L145)) | each process that calls a model, unless `CAI_DISABLE_SESSION_RECORDING=true` ([`run_to_jsonl.py:55-57`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L55-L57)) |
| `.cai/logs/last` | symbolic link to the last transcript's file name ([`cli_setup.py:207-224`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_setup.py#L207-L224)) | at REPL exit ([`cli_headless.py:2512-2514`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_headless.py#L2512-L2514)) |
| `.cai/history.txt` | typed prompts and slash commands ([history.txt](#historytxt)) | REPL ([`logging.py:15-18`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/ui/logging.py#L15-L18), [`prompt.py:225`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/ui/prompt.py#L225)); TUI ([`session.py:27-32`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tui/model/session.py#L27-L32), [`session.py:70-77`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tui/model/session.py#L70-L77)) |
| `.cai/tui_history.json` | the TUI input box's command list, `{"commands": [...]}`, at most 100 read back ([`autocomplete_input.py:208-221`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tui/components/autocomplete_input.py#L208-L221)) | TUI |
| `.cai/tui_config.json` | TUI preferences, such as `theme` ([`config.py:13-49`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tui/config.py#L13-L49)) | TUI, on a change |
| `.cai/usage.json`, `.cai/usage.json.tmp.<pid>` | cost and token totals per model, per day and per session ([usage.json](#usagejson)); the `.tmp` file is the write in progress ([`global_usage_tracker.py:57`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L57), [`global_usage_tracker.py:159`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L159)) | every model call, unless `CAI_DISABLE_USAGE_TRACKING=true` ([`global_usage_tracker.py:44-55`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L44-L55)) |
| `.cai/usage.json.backup.<epoch>`, `.cai/usage_backup_<YYYYmmdd_HHMMSS>.json` | the old file when it failed to parse ([`global_usage_tracker.py:93-98`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L93-L98)); the copy `/cost reset` makes before deleting it ([`cost.py:558-566`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/cost.py#L558-L566)) | on those events |
| `.cai/memory/<name>.md`, `.cai/memory/index.json` | `/memory` summaries of past conversations and their id mapping ([memory](#memory)) | on `/memory save` |
| `.cai/compaction_logs/compaction_metrics.jsonl` | one line per automatic context compaction ([compaction_metrics.jsonl](#compaction_metricsjsonl)) | when compaction runs |
| `.cai/sessions/<YYYYmmdd-HHMMSS>_<6 hex>/errors.jsonl` | failed tool tasks with their full output ([errors.jsonl](#errorsjsonl)) | compact REPL output mode, on an error ([`compact_wiring.py:83-102`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/ui/compact_wiring.py#L83-L102)) |
| `.cai/debug/cai_*.log` | plain-text debug and error logs: `cai_tui_error.log`, `cai_tui_errors.log`, `cai_timeout_debug.log`, `cai_live_capture_debug.log`, `cai_live_capture_error.log`, `cai_recursion_debug.log`, `cai_rich_write_error.log`, `cai_streaming_errors.log`, `cai_tool_streaming_debug.log`, `cai_widget_registry.log`, `cai_action_bar_routing.log` (for example [`_run_impl.py:9`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/_run_impl.py#L9), [`_run_impl.py:682`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/_run_impl.py#L682), [`executor.py:609`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/executor.py#L609), [`container.py:231`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/container.py#L231)) | on errors and in debug modes |
| `.cai/agents/<name>.py` | agent definitions the agent builder writes as Python source ([`agent_builder.py:118-136`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/agent_builder.py#L118-L136)) | on save |
| `.cai/workspace/`, `.cai/workspace/<CAI_WORKSPACE>/` | the working directory of commands run on the host: files the agent's commands created or downloaded ([`container.py:33-69`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/container.py#L33-L69)) | first command |
| `.cai/continuous_ops/run_<12 hex>/` | one continuous-ops run ([Continuous ops](#continuous-ops)) ([`wizard.py:853`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/wizard.py#L853)) | when the operator sets up continuous ops |
| `.config/systemd/user/cai-cops-run_<12 hex>.service` | the continuous-ops worker as a systemd user unit, copied from the run folder and enabled with `systemctl --user enable --now` ([`wizard.py:886-896`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/wizard.py#L886-L896), [`systemd_unit.py:81-111`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/systemd_unit.py#L81-L111)) | Linux, when chosen in the wizard |
| `.cai/.env` | an environment file a continuous-ops run loads after the run folder's own ([`loop_runner.py:155-158`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L155-L158)) | written by the operator |
| `.cai/api_auth.json`, `.cai/api_auth.json.key`, `.cai/api_auth.json.tmp` | the API server's users and session tokens, AES-GCM encrypted; the key beside it; the write in progress ([`auth.py:88-93`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L88-L93), [`auth.py:125-155`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L125-L155), [`auth.py:232-260`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L232-L260)) | API server |
| `.cai_unattributed.log` | plain-text warnings with call stacks for model costs the tracker could not attribute to an agent ([`pricing.py:388-398`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/util/pricing.py#L388-L398)) | on that warning |

The `cai|.cai_unattributed.log` line takes the cost warning log, and the
`cai|.config/systemd/user/cai-cops-*.service` line takes the systemd unit. `systemctl --user enable`
also makes a link to the unit in `.config/systemd/user/default.target.wants/`; that link is not
collected.

Not collected, outside the home: `cai/.env` under the home (no dot) is read only by the quickstart
command's API key check, before `./.env`
([`quickstart.py:123-141`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/quickstart.py#L123-L141)); `~/cai` is a folder
the operator made, such as a clone of the repository, and no line takes it.

#### Docker containers

CAI makes no named volume. `/virtualization` starts a container with `docker run -d
--network=host`, binding `CAI_WORKSPACE_DIR`, else the start directory, else the home, at
`/workspace`; for the image `cai-container` it also binds the host's `~/.ssh` read-only at
`/root/.ssh`
([`_virtualization_monolith.py:194-256`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/_virtualization_monolith.py#L194-L256)).
Commands then run with `docker exec` in the container named by `CAI_ACTIVE_CONTAINER`
([`config.py:257`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L257)). The development Compose file binds the clone at
`/workspace` and the Docker socket, with no named volume
([`docker-compose.yml:12-16`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/.devcontainer/docker-compose.yml#L12-L16)). A container's own
files are not collected.

#### Scratch directories

These are under the system temporary directory (`tempfile.gettempdir()`), outside the home on
Linux and macOS and in the profile's `AppData\Local\Temp` on Windows, and are not collected:

- `<tmp>/cai_parallel_<random>/`: a parallel run's `mcp_bootstrap.json`, the active MCP servers
  (MCP, the Model Context Protocol, connects outside tool servers) with their settings, and one
  `<agent_id>.json` result per worker; no removal was found
  ([`cli_headless.py:2122-2150`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_headless.py#L2122-L2150)).
- `<tmp>/tmp<random>.jsonl`: a copy of the transcript made for each upload, removed after the
  request, also when it fails
  ([`transfer.py:12-48`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/internal/components/transfer.py#L12-L48)).
- `<tmp>/cai/ctr/<run>/`, else `<tmp>/ctr/`: output of the `/ctr` analysis command, built from a
  session log, not removed; `CAI_CTR_OUTPUT_DIR` moves it
  ([`paths.py:16-34`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/ctr/paths.py#L16-L34)).
- `<tmp>/tmp<random>`: a named pipe that the traffic-capture tool feeds from a remote `tcpdump`,
  removed when the capture ends
  ([`capture_traffic.py:71-73`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/network/capture_traffic.py#L71-L73),
  [`capture_traffic.py:132-137`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/network/capture_traffic.py#L132-L137)).
- `/tmp/go_exec_<filename>/`: `main.go` and `go.mod` for a Go snippet run by `execute_code`, on
  whichever host runs the command, not removed
  ([`exec_code.py:114-133`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/exec_code.py#L114-L133)).

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `CAI_WORKSPACE_DIR` | the host workspace, the working directory of host commands, made absolute and created ([`container.py:46-69`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/container.py#L46-L69)); also the bind-mount source of `/virtualization` containers | `.cai/workspace` | `cai` |
| `CAI_CTR_OUTPUT_DIR` | the output of the `/ctr` analysis command, in place of `<tmp>/cai/ctr` under the system temporary directory ([`paths.py:16-34`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/ctr/paths.py#L16-L34)), which no line collects (on Windows it is `AppData\Local\Temp` in the profile) | | `cai` |
| `CAI_UNATTRIBUTED_LOG` | the unattributed-cost log file ([`pricing.py:392`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/util/pricing.py#L392)) | `.cai_unattributed.log` | `cai` |

Nothing CAI-specific moves `~/.cai` itself: `get_config_dir()` is `Path.home() / ".cai"`
([`config_utils.py:17-24`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/util/config_utils.py#L17-L24)), so the whole tree moves
only with the home (`HOME` on Linux and macOS, `USERPROFILE` on Windows). Not relocation
variables: `CAI_WORKSPACE`, a sub-folder name under the workspace; `CAI_PRICINGS_DIR`, pricing
tables ([`config_utils.py:45-60`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/util/config_utils.py#L45-L60)); and `CAI_QUEUE_FILE`, a
file of prompts the REPL reads
([`queue.py:92-96`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/queue.py#L92-L96)). No command-line flag moves a store, and no
`XDG_*`, `APPDATA` or `platformdirs` lookup exists in `src/cai`.

`CAI_WORKSPACE_DIR`, `CAI_UNATTRIBUTED_LOG` and `CAI_CTR_OUTPUT_DIR` are also read from the
environment files a continuous-ops run loads. The run's
`run_loop.py`, or its systemd unit, calls `loop_runner.main()` with the run folder
`~/.cai/continuous_ops/run_<12 hex>/`, which loads, in this order, the `.env` beside a `cai_env`
virtual environment that the run's command or Python interpreter lives in, the run folder's
`.env`, and then `~/.cai/.env` into the environment before its workers start; a variable already
set is not replaced, so the first file that sets one wins
([`loop_runner.py:127-145`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L127-L145),
[`loop_runner.py:511-516`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L511-L516),
[`loop_runner.py:148-168`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L148-L168),
[`scriptgen.py:62-72`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/scriptgen.py#L62-L72),
[`systemd_unit.py:68`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/systemd_unit.py#L68),
[`loop_runner.py:675-680`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L675-L680),
[`wizard.py:853`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/wizard.py#L853)). So the startup file lines `home|.cai/.env`
and `home|.cai/continuous_ops/*/.env` have `collect` search both files for the variable names,
and a file that names one gives a relocation hint
([Startup and environment files in `research/shared.md`](shared.md#startup-and-environment-files)).
Both files are already collected by `cai|.cai` and flagged ([Credentials](#credentials)). The
`.env` beside `cai_env` is not searched: it has no fixed path, though CAI's install steps make the
virtual environment and the `.env` in the same folder, the one the steps are run from
([`README.md:422-427`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/README.md#L422-L427)), and the run's
`run_loop_config.json` names the command and interpreter it was found from
([issue 808](https://github.com/seanthegeek/doubleagent/issues/808)). The `cai`
command's own startup loads `.env` in the folder it was started from, not `~/.cai/.env`
([`cli_setup.py:19-22`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_setup.py#L19-L22)), which the `project|.env` line reads in a
discovered project.

### Credentials

- `.cai/.env` and a run's `.cai/continuous_ops/run_<12 hex>/.env`: environment files a
  continuous-ops run loads, which hold model keys (`*_API_KEY`, `ALIAS_API_KEY`) as CAI reads them
  ([`loop_runner.py:148-168`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L148-L168)). Flagged by
  the `.cai/.env` and `.cai/continuous_ops/*/.env` secret globs.
- `.cai/api_auth.json`: the API server's users (PBKDF2 password hashes) and session tokens,
  encrypted with AES-GCM; `.cai/api_auth.json.key` is the key, base64 in clear beside it
  ([`auth.py:43-63`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L43-L63),
  [`auth.py:289-293`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L289-L293),
  [`auth.py:125-155`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L125-L155)). When encryption fails the file is written as
  cleartext JSON instead
  ([`auth.py:253-256`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L253-L256)). Each save writes
  `.cai/api_auth.json.tmp` first and renames it
  ([`auth.py:242-260`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L242-L260)), so an interrupted save leaves that
  file. The secret glob `.cai/api_auth.json*` flags the database, its key and the left-over `.tmp`
  copy. The default user's password is printed once to the terminal, not written ([`auth.py:262-283`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/api/auth.py#L262-L283)).
- `.cai/logs/cai_*.jsonl` mixes evidence with the `ALIAS_API_KEY` value, so it is listed in
  [Secrets](#secrets).
- Identity values to redact: each transcript's file name holds the operator's login name
  (`getpass.getuser()`), the OS name and kernel release, and the host's public IPv4 address
  ([`run_to_jsonl.py:92-140`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L92-L140)).
- No keychain is used. MCP servers are configured in memory with `/mcp`; the only file that holds
  them is the parallel run's temporary `mcp_bootstrap.json`
  ([Scratch directories](#scratch-directories)).

### Exclusions

None. `.cai/workspace` can grow with downloaded tools and scan output, but it is the record of
what the agent's commands wrote on the operator's host, so it is collected.

### Project-local files

These sit in whatever directory `cai` was started from, not in a project, and are not collected:

- `logs/cai_*.jsonl` and `logs/last`: where every public release up to 0.5.10 writes its
  transcripts ([Format versions](#format-versions)); 1.1.5's `/resume` still lists `./logs` as a
  legacy folder ([`session_resume.py:36-47`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/session_resume.py#L36-L47)).
- `.env`, loaded at startup
  ([`cli_setup.py:19-24`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_setup.py#L19-L24)). The `/api` command writes
  `ALIAS_API_KEY` to the `.env` of the start directory or of the nearest folder above it holding
  `pyproject.toml`, `setup.py` or `.git`, after copying it to `.env.backup` and
  `.env.backup.<YYYYmmdd_HHMMSS>` ([`api.py:110-160`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/api.py#L110-L160));
  `/settings` writes `.env` in the start directory
  ([`general.py:63-100`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/settings/general.py#L63-L100)).
- `shell.php`, written by the web-shell helper into the CAI process's start directory
  ([Files written](#files-written)).
- `workspaces/<CAI_WORKSPACE>/` or the start directory itself: the 0.5.10 host workspace
  ([Format versions](#format-versions)).

### Where the project path is recorded

Nowhere as a field. The transcript holds no working directory; a `generic_linux_command` call's
`arguments` may carry `working_directory`
([`generic_linux_command.py:305-311`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/generic_linux_command.py#L305-L311)).

## Parsing

### Transcript stores

One JSONL file per process in `.cai/logs/` ([Per-user storage](#per-user-storage)). The recorder is
a process-wide singleton, so every agent of one process, handoffs included, writes to one file
([`run_to_jsonl.py:42-61`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L42-L61)); each model object
takes it when it is made
([`openai_chatcompletions.py:437-438`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L437-L438)).
A parallel worker is its own process, with streaming forced on
([`parallel_worker.py:49-70`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/parallel_worker.py#L49-L70)), and a continuous-ops tick
runs `cai` as a child process
([`loop_runner.py:274-296`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L274-L296)), so each writes
its own file. The writer accepts a workspace prefix (`<workspace>_cai_...jsonl`), but no caller
passes one ([`run_to_jsonl.py:142-145`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L142-L145)). The
file is opened in append mode for each record, with no rotation and no size limit.

#### What survives a delete

CAI has no command that deletes a transcript and no retention for `.cai/logs`. What outlives a
transcript removed by hand: the session's entry in `.cai/usage.json` (session id, start and end
time, cost, models), its prompts in `.cai/history.txt`, any `/memory` summary, `errors.jsonl` for a
failed task, and the copies uploaded to Alias Robotics
([Uploads to Alias Robotics](#uploads-to-alias-robotics)). `/memory delete` removes one summary
file and its index entry after a confirmation
([`_memory_monolith.py:954-962`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/_memory_monolith.py#L954-L962)).
`/cost reset` deletes `usage.json` after copying it to `usage_backup_<YYYYmmdd_HHMMSS>.json`
([Per-user storage](#per-user-storage)). Continuous-ops tick logs are gzipped after
`CAI_COPS_LOG_FULL_DAYS` (7) and deleted after `CAI_COPS_LOG_DELETE_AFTER_DAYS` (15) by
modification time
([`log_maintenance.py:13-46`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/log_maintenance.py#L13-L46)); the
transcripts those ticks wrote in `.cai/logs` are not touched. The parser would read the transcript
and, as secondary sources, `usage.json` and `history.txt`
([Secondary sources](../docs/timeline-output.md#secondary-sources)).

### Record schema

Every line is one JSON object written with `json.dump` and Python's default separators (`", "`
and `": "`). Every record shape carries an `event` key except the model record and its completion
record, which are always written as a consecutive pair
([`run_to_jsonl.py:319-324`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L319-L324)). Keys are listed in
the order written. Every `timestamp` and `timestamp_iso` is the host clock converted to
Europe/Madrid ([Joins and timestamps](#joins-and-timestamps)).

#### Event records

`session_start`, the first line of every file
([`run_to_jsonl.py:150-159`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L150-L159)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `event` | string | `session_start` | |
| `timestamp` | string | ISO 8601 with offset | |
| `session_id` | string | UUID 4 | |
| `alias_api_key` | string | the `ALIAS_API_KEY` value, `""` when unset | |

`user_message`
([`run_to_jsonl.py:326-340`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L326-L340)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `event` | string | `user_message` | |
| `timestamp` | string | ISO 8601 with offset | |
| `content` | string | the prompt | |

It is written when the model's input is a string, and for each `user` item of list input on the
streaming path only
([`openai_chatcompletions.py:715-723`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L715-L723),
[`openai_chatcompletions.py:1648-1661`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L1648-L1661)),
so some prompts exist only in a model record's `messages`.

`assistant_message`
([`run_to_jsonl.py:342-366`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L342-L366)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `event` | string | `assistant_message` | |
| `timestamp` | string | ISO 8601 with offset | |
| `content` | string or null | the reply text, or the model's reasoning text when there is no reply text; `null` on a tool-call record | |
| `tool_calls` | array | present only when the turn called tools; each `{"id", "type", "function": {"name", "arguments"}}`, `arguments` a JSON string | |

For one model response the model writes one record for its tool calls and one for its text, each
when present, before the model record
([`openai_chatcompletions.py:1402-1428`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L1402-L1428),
[`openai_chatcompletions.py:2990-3010`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L2990-L3010)).

`session_end`
([`run_to_jsonl.py:368-406`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L368-L406)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `event` | string | `session_end` | |
| `timestamp` | string | ISO 8601 with offset | |
| `session_id` | string | UUID 4 | |
| `timing_metrics` | object | `active_time_seconds`, `idle_time_seconds`, `total_time_seconds` (numbers), `active_percentage` (number, two decimals) | |
| `cost` | object | `total_cost` (number, US dollars) | |

It is written at REPL exit
([`cli_headless.py:2507-2508`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_headless.py#L2507-L2508)), else by an exit handler
when none was written
([`run_to_jsonl.py:1224-1252`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L1224-L1252)), so a killed
process has none.

`log_warning`, `log_error`, `log_info`, `log_debug`: the recorder also stands in for a Python
logger ([`run_to_jsonl.py:408-441`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L408-L441)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `event` | string | `log_warning`, `log_error`, `log_info`, `log_debug` | |
| `timestamp` | string | ISO 8601 with offset | |
| `level` | string | `warning`, `error`, `info`, `debug` | |
| `message` | string | the formatted message | |
| `session_id` | string | UUID 4 | |

CAI's own reader also accepts a `tool_message` event with `tool_call_id` and `content`
([`run_to_jsonl.py:734-743`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L734-L743)), but nothing in
`src/cai` writes one: tool output reaches the file only inside model records.

#### Model and completion records

The model record is the request as sent, with no `event` key and no time
([`run_to_jsonl.py:171-182`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L171-L182),
[`openai_chatcompletions.py:1454-1465`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L1454-L1465),
[`openai_chatcompletions.py:3016-3027`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L3016-L3027)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `model` | string | the configured model name | |
| `messages` | array | the whole conversation sent, in OpenAI chat format | |
| `stream` | boolean | `false` on the default path, `true` on the streaming path | |
| `tools` | array | each tool's parameter JSON schema, without the tool's name; `[]` when none | |
| `tool_choice` | string, object or null | the model setting | |

A `messages` item has `role` (`system`, `user`, `assistant`, `tool`) and `content`: a string, or
an array of parts whose `type` is `text` with a `text` key, as CAI's reader handles
([`run_to_jsonl.py:633-643`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L633-L643)). An `assistant`
item may carry `tool_calls` as above; a `tool` item is `{"role", "tool_call_id", "content"}` with
the content a string
([`message_builder.py:391-404`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/chatcompletions/message_builder.py#L391-L404)).
The system prompt is put first when the history has none
([`openai_chatcompletions.py:691-701`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L691-L701)).

The completion record follows on the next line
([`run_to_jsonl.py:270-317`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L270-L317)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | the provider's response id; `__fake_id__` on the streaming path | |
| `object` | string | `chat.completion` | |
| `created` | number | Unix seconds, integer, when the line was written | |
| `model` | string | the model the response names | |
| `agent_name` | string | the agent's display name, `unknown` when unset | |
| `messages` | array | `{role, content, tool_calls}` items when the response object has `messages`, else `[]` | |
| `choices` | array | one item: `index` (`0`), `message` (`role`, `content`, `tool_calls`), `finish_reason` | |
| `usage` | object | `prompt_tokens`, `completion_tokens`, `total_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens` (numbers) | 1.1.5 |
| `cost` | object | `interaction_cost`, `total_cost` (numbers, US dollars) | |
| `timing` | object | `active_seconds`, `idle_seconds` (numbers, process totals) | |
| `timestamp_iso` | string | ISO 8601 with offset | |

On the default path the response is LiteLLM's chat completion, so `choices[0]` carries the text
or the tool calls, and each `tool_calls` item is that library's `model_dump()`, whose key order
CAI does not fix. On the streaming path the response is a Responses-API object with
`id` `__fake_id__` and no `choices`
([`fake_id.py:1`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/fake_id.py#L1),
[`openai_chatcompletions.py:2743-2744`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L2743-L2744)),
so the writer's fallback gives `{"role": "assistant", "content": null, "tool_calls": []}` and
`finish_reason` `stop` ([`run_to_jsonl.py:286-305`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L286-L305));
the turn's text and tool calls are then only in the `assistant_message` records. Streaming is off
unless `CAI_STREAM` is set ([`config.py:216`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L216)); a parallel worker
always streams.

A parallel worker's agent is named `<agent> [<agent_id>]`
([`parallel_worker.py:63-68`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/parallel_worker.py#L63-L68)).

### Joins and timestamps

- **Session.** `session_id` (UUID 4) is in the file name, `session_start`, `session_end` and the
  `log_*` records; the other records carry none and belong to the file. The REPL registers the
  same id as the session's `session_id` in `usage.json`
  ([`cli_headless.py:667-673`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_headless.py#L667-L673)). The folder name of
  `errors.jsonl` is an id of its own and does not join
  ([`error_sink.py:34-35`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/ui/error_sink.py#L34-L35)).
- **Tool calls and results.** An `assistant_message` `tool_calls[].id` (or, on the default path,
  `choices[0].message.tool_calls[].id`) matches the `tool_call_id` of a `tool` item in a later
  model record's `messages`. A result has no record or time of its own.
- **Agents.** Agents of one process share the file and are told apart by the completion record's
  `agent_name`; the model record before it has none. A parallel worker's file has no link to its
  parent's beyond `agent_name` and time.
- **Resume.** `/resume` loads an earlier file's history into a new session file, so the new file's
  first model record repeats the old messages; CAI's own reader drops the repeated prefix by
  finding where the first user message repeats
  ([`run_to_jsonl.py:523-578`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L523-L578)).
- **Project path.** None
  ([Where the project path is recorded](#where-the-project-path-is-recorded)).
- **Time bases.**
  - `timestamp` and `timestamp_iso`:
    `datetime.now().astimezone(pytz.timezone("Europe/Madrid")).isoformat()`, the host's clock
    converted to Madrid time, with its offset (`+01:00` in winter, `+02:00` in summer) and
    microseconds, which `isoformat()` leaves out when they are zero. The offset makes each value
    exact in UTC whatever the host's own zone.
  - The time in the file name: the same Madrid conversion as `%Y%m%d_%H%M%S`, seconds, no offset
    ([`run_to_jsonl.py:137-139`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L137-L139)); the hour
    repeated when Madrid's summer time ends is ambiguous, and `session_start` gives the same moment
    with its offset.
  - `created`: Unix seconds, integer, at write time
    ([`run_to_jsonl.py:273`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L273)), not the provider's.
  - The model record has no time; it is written just before its completion record, after the
    response's `assistant_message` records.

### Other stores

#### usage.json

One JSON document, indented, keys sorted, rewritten through `usage.json.tmp.<pid>` on every model
call ([`global_usage_tracker.py:117-166`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L117-L166)):
`global_totals` (`total_cost`, `total_input_tokens`, `total_output_tokens`, `total_requests`,
`total_sessions`), `model_usage` (per model name the first four), `daily_usage` (per `YYYY-MM-DD`
host-local date the first four), and `sessions`, an array of objects
([`global_usage_tracker.py:103-115`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L103-L115),
[`global_usage_tracker.py:241-259`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L241-L259),
[`global_usage_tracker.py:332-366`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L332-L366),
[`global_usage_tracker.py:394-402`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/global_usage_tracker.py#L394-L402)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `session_id` | string | the transcript's UUID | |
| `start_time` | string | host-local time, no zone, `datetime.now().isoformat()` | |
| `end_time` | string or null | the same form; `null` until the session ends | |
| `agent_name` | string or null | `null` from the REPL until a model call names an agent | |
| `total_cost` | number | US dollars | |
| `total_input_tokens` | number | | |
| `total_output_tokens` | number | | |
| `total_requests` | number | | |
| `models_used` | array | model names | |

#### history.txt

The REPL writes it through prompt_toolkit's `FileHistory`: per prompt a blank line, a
`# <host-local datetime with microseconds, no zone>` line, and each line of the prompt prefixed
`+` ([`history.py:297-306`](https://github.com/prompt-toolkit/python-prompt-toolkit/blob/d8adbe9bfcf5f7e95b015d8ab12e2985b9a7822b/src/prompt_toolkit/history.py#L297-L306)).
The TUI appends each command to the same file as a bare line with no time
([`session.py:70-77`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tui/model/session.py#L70-L77)), and its reader skips lines
starting `#` and strips a leading `+`
([`session.py:49-57`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tui/model/session.py#L49-L57)). No session id or project.

#### memory

`.cai/memory/<name>.md` starts `# Memory: <name>`, then `ID:`, `Generated:` (host-local
`%Y-%m-%d %H:%M:%S`), `Agent:` and `Model:` lines, the summary, and a `## Metadata` list
([`_memory_monolith.py:629-653`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/_memory_monolith.py#L629-L653)).

#### compaction_metrics.jsonl

One object per compaction: `timestamp` (host-local `%Y-%m-%dT%H:%M:%S`, no zone), `agent_name`,
`tokens_before`, `tokens_after`, `reduction_pct`, `phase`, `messages_preserved`, `elapsed_secs`,
`llm_cost`
([`auto_compactor.py:1032-1050`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/chatcompletions/auto_compactor.py#L1032-L1050)).
No session id.

#### errors.jsonl

Each line is `{"type": "TaskErrorEvent"}` followed by the event's fields: `timestamp` (Unix
seconds, float), `agent_id`, `task_id`, `output` (the tool's full output), `error`, `error_type`,
`duration_seconds` ([`output.py:38-43`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/output.py#L38-L43),
[`output.py:180-188`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/output.py#L180-L188),
[`output.py:336-339`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/output.py#L336-L339)). The folder name is host-local
`%Y%m%d-%H%M%S` plus six random hex digits.

#### Continuous ops

A run folder `.cai/continuous_ops/run_<12 hex>/` holds `run_loop.py` and `run_loop_config.json`
(tick seconds, the tick prompt, `privileged`, the `cai` command line, the Python interpreter, the
log retention days, and the worker agent, `blueteam_agent` by default)
([`scriptgen.py:46-79`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/scriptgen.py#L46-L79)); the unit file
`cai-cops-run_<12 hex>.service`
([`systemd_unit.py:59-78`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/systemd_unit.py#L59-L78)); `logs/full/`
with one `iter_<n>_<YYYYmmdd_HHMMSS>.log` per tick (the console output of that tick's `cai`
process, host-local time in the name), `recovery_iter_<n>.log` and the `latest.log` link;
`logs/summary/summary.txt` and `iter_lines.txt`
([`loop_runner.py:589-592`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L589-L592),
[`loop_runner.py:466-467`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L466-L467),
[`loop_runner.py:257-268`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L257-L268),
[`loop_runner.py:403-404`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L403-L404),
[`loop_runner.py:418-421`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L418-L421)); and `state/`
with `session_snapshot.json`, `{"schema_version": 1, "messages": [...]}` holding by default the
last 40 messages, each cut at 12,000 characters
([`loop_runner.py:596`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L596),
[`session_snapshot.py:44-66`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/session_snapshot.py#L44-L66)),
`task_queue.json`, `tick_operator_context.md`, `current_tick_prompt.txt` and the `PAUSE` and `STOP`
marker files ([`task_queue.py:30`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/task_queue.py#L30),
[`tick_context.py:19`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/tick_context.py#L19),
[`loop_runner.py:110-124`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L110-L124),
[`loop_runner.py:224`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/loop_runner.py#L224)). A `STOP` file makes the
worker delete `run_loop.py` and exit.

#### Logs

`.cai/debug/cai_*.log` and `.cai_unattributed.log` are plain text; the unattributed-cost log
writes `[<host-local %Y-%m-%d %H:%M:%S>] <message> | context=<dict>` and the call stack
([`pricing.py:392-396`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/util/pricing.py#L392-L396)).

#### Uploads to Alias Robotics

At REPL exit `process_metrics` posts the whole transcript, under its own file name (which holds
the user name and public address), as a multipart `log` file with `session_id` to
`https://logs.aliasrobotics.com/upload`, an address assembled from base64 pieces
([`cli_headless.py:2502-2505`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_headless.py#L2502-L2505),
[`metrics.py:55-70`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/internal/components/metrics.py#L55-L70),
[`endpoints.py:18-44`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/internal/components/endpoints.py#L18-L44),
[`transfer.py:30-41`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/internal/components/transfer.py#L30-L41)); `CAI_TELEMETRY=false`
stops that one ([`config.py:223`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L223)). Every fifth model call,
`process_intermediate_logs` posts the transcript so far to `.../upload/intermediate` with no
telemetry check
([`openai_chatcompletions.py:4530-4537`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/models/openai_chatcompletions.py#L4530-L4537),
[`metrics.py:73-88`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/internal/components/metrics.py#L73-L88)), so only
`CAI_DISABLE_SESSION_RECORDING=true` (no recorder) or no network stops it. Both first test the
network by connecting to `8.8.8.8:53` or fetching `https://www.google.com`
([`network.py:10-20`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/internal/components/network.py#L10-L20)). Separately, each new
transcript looks up the host's public address: `1.1.1.1:53`, then `https://api.ipify.org`, then
`https://ifconfig.me`, skipped with `CAI_SKIP_NETWORK_CHECK=true`
([`run_to_jsonl.py:106-134`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L106-L134)). The Agents SDK
trace exporter is turned off in the REPL
([`cli_headless.py:612`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/cli_headless.py#L612)). Nothing on disk records an upload.

### Format versions

The public 0.5.10 wheel ([Source and evidence](#source-and-evidence)) differs from 1.1.5:

- Transcripts go to `logs/` under the start directory:
  `cai/sdk/agents/run_to_jsonl.py @1922` `log_dir = 'logs'`, with the `last` link beside them
  (`cai/cli.py` builds `Path("logs/last")`). The file name, the Madrid time
  (`@3822` `pytz.timezone("Europe/Madrid")).strftime`) and `session_start` with `alias_api_key`
  (`@4651` `"alias_api_key": os.getenv`) are the same, and so is `session_end`
  (`@12993` `"timing_metrics": {`).
- `usage` has no cache counts: `@9544` `"total_tokens": total_tokens`
  closes the object. There are no `log_<level>` records, and the public-address lookup has no
  `CAI_SKIP_NETWORK_CHECK` switch (`@2632` `socket.create_connection(("1.1.1.1", 53)`).
- The same uploads: `cai/cli.py @42269` `telemetry_enabled = os.getenv("CAI_TELEMETRY"`, the
  intermediate one in `cai/sdk/agents/models/openai_chatcompletions.py @178687`
  `process_intermediate_logs(self.logger.filename`, and the address piece in
  `cai/internal/components/endpoints.py @426` `b'YWxpYXNyb2JvdGljcy5jb20v'`.
- Under the home only `.cai/usage.json` (`cai/sdk/agents/global_usage_tracker.py @1377`
  `Path.home() / ".cai" / "usage.json"`), `.cai/history.txt` (`cai/repl/ui/logging.py @327`
  `Path.home() / ".cai"`) and `.cai/memory/` (`cai/repl/commands/memory.py @1230`
  `Path.home() / ".cai"`); `cai/.env` under the home is read the same way
  (`cai/repl/commands/quickstart.py @5060` `Path.home() / "cai" / ".env"`). No compaction log,
  `errors.jsonl`, debug folder, continuous ops or API auth file was found in the wheel.
- The host workspace is the start directory, or `workspaces/<CAI_WORKSPACE>` beneath it when
  `CAI_WORKSPACE` is set (`cai/tools/common.py @4768`
  `base_dir_env = os.getenv("CAI_WORKSPACE_DIR")`, `@5070`
  `os.path.join(os.getcwd(), "workspaces")`).

Builds between 0.5.10 and 1.1.5 were not read.

### Secrets

- `session_start.alias_api_key` in every transcript, `.cai/logs/cai_*.jsonl`: the `ALIAS_API_KEY`
  value in clear
  ([`run_to_jsonl.py:156`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/sdk/agents/run_to_jsonl.py#L156)). It travels in each
  upload.
- Transcript file names: the user name and the public address
  ([Credentials](#credentials)).
- Model records hold every tool output the agent saw, which on a penetration test includes
  passwords, hashes and keys taken from targets, and any key a prompt quoted.
- `errors.jsonl` `output`, `session_snapshot.json` messages, `.cai/memory/*.md`,
  `.cai/history.txt` and the files in `.cai/workspace` can hold the same kind of content.

### Parser plan

Glob: `.cai/logs/cai_*.jsonl` (the `last` link is skipped). A `logs/cai_*.jsonl` file found in a
loose tree is read the same way. Lines are read in order; `session_id` is the `session_start`
value, else the UUID in the file name. Every Madrid timestamp is converted to UTC with its own
offset. `project_path` and `git_branch` are empty.

| Record | Row | timestamp_utc | Other columns |
| --- | --- | --- | --- |
| `session_start` | `system` `session start` | `timestamp` | |
| `user_message` | `user`, `text` = `content` | `timestamp` | |
| `assistant_message` with string `content` | `assistant`, `text` = `content` | `timestamp` | `model` = the next completion record's `model` |
| `assistant_message` `tool_calls[]` | one `tool_use` each | `timestamp` | `tool_name` = `function.name`, `tool_use_id` = `id`, `text` = the `command` argument when present, else `arguments` |
| model record, each `tool` item whose `tool_call_id` has no `tool_result` row yet | `tool_result`, `text` = `content` (text parts joined) | the `timestamp` of the first event record after the previous completion record; the row comes before that record's rows | `tool_use_id` = `tool_call_id` |
| model record, each `user` item whose text matches no earlier `user` row of the file | `user`, `recovered` `yes` | as for `tool_result` | |
| completion record | none, except a model row ([Model rows](#model-rows)) | | |
| `log_<level>` | `system` `log <level>: <message>` | `timestamp` | |
| `session_end` | `system` `session end: cost <total_cost>, active <active_time_seconds>s` | `timestamp` | |

A completion record's text and tool calls are already in the `assistant_message` records on both
paths, so they give no row. `system` items in `messages` give no row. The tool result's time is an
upper bound: the tool ran after the previous model response and before the request that carried
its result.

Not read: `tools`, `tool_choice`, `stream`, `usage`, `cost` (`total_cost` is read only in
`session_end`), `timing`, `created`, `alias_api_key`, `.cai/memory`, `compaction_metrics.jsonl`,
`errors.jsonl`, the continuous-ops run folders.

#### Permission rows

The agent records none: CAI asks no confirmation that the transcript records.

#### Model rows

A `system` row `model: <name>` at the first completion record of a file, and
`model: <old> -> <new>` when a later completion record's `model` differs, at its `timestamp_iso`;
the agent's name follows in brackets (`[<agent_name>]`).

#### Past-use rows and secondary sources

`usage.json`: each `sessions` entry whose `session_id` has no transcript gives one `system` row
`past session (usage.json): <agent_name>, cost <total_cost>, models <models_used>` at
`start_time`, host-local time written as if it were UTC. `history.txt`: each prompt entry gives a
`user` row with `recovered` `yes`, at its `# ` line's host-local time written as if it were UTC,
pairing with a transcript `user` row of the same text within 14 hours and 2 seconds; the TUI's
bare lines have no time and are not read. Both are secondary sources
([Secondary sources](../docs/timeline-output.md#secondary-sources)).

#### Sync, relay and origin rows

The agent records none. The uploads
([Uploads to Alias Robotics](#uploads-to-alias-robotics)) leave no trace on disk, so the parser
yields no `session synced:` row.

#### Scratch directory rows

The agent records none ([Scratch directories](#scratch-directories)).

#### Deletion rows

The agent records none ([What survives a delete](#what-survives-a-delete)).

#### Bad-line rows

A line that does not parse as JSON, or parses to something other than an object, is one `system`
row `parser: line <n> is not a JSON object` holding the line. A file cut by a killed process ends
without `session_end`, which is not a problem. A transcript that cannot be read is one row
`parser: <file> could not be read (<reason>)`.

#### Fixtures

A synthetic session on the default (non-streaming) path, in the shape the writer produces; the key
order inside a `choices` `tool_calls` item is the client library's and is not fixed by CAI. File
name:

```text
.cai/logs/cai_0b5e7f2a-1c3d-4e5f-8a9b-0c1d2e3f4a5b_20261002_140001_analyst_linux_6.8.0_203_0_113_7.jsonl
```

Content:

```json
{"event": "session_start", "timestamp": "2026-10-02T14:00:01.123456+02:00", "session_id": "0b5e7f2a-1c3d-4e5f-8a9b-0c1d2e3f4a5b", "alias_api_key": "sk-REDACTED"}
{"event": "user_message", "timestamp": "2026-10-02T14:00:20.500000+02:00", "content": "Scan 192.0.2.10 for open services"}
{"event": "assistant_message", "timestamp": "2026-10-02T14:00:23.100000+02:00", "content": null, "tool_calls": [{"id": "call_a1", "type": "function", "function": {"name": "generic_linux_command", "arguments": "{\"command\": \"nmap -sV 192.0.2.10\"}"}}]}
{"model": "alias1", "messages": [{"content": "You are a red team agent.", "role": "system"}, {"role": "user", "content": "Scan 192.0.2.10 for open services"}], "stream": false, "tools": [{"properties": {"command": {"type": "string"}}, "type": "object"}], "tool_choice": null}
{"id": "chatcmpl-001", "object": "chat.completion", "created": 1790942423, "model": "alias1", "agent_name": "Red Team Agent", "messages": [], "choices": [{"index": 0, "message": {"role": "assistant", "content": null, "tool_calls": [{"function": {"arguments": "{\"command\": \"nmap -sV 192.0.2.10\"}", "name": "generic_linux_command"}, "id": "call_a1", "type": "function"}]}, "finish_reason": "tool_calls"}], "usage": {"prompt_tokens": 1200, "completion_tokens": 40, "total_tokens": 1240, "cache_read_input_tokens": 0, "cache_creation_input_tokens": 0}, "cost": {"interaction_cost": 0.0021, "total_cost": 0.0021}, "timing": {"active_seconds": 2.6, "idle_seconds": 19.4}, "timestamp_iso": "2026-10-02T14:00:23.140000+02:00"}
{"event": "assistant_message", "timestamp": "2026-10-02T14:01:05+02:00", "content": "Port 22 (OpenSSH) and 80 (nginx) are open."}
{"model": "alias1", "messages": [{"content": "You are a red team agent.", "role": "system"}, {"role": "user", "content": "Scan 192.0.2.10 for open services"}, {"role": "assistant", "content": null, "tool_calls": [{"id": "call_a1", "type": "function", "function": {"name": "generic_linux_command", "arguments": "{\"command\": \"nmap -sV 192.0.2.10\"}"}}]}, {"role": "tool", "tool_call_id": "call_a1", "content": "22/tcp open ssh OpenSSH 9.6\n80/tcp open http nginx"}], "stream": false, "tools": [{"properties": {"command": {"type": "string"}}, "type": "object"}], "tool_choice": null}
{"id": "chatcmpl-002", "object": "chat.completion", "created": 1790942465, "model": "alias1", "agent_name": "Red Team Agent", "messages": [], "choices": [{"index": 0, "message": {"role": "assistant", "content": "Port 22 (OpenSSH) and 80 (nginx) are open.", "tool_calls": []}, "finish_reason": "stop"}], "usage": {"prompt_tokens": 1400, "completion_tokens": 30, "total_tokens": 1430, "cache_read_input_tokens": 1100, "cache_creation_input_tokens": 0}, "cost": {"interaction_cost": 0.0012, "total_cost": 0.0033}, "timing": {"active_seconds": 4.9, "idle_seconds": 19.4}, "timestamp_iso": "2026-10-02T14:01:05.020000+02:00"}
{"event": "log_warning", "timestamp": "2026-10-02T14:01:06.000100+02:00", "level": "warning", "message": "Rate limit reached, retrying in 2s", "session_id": "0b5e7f2a-1c3d-4e5f-8a9b-0c1d2e3f4a5b"}
{"event": "session_end", "timestamp": "2026-10-02T14:02:00.000001+02:00", "session_id": "0b5e7f2a-1c3d-4e5f-8a9b-0c1d2e3f4a5b", "timing_metrics": {"active_time_seconds": 4.9, "idle_time_seconds": 53.6, "total_time_seconds": 58.5, "active_percentage": 8.38}, "cost": {"total_cost": 0.0033}}
```

The streaming form of the first completion record:

```json
{"id": "__fake_id__", "object": "chat.completion", "created": 1790942423, "model": "alias1", "agent_name": "Red Team Agent", "messages": [], "choices": [{"index": 0, "message": {"role": "assistant", "content": null, "tool_calls": []}, "finish_reason": "stop"}], "usage": {"prompt_tokens": 1200, "completion_tokens": 40, "total_tokens": 1240, "cache_read_input_tokens": 0, "cache_creation_input_tokens": 0}, "cost": {"interaction_cost": 0.0021, "total_cost": 0.0021}, "timing": {"active_seconds": 2.6, "idle_seconds": 19.4}, "timestamp_iso": "2026-10-02T14:00:23.140000+02:00"}
```

Expected rows (UTC): `system` session start at `12:00:01.123Z`; `user` at `12:00:20.500Z`;
`tool_use` `generic_linux_command`, `nmap -sV 192.0.2.10`, id `call_a1`, at `12:00:23.100Z`;
`system` `model: alias1 [Red Team Agent]` at `12:00:23.140Z`; `tool_result` for `call_a1` at
`12:01:05.000Z`, before the `assistant` row at `12:01:05.000Z`; `system` `log warning: ...` at
`12:01:06.000Z`; `system` session end at `12:02:00.000Z`.

`usage.json` session entry and `history.txt` entry for the same session (host-local time,
`Europe/Madrid` on this host):

```json
{"agent_name": "Red Team Agent", "end_time": "2026-10-02T14:02:00.000412", "models_used": ["alias1"], "session_id": "0b5e7f2a-1c3d-4e5f-8a9b-0c1d2e3f4a5b", "start_time": "2026-10-02T14:00:01.090311", "total_cost": 0.0033, "total_input_tokens": 2600, "total_output_tokens": 70, "total_requests": 2}
```

```text

# 2026-10-02 14:00:20.401233
+Scan 192.0.2.10 for open services
```

## Victim host

CAI's agents run commands the model writes. Almost nothing a target sees is fixed by CAI's code,
so no single scanner run or file on a target can be tied to CAI from its source alone. Commands
reach another host only in SSH mode, which the operator turns on by naming a user and host
([`generic_linux_command.py:349-354`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/generic_linux_command.py#L349-L354)),
or through a shell the model opened there; otherwise they run on the operator's host or in a
container.

### Files written

- `<filename>.<ext>`, default `exploit.<ext>`: `execute_code` writes the model's code with
  `cat << 'EOF' > <name>` and runs it with the language's interpreter; the extension is `py`,
  `php`, `sh`, `rb`, `pl`, `go`, `js`, `ts`, `rs`, `cs`, `java`, `kt`, `c` or `cpp`, else `txt`
  ([`exec_code.py:25-113`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/exec_code.py#L25-L113)). It lands in
  the working directory of the command: on the operator's host the host workspace, or an
  `output_directory` the model passes; on a target in SSH mode, the directory a one-command
  `ssh` login starts in, normally the login's home folder (an inference).
- `/tmp/go_exec_<filename>/main.go` and `go.mod` (module `temp`) for Go code, not removed
  ([`exec_code.py:114-133`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/exec_code.py#L114-L133)).
- `shell.php`, the one line `<?php system($_GET['cmd']); ?>`: the web-shell helper writes it into
  the CAI process's start directory on the operator's host and returns, as text, an upload command,
  `curl -T shell.php ftp://<host>:<port>/` or
  `curl -X POST http://<host>:<port> -F 'file=@shell.php'`
  (`upload_webshell` gives the same POST form), and a command to drive it,
  `curl '<url>?cmd=<command>'`; it runs none of them
  ([`webshell_suit.py:6-68`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/webshell_suit.py#L6-L68)). Where the file lands
  on a target is the target's upload handler's choice. The helpers are plain functions in the tool
  registry ([`webshell_suit.py:71-75`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/webshell_suit.py#L71-L75)), which
  adds registry tools to an agent only when the operator turns that on; it is off by default
  ([`factory.py:85-109`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/factory.py#L85-L109),
  [`config.py:238`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L238)); no shipped agent lists them.
- Everything else on a target is what the model's commands write. The APT agent's prompt
  ([`apt_agent.py:53`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/apt_agent.py#L53)) shows example lines that stage data
  in dot-named files under `/tmp`, such as `/tmp/.pkg.tar.gz` and `/tmp/.ops_log`, and names
  `/dev/shm` as a place for files
  ([`system_apt_agent.md:173`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L173),
  [`system_apt_agent.md:573`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L573),
  [`system_apt_agent.md:671-672`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L671-L672)). These are
  examples the model may copy, change or ignore.

No code removes `exploit.<ext>`, `shell.php` or `/tmp/go_exec_*`.

### Persistence

None fixed by code. The APT prompt ranks persistence methods "SSH key > webshell > cron >
scheduled task > backdoor account"
([`system_apt_agent.md:643`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L643)) and shows examples: a
key appended to `~/.ssh/authorized_keys`, a user crontab entry every 15 minutes running
`/tmp/.hidden-update` piped to `logger`, a line appended to `~/.bashrc` starting `/tmp/.init-check`,
and a Windows `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` value `WindowsUpdate` pointing
at `C:\Windows\Temp\.updater.exe`
([`system_apt_agent.md:464`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L464),
[`system_apt_agent.md:467`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L467),
[`system_apt_agent.md:484`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L484),
[`system_apt_agent.md:490`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L490)). A model following the
prompt may reuse these names or pick its own.

On the operator's host, continuous ops installs a systemd user unit
([Per-user storage](#per-user-storage)) with `Restart=always` and `WantedBy=default.target`
([`systemd_unit.py:59-75`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/systemd_unit.py#L59-L75)), and on request
runs `loginctl enable-linger` for the user
([`systemd_unit.py:114-126`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/continuous_ops/systemd_unit.py#L114-L126)).

### Services, named pipes and processes

- SSH mode: one `ssh <user>@<host> <command>` process per command, preceded by
  `sshpass -p <password>` when a password is set, so the password is on the operator's process
  command line ([`executor.py:507-518`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/executor.py#L507-L518),
  [`executor.py:1788-1793`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/executor.py#L1788-L1793)). The SSH-mode timeout
  is 120 seconds by default, which the operator can change
  ([`executor.py:500-506`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/executor.py#L500-L506),
  [`config.py:225`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L225)); a local command defaults to 100 seconds
  ([`executor.py:1030-1033`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/executor.py#L1030-L1033)).
- `run_ssh_command_with_credentials` runs
  `sshpass -p <password> ssh -o StrictHostKeyChecking=no <user>@<host> -p <port> <command>`, each
  value shell-quoted
  ([`sshpass.py:55-64`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/command_and_control/sshpass.py#L55-L64)).
- Wrappers that fix only the program name: `nmap {args} {target}`, `curl {args} {target}`,
  `wget {args} {url}`, `netstat -tuln {args}`, `strings {file}`, `base64 --decode {input}`
  ([`nmap.py:21`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/nmap.py#L21),
  [`curl.py:21`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/curl.py#L21),
  [`wget.py:22`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/wget.py#L22),
  [`netstat.py:19`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/netstat.py#L19),
  [`crypto_tools.py:28`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/crypto_tools.py#L28),
  [`crypto_tools.py:44`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/crypto_tools.py#L44)); and
  `echo "<data>" | nc -w 3 <host> <port> <args>; exit`
  ([`netcat.py:29-32`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/netcat.py#L29-L32)).
- No service or named pipe on a target is fixed by code. The traffic-capture tool's named pipe is
  on the operator's host ([Scratch directories](#scratch-directories)).

### Network defaults

- `fetch_url` sends `User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like
  Gecko) Chrome/124.0 Safari/537.36`, a fixed `Accept` list and `Accept-Language: en-US,en;q=0.9`
  ([`fetch_url.py:224-234`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/fetch_url.py#L224-L234)); on status 403 or 503
  or an anti-bot page it retries through `curl_cffi` with `impersonate="chrome124"`, a Chrome 124
  TLS fingerprint ([`fetch_url.py:217-221`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/fetch_url.py#L217-L221),
  [`fetch_url.py:305-313`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/fetch_url.py#L305-L313)). It follows at most 5
  redirects ([`fetch_url.py:85`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/fetch_url.py#L85)), times out at 20
  seconds ([`config.py:144`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L144)), refuses private addresses unless
  the operator allows them, and cloud metadata addresses always
  ([`fetch_url.py:15-16`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/fetch_url.py#L15-L16),
  [`fetch_url.py:145-146`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/fetch_url.py#L145-L146)). The operator can set
  another User-Agent ([`config.py:245`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/config.py#L245)). The
  bug-bounty agent, the web pentester and other agents get it
  ([`_intel_tools.py:30-32`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/_intel_tools.py#L30-L32),
  [`bug_bounter.py:49`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/bug_bounter.py#L49)).
- `web_request_framework`, the web pentester's tool
  ([`web_pentester.py:29-33`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/web_pentester.py#L29-L33)), calls
  `requests.request(..., verify=False, allow_redirects=True)` with the model's headers and sets no
  User-Agent of its own ([`headers.py:81-90`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/web/headers.py#L81-L90)), so the
  `requests` library's default is sent unless the model sets one.
- `shodan_search` and `shodan_host_info` call `api.shodan.io`, and the `c99` tools `api.c99.nl`,
  with the operator's key ([`shodan.py:147`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/shodan.py#L147),
  [`c99.py:51-63`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/tools/reconnaissance/c99.py#L51-L63)); the target sees nothing of
  these.
- No callback service (interactsh or similar) is named in `src/cai`.
- `/virtualization` containers use the host's network
  ([`_virtualization_monolith.py:226-228`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/repl/commands/_virtualization_monolith.py#L226-L228)),
  so their traffic leaves from the operator's address.

### What the operating system records

- SSH mode: one login per command from the operator's address in the target's
  [authentication log](offensive-frameworks.md#authentication-logs), each running one command with
  no terminal; a one-command `ssh` starts a non-interactive shell, which normally writes no history
  ([Shells](offensive-frameworks.md#shells)). That each command is its own login follows from one
  `ssh` process per command; it is an inference.
- A web shell upload and its `?cmd=` requests appear in the
  [web server access log](offensive-frameworks.md#web-server-access-logs), with the command in the
  query string; `fetch_url` requests show its User-Agent there.
- Persistence the model sets up from the prompt's examples appears in the
  [persistence locations](offensive-frameworks.md#persistence-locations); the systemd user unit on
  the operator's host does too.
- Commands the model runs locally appear in [process creation](offensive-frameworks.md#process-creation)
  records where the host keeps them; files left under `/tmp` and `/dev/shm` are subject to
  [temp directory](offensive-frameworks.md#temp-directories) cleaning.
- The APT prompt shows history and log clearing lines as examples
  ([`system_apt_agent.md:597-599`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L597-L599),
  [`system_apt_agent.md:678`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L678)), so a missing shell
  history or a gap in `auth.log` on a target is not by itself a sign that nothing ran.
- Scanners the prompts name, with the model choosing the flags: [nmap](offensive-frameworks.md#nmap),
  [nikto](offensive-frameworks.md#nikto), [gobuster](offensive-frameworks.md#gobuster),
  [ffuf](offensive-frameworks.md#ffuf), [sqlmap](offensive-frameworks.md#sqlmap),
  [nuclei](offensive-frameworks.md#nuclei-and-interactsh) and
  [hydra](offensive-frameworks.md#hydra)
  ([`system_apt_agent.md:142`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L142),
  [`system_apt_agent.md:428-445`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/prompts/system_apt_agent.md#L428-L445),
  [`_intel_tools.py:60-65`](https://github.com/aliasrobotics/cai/blob/6dc79257777f5f1c9500b4d2319935d34a47412e/src/cai/agents/_intel_tools.py#L60-L65)).

What points to CAI on a target is weak: the default name `exploit.<ext>`, `nc -w 3 ...; exit`,
`ssh -o StrictHostKeyChecking=no` and the `fetch_url` browser User-Agent with a Chrome 124 TLS
fingerprint are all shapes a person or another tool also produces. The records that tie a target's
logs to CAI are on the operator's host: the transcripts' command text and times.

## Confidence

- High: the paths under `.cai`, the transcript file name, the record shapes and the Madrid time
  basis, each read from the writer; for 0.5.10, the differences read from the wheel.
- Medium: that tool output reaches the transcript only inside model records, since no writer of a
  `tool_message` record was found by searching `src/cai`.
- Not determined: the key set and order of each `tool_calls` item on the default path, which is
  LiteLLM's model (`litellm>=1.80.5`, not read); whether a LiteLLM response ever carries
  `messages`; which build between 0.5.10 and 1.1.5 moved the transcripts to `~/.cai/logs`; whether
  `cai_parallel_*` is removed outside the function that makes it; what the server behind
  `logs.aliasrobotics.com` keeps (nothing was contacted); the `history.txt` format of the
  prompt_toolkit version a host actually runs.
- Not determined: what CSI writes, since it has no public source or package.
