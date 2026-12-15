# TaskWeaver

[microsoft/TaskWeaver](https://github.com/microsoft/TaskWeaver) at
[`d44ddef23f90059fb17999d3095db4240e98f955`](https://github.com/microsoft/TaskWeaver/commit/d44ddef23f90059fb17999d3095db4240e98f955)
(last commit 2026-03-23), MIT
([LICENSE](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/LICENSE)).
A code-first agent framework that plans and executes Python for data
analytics
([README.md:13](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/README.md#L13)),
with a CLI, a web UI and a sample `project/` directory.

All state lives in the project directory, which is an explicit `--project`
or the nearest ancestor of the working directory that holds
`taskweaver_config.json`, falling back to the working directory
([app_utils.py:6-46](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/utils/app_utils.py#L6-L46),
[config_mgt.py:48](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/config/config_mgt.py#L48)):

- `<project>/workspace/sessions/<session_id>/`
  ([workspace.py:13-28](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/workspace/workspace.py#L13-L28))
  holds `<id>.json` and `<id>_<round>.json`, the session and per-round
  transcript dumps
  ([session.py:122-125](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/session/session.py#L122-L125),
  [267-273](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/session/session.py#L267-L273));
  `planner_prompt_log_*.json` and `code_generator_prompt_log_*.json`
  ([session.py:183-197](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/session/session.py#L183-L197));
  and `cwd/`, the execution working directory, and `ces/`
  ([environment.py:194-198](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/ces/environment.py#L194-L198)).
- `<project>/logs/task_weaver.log`
  ([logging/\_\_init\_\_.py:28-30](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/logging/__init__.py#L28-L30)),
  `<project>/experience/`
  ([session.py:23-25](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/session/session.py#L23-L25)),
  `<project>/env/`
  ([execution_service.py:13-16](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/module/execution_service.py#L13-L16)),
  `<project>/plugins/`
  ([plugin.py:303-309](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/memory/plugin.py#L303-L309)).
- Credentials: `<project>/taskweaver_config.json` key `llm.api_key`
  ([project/taskweaver_config.json:3](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/project/taskweaver_config.json#L3)).

Docker: no named volumes. Container kernel mode bind-mounts the session's
`ces/` and `cwd/` directories
([environment.py:255-263](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/ces/environment.py#L255-L263)),
and the documented `docker run` commands pass no `-v`
([docker.md:38](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/website/docs/usage/docker.md#L38)).

It executes on the host in `local` kernel mode. The default `kernel_mode`
is `container`, which runs code in Docker; `local` runs a Jupyter kernel on
the host and prints a warning
([execution_service.py:17-29](https://github.com/microsoft/TaskWeaver/blob/d44ddef23f90059fb17999d3095db4240e98f955/taskweaver/module/execution_service.py#L17-L29)).

**No catalog line:** no home-relative state, and nothing under the home
records the project path, so project discovery has nothing to read. The
manual step (find `taskweaver_config.json`, collect `workspace/sessions`
beside it) is in [coverage.md](../../docs/coverage.md). Confidence high; the
Chainlit UI (`playground/`) was not read.
