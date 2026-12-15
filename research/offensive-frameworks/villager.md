# Villager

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

## Operator host

### Install marker and listener

- The wheel installs the entry point `villager = interfaces.boot:main`
  (`villager-0.2.1rc1.dist-info/entry_points.txt @18`) and the top-level package names `dist`,
  `interfaces`, `scheduler`, `test` and `tools` (`villager-0.2.1rc1.dist-info/top_level.txt @0`).
  The names are generic, so the `villager-0.2.1rc1.dist-info/` folder in the Python environment is
  the reliable marker of an install.
- `villager serve` listens on every interface:
  `interfaces/boot.py @165` `def serve(host: str = '0.0.0.0', port: int = 37695):`. A task starts
  with `interfaces/interface.py @3810` `@app.post("/task")`.

### Files in the working directory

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

### Processes and outbound traffic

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

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working directory | the folder `villager serve` starts in | `dataset_output/`, `<task id>.mermaid` and the files written only on request | none: no home-relative default | `scheduler/core/sharegpt_logger.py @377`, `interfaces/interface.py @1467` |
| Python argument | `ShareGPTLoggerConfig.output_dir` | the model-call record folder; nothing in the wheel sets it | `dataset_output` | `scheduler/core/sharegpt_logger.py @377` |
| Python argument | the file logger's `filename` | the function log, used only if a caller switches from the console | `function_log.json` | `tools/logging.py @1956` |
| Environment variable | `LOGGING_LEVEL` | filters console output only; not a store | `0` | `tools/logging.py @5278` `os.environ.get("LOGGING_LEVEL", 0)` |

## Victim host

### What the wheel fixes for a target

Not determined. The wheel holds no code that sends a command or a request to a target: that is the
job of the missing MCP service and the Kali and browser servers behind it. A search of the `.py`,
`.json`, `.md` and `.txt` files under `interfaces`, `scheduler` and `tools` for `/tmp`,
`/var/www`, `webshell`, `reverse shell`, `wget`, `curl`, `authorized_keys`, `crontab`, `useradd`,
`bash -i`, `rm -rf` and `shred` found nothing, nor did one for `User-Agent`, `interactsh` and
`oast`. So the wheel fixes no command template, User-Agent, payload file, account or callback
service.

### What the prompts steer

The planner prompt tells the model to use existing tools for security tasks, nuclei for
vulnerability scanning and msfconsole for system vulnerabilities
(`scheduler/core/tasks/task.py @12599` `如漏扫直接使用nuclei，系统漏洞直接使用msfconsole`, quoted as data). The
console test agent's prompt gives the model "the ability to operate Kali Linux Bash"
(`scheduler/core/console/agent_test.py @1625` `Kali Linux Bash`). Neither names a path on a target.
A nuclei run leaves nuclei's traces ([nuclei and interactsh](../scanners.md#nuclei-and-interactsh)); what
msfconsole does depends on the module the model picks.

### Cleanup

None found: a search for `shred`, `HISTFILE`, `history -c`, `rm -rf`, `os.remove`, `unlink` and
`rmtree` found only an unrelated method of the task graph.

## Attribution

Nothing a target sees can be tied to Villager from the wheel. Its traffic is whatever the Kali and
browser servers send; do not read it as MCP-Kali-Server or HexStrike AI without evidence. On the
operator host, `villager-0.2.1rc1.dist-info/`, `dataset_output/*.sharegpt.json`, a `.mermaid` task
graph and a listener on TCP 37695 point to it.

## Confidence

Medium for the operator host: the wheel is the shipped code, but the `config` module and the
service it calls are missing, so the addresses and the task id are not determined. The victim side
is not determined. Also not determined: whether the planner reaches `os_execute_cmd`; whether the
bundled `RAGL.sqlite` knowledge base is read in a normal run; where `loguru` writes by default,
since its code is not in the wheel.

**No catalog line:** every file is relative to the working directory, and nothing is written under a
home.
