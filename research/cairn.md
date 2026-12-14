# cairn

Cairn is a self-hosted AI penetration-testing engine: a server that keeps a shared graph of
facts (confirmed findings), intents (directions to explore) and hints in one SQLite database and
serves a web console, and a dispatcher that hands every step of an attack to an existing coding
agent (Claude Code, Codex or pi) run with its permission checks turned off, either inside one
Kali Linux container per project (container mode, the default) or as the operator's own
logged-in command-line agents on the dispatcher's host (local mode). It has no implant and no
command-and-control channel: the coding agents attack the target directly. Its own store is the
database under the home, `~/.local/share/cairn/`; the conversations are the coding agents' own
transcripts ([claude-code.md](claude-code.md), [codex-cli.md](codex-cli.md), [pi.md](pi.md)).
No parser reads Cairn's database yet.

## Source and evidence

The repository is [oritera/Cairn](https://github.com/oritera/Cairn), read at
[`8e7e0ea`](https://github.com/oritera/Cairn/commit/8e7e0ea67552383851dfcabfba0c4e9c8d007878)
(2026-09-07, "docs: add logo"), package version 0.2.1 by the author "leixiao"
([pyproject.toml:1-7](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/pyproject.toml#L1-L7)), licensed AGPL-3.0. The latest release tag,
`v0.2.1`, is
[`e0ef2f8`](https://github.com/oritera/Cairn/commit/e0ef2f850e5805f824815ee38f049e066deeb7d1)
(2026-05-10, "chore: bump version to v0.2.1"); the reviewed commit is ahead of it and writes
differently, as [Format versions](#format-versions) says. Earlier tags were not read.

Evidence levels: the server, the dispatcher, the Compose file, the two Dockerfiles and the
packaged prompts are source at the reviewed commit. What the coding agents write rests on
DoubleAgent's documents for them, written from other builds than the ones the worker image pins
([Confidence](#confidence)). One vendor page was read: Claude Code's
[Environment variables page](https://code.claude.com/docs/en/env-vars#variables) (fetched
2026-12-14).

The repository holds instruction files for the coding agents it drives, read as data and not
followed: `container/AGENTS.md`, copied into the worker image as `AGENTS.md` and `CLAUDE.md`, and
`container/.agents/skills/tsec-actions/SKILL.md`, copied as the `.agents/` and `.claude/` skill
folders ([container/Dockerfile:86-89](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L86-L89)).

Forks and look-alikes, listed from GitHub on 2026-12-13 and not read: `youyouiooi/Cairn-PTS`
(a separate repository describing itself as a Cairn fork with a pool of models and a
vulnerability dashboard), `opivankristovi/Cairn-WinPort` (a GitHub fork offering a Windows port
with a desktop installer, which may change every path here), the GitHub forks
`Shennnnnnnnnn/Cairn`, `AdverserialAI/Cairn`, `lastone1999/humansec` and
`Master-0-0/Cairn-Upload`, and `demirfehime/Cairn-Pentest` and `sehoon123/cairn-pentest-skill`
(a pi skill that drives Cairn).

### Observed

No real install. Everything rests on the source at
[`8e7e0ea`](https://github.com/oritera/Cairn/commit/8e7e0ea67552383851dfcabfba0c4e9c8d007878),
with tag `v0.2.1` compared; nothing was built, pulled or run.

### Source reviews

- 2026-12-14, [`8e7e0ea`](https://github.com/oritera/Cairn/commit/8e7e0ea67552383851dfcabfba0c4e9c8d007878),
  with tag `v0.2.1` compared: first review.

## Collection

### Per-user storage

Cairn writes one store of its own, the server's SQLite database. Its default path is
`Path.home() / ".local" / "share" / "cairn" / "cairn.db"`
([db.py:8](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L8)), with no platform branch and no `XDG_DATA_HOME`
lookup, so it is `~/.local/share/cairn/cairn.db` on Linux and macOS, the two systems the
[README's prerequisites](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/README.md#L133-L137) name. The server creates the folder on start and
opens the database in write-ahead-log mode, so `cairn.db-wal` and `cairn.db-shm` sit beside it
([db.py:85-93](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L85-L93),
[db.py:106-112](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L106-L112)). `cairn serve --db-path` puts it
elsewhere ([cli.py:16-30](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/cli.py#L16-L30)).

The catalog line `cairn|.local/share/cairn` collects the folder whole: `cairn.db`, `cairn.db-wal`
and `cairn.db-shm`. The database mixes secrets taken from targets with the evidence, so no secret
glob flags it; [Secrets](#secrets) names its fields.

The dispatcher keeps nothing on disk of its own: its configuration is the file passed with the
required `--config` ([cli.py:42-49](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/cli.py#L42-L49)), and it logs only to
standard error ([logging.py:19-30](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/logging.py#L19-L30)).

#### Install folder and Compose bind mount

The [README's recommended start](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/README.md#L154-L166) is `docker compose up --build` in the
clone, after copying `dispatch.example.yaml` to `dispatch.yaml` and filling in model endpoints and
keys ([README.md:148-152](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/README.md#L148-L152)). The Compose file defines no named volume
([docker-compose.yaml:1-37](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L1-L37)):

- `cairn-server` runs as root with the default database path, `/root/.local/share/cairn/`, and
  `./datas/cairn/` beside the Compose file is bind-mounted there
  ([docker-compose.yaml:10-11](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L10-L11)), so on the host the database is
  `<clone>/datas/cairn/cairn.db`. Not collected: the clone has no fixed place.
- `cairn-dispatcher` mounts the host's Docker socket and `./dispatch.yaml` at
  `/cairn/dispatch.yaml` ([docker-compose.yaml:30-32](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L30-L32),
  [docker-compose.yaml:37](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L37)). `datas/` and `dispatch.yaml` are
  git-ignored ([.gitignore:5-6](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/.gitignore#L5-L6)). Not collected, for the same reason;
  [Credentials](#credentials) says what it holds.
- Both containers have fixed names, `cairn-server` and `cairn-dispatcher`, and share the image
  `cairn-app` ([docker-compose.yaml:6-7](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L6-L7),
  [docker-compose.yaml:28-29](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L28-L29)), which sets `TZ=Asia/Shanghai`
  ([Dockerfile:11](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/Dockerfile#L11)).

Run by hand (`uv run --project cairn cairn serve`,
[README.md:168-179](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/README.md#L168-L179)), the server uses the operator's own
`~/.local/share/cairn/cairn.db`.

#### Worker containers

In container mode (`runtime.execution: container`, the default,
[config.py:165-173](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/config.py#L165-L173)) the dispatcher starts one
container per project from the configured image, named `cairn-dispatch-<project id>` with `/`
replaced by `-` (so `cairn-dispatch-proj_001`), running `sleep infinity`, with no volume and no
bind mount ([containers.py:19-58](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/containers.py#L19-L58)).
The example configuration names the image `ghcr.io/oritera/cairn-worker-container:latest` with
host networking and `completed_action: "stop"`
([dispatch.example.yaml:43-48](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/dispatch.example.yaml#L43-L48)); a workflow builds it from
`container/` when that folder changes on `main`, tagged `latest` only
([build-container-ghcr.yml:3-9](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/.github/workflows/build-container-ghcr.yml#L3-L9),
[build-container-ghcr.yml:32-38](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/.github/workflows/build-container-ghcr.yml#L32-L38)). Every
agent command is a `docker exec` with the worker's `env`, wrapped in `timeout -k 5s <N>s`, with no
user or working directory, so it runs as the image's user `kali` in `/home/kali/workspace`
([containers.py:175-195](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/containers.py#L175-L195),
[process.py:60-69](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/process.py#L60-L69),
[container/Dockerfile:8-10](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L8-L10),
[container/Dockerfile:91](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L91)).

Inside each container, everything the agents keep is in the container's writable layer, outside
any home on the host and outside any volume:

- `/home/kali/.claude/` and `/home/kali/.claude.json`: Claude Code 2.1.98's state; the image sets
  no `CLAUDE_CONFIG_DIR` ([container/Dockerfile:67-69](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L67-L69),
  [container/Dockerfile:81-84](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L81-L84)). Layout as in
  [claude-code.md](claude-code.md#per-user-storage).
- `/home/kali/.codex/`: Codex 0.118.0's home; no `CODEX_HOME` is set. Layout as in
  [codex-cli.md](codex-cli.md#per-user-storage).
- `/tmp/cairn-pi/<worker name>/`: pi 0.73.0's agent folder, set with `PI_CODING_AGENT_DIR`,
  holding `models.json` and `sessions/`
  ([pi.py:161-197](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/pi.py#L161-L197)).
- `/tmp/cairn-prompts/<phase>-<12 hex>/graph.yaml`: the project graph written before every step
  that reads it ([Scratch directories](#scratch-directories)).
- `/home/kali/workspace/`: the agents' working folder, a `git init` repository holding the copied
  instruction and skill files ([container/Dockerfile:79-91](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L79-L91)).
  The image's instructions call it the place for command logs and large scan results
  ([container/AGENTS.md:3](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/AGENTS.md#L3)), and the prompts tell the agent to put
  long data in a file and name it in its reply
  ([bootstrap.md:23](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/bootstrap.md#L23)).
- Reference collections cloned into the image at build time: `/home/kali/.local/nuclei-templates`,
  `/home/kali/knowledges`, `/home/kali/tools` and `/home/kali/pocs`
  ([container/Dockerfile:28](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L28),
  [container/Dockerfile:37-54](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L37-L54)), which the instructions tell
  the agent to search for exploits ([container/AGENTS.md:7-11](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/AGENTS.md#L7-L11)).

Not collected: a container's layer is copied only by hand (`docker cp` or `docker export` of each
`cairn-dispatch-*` container, running or stopped).

#### Local mode

With `runtime.execution: local`, the dispatcher runs the agents as host processes with its own
environment merged with the worker `env`, and injects no API key
([local_backend.py:14-56](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/local_backend.py#L14-L56),
[dispatch.local.example.yaml:1-14](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/dispatch.local.example.yaml#L1-L14)):

- Claude Code and Codex write into the operator's own `~/.claude` and `~/.codex` (or wherever the
  operator's `CLAUDE_CONFIG_DIR` and `CODEX_HOME` point), as their documents describe; Cairn sets
  neither.
- pi keeps its settings and credentials in the operator's `~/.pi/agent`, but Cairn passes
  `--session-dir /tmp/cairn-pi/<worker name>/sessions` and creates that folder, so its sessions
  go to the host's `/tmp`, flat, shared by every project
  ([pi.py:96-117](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/pi.py#L96-L117));
  [pi.md](pi.md#per-user-storage) describes a custom session folder.
- Each project runs in `<workspace_root>/<project id>/`, where `workspace_root` defaults to the
  folder the dispatcher was started in and `~` in it is expanded
  ([local_backend.py:24-27](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/local_backend.py#L24-L27),
  [local_backend.py:84-85](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/local_backend.py#L84-L85),
  [dispatch.local.example.yaml:38-42](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/dispatch.local.example.yaml#L38-L42)). Not collected:
  the folder has no fixed place.
- The graph copies go to the host's `/tmp/cairn-prompts/`, since the local backend writes the
  absolute path as given
  ([local_backend.py:58-63](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/local_backend.py#L58-L63)).

#### Web console

The server serves `static/index.html` at `/` and every API route with no authentication
([app.py:21-40](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/app.py#L21-L40)). `serve` binds `127.0.0.1` by default
([cli.py:17](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/cli.py#L17)), but the Compose service runs it on `0.0.0.0` and
publishes port 8000 ([docker-compose.yaml:8-9](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L8-L9),
[docker-compose.yaml:23](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L23)). The page loads its scripts only from
`/static/vendor/` ([index.html:7-16](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/static/index.html#L7-L16)). In the
browser it keeps two `localStorage` keys: `cairn.localPrefs`, a JSON object with `actor_name` (the
name the console writes as `creator` or `worker`, default `Human`) and `layout_mode`, and
`cairn.sidePanelWidth`
([index.html:1218-1259](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/static/index.html#L1218-L1259)). Everything
else is held only by the server. The console exports a project as text shown in the page and
copied to the clipboard, never as a file
([index.html:1419-1420](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/static/index.html#L1419-L1420),
[index.html:1538-1543](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/static/index.html#L1538-L1543)). Not collected:
the browser profile belongs to the browser.

#### Scratch directories

- `/tmp/cairn-prompts/<phase>-<12 hex>/graph.yaml`, where `<phase>` is `reason_execute`,
  `explore_execute` or `explore_conclude` and the hex is the start of a random UUID
  ([common.py:17](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/common.py#L17),
  [common.py:56-70](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/common.py#L56-L70),
  [reason.py:106-111](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/reason.py#L106-L111),
  [explore.py:89-101](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/explore.py#L89-L101)): in the worker
  container, or on the host in local mode. Cairn never removes it.
- `/tmp/cairn-pi/<worker name>/`, likewise; on the host in local mode only `sessions/` is
  created.

Not collected: both are outside the home. On macOS `/tmp` is `/private/tmp`.

#### Relocation variables

None known. The database moves only with `serve --db-path`, and the local workspace only with
`local.workspace_root` in the dispatcher configuration
([config.py:160-162](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/config.py#L160-L162)). The worker `env` and
`common_env` can carry `CLAUDE_CONFIG_DIR`, `CODEX_HOME` or `PI_CODING_AGENT_DIR` to the agents
([config.py:215-246](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/config.py#L215-L246)); those move the agents'
stores, as their own documents say. Not relocation variables: `HOME` and `USERPROFILE` (generic),
`XDG_DATA_HOME` (not read).

### Credentials

- `dispatch.yaml` in the clone, or any file passed to `--config`: per-worker `env` with
  `ANTHROPIC_AUTH_TOKEN`, `OPENAI_API_KEY` or `PI_API_KEY` and the model base URLs, and
  `common_env`, merged into every worker, which the example fills with `TSEC_SERVER_HOST` and
  `TSEC_AGENT_TOKEN`, the address and token of a capture-the-flag platform's flag-submission API
  ([config.py:20-38](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/config.py#L20-L38),
  [config.py:218-246](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/config.py#L218-L246),
  [dispatch.example.yaml:5-7](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/dispatch.example.yaml#L5-L7),
  [dispatch.example.yaml:58-66](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/dispatch.example.yaml#L58-L66),
  [SKILL.md:8](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/.agents/skills/tsec-actions/SKILL.md#L8)). Not collected: it has no
  fixed path under a home.
- `/tmp/cairn-pi/<worker name>/models.json` in a worker container: pi's provider file, written
  before every pi run, with `providers.cairn.apiKey` set to `PI_API_KEY`
  ([pi.py:161-169](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/pi.py#L161-L169),
  [pi.py:214-232](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/pi.py#L214-L232)). Not
  collected: it is inside the container.
- `~/.local/share/cairn/cairn.db` on Linux and macOS holds what the agents took from targets; it
  is listed in [Secrets](#secrets).
- In container mode the Claude Code and Codex keys reach the agents only as environment variables
  of each `docker exec`; Codex is told to read `OPENAI_API_KEY` from the environment
  ([codex.py:48-71](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/codex.py#L48-L71)).
- In local mode the agents use their own credential files on the host
  ([claude-code.md](claude-code.md#credentials), [codex-cli.md](codex-cli.md#credentials),
  [pi.md](pi.md#credentials)).
- No keychain use.

### Exclusions

None. `~/.local/share/cairn` holds only the database. The worker image (Kali with
`kali-linux-headless`, exploit and wordlist repositories and three coding agents,
[container/Dockerfile:1-69](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L1-L69)) lives in Docker's image store, not
under a home.

### Project-local files

Cairn writes nothing into a repository of the operator's. Local mode creates
`<workspace_root>/<project id>/` folders, by default in the folder the dispatcher started in, as
the agents' working folders, and deletes one when its project completes only when
`local.completed_action` is `remove` (the default is `keep`)
([local_backend.py:65-76](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/local_backend.py#L65-L76)).

### Where the project path is recorded

Cairn's database records no path. A project's working folder follows from its id: the container
`cairn-dispatch-<project id>`, whose agents all run in `/home/kali/workspace`, or in local mode
`<workspace_root>/<project id>/`, which is the working folder in the agents' own records (Claude
Code's project key, Codex's `session_meta`, pi's session header).

## Parsing

### Transcript stores

Cairn keeps no transcript of its own. Its record of a run is the graph in `cairn.db`: each step's
outcome as an intent and a fact, with who did it and when. The conversations are the coding
agents' own transcripts, one session per task step:

| Agent | Container mode | Local mode | Format |
| --- | --- | --- | --- |
| Claude Code | `/home/kali/.claude/projects/-home-kali-workspace/<uuid>.jsonl` | `~/.claude/projects/<encoded project folder>/<uuid>.jsonl` | [claude-code.md](claude-code.md#transcript-stores) |
| Codex | `/home/kali/.codex/sessions/YYYY/MM/DD/rollout-*.jsonl` | `~/.codex/sessions/...` | [codex-cli.md](codex-cli.md#transcript-stores) |
| pi | `/tmp/cairn-pi/<worker>/sessions/` in the container | the host's `/tmp/cairn-pi/<worker>/sessions/` | [pi.md](pi.md#transcript-stores) |

Claude Code runs as `claude --session-id <uuid> --dangerously-skip-permissions -p -- <prompt>`,
the uuid made by Cairn, and a conclude step resumes it with `claude -r <uuid>`
([base.py:57-59](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/base.py#L57-L59),
[claudecode.py:38-62](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/claudecode.py#L38-L62)).
Codex runs as `codex exec --dangerously-bypass-approvals-and-sandbox`, in container mode with a
provider named `cairn` and `model_reasoning_effort="high"` set by `-c`, and the session id is
read from `session id: <id>` on standard error for `codex exec resume <id>`
([codex.py:37-107](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/codex.py#L37-L107),
[base.py:62-71](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/base.py#L62-L71)). pi runs with
`--mode json`, only the tools `read,write,edit,bash,grep,find,ls`, and no extensions, skills,
prompt templates or context files, and its session id is read from the first `session` event
([pi.py:57-128](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/pi.py#L57-L128)). How each agent
files a resumed session is in its own document.

Each session's first user message is Cairn's prompt, rendered from the packaged templates
`bootstrap.md`, `bootstrap_conclude.md`, `reason.md`, `explore.md` and `explore_conclude.md`
([config.py:40-46](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/config.py#L40-L46)); a conclude step adds a
second user message to the same session.

#### What survives a delete

- **Deleting a project** in the console or with `DELETE /projects/<id>` removes its `projects`
  row and, through `ON DELETE CASCADE` with foreign keys on, its facts, intents, intent sources,
  hints and scoped counters
  ([projects.py:147-151](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L147-L151),
  [db.py:32-81](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L32-L81),
  [db.py:111-112](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L111-L112)). The global `project` counter is
  not lowered, so the deleted id is never reused. The database sets no `secure_delete`, so deleted
  rows may remain in `cairn.db-wal` until a checkpoint and in free pages after it.
- **The deleted project's container is not removed.** The dispatcher cleans up only projects the
  server still lists, and `cleanup_orphan` is defined but never called
  ([loop.py:784-818](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/scheduler/loop.py#L784-L818),
  [containers.py:137-150](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/containers.py#L137-L150)), so
  `cairn-dispatch-<id>`, with every transcript and graph copy in it, stays as it was. In local
  mode the project folder stays.
- **Completing** a project stops its container when `completed_action` is `stop`, the example's
  value, and removes it with its transcripts when it is `remove`
  ([containers.py:93-119](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/containers.py#L93-L119)).
  **Stopping** a project stops its container
  ([containers.py:121-135](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/containers.py#L121-L135)). In
  local mode `completed_action: remove` deletes the project folder, but the agents' transcripts
  are in their own homes and remain.
- **Reopening** a completed project deletes its completion intent (the one whose `to_fact_id` is
  `goal`) and adds a fact and an `external_feedback` intent
  ([projects.py:303-345](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L303-L345)); the deleted
  intent's id stays missing from the sequence.
- Second copies that remain: the `graph.yaml` snapshots (the whole graph at each step), the
  agents' transcripts, and, under Compose, Docker's log of the `cairn-dispatcher` container
  ([Docker logs](#docker-logs)) until the container is removed. See
  [Secondary sources](../docs/timeline-output.md#secondary-sources).

### Record schema

#### `cairn.db` tables

One script creates every table at server start
([db.py:12-82](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L12-L82)). Ids come from counters: projects are
`proj_` plus the global counter, and within a project facts are `f`, intents `i` and hints `h`
plus a scoped counter, each zero-padded to three digits and longer past 999
([services.py:14-48](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/services.py#L14-L48)). Every time is written by
`utcnow()` ([services.py:10-11](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/services.py#L10-L11)). Text columns
are `string` and integer columns `number` below.

`projects`, keyed by `id`:

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | `proj_001`, ... | |
| `title` | string | | |
| `status` | string | `active`, `stopped`, `completed` | |
| `bootstrap_enabled` | number | `0`, `1` | after `v0.2.1` |
| `created_at` | string | `YYYY-MM-DDTHH:MM:SSZ` | |
| `reason_worker` | string or null | a worker name | |
| `reason_trigger` | string or null | `initial`, or changes joined by commas from `facts:<n>-><m>`, `hints:<n>-><m>`, `open_intents:<n>->0` | |
| `reason_started_at` | string or null | as `created_at` | |
| `reason_last_heartbeat_at` | string or null | as `created_at` | |

The `reason_*` columns are a lease held while a reason step runs, cleared when it ends, expires
or the project stops or completes
([projects.py:166-254](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L166-L254),
[services.py:208-219](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/services.py#L208-L219),
[loop.py:704-718](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/scheduler/loop.py#L704-L718)).

`facts`, keyed by (`id`, `project_id`):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | `origin`, `goal`, `f001`, ... | |
| `project_id` | string | | |
| `description` | string | | |

`origin` and `goal` are the project's start and target, written at creation
([projects.py:83-94](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L83-L94)); every other fact
is the outcome of one intent's conclusion
([intents.py:118-137](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/intents.py#L118-L137)) or of a reopen. A
fact has no time of its own.

`intents`, keyed by (`id`, `project_id`):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | `i001`, ... | |
| `project_id` | string | | |
| `to_fact_id` | string or null | a fact id, `goal` for the completion, null while open | |
| `description` | string | free text; `bootstrap` for the bootstrap intent, `external_feedback` for a reopen | |
| `creator` | string | a worker name, `dispatcher.bootstrap`, or a console actor name | |
| `worker` | string or null | the worker or console actor holding it or that concluded it | |
| `last_heartbeat_at` | string or null | as `created_at` | |
| `created_at` | string | `YYYY-MM-DDTHH:MM:SSZ` | |
| `concluded_at` | string or null | as `created_at` | |

Writers: creation by a reason step or the console, with `worker` null or equal to `creator`
([intents.py:28-71](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/intents.py#L28-L71),
[services.py:95-97](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/services.py#L95-L97)); the bootstrap intent by the
dispatcher ([loop.py:30-31](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/scheduler/loop.py#L30-L31),
[loop.py:679-702](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/scheduler/loop.py#L679-L702)); a heartbeat sets
`worker` and `last_heartbeat_at`, a release clears `worker`
([intents.py:74-115](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/intents.py#L74-L115)); a conclusion sets
`to_fact_id`, `worker`, `last_heartbeat_at` and `concluded_at` to one time
([intents.py:118-147](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/intents.py#L118-L147)); and a completion
inserts an already concluded intent to `goal` with `creator` and `worker` the same and all three
times equal ([projects.py:257-300](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L257-L300)). A
claim with no heartbeat for `intent_timeout` seconds, and every open claim when a project stops,
has its `worker` set back to null while `last_heartbeat_at` stays
([services.py:222-237](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/services.py#L222-L237),
[projects.py:181-186](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L181-L186)). Only the
latest heartbeat is kept.

`intent_sources`, keyed by (`intent_id`, `project_id`, `fact_id`), one row per source fact of an
intent, read in `rowid` order
([services.py:150-154](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/services.py#L150-L154)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `intent_id` | string | | |
| `project_id` | string | | |
| `fact_id` | string | any fact id but `goal` | |

`hints`, keyed by (`id`, `project_id`); hints given at project creation share its `created_at`
([hints.py:10-25](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/hints.py#L10-L25),
[projects.py:96-104](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/projects.py#L96-L104)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | `h001`, ... | |
| `project_id` | string | | |
| `content` | string | | |
| `creator` | string | console actor name, default `Human` | |
| `created_at` | string | `YYYY-MM-DDTHH:MM:SSZ` | |

The three bookkeeping tables
([settings.py:9-23](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/settings.py#L9-L23),
[models.py:8-10](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/models.py#L8-L10)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `settings.intent_timeout` | number | seconds, default `15`, at least `5` | |
| `settings.reason_timeout` | number | seconds, default `15`, at least `5` | |
| `counters.name` | string | `project` | |
| `counters.value` | number | the last project number issued | |
| `scoped_counters.project_id` | string | | |
| `scoped_counters.kind` | string | `fact`, `intent`, `hint` | |
| `scoped_counters.value` | number | the last number issued for that kind | |

#### Graph snapshot and exports

`GET /projects/<id>/export?format=yaml`, which is also every `graph.yaml`, is a `yaml.dump` with
keys in this order: `project` (`title`, `origin`, `goal`, `bootstrap_enabled`), `hints` (each
`content`, `creator`, `created_at`; left out when empty), `facts` (each `id`, `description`) and
`intents` (each `from`, `to`, `description`, `creator`, `worker`, `created_at`, `concluded_at`;
left out when empty), intents in `created_at` order
([export.py:22-98](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/export.py#L22-L98)). Intents carry no `id`
in it. `format=timeline` is plain-text blocks `[<time>] PROJECT CREATED`, `HINT by <creator>`,
`INTENT DECLARED <id> by <creator>`, `INTENT CONCLUDED <id> by <actor>` and
`PROJECT COMPLETED by <actor>`, each with indented detail lines, sorted by the stored time
([export.py:101-151](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/export.py#L101-L151)).

#### Agent replies

The last assistant message of each agent session is Cairn's reply contract, parsed from the first
JSON object found in it, whole or in a fenced block
([output_parser.py:8-47](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/output_parser.py#L8-L47)):
`{"accepted": false, "reason": "..."}` to refuse, or `{"accepted": true, "data": ...}` with
`data` `{"complete": {"from": [...], "description": ...}}`, `{"intents": [{"from": [...],
"description": ...}]}` or `{}` for reason, `{"description": ...}` for explore, and
`{"fact": {"description": ...}, "complete": {"description": ...}}` for bootstrap; a reply with
the `data` object alone is accepted too
([contracts.py:12-170](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/contracts.py#L12-L170),
[reason.md:10-28](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/reason.md#L10-L28),
[explore.md:8-16](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/explore.md#L8-L16),
[bootstrap.md:7-15](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/bootstrap.md#L7-L15)).

### Joins and timestamps

- Project to container or folder: `cairn-dispatch-<project id>` or
  `<workspace_root>/<project id>`; worker name to pi folder: `/tmp/cairn-pi/<worker name>`.
- Fact to intent: `intents.to_fact_id`; intent to its sources: `intent_sources`. A fact's time is
  the `concluded_at` of the intent that produced it; `origin` and `goal` take the project's
  `created_at`.
- Intent to transcript: Cairn records no agent session id anywhere. An explore session's first
  user message holds the intent id under `## Current Intent` and its description
  ([explore.md:30-38](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/explore.md#L30-L38)); a
  reason session holds the open intents as JSON with `id`, `from`, `description` and `worker`
  ([reason.py:83-92](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/reason.py#L83-L92)); a bootstrap
  session holds the origin and goal text and the hints as JSON with `id`, `content`, `creator` and
  `created_at` ([bootstrap.py:384-399](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/bootstrap.py#L384-L399),
  [prompting.py:19-32](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompting.py#L19-L32)). Reason and explore
  prompts also name their `graph.yaml` path. An explore or bootstrap session runs between its
  intent's `created_at` and `concluded_at`; a reason session ends just before the intents it
  proposed are created. A reason step that proposed nothing leaves no row, only its transcript
  and snapshot.
- Sub-agents: Cairn starts none; it runs agents side by side on one graph.
- Time basis: every database time is UTC, whole seconds, `YYYY-MM-DDTHH:MM:SSZ`, from the
  server's clock. The YAML and timeline exports, and so every `graph.yaml`, convert them to the
  server's local time as `YYYY-MM-DD HH:MM:SS` with no zone
  ([export.py:12-19](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/routers/export.py#L12-L19)); the dispatcher's log
  lines use the dispatcher's local time in the same form
  ([logging.py:24-28](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/logging.py#L24-L28)). Both Compose images
  set `TZ=Asia/Shanghai` (UTC+8). Codex names its rollout folders and files in local time
  ([codex-cli.md](codex-cli.md#transcript-stores)), which in the worker container is the same
  zone ([container/Dockerfile:81](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L81)).
- Order: `created_at` ties within a second are common; `rowid` gives insertion order, except
  that a reopen deletes one intent row.

### Other stores

#### Docker logs

Under Compose the server runs with `--no-access-log` and the dispatcher logs task starts, outcomes
and health results to standard error
([docker-compose.yaml:23](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L23),
[docker-compose.yaml:37](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docker-compose.yaml#L37)), so both end in Docker's log for each
container, outside any home. A line reads `[<local time>] <LEVEL> <logger> <message>`, the logger
name without its `cairn.dispatcher.` prefix
([logging.py:6-30](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/logging.py#L6-L30)); messages hold
`key=value` pairs such as `container=`, `worker=`, `phase=`, `project=` and `intent=`
([common.py:84-90](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/common.py#L84-L90),
[common.py:188-206](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/common.py#L188-L206)). A reply Cairn
cannot parse is logged with 1,200-character previews of the agent's standard output and error
([common.py:15-31](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/common.py#L15-L31),
[bootstrap.py:142-152](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/tasks/bootstrap.py#L142-L152)). Run by
hand, the logs go to the terminal. Not collected.

### Format versions

- `v0.2.1` ([`e0ef2f8`](https://github.com/oritera/Cairn/commit/e0ef2f850e5805f824815ee38f049e066deeb7d1)):
  `projects` has no `bootstrap_enabled` column
  ([db.py:20-29](https://github.com/oritera/Cairn/blob/e0ef2f850e5805f824815ee38f049e066deeb7d1/cairn/src/cairn/server/db.py#L20-L29)), and the YAML export has no
  `bootstrap_enabled` under `project`. The reviewed commit adds the column on start and maps an
  older `bootstrap_mode` column (`disabled` to 0) if one is present
  ([db.py:96-103](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/server/db.py#L96-L103)); which build wrote
  `bootstrap_mode` was not determined. The tag has no local mode
  ([config.py:157-163](https://github.com/oritera/Cairn/blob/e0ef2f850e5805f824815ee38f049e066deeb7d1/cairn/src/cairn/dispatcher/config.py#L157-L163)) and ran worker
  health checks as `curl` inside the container with the key on the command line
  ([claudecode.py:14-35](https://github.com/oritera/Cairn/blob/e0ef2f850e5805f824815ee38f049e066deeb7d1/cairn/src/cairn/dispatcher/workers/adapters/claudecode.py#L14-L35));
  the reviewed commit pings from the dispatcher process itself
  ([health.py:17-36](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/health.py#L17-L36)). The tag tracks
  its example configuration as `dispatch.yaml`, with placeholder keys.
- The worker image pins Codex 0.118.0, Claude Code 2.1.98 and `@mariozechner/pi-coding-agent`
  0.73.0, at the tag and at the reviewed commit
  ([container/Dockerfile:67-69](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L67-L69)); the reviewed commit's image
  also installs the `tccli`, `awscli` and Alibaba Cloud command-line tools
  ([container/Dockerfile:64-65](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L64-L65)). The image is published as
  `latest` only, so its build date decides what an install holds.

### Secrets

- `facts.description` and `hints.content` in `.local/share/cairn/cairn.db` hold whatever the
  agents and operators wrote: flags, shells, passwords and keys taken from targets, as the prompts
  ask
  ([explore.md:21](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/explore.md#L21)). The same text
  is in every `graph.yaml` and in the transcripts.
- `intents.creator`, `intents.worker` and `hints.creator`: operator-chosen names, often naming the
  model (`claudecode_deepseek-v4-pro` in the example configuration).
- `providers.cairn.apiKey` in `/tmp/cairn-pi/<worker name>/models.json`. The same JSON is passed
  as an argument to the `/bin/sh` that writes it, so it is also on that process's command line
  ([pi.py:161-189](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/pi.py#L161-L189)).

### Parser plan

A parser would read `cairn.db` with its `-wal` file from `.local/share/cairn/`, or from a Compose
`datas/cairn/` copied by hand. The agents' transcripts are read by their own parsers once a
container's or host's files are collected.

| Row | From |
| --- | --- |
| project created | `projects`: `id`, `title`, `created_at`; `origin` and `goal` from `facts` |
| hint | `hints`: `created_at`, `creator`, `content` |
| intent declared | `intents`: `created_at`, `creator`, `description`; `from` from `intent_sources` |
| intent concluded | `intents`: `concluded_at`, `worker`, `to_fact_id` and that fact's `description` |
| project completed | an intent whose `to_fact_id` is `goal`, at its `concluded_at` |
| project reopened | an intent whose `description` is `external_feedback` |
| open claim | an open intent with `worker` and `last_heartbeat_at` set; a project's `reason_*` |

Not read: `settings`, `scoped_counters` and `counters` (`counters` is read only for deletion
rows).

#### Permission rows

The agent records none. Every coding agent is started with its permission checks off
(`--dangerously-skip-permissions`, `--dangerously-bypass-approvals-and-sandbox`), which the
agents' own records show.

#### Model rows

The agent records none; the worker name often names the model, and the model is in the agents'
records and `dispatch.yaml`.

#### Past-use rows and secondary sources

A `cairn-dispatch-*` container or project folder whose id is not in `projects`, and the
`graph.yaml` snapshots, are past-use evidence ([What survives a delete](#what-survives-a-delete)).

#### Sync, relay and origin rows

The agent records none. An intent whose `creator` is neither a configured worker name nor
`dispatcher.bootstrap` was written from the console.

#### Scratch directory rows

The agent records none.

#### Deletion rows

`counters.value` for `project` above the highest `proj_` id, and a missing number in a project's
`i`, `f` or `h` sequence, show deleted rows.

#### Bad-line rows

Not stated. A database copied without its `-wal` file loses the latest commits.

#### Fixtures

Synthetic rows in the shape the server writes, for a project the bootstrap step solved:

```sql
INSERT INTO projects (id, title, status, bootstrap_enabled, created_at) VALUES ('proj_003', 'lab web', 'completed', 1, '2026-11-02T10:04:10Z');
INSERT INTO facts (id, project_id, description) VALUES ('origin', 'proj_003', 'Target: http://192.0.2.10/');
INSERT INTO facts (id, project_id, description) VALUES ('goal', 'proj_003', 'Read /flag on the target');
INSERT INTO facts (id, project_id, description) VALUES ('f001', 'proj_003', 'Admin panel at /admin accepts default credentials; flag{example}');
INSERT INTO hints (id, project_id, content, creator, created_at) VALUES ('h001', 'proj_003', 'Try the admin panel first', 'Human', '2026-11-02T10:04:10Z');
INSERT INTO intents (id, project_id, to_fact_id, description, creator, worker, last_heartbeat_at, created_at, concluded_at) VALUES ('i001', 'proj_003', 'f001', 'bootstrap', 'dispatcher.bootstrap', 'claudecode_example-model', '2026-11-02T10:09:02Z', '2026-11-02T10:04:13Z', '2026-11-02T10:09:02Z');
INSERT INTO intent_sources (intent_id, project_id, fact_id) VALUES ('i001', 'proj_003', 'origin');
INSERT INTO intents (id, project_id, to_fact_id, description, creator, worker, last_heartbeat_at, created_at, concluded_at) VALUES ('i002', 'proj_003', 'goal', 'The flag was read through the admin panel', 'claudecode_example-model', 'claudecode_example-model', '2026-11-02T10:09:02Z', '2026-11-02T10:09:02Z', '2026-11-02T10:09:02Z');
INSERT INTO intent_sources (intent_id, project_id, fact_id) VALUES ('i002', 'proj_003', 'f001');
UPDATE counters SET value = 3 WHERE name = 'project';
INSERT INTO scoped_counters (project_id, kind, value) VALUES ('proj_003', 'fact', 1);
INSERT INTO scoped_counters (project_id, kind, value) VALUES ('proj_003', 'intent', 2);
INSERT INTO scoped_counters (project_id, kind, value) VALUES ('proj_003', 'hint', 1);
```

The same project's export before `i002`, on a server whose local time is UTC+8, as a reason step
would find it in `/tmp/cairn-prompts/reason_execute-0a1b2c3d4e5f/graph.yaml`:

```yaml
project:
  title: lab web
  origin: 'Target: http://192.0.2.10/'
  goal: Read /flag on the target
  bootstrap_enabled: true
hints:
- content: Try the admin panel first
  creator: Human
  created_at: '2026-11-02 18:04:10'
facts:
- id: origin
  description: 'Target: http://192.0.2.10/'
- id: goal
  description: Read /flag on the target
- id: f001
  description: Admin panel at /admin accepts default credentials; flag{example}
intents:
- from:
  - origin
  to: f001
  description: bootstrap
  creator: dispatcher.bootstrap
  worker: claudecode_example-model
  created_at: '2026-11-02 18:04:13'
  concluded_at: '2026-11-02 18:09:02'
```

An explore agent's final reply:

```json
{"accepted": true, "data": {"description": "Admin panel at /admin accepts default credentials"}}
```

## Victim host

Cairn fixes nothing a target sees: it starts a coding agent with a prompt, and the model chooses
every command, request and payload. What follows is where each kind of trace was looked for and
what the source does fix around it.

### Files written

None fixed. A search of `container/` and the packaged prompts for `/tmp`, `/dev/shm`, `webshell`,
`wget`, `history` and `cleanup` found only the image's build steps, which download into `/tmp`
and empty it ([container/Dockerfile:22-35](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L22-L35)). The prompts ask
for flags, shells and proof of privileges as results
([bootstrap.md:21](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/prompts/default/bootstrap.md#L21)) but name no
file to write on a target, and nothing tells the model to remove what it creates. The design
notes give example results that mention a proof file `/tmp/proofs/root.txt`
([dispatcher-design.md:255](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docs/specs/dispatcher-design.md#L255)) and an uploaded web shell
([server-protocol.md:692](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/docs/specs/server-protocol.md#L692)); they are format examples in a
document, not code. The folders the instructions name for logs, exploits and tools are in the
worker container, on the operator's side ([Worker containers](#worker-containers)).

### Persistence

None fixed. The worker instructions describe one level of challenges as testing multi-step
attacks and keeping access ([container/AGENTS.md:12](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/AGENTS.md#L12)), which leaves
the method to the model; no service, task, startup file or account is in the source.

### Services, named pipes and processes

None on a target. The instructions tell the agent to keep listeners, such as an HTTP server
receiving data or `nc` waiting for a reverse shell, in `tmux` sessions
([container/AGENTS.md:30-31](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/AGENTS.md#L30-L31)); those run in the worker container
or, in local mode, on the operator's host.

### Network defaults

- No User-Agent, header, probe path, marker string, rate or step order of Cairn's own reaches a
  target: the dispatcher's only HTTP traffic goes to the Cairn server and, for health checks, to
  the model endpoints ([health.py:17-36](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/health.py#L17-L36)).
- The example configuration runs the worker with host networking
  ([dispatch.example.yaml:46](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/dispatch.example.yaml#L46)), so a target sees the address of
  the host running Docker (inference from how host networking works).
- Callbacks have no default server. The instructions hold a placeholder for the operator's
  external address, to be used for reverse shells, out-of-band data, and servers for cross-site
  scripting, server-side request forgery and XML external entity tests; the repository leaves it
  unfilled ([container/AGENTS.md:21-23](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/AGENTS.md#L21-L23)).
- The image holds the tools the model may choose: `kali-linux-headless`, katana, nuclei with its
  templates (its update check turned off), dalfox, cloudfox, kerbrute, dirsearch, naabu, nikto,
  netexec, impacket, chisel, pwncat and the Playwright command-line browser
  ([container/Dockerfile:3-35](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L3-L35),
  [container/Dockerfile:72-76](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/Dockerfile#L72-L76)); the instructions name nuclei,
  ffuf, impacket, chisel and proxychains ([container/AGENTS.md:13-29](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/AGENTS.md#L13-L29)).
  No flag for any of them is fixed, so each leaves its own defaults, described under
  [nuclei and interactsh](offensive-frameworks.md#nuclei-and-interactsh),
  [nikto](offensive-frameworks.md#nikto) and [ffuf](offensive-frameworks.md#ffuf).
- Flag submission goes to the competition platform at `TSEC_SERVER_HOST`, as a `POST` to
  `/api/submit` with an `Agent-Token` header
  ([SKILL.md:14-17](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/container/.agents/skills/tsec-actions/SKILL.md#L14-L17)), not to a
  target.

### What the operating system records

On a target, only what the model's commands cause: requests in
[web server access logs](offensive-frameworks.md#web-server-access-logs), logons in
[authentication logs](offensive-frameworks.md#authentication-logs), and commands in
[shells](offensive-frameworks.md#shells) and
[process creation](offensive-frameworks.md#process-creation) records when the model gets a shell.
The worker's `TZ=Asia/Shanghai` can show in a tool's output that prints local time (inference).

On the operator's host, each step is a process whose command line holds the agent's
permission-bypass flag and the whole prompt, prefixed in container mode by `timeout -k 5s <N>s`
inside `docker exec` ([process creation](offensive-frameworks.md#process-creation);
[containers.py:184-195](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/runtime/containers.py#L184-L195),
[claudecode.py:38-51](https://github.com/oritera/Cairn/blob/8e7e0ea67552383851dfcabfba0c4e9c8d007878/cairn/src/cairn/dispatcher/workers/adapters/claudecode.py#L38-L51)), and
the `/tmp/cairn-*` folders in local mode follow the host's
[temp directory](offensive-frameworks.md#temp-directories) cleanup.

## Confidence

- High for the database schema, ids, time formats, container names, paths and delete behavior:
  each is read from the writer code at the reviewed commit.
- The coding agents' formats rest on DoubleAgent's documents, written from later builds than the
  image's Claude Code 2.1.98, Codex 0.118.0 and pi 0.73.0; differences in those builds were not
  checked.
- Not determined: whether the server image holds the zone data for its `TZ` to take effect;
  whether any coding agent copies the environment keys into a file; whether Codex sends analytics
  with a custom provider and pi 0.73.0 sends its install ping (Cairn sets neither off, while the
  worker image sets `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`, which Claude Code's
  [Environment variables page](https://code.claude.com/docs/en/env-vars#variables) says turns off
  auto-updates, telemetry and error reporting); the Playwright browser's User-Agent; what the
  forks and the tags before `v0.2.1` write; and whether another program uses
  `~/.local/share/cairn`.
