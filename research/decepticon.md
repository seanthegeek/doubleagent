# decepticon

Decepticon (catalog agent `decepticon`, from BitterSecurity) is an open-source autonomous red-team
agent: a language model drives an orchestrator that hands work to specialist sub-agents, whose
shell commands run in a Kali Linux "sandbox" container. Its surfaces are a Go launcher
(`decepticon`) that keeps its home in `~/.decepticon` and drives a Docker Compose stack, a terminal
client that runs in that stack's `cli` container, a Python package of LangGraph agents (LangGraph
is LangChain's library for agent graphs) served by `langgraph dev` in the `langgraph` container,
and an MCP server (`decepticon mcp serve`; MCP, the Model Context Protocol, lets another agent call
its tools) that Claude Code, Codex and other agents can register. It has no lineage with another
catalog agent, though it reads and rewrites Claude Code's and Codex's sign-in files. Every
conversation is kept as Python pickle files in the Docker volume `decepticon_langgraph_data`; each
engagement's folder under `~/.decepticon/workspace/` adds a content-free event log, the plan and
the findings. No parser exists; the pickle stores and `events.jsonl` can be parsed
([Parser plan](#parser-plan)).

## Source and evidence

[BitterSecurity/Decepticon](https://github.com/BitterSecurity/Decepticon), Apache 2.0, commit
[`76849b1`](https://github.com/BitterSecurity/Decepticon/commit/76849b10439139fd3e04c2dfab62aacfedc9da08)
(2026-12-13). Every Decepticon claim rests on the source at that commit, read with `git show` and
`git grep`, unless it names another source. Nothing was installed, built, pulled or run.

- **Release tag.** The latest tag is `v2.2.2`, commit
  [`d839e0a`](https://github.com/BitterSecurity/Decepticon/commit/d839e0ab97f554c7b8ad0b16173def499bd24d5f),
  read by fetching raw files at that commit on 2026-12-13. The reviewed commit is ahead of it in
  what it writes ([Format versions](#format-versions)).
- **Shipped packages.** The conversation store is written by libraries that have no public
  repository, `langgraph-runtime-inmem` 0.36.9 and `langgraph-api` 0.16.6, each Elastic 2.0,
  pinned in
  [`uv.lock:1888-1889`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L1888-L1889)
  and
  [`uv.lock:1795-1796`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L1795-L1796).
  They were read as wheels from files.pythonhosted.org at the URLs in `uv.lock`, unpacked into
  empty folders and read with `grep`:
  `langgraph_runtime_inmem-0.36.9-py3-none-any.whl`, 54,367 bytes, sha256
  `b413d26b659ce0c8ff2e50c64eba651fcfd37ce0ef97b48519a2a11bc889ec8d`;
  `langgraph_api-0.16.6-py3-none-any.whl`, 650,492 bytes, sha256
  `ef51c356ed24d068189f0ee4e0d3def7b998320d6fd866341a0008bec43e99cd`; and, for the tag,
  `langgraph_runtime_inmem-0.30.0-py3-none-any.whl`, 51,762 bytes, sha256
  `08a36b83b5e32fe6e30cb25062a1e671a42e2a0206e4043cc95f41198dcbbb12`. Each hash matches
  `uv.lock`. A citation to them is `<file in the wheel> @<0-based byte offset>` with the snippet;
  the files are those of the 0.36.9 wheel unless it says otherwise.
- **Dependencies read from source** at the versions `uv.lock` pins, each a shallow clone of the
  tag: `langgraph-checkpoint` 4.3.0
  ([`uv.lock:1840-1841`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L1840-L1841))
  and `langgraph` 1.2.17
  ([`uv.lock:1778-1779`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L1778-L1779)),
  each in [langchain-ai/langgraph](https://github.com/langchain-ai/langgraph), MIT, at
  [`b7d053b`](https://github.com/langchain-ai/langgraph/commit/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e)
  and
  [`4c52e12`](https://github.com/langchain-ai/langgraph/commit/4c52e129eb1ab69a3da58b799f67929f77d81149);
  `langchain-core` 1.7.0 and `langchain` 1.4.7
  ([`uv.lock:1716-1717`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L1716-L1717),
  [`uv.lock:1688-1689`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L1688-L1689)),
  [langchain-ai/langchain](https://github.com/langchain-ai/langchain), MIT, at
  [`f4e6cde`](https://github.com/langchain-ai/langchain/commit/f4e6cde98d85910cef5d1f43e26e7a497ae861f3);
  and `deepagents` 0.7.32
  ([`uv.lock:908-909`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/uv.lock#L908-L909)),
  [langchain-ai/deepagents](https://github.com/langchain-ai/deepagents), MIT, at
  [`e85c6b9`](https://github.com/langchain-ai/deepagents/commit/e85c6b98087861512d2c5240305e16cfac68a746).
  The `langgraph` image installs exactly these with `uv sync --frozen`
  ([`langgraph.Dockerfile:38`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/langgraph.Dockerfile#L38)).
- **Vendor documentation**, each page fetched 2026-12-14: PostgreSQL's
  [Database File Layout](https://www.postgresql.org/docs/17/storage-file-layout.html), Neo4j's
  [Default file locations](https://neo4j.com/docs/operations-manual/5/configuration/file-locations/)
  and Docker's [Compose volumes reference](https://docs.docker.com/reference/compose-file/volumes/).

### Observed

- No real install. Nothing was installed or run. Every row and shape rests on the source at
  [`76849b1`](https://github.com/BitterSecurity/Decepticon/commit/76849b10439139fd3e04c2dfab62aacfedc9da08)
  and the packages named in [Source and evidence](#source-and-evidence).

### Source reviews

- 2026-12-14: first review, of
  [`76849b1`](https://github.com/BitterSecurity/Decepticon/commit/76849b10439139fd3e04c2dfab62aacfedc9da08)
  and the pinned packages: the home and volume layouts, the credential files and their copies, the
  pickle stores and their record shapes, what a delete or `decepticon remove` leaves, and what the
  agent leaves on the hosts it attacks ([Victim host](#victim-host)).

## Collection

### Per-user storage

The home is `~/.decepticon` on every operating system, collected whole by
`decepticon|.decepticon`. The launcher joins `os.UserHomeDir()` and `.decepticon`, with no platform
branching
([`config.go:29-39`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L29-L39));
the Windows installer uses `%USERPROFILE%\.decepticon`
([`install.ps1:113-114`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.ps1#L113-L114))
and the Unix one `~/.decepticon`
([`install.sh:503-504`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.sh#L503-L504)).
The `cli` container mounts the same folder at `/decepticon-home`
([`docker-compose.yml:595`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L595))
and sets its home there
([`docker-compose.yml:589`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L589)),
so what the terminal client writes lands in the host's home. Files the Python package writes under
`Path.home()` land in the `langgraph` container's own `/root/.decepticon`, not on the host, except
the telemetry folder, which is mounted
([`docker-compose.yml:507`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L507)).

| Path | What it holds |
| --- | --- |
| `.decepticon/.env` | The stack's settings and keys ([Credentials](#credentials)), written from the template built into the launcher ([`config.go:98-101`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L98-L101)); the launcher adds a `DECEPTICON_HOME=<path>` line when none is there ([`start.go:299-307`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L299-L307)) |
| `.decepticon/.env.tmp-<random>`, `.env.bak`, `.env.before-credential-migration` | Copies of `.env` ([Credentials](#credentials)) |
| `.decepticon/.env.example` | The repository's template, downloaded by the installer ([`install.sh:231-234`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.sh#L231-L234)) |
| `.decepticon/.credential-migration.json` | New database and proxy passwords while an upgrade replaces old default ones ([Credentials](#credentials)) |
| `.decepticon/.credential-migration-<16 hex>.complete` | `complete`, one per Compose project, written when that upgrade is done ([`legacy_credentials.go:82-85`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L82-L85), [`legacy_credentials.go:188-193`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L188-L193)) |
| `.decepticon/.version` | The installed release, without the `v` ([`updater.go:631-634`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/updater/updater.go#L631-L634)) |
| `.decepticon/.migrations.json` | Interactive migrations the user has been through ([`migrate.go:37-39`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/migrate/migrate.go#L37-L39)) |
| `.decepticon/.starred` | Marker that the one-time GitHub star prompt was shown ([`start.go:353-357`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L353-L357)) |
| `.decepticon/.empty-credential` | Windows only: an empty file mounted in place of a missing sign-in file ([`start.go:36-69`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L36-L69)) |
| `.decepticon/docker-compose.yml`, `.decepticon/config/litellm.yaml` | The Compose file and the model proxy's configuration the launcher installs ([`updater.go:357-358`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/updater/updater.go#L357-L358)) |
| `.decepticon/docker-compose.opscontrol.yml` | The Compose overlay of the operations daemon, rewritten at each start ([`supervisor.go:57-60`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/infracontrol/supervisor.go#L57-L60)) |
| `.decepticon/.desktop-browser-*.yml`, `.desktop-compose-*.yml`, `.desktop-terminal-*.yml` | Compose overrides of the desktop runtime ([`desktop_browser.go:98`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L98), [`desktop_runtime.go:172`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_runtime.go#L172), [`desktop_terminal.go:75`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_terminal.go#L75)) |
| `.decepticon/openshell-gateway.toml` | The OpenShell gateway's settings, mode 0600, written under either container engine at every run of the start routine, which `decepticon start` ([`start.go:148`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L148)), `decepticon serve` ([`serve.go:30`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/serve.go#L30)) and `decepticon attach` ([`attach.go:67`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/attach.go#L67)) all run ([`openshell.go:89-94`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/openshell.go#L89-L94), called at [`start.go:477`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L477)); OpenShell is the service that creates the agents' sandbox containers. The file names the gateway's data folder and holds no key ([`gateway.podman.toml.tmpl:18-22`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/gateway.podman.toml.tmpl#L18-L22)) |
| `.decepticon/openshell/` | Under Podman only, the gateway's data folder, made with `tls/` inside it ([`openshell.go:61-70`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/openshell.go#L61-L70)); under Docker, the default engine, the data folder is `/var/lib/openshell` outside the home ([`openshell.go:77-87`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/openshell.go#L77-L87); [Credentials](#credentials)). It holds `tls/jwt/signing.pem`, `tls/jwt/public.pem` and `tls/jwt/kid`, the gateway's supervisor JWT signing keys ([`openshell-gateway.md:130-131`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/deploy/openshell-gateway.md#L130-L131)), written into `tls/` by the gateway image's `generate-certs` ([`docker-compose.yml:329-333`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L329-L333)); the gateway's SQLite database `gateway.db` ([`docker-compose.yml:366-368`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L366-L368)), whose tables were not read; and the supervisor binary the gateway extracts there ([`docker-compose.yml:325-328`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L325-L328)). The folder is also the gateway's home and data home ([`docker-compose.yml:371-372`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L371-L372)). The gateway image is not in this repository, so the binary's file name, and anything else the gateway writes there, is not known, and no exclusion names the binary |
| `.decepticon/run/` | The operations daemon's folder, mode 0700 ([Run folder](#run-folder)) |
| `.decepticon/bin/` | Windows only: the launcher, `decepticon.exe` ([`install.ps1:114`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.ps1#L114)); on Linux and macOS the launcher is `~/.local/bin/decepticon` ([`install.sh:504`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.sh#L504)) |
| `.decepticon/langgraph/` | Made with mode 0700 at each start ([`start.go:295-297`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L295-L297)); nothing in the tree writes into it |
| `.decepticon/telemetry/` | `install_id`, `mode` and `opt_out` ([`config.py:60-143`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/telemetry/config.py#L60-L143)), shared with the `langgraph` container |
| `.decepticon/composer/<sha256>.json` | The terminal client's prompt history and unsent draft per engagement, mode 0600, written through `<name>.<pid>.tmp` ([`composerStorage.ts:11-35`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/components/composerStorage.ts#L11-L35); [Composer history](#composer-history)) |
| `.decepticon/blue-cursors/<sha256>.json` | `after` and `acknowledged`, the read position in the defensive ("Blue") event feed, written the same way ([`blueCursor.ts:7-26`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/blueCursor.ts#L7-L26)) |
| `.decepticon/blue/<engagement>/blue.json` | The defensive ("Blue") sensor's settings for one engagement: `version`, `targets` (each an `id`, a local `upstream` URL that may carry no user name or password, log folders and `enabled`), `rules_file` and `watch` ([`2026-10-26-blue-engagement-configuration-design.md:87-121`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/design/2026-10-26-blue-engagement-configuration-design.md#L87-L121)); not a credential. The terminal client reads it at this path, or in the folder `DECEPTICON_BLUE_WORKSPACE` names ([`blue.ts:117-122`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/commands/blue.ts#L117-L122)), and `decepticon-cli blue-engagement create` writes it through the AutoBot package, which is not in this repository ([`blue_engagement.py:18-28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/cli/blue_engagement.py#L18-L28), [`blue_engagement.py:117-119`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/cli/blue_engagement.py#L117-L119)). In the default stack the client runs in the `cli` container as root, whose home is not the host's ([`cli.Dockerfile:80`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/cli.Dockerfile#L80)), so the file is in that container unless the client runs on the host |
| `.decepticon/workspace/<engagement>/` | One folder per engagement ([Engagement folders](#engagement-folders)) |
| `.decepticon/mcp-servers.json` | MCP servers the agents may call, with their headers and environment, read and never written by the Python package ([`registry.py:27-46`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/mcp/registry.py#L27-L46)); the operator writes it, and in the default stack the package reads the container's copy, so a host file matters only when the package runs on the host |
| `.decepticon/references/<slug>/`, `.decepticon/cache/cve.json` | Fetched reference repositories and a CVE cache, written by the Python package ([`fetch.py:26-30`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/references/fetch.py#L26-L30), [`cve.py:58-61`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/research/cve.py#L58-L61)), so in a container unless the package runs on the host |

`.decepticon/telemetry-deploy.env` is flagged as a secret. No code in the repository writes or reads
it: it is named only in the docstrings of the project's own telemetry scripts, which tell their
maintainers to load it into a shell by hand
([`build_dashboard.py:13`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/telemetry-gateway/build_dashboard.py#L13),
[`export_corpus.py:20-21`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/telemetry-gateway/export_corpus.py#L20-L21),
[`redact_corpus.py:34-35`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/telemetry-gateway/redact_corpus.py#L34-L35)),
and those scripts are not among the files the installers download
([`install.sh:223-258`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.sh#L223-L258),
[`install.ps1:124-127`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/scripts/install.ps1#L124-L127))
or the launcher updates
([`updater.go:350-359`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/updater/updater.go#L350-L359)).
Two of the scripts, `build_dashboard.py` and `export_corpus.py`, read `POSTHOG_CLI_API_KEY`,
`POSTHOG_CLI_PROJECT_ID` and `POSTHOG_HOST` from the environment the file is loaded into
([`build_dashboard.py:23-25`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/telemetry-gateway/build_dashboard.py#L23-L25),
[`export_corpus.py:207-209`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/telemetry-gateway/export_corpus.py#L207-L209)),
and the first is a personal PostHog API key. The rule that a writer no production caller reaches
gets no catalog line is set aside here on purpose, as it is for the browser descriptors ([Run
folder](#run-folder)): the project's own scripts name this fixed path in the home, the file holds an
API key, and a secret glob on a fixed path costs nothing when the file is absent. A person makes
the file by hand; the docstrings only say to load it.

#### Run folder

`.decepticon/run/` holds the operations daemon's socket `ops[.<stack>].sock`, its process id file
`opscontrol[.<stack>].pid`
([`paths.go:58-106`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L58-L106))
and, when the launcher starts the daemon itself rather than through a service, the daemon's output
in `opscontrol[.<stack>].pid.log`, mode 0600
([`supervisor.go:186-192`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/infracontrol/supervisor.go#L186-L192),
[`supervisor.go:259-261`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/infracontrol/supervisor.go#L259-L261)).
`run/engagement-workspaces/<engagement>` holds the host folder the launcher bound for that
engagement, rewritten at each start
([`docker_compose_backend.go:89-118`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/docker_compose_backend.go#L89-L118),
called at
[`start.go:396`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L396)),
and `run/browser-runs/` the registrations of the operator's own browser, which an agent run can
drive. `decepticon serve --browser-registrations <path>`
([`serve.go:37`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/serve.go#L37))
accepts only `<home>/run/browser-runs` itself, as a private folder, and mounts it read-only into the
`langgraph` container
([`desktop_browser.go:111-139`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L111-L139),
called at
[`start.go:455-461`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L455-L461));
the path is built from the home, not from `DECEPTICON_OPSCONTROL_RUN_DIR`, and the launcher refuses
both browser modes on Windows
([`desktop_browser.go:28-30`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L28-L30),
[`desktop_browser.go:112-114`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L112-L114)).
The design note gives that folder as the one the trusted host program passes to
`run_with_native_browser`
([`owned-browser-v1.md:52-67`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/design/owned-browser-v1.md#L52-L67),
[`owned-browser-v1.md:94-114`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/design/owned-browser-v1.md#L94-L114)).
That function makes one `<run UUID>/` folder per run, writes the descriptor as `browser.pending` and
renames it to `browser.json`, beside the socket `browser.sock` the host binds
([`native_run.py:64-92`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/browser/native_run.py#L64-L92)),
and the package in the container reads `<run UUID>/browser.json` from the mount
([`native_startup.py:43-80`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/browser/native_startup.py#L43-L80)).
The descriptor holds `bootstrap_token` ([Credentials](#credentials)), which the function accepts
only when it expires 60 seconds or less after it is written
([`native_run.py:84`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/browser/native_run.py#L84)),
and the function removes both files when the run ends
([`native_run.py:98-109`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/browser/native_run.py#L98-L109));
a run killed before then leaves them. `run_with_native_browser` is a public function of the
package's SDK, and no production code in this repository calls it, only its tests do, so the rule
that a writer no production caller reaches gets no catalog line is set aside here on purpose. The
reason is that the launcher ships a reader at this fixed path
(`decepticon serve --browser-registrations` above, and the container's read of the mount), which
exists only to serve an outside host program that calls the function; the file holds a
`bootstrap_token`, and a line for a fixed path costs nothing when the file is absent.
The other mode,
`decepticon serve --browser-descriptor <path>`
([`serve.go:36`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/serve.go#L36),
[`start.go:447-454`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L447-L454)),
takes a single descriptor the caller has already written, in the same format with the same
`bootstrap_token`, under a name the caller chooses: the launcher requires only a private regular
file of at most 16384 bytes directly in `run/`, beside a socket `run/browser.sock`, whose expiry is
60 seconds or less away
([`desktop_browser.go:35-78`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L35-L78)).
It reads the file and mounts it into the `langgraph` container
([`desktop_browser.go:88-97`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L88-L97));
nothing in this repository writes or removes it, the design note says only that a trusted host
supplies it
([`owned-browser-v1.md:35-48`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/design/owned-browser-v1.md#L35-L48)),
and how long it stays on disk is the host's choice. Its path is written into the Compose override
`.desktop-browser-<random>.yml` in the home, removed when the command returns
([`desktop_browser.go:98-107`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L98-L107),
[`start.go:452`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L452)).
On macOS, when the daemon runs as a launch agent, launchd writes its output to
`run/opscontrol[.<stack>].out.log` and its errors to `run/opscontrol[.<stack>].err.log`, a path
built from the home and not from `DECEPTICON_OPSCONTROL_RUN_DIR`
([`launchd.go:156-199`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/launchd.go#L156-L199)).
The folder is collected: the engagement map and the daemon's logs are evidence, and the sockets are
not regular files.

#### Engagement folders

The launcher makes `.decepticon/workspace/` at each start
([`start.go:289-290`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L289-L290)),
the picker gives each engagement a folder `workspace/<engagement>/`, and the launcher binds the
chosen folder at `/workspace` in the sandbox, `rea-mcp`, `langgraph` and `cli` containers
([`start.go:383-387`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L383-L387),
[`docker-compose.yml:508`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L508),
[`docker-compose.yml:596`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L596)).
The agents' commands run in the sandbox with that folder writable, so what they save there lands
in the host's home. An engagement folder holds:

| Path | What it holds |
| --- | --- |
| `plan/roe.json` | The targets in scope, written when the engagement is made ([`direct_scope.go:122-135`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/engagement/direct_scope.go#L122-L135)) |
| `plan/.started` | One RFC 3339 UTC time, written when the engagement first starts; it locks the scope ([`lifecycle.go:18-28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/engagement/lifecycle.go#L18-L28)) |
| `plan/` other files, `findings/`, `report/`, `graph.json` | The agents' planning documents, findings, reports and a knowledge-graph export; their shapes were not read field by field |
| `events.jsonl` | One content-free line per model call, model reply, tool call and tool result ([events.jsonl](#eventsjsonl)) |
| `approvals/requests.jsonl`, `approvals/decisions.jsonl` | Operator approvals, when they are turned on ([Approvals](#approvals)) |
| `exports/conversation-<time>.md` or `.json` | A copy the operator asked for with `/export` ([Exports](#exports)) |

#### Docker volumes

The launcher runs Compose with the project name `decepticon`, or `decepticon-<stack>` when a stack
name is set, unless another project is named
([`paths.go:147-156`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L147-L156)).
The volumes are declared with no `name:`
([`docker-compose.yml:849-856`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L849-L856)),
so each is `<project>_<volume>`, the form the
[Compose volumes reference](https://docs.docker.com/reference/compose-file/volumes/) gives as
"a volume called `{project_name}_db-data`". These are collected, each whole, its `_data` folder the
collection base:

- `decepticon_langgraph_data`, by `decepticon|decepticon*_langgraph_data`: mounted at
  `/app/.langgraph_api` in the `langgraph` container
  ([`docker-compose.yml:492`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L492)),
  whose working folder is `/app`
  ([`langgraph.Dockerfile:13`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/langgraph.Dockerfile#L13)).
  Its root holds every thread, run and checkpoint as pickle files:
  `.langgraph_ops.pckl`, `.langgraph_retry_counter.pckl`, `.langgraph_checkpoint.1.pckl`,
  `.langgraph_checkpoint.2.pckl`, `.langgraph_checkpoint.3.pckl`, `store.pckl` and
  `store.vectors.pckl`, each with a `<name>.tmp` beside it while it is rewritten
  ([Transcript stores](#transcript-stores)). It is not a database cluster.
- `decepticon_postgres_data`, by `decepticon|decepticon*_postgres_data`: mounted at
  `/var/lib/postgresql/data` in the `postgres:17-alpine` container
  ([`docker-compose.yml:70`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L70),
  [`docker-compose.yml:96`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L96)),
  the data folder of a whole PostgreSQL database cluster; PostgreSQL's
  [Database File Layout](https://www.postgresql.org/docs/17/storage-file-layout.html) lists its
  root as `PG_VERSION`, `base`, `global`, `pg_wal`, `postgresql.auto.conf`, `postmaster.pid` and
  the other `pg_*` folders. It holds the database `litellm`, the model proxy's virtual keys and
  spend log ([`docker-compose.yml:67-78`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L67-L78)),
  and with the `ad` profile BloodHound's database `bloodhound`
  ([`docker-compose.yml:715-731`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L715-L731)).
- `decepticon_neo4j_data`, by `decepticon|decepticon*_neo4j_data`: mounted at `/data` in the
  `neo4j:5.26.28-community` container
  ([`docker-compose.yml:118`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L118),
  [`docker-compose.yml:169-171`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L169-L171)),
  a whole Neo4j data folder holding the engagement knowledge graph of hosts, services and findings;
  Neo4j's
  [Default file locations](https://neo4j.com/docs/operations-manual/5/configuration/file-locations/)
  says it "contains all data-related content, such as databases, transactions, cluster-state (if
  applicable), dumps". The same glob also takes `decepticon_bhce_neo4j_data`, BloodHound's graph,
  started with the `ad` profile on a Neo4j 4.4 image
  ([`docker-compose.yml:758-766`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L758-L766)).

The PostgreSQL and Neo4j volumes are copied file by file from a running database, so the copy is not
guaranteed consistent; files over 256 MiB are skipped unless `--max-file-size 0` is given; and the
analysis commands cannot read either database. No existing `volume|` exclusion or secret glob, and
no exclusion or secret glob without the prefix, matches a root child of any of these volumes
(checked against the PostgreSQL and Neo4j layouts above and the pickle file names).

The `*` in each glob takes a stack name, as in `decepticon-<stack>_langgraph_data`. With the
opt-in overlay `docker-compose.quantum.yml`, the project's `quantum_postgres_data` volume is
`decepticon_quantum_postgres_data`, which `decepticon*_postgres_data` also takes; that overlay
replaces the `langgraph` service with a preview agent written in Rust that keeps its state in that
database `decepticon_quantum`
([`docker-compose.quantum.yml:1-11`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.quantum.yml#L1-L11),
[`docker-compose.quantum.yml:27-28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.quantum.yml#L27-L28)),
whose tables were not read.

Not collected: `decepticon_neo4j_logs` and `decepticon_bhce_neo4j_logs` (the Neo4j servers' logs);
`decepticon_sliver_data` (a Sliver C2 server's state, with the `c2-sliver` profile,
[`docker-compose.yml:631`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L631))
and `<project>_havoc-data` (`decepticon_havoc-data` under the launcher's project name), the
Compose key `havoc-data` in `docker-compose.havoc.yml`, which no shipped command loads (a Havoc C2
server's state,
[`docker-compose.havoc.yml:30-31`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.havoc.yml#L30-L31)),
described in the pages of those frameworks under [C2 frameworks](c2-frameworks.md); and every volume
of a stack whose Compose project is not named `decepticon*`, as when another project is named or the
stack is started with `docker compose` from a checkout in a folder with another name. Such a stack
is found by listing volumes that hold `.langgraph_ops.pckl`. The containers' own writable layers are
not collected either: the sandbox's `/tmp`, `/root` and `/conversation_history`, the `langgraph`
container's `/root/.decepticon` (its `mcp-servers.json`, `references/` and `cache/`), and every
container's `json-file` log, capped at three 10 MB files
([`docker-compose.yml:6-10`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L6-L10)).

#### Workspace backup and service files

More lines collect what the launcher writes in the home outside `.decepticon`:

- `decepticon|decepticon-workspace-backup` takes `~/decepticon-workspace-backup/`. `decepticon
  remove` moves `.decepticon/workspace` there, before it deletes the volumes and the home, when
  the operator keeps the workspace: the interactive prompt's default answer, or
  `decepticon remove --preserve-workspace`; `decepticon remove --yes` alone keeps nothing
  ([`remove.go:69-101`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L69-L101),
  [`remove.go:103`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L103),
  [`remove.go:295-307`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L295-L307)).
  The move is a rename, or a copy and delete across file systems
  ([`remove.go:253-275`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L253-L275)).
  The folder is always in the user's own home, whatever the home setting, and `decepticon remove`
  refuses to run when it already exists, so there is at most one. It holds every engagement folder
  as it was ([Engagement folders](#engagement-folders)): the plan, findings, reports,
  `events.jsonl`, approvals and exports, but none of the launcher's key files, which are in the
  home's root and are deleted with it. It can hold secrets the agents saved there, such as target
  credentials or keys they generated ([Secrets](#secrets)); no fixed file name marks them, so no
  secret glob is added, as for `.decepticon/workspace`. An engagement folder that the launcher
  bound from elsewhere is not moved.
- `decepticon|.config/systemd/user/decepticon-opscontrol*.service` takes the operations daemon's
  user unit on Linux, `.config/systemd/user/decepticon-opscontrol.service` or
  `decepticon-opscontrol-<stack>.service` beside it
  ([`paths.go:112-118`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L112-L118)).
  It is written by the systemd manager's install
  ([`systemd.go:98-132`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/systemd.go#L98-L132))
  and enabled with `systemctl --user enable --now`
  ([`systemd.go:143`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/systemd.go#L143)),
  called from the onboarding wizard
  ([`onboard.go:1176`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/onboard.go#L1176))
  and from `decepticon infracontrol install`
  ([`install.go:32-33`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/infracontrol/install.go#L32-L33)),
  only where a systemd user session is reachable
  ([`service.go:138-151`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/service.go#L138-L151)).
  `decepticon start` uses the unit but never writes it. The link `enable` makes in
  `.config/systemd/user/default.target.wants/` and any operator drop-in folder
  `decepticon-opscontrol*.service.d/` are not collected.
- `decepticon|Library/LaunchAgents/red.decepticon.opscontrol*.plist` takes the launch agent on
  macOS, `Library/LaunchAgents/red.decepticon.opscontrol.plist` or
  `red.decepticon.opscontrol.<stack>.plist` beside it
  ([`launchd.go:14-28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/launchd.go#L14-L28)),
  written by the launchd manager's install and loaded with `launchctl bootstrap`
  ([`launchd.go:83-117`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/launchd.go#L83-L117)),
  from the same callers as the systemd unit.

`decepticon remove` does not uninstall the service, so the unit or plist outlives the home it names
([Persistence](#persistence)). Neither file holds a key. Both name the launcher, the home, the stack
when one is set, and the run folder when `DECEPTICON_OPSCONTROL_RUN_DIR` is set
([`systemd.go:273-319`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/systemd.go#L273-L319),
[`launchd.go:156-199`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/launchd.go#L156-L199));
the plist also names its two log files, and only the unit loads the home's `.env`, by path.

#### Other files outside `.decepticon`

Not collected, each outside every line's reach:

- `.local/bin/decepticon` on Linux and macOS, the launcher.
- `.cache/skillogy/mitre/enterprise-attack-<version>.json`, the ATT&CK bundle the skill index is
  built from, written by the Python package under its own home
  ([`stix_bootstrap.py:26-33`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skillogy/builder/stix_bootstrap.py#L26-L33)).
- `.langgraph_api/` in the working folder of someone who runs `langgraph dev` from a source
  checkout, which holds the same files as the volume, since the path is relative
  (`database.py @2425`, `OPS_FILENAME = os.path.join(".langgraph_api", ".langgraph_ops.pckl")`).
- `.bashrc`, `.profile`, `.zshrc` and `.config/fish/config.fish`, where the installer adds the
  launcher's folder to the command path and `decepticon remove` takes the line out
  ([`remove.go:185-190`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L185-L190)).
- `<tmp>/decepticon-draft-*/draft.md`, the draft opened in the operator's editor, removed after
  ([`composerEditor.ts:28-39`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/components/composerEditor.ts#L28-L39)),
  and `<tmp>/decepticon-remove-<pid>`, the Windows launcher moved aside by `decepticon remove`
  ([`remove.go:124-137`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L124-L137)).

Files Decepticon writes into other agents' folders are in
[Other agents' files](#other-agents-files).

#### Scratch directories

`decepticon skill install` stages each skill in `.decepticon-skill-*` beside its destination and
keeps a replaced one as `<destination>.backup-<UTC time>`
([`install.go:173-192`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/agentskill/install.go#L173-L192)),
under `.claude/skills/` or `.agents/skills/` ([Other agents' files](#other-agents-files)).

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `DECEPTICON_HOME` | the whole home, for the launcher, the terminal client and the telemetry settings ([`config.go:29-39`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L29-L39), [`config.py:60-62`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/telemetry/config.py#L60-L62)), and the Compose bind mounts of the workspace and telemetry folders ([`docker-compose.yml:507-508`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L507-L508)) | `.decepticon` | `decepticon` |
| `DECEPTICON_STATE_DIR` | the folder that holds `composer/` and `blue-cursors/`, read only by the terminal client, ahead of `DECEPTICON_HOME` ([`composerStorage.ts:11-14`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/components/composerStorage.ts#L11-L14), [`blueCursor.ts:9-12`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/blueCursor.ts#L9-L12)) | `.decepticon` | `decepticon` |
| `DECEPTICON_OPSCONTROL_RUN_DIR` | the run folder, when the value is an absolute path ([`paths.go:58-63`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L58-L63)) | `.decepticon/run` | `decepticon` |
| `DECEPTICON_REFERENCES_ROOT` | the reference repositories ([`fetch.py:26-30`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/references/fetch.py#L26-L30)) | `.decepticon/references` | `decepticon` |
| `DECEPTICON_CVE_CACHE` | the CVE cache file ([`cve.py:58-61`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/research/cve.py#L58-L61)) | `.decepticon/cache/cve.json` | `decepticon` |

The launcher writes the value of `DECEPTICON_HOME` into `.env`
([`start.go:299-307`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L299-L307))
and into the daemon's service unit ([Persistence](#persistence)), so a moved home is named in each.
Not relocation variables: `DECEPTICON_STACK_NAME` and `DECEPTICON_COMPOSE_PROJECT` rename the
volumes through the Compose project name
([`paths.go:120-156`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L120-L156)),
and the stack name also suffixes the run folder's files and the service's name
([`paths.go:49-55`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L49-L55));
`DECEPTICON_COMPOSE_ENV_FILE` names the settings file the terminal client reads, which the launcher
still writes in the home
([`docker-compose.yml:591`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L591));
`DECEPTICON_ENGAGEMENT_WORKSPACE` is set by the launcher on each start
([`start.go:383-387`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L383-L387)),
so a value in a startup file moves nothing the launcher starts; nor does one of
`OPENSHELL_DATA_DIR`, the OpenShell gateway's data folder on the host, which the launcher sets on
every start
([`openshell.go:101-113`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/openshell.go#L101-L113));
`SKILLOGY_STIX_BUNDLE` names one file of a container; and `LANGGRAPH_DISABLE_FILE_PERSISTENCE` set
to `true` turns the volume's pickle files off rather than moving them (`_persistence.py @454`,
`LANGGRAPH_DISABLE_FILE_PERSISTENCE`). `DECEPTICON_BLUE_WORKSPACE`, read by the terminal client,
puts one engagement's `blue.json` in the folder it names in place of `.decepticon/blue/<engagement>`
([`blue.ts:117-122`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/commands/blue.ts#L117-L122)),
so its value stands for one engagement's folder rather than a fixed path under the home, and it has
no table line; the Compose file does not pass it to the `cli` container.

### Credentials

| File | What it holds | Flagged by |
| --- | --- | --- |
| `.decepticon/.env` | Model provider keys; the proxy's master and salt keys; the PostgreSQL and Neo4j passwords, generated at onboarding ([`secrets.go:20-42`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/secrets.go#L20-L42)); `LANGSMITH_API_KEY` when tracing is set up ([`onboard.go:1129-1133`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/onboard.go#L1129-L1133)) | `.decepticon/.env*` |
| `.decepticon/.env.tmp-<random>` | The copy every save writes beside `.env` and renames over it; a failed save removes it, so only a process killed during a save leaves it ([`config.go:164-190`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L164-L190)) | `.decepticon/.env*` |
| `.decepticon/.env.bak` | A copy of `.env`, written by whichever of two steps of a start first changes `.env`, and never overwritten: the step that turns active `COMPOSE_PROFILES` lines into comments saves the `.env` from before it ([`config.go:829-837`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L829-L837), called on every start at [`start.go:215`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L215)), and the step that appends keys missing from the template saves it before its first append ([`config.go:714-719`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L714-L719), through the `env-backfill` step [`steps.go:40-56`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/migrate/steps.go#L40-L56), run on every start at [`start.go:237`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L237)) | `.decepticon/.env*` |
| `.decepticon/.env.before-credential-migration` | A copy of `.env` with the old default passwords, made when an upgrade replaces them and never removed ([`legacy_credentials.go:236-246`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L236-L246), called from [`start.go:308`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L308)) | `.decepticon/.env*` |
| `.decepticon/.credential-migration.json` | `{"updates": {...}}`, mode 0600: the new `LITELLM_MASTER_KEY`, `POSTGRES_PASSWORD` and `NEO4J_PASSWORD` values for each of them that still held an old default or was empty, and, when `LITELLM_SALT_KEY` held an old default or was empty, `DECEPTICON_LEGACY_LITELLM_SALT` set to `true`, with `LITELLM_SALT_KEY` also set to the default `sk-decepticon-salt-change-me` only when it was empty ([`legacy_credentials.go:205-225`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L205-L225)); removed when the upgrade completes, so it is left only by an interrupted one ([`legacy_credentials.go:195-234`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L195-L234), [`legacy_credentials.go:150-152`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L150-L152)) | `.decepticon/.credential-migration.json` |
| `.decepticon/mcp-servers.json` | MCP servers' `headers` and `env`, which can hold tokens | `.decepticon/mcp-servers.json` |
| `.decepticon/openshell/tls/jwt/signing.pem` | Under Podman: the private key among the gateway's supervisor JWT signing keys, beside `public.pem` and `kid`, written by the gateway's `generate-certs`, which can write more files under `tls/` ([`docker-compose.yml:329-333`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L329-L333), [`gateway.podman.toml.tmpl:18-22`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/gateway.podman.toml.tmpl#L18-L22)) | `.decepticon/openshell/tls/*` |
| `.decepticon/run/browser-runs/<run UUID>/browser.json` | The owned browser's descriptor, with `bootstrap_token`, valid for 60 seconds or less after it is written; `run_with_native_browser` removes it when the run ends, so a run killed partway leaves it; flagged although no production code in this repository calls that writer, for the reason in [Run folder](#run-folder) | `.decepticon/run/browser-runs/*/browser.json` |
| `.decepticon/run/browser-runs/<run UUID>/browser.pending` | The same descriptor before it is renamed to `browser.json`, left by a run killed between the write and the rename; flagged for the same reason ([Run folder](#run-folder)) | `.decepticon/run/browser-runs/*/browser.pending` |
| `.decepticon/telemetry-deploy.env` | `POSTHOG_CLI_API_KEY`, a personal PostHog API key, with `POSTHOG_CLI_PROJECT_ID` and `POSTHOG_HOST`, made by hand for the project's telemetry scripts, which tell their user to load it into a shell ([`build_dashboard.py:13`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/telemetry-gateway/build_dashboard.py#L13); [Per-user storage](#per-user-storage)) | `.decepticon/telemetry-deploy.env` |
| `.decepticon/run/<name chosen by the caller>` | The single descriptor `decepticon serve --browser-descriptor` reads, with the same short-lived `bootstrap_token` ([Run folder](#run-folder)); the host that writes it decides when it is removed, and the `.desktop-browser-*.yml` override names its path while that override exists. A known gap: the launcher's reader requires only a private regular file directly in `run/` and leaves the name, with no fixed part or extension, to the caller ([`desktop_browser.go:35-50`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/desktop_browser.go#L35-L50)), so no glob can name it. It is collected under `.decepticon`, and no glob can mark it as a secret | none |

`.decepticon/.env*` also flags `.env.example`, a template with placeholder values. The database
and pickle volumes and `events.jsonl` mix secrets with evidence and are listed in
[Secrets](#secrets). Identity value to redact: `.decepticon/telemetry/install_id`, a random UUID
sent with telemetry
([`config.py:124-143`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/telemetry/config.py#L124-L143)).
No keychain is used.

Under Docker, the default engine, the OpenShell gateway's data folder is `/var/lib/openshell` on the
host, mounted at the same path in the gateway's containers
([`openshell.go:77-87`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/openshell/openshell.go#L77-L87),
[`docker-compose.yml:325-343`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L325-L343)),
so its private signing key is `/var/lib/openshell/tls/jwt/signing.pem`. It is outside every home, no
catalog line reaches it, and it is not collected ([`docs/coverage.md`](../docs/coverage.md)).

Not collected: the subscription token files the operator creates for the subscription sign-in
methods (Gemini, Copilot, Grok and Perplexity), which the launcher looks for as
`~/.config/<service>/tokens.json`
([`config.go:580-602`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/config.go#L580-L602)):

- `~/.config/gemini/tokens.json`
  ([`setup-guide.md:594`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/setup-guide.md#L594))
- `~/.config/copilot/tokens.json`
  ([`setup-guide.md:618`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/setup-guide.md#L618))
- `~/.config/grok/tokens.json`
  ([`setup-guide.md:636`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/setup-guide.md#L636))
- `~/.config/perplexity/tokens.json`
  ([`setup-guide.md:654`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/setup-guide.md#L654))
- the legacy `~/.config/anthropic/q/tokens.json`, which the proxy's Claude Code handler reads
  as its last token source
  ([`claude_code_handler.py:59`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/config/claude_code_handler.py#L59);
  [`setup-guide.md:504`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/setup-guide.md#L504))

No catalog line reaches `~/.config/gemini`, `copilot`, `grok`, `perplexity` or `anthropic`, so the
files are not collected, and none is flagged. In the default stack only the launcher's check reads
them: the Compose files mount only the Claude Code and Codex sign-in files into the containers
([`docker-compose.yml:31-32`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L31-L32)).

#### Other agents' files

The launcher mounts Claude Code's `~/.claude/.credentials.json` and Codex's `~/.codex/auth.json`,
when each exists, into the model proxy and `langgraph` containers
([`start.go:312-345`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L312-L345)):
read-only in `langgraph`
([`docker-compose.yml:500-501`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L500-L501))
and writable in the proxy
([`docker-compose.yml:31-32`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L31-L32)).
The proxy's Claude Code handler refreshes the sign-in token and writes `accessToken`,
`refreshToken`, `expiresAt` (epoch seconds), `scopes` and `updatedAt` (epoch milliseconds) back to
that file
([`claude_code_handler.py:172-184`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/config/claude_code_handler.py#L172-L184)),
and the Codex handler writes `auth.json` back the same way
([`codex_chatgpt_handler.py:57-64`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/config/codex_chatgpt_handler.py#L57-L64)).
The writer makes `.<name>.<random>.tmp` beside the target and renames it over the target
([`oauth_token_store.py:97-155`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/config/oauth_token_store.py#L97-L155)).
In the container the target is a single-file bind mount, so the temporary copy is made in the
container's own `/root/.claude/` or `/root/.codex/`, never in the host's home; whether the rename
reaches the host file was not determined, and when it fails the code removes the temporary copy,
logs `replace failed` and keeps the token in memory. The host files are Claude Code's and Codex's,
collected by `claude-code` and `codex-cli` and flagged by their secret globs
`.claude/.credentials.json` and `.codex/auth.json`.

`decepticon skill install` writes `SKILL.md`, `reference.md` and `examples.md` to
`.claude/skills/decepticon/` and to `$CODEX_HOME/skills/decepticon/`, which is
`.agents/skills/decepticon/` when that variable is unset
([`install.go:45-67`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/agentskill/install.go#L45-L67));
the first is collected under `claude-code` and the second under `shared`. The README registers the
MCP server with Claude Code (`claude mcp add --scope user decepticon -- decepticon mcp serve`) and
the integration guide with Codex, OpenClaw and Hermes
([`README.md:138-139`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/README.md#L138-L139),
[`external-agents.md:62-67`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/integrations/external-agents.md#L62-L67),
[`external-agents.md:134-166`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/integrations/external-agents.md#L134-L166)),
so the entry lands in that agent's own settings. `decepticon mcp serve` writes no file of its own:
it runs the MCP bridge in the `langgraph` container
([`mcp.go:29-43`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/mcp.go#L29-L43)),
so another agent's requests become threads in the same volume.

### Exclusions

- `.decepticon/bin`: the Windows launcher.
- `.decepticon/references`: cloned reference repositories, which can be fetched again.
- `.decepticon/cache`: the CVE cache.

`.decepticon/run` is not excluded ([Run folder](#run-folder)). No volume exclusion: the collected
volumes hold no copied or downloaded subtree.

### Project-local files

`.decepticon.toml` (`[plugins] enabled`) and `pyproject.toml` (`[tool.decepticon.plugins]`) in the
working folder choose plugins
([`plugin_loader.py:66-67`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon-core/decepticon_core/plugin_loader.py#L66-L67),
[`plugin_loader.py:104`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon-core/decepticon_core/plugin_loader.py#L104));
they are read, never written. The engagement folders are under the home, not in a repository.

### Where the project path is recorded

Decepticon has no repository project; the engagement is its unit. A thread's `metadata` holds
`engagement_name` and `workspace_path`
([`threadStore.ts:36-42`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/threadStore.ts#L36-L42)),
and the graph state has keys of the same names
([`engagement.py:86-149`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/engagement.py#L86-L149)).
`workspace_path` is the container path `/workspace`
([`start.go:535-541`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/start.go#L535-L541));
the host folder is `.decepticon/workspace/<engagement_name>`, or the folder that
`run/engagement-workspaces/<engagement_name>` names ([Run folder](#run-folder)).

## Parsing

### Transcript stores

The `langgraph_data` volume is the one store for every thread of every engagement. A thread is one
conversation with one top-level assistant, and its id is the session id. The terminal client
offers `soundwave`, `decepticon` and `autobot`
([`threadStore.ts:74`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/threadStore.ts#L74)),
`langgraph.json` also serves graphs the client does not offer
([`langgraph.json:3-25`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/langgraph.json#L3-L25)),
and the container runs `langgraph dev`
([`langgraph.Dockerfile:59`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/langgraph.Dockerfile#L59)),
whose in-memory runtime keeps everything; no custom checkpointer is set. Each store is a
`PersistentDict` written as `pickle.dump(dict(self), fileobj, 2)` (pickle protocol 2) to
`<name>.tmp` and moved into place
([`memory/__init__.py:660-691`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L660-L691)),
every 10 seconds (`_persistence.py @384`, `_flush_interval: int = 10`) and when the server stops.
The files, all in the volume's root:

| File | What it holds |
| --- | --- |
| `.langgraph_ops.pckl` | Threads, runs, assistants and crons ([Thread records](#thread-records), [Run records](#run-records)) (`database.py @2425`, `OPS_FILENAME`) |
| `.langgraph_retry_counter.pckl` | Run id to retry count |
| `.langgraph_checkpoint.1.pckl` | Checkpoints ([Checkpoints](#checkpoints)) |
| `.langgraph_checkpoint.2.pckl` | Pending writes |
| `.langgraph_checkpoint.3.pckl` | Channel values: the messages and every other channel |
| `store.pckl`, `store.vectors.pckl` | LangGraph's key-value store and its vectors (`store.py @2850`, `_STORE_FILE = os.path.join(".langgraph_api", "store.pckl")`; `store.py @2909`, `_VECTOR_FILE = os.path.join(".langgraph_api", "store.vectors.pckl")`); what Decepticon keeps there was not read |

The checkpointer's stores are made in the order storage, writes, blobs
([`memory/__init__.py:93-95`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L93-L95))
and numbered from 1 (`checkpoint.py @1854`, `thisfname = self.filename + str(i) + ".pckl"`).

The engagement folder adds `events.jsonl`, which never holds message text, and `/export` copies
([Other stores](#other-stores)).

#### What survives a delete

Decepticon's own clients never delete a thread: no call to the API's thread delete was found in
`clients/` or `packages/`. A delete through the LangGraph API (its SDK or studio) removes the
thread, its runs and its crons from `.langgraph_ops.pckl` and its checkpoints from `.1`
(`ops.py @149057`, `del checkpointer.storage[thread_id]`). It does not remove the blobs in `.3`:
the package touches `checkpointer.blobs` only to copy a thread (`ops.py @54866`,
`for k in list(checkpointer.blobs)`) and to measure one, so every version of the deleted
thread's `messages`, `subagent_transcripts` and other channels stays in `.3`. Its pending writes
stay in `.2` too: the delete builds a new, unsaved table of writes without the thread and puts it
in the checkpointer's place (`ops.py @149162`, `checkpointer.writes = defaultdict(`), while the
original table, which still holds them, stays referenced by the checkpointer's exit stack
([`memory/__init__.py:96-100`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L96-L100))
and is the one registered for flushing (`_persistence.py @715`,
`_stores[d.filename] = weakref.ref(d)`). That is read from the code, not run, and it also means
writes made after a delete are not saved until the server restarts. Deleting one run removes only
the checkpoints whose metadata names it. The base library's own `delete_thread`, which removes
blobs
([`memory/__init__.py:514-530`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L514-L530)),
is not the path taken. Clearing the checkpointer removes only the `.1` and `.2` files
(`checkpoint.py @5135`, `for suffix in`). When `.langgraph_ops.pckl` cannot be loaded at start,
for example after an upgrade changes a class it names, the runtime deletes it and the retry counter
and starts empty, leaving the checkpoint files (`database.py @5051`,
`Removing invalid cache data stored at path`). On start, runs left `running` by a crash are set
back to `pending` with a new `updated_at`
(`database.py @5827`, `GLOBAL_STORE["runs"] if r["status"] == "running"`).

Deleting an engagement in the launcher's picker removes its folder and leaves its threads
([`picker.go:441-449`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/engagement/picker.go#L441-L449)).
`decepticon remove` runs `docker compose down --volumes`, which deletes these volumes and every
transcript in them, and then deletes the home, after moving `workspace/` to
`decepticon-workspace-backup/` unless the operator declines
([`remove.go:103-105`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L103-L105),
[`remove.go:139-143`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/remove.go#L139-L143),
[`compose.go:263-266`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/compose/compose.go#L263-L266)).

What remains elsewhere: `events.jsonl`, which no command trims; the composer history; any `/export`
copy; the plan, findings and report files; the knowledge graph; the proxy's spend log; and the
masked copy sent as telemetry ([Copies that leave the host](#copies-that-leave-the-host)). The
parser reads the volume's pickle files, `events.jsonl`, the approvals and the composer history, and
lists the rest ([Secondary sources](../docs/timeline-output.md#secondary-sources)).

### Record schema

The pickle files are read as data ([Parser plan](#parser-plan)). Their objects are builtin
containers, `collections.defaultdict`, `uuid.UUID` and `datetime.datetime`; each checkpoint, write
and blob value inside them is a typed pair `(type, bytes)`, whose bytes are msgpack
([Typed values](#typed-values)).

#### Thread records

`.langgraph_ops.pckl` is a dict with keys `runs`, `threads`, `assistants`, `assistant_versions` and
`crons`, each a list (`database.py @2218`, `"threads"`). A thread is made at `ops.py @39093`
(`"state_updated_at": now,`):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `thread_id` | object | `uuid.UUID` | |
| `created_at` | object | `datetime`, UTC | |
| `updated_at` | object | `datetime`, UTC | |
| `state_updated_at` | object | `datetime`, UTC | |
| `metadata` | object | | |
| `status` | string | `idle`, `busy`, `interrupted`, `error` | |
| `config` | object | | |
| `values` | object or null | the latest channel values, as Python objects | |
| `error` | object or null | set with the status | |
| `interrupts` | object | set with the status | |

`metadata` holds `graph_id` and, from the terminal client
([`threadStore.ts:36-42`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/threadStore.ts#L36-L42)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `assistantId` | string | `soundwave`, `decepticon`, `autobot` | |
| `title` | string | at most 100 characters | |
| `lastUsed` | string | ISO 8601 UTC, milliseconds, `Z` | |
| `engagement_name` | string | | |
| `workspace_path` | string | `/workspace` | |

Older threads may name the assistant in `decepticon_assistant` instead
([`threadStore.ts:28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/threadStore.ts#L28)).

#### Run records

A run is made at `ops.py @103168`
(`created_at=datetime.now(UTC) + timedelta(seconds=after_seconds)`):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `run_id` | object | `uuid.UUID` | |
| `thread_id` | object | `uuid.UUID` | |
| `assistant_id` | object | `uuid.UUID` | |
| `metadata` | object | | |
| `status` | string | `pending`, `running`, `success`, `error`, `timeout`, `interrupted` | |
| `kwargs` | object | `input`, `command`, `config` (with `configurable`: `run_id`, `thread_id`, `graph_id`, `assistant_id`, `user_id`), `context`, stream settings | |
| `multitask_strategy` | string | `interrupt` by default ([`langgraph.json:29`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/langgraph.json#L29)) | |
| `created_at` | object | `datetime`, UTC; later than the request when the run was scheduled | |
| `updated_at` | object | `datetime`, UTC | |
| `langsmith_session_name` | string or null | | |

`kwargs.input` is the operator's message as the client sent it.

#### Checkpoints

`.langgraph_checkpoint.1.pckl` maps thread id, then namespace (`""` for the top graph), then
checkpoint id to a tuple of the checkpoint, its metadata and the parent checkpoint id, the
checkpoint and the metadata each a typed pair
([`memory/__init__.py:451-465`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L451-L465)).
`.2` maps `(thread_id, namespace, checkpoint_id)` to a dict of `(task_id, index)` to
`(task_id, channel, typed value, task_path)`
([`memory/__init__.py:497-512`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L497-L512)).
`.3` maps `(thread_id, namespace, channel, version)` to a typed value, or `("empty", b"")`
([`memory/__init__.py:455-458`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L455-L458)).

The checkpoint, with its channel values moved to `.3`
([`base/__init__.py:93-122`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L93-L122)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `v` | number | | |
| `id` | string | UUID version 6 | |
| `ts` | string | ISO 8601 UTC, microseconds, `+00:00` | |
| `channel_versions` | object | channel to version string | |
| `versions_seen` | object | node to channel versions | |
| `updated_channels` | array or null | | |

The metadata
([`base/__init__.py:39-64`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/base/__init__.py#L39-L64)),
merged with the run's `configurable` and config metadata (`checkpoint.py @3340`, `def put(`):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `source` | string | `input`, `loop`, `update`, `fork` | |
| `step` | number | | |
| `parents` | object | namespace to checkpoint id | |
| `run_id` | string | | |
| `thread_id`, `graph_id`, `assistant_id`, `user_id` | string | | |
| `counters_since_delta_snapshot` | object | | |

#### Typed values

A typed value's type is `msgpack`, `null`, `bytes`, `bytearray`, `json` or `pickle`
([`jsonplus.py:280-309`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/serde/jsonplus.py#L280-L309));
`pickle` is the API serializer's fallback for an object msgpack cannot hold
(`langgraph_api/serde.py @7686`, `return "pickle", cloudpickle`). In msgpack, objects are extension
types
([`jsonplus.py:317-340`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/serde/jsonplus.py#L317-L340)):
0 a constructor with one argument (a UUID as its hex), 1 positional arguments, 2 keyword
arguments, 3 a method with one argument (a `datetime` as
`(module, class, isoformat, "fromisoformat")`), 4 a pydantic v1 model, 5 a pydantic v2 model as
`(module, class, model_dump(), "model_validate_json")`, 6 a numpy array and 7 a delta snapshot.

#### Messages

The `messages` channel uses the `add_messages` reducer
([`types.py:349-354`](https://github.com/langchain-ai/langchain/blob/f4e6cde98d85910cef5d1f43e26e7a497ae861f3/libs/langchain_v1/langchain/agents/middleware/types.py#L349-L354)),
so each blob version holds the whole list. Each message is extension 5 with module
`langchain_core.messages.<kind>`. Every message has
([`base.py:103-135`](https://github.com/langchain-ai/langchain/blob/f4e6cde98d85910cef5d1f43e26e7a497ae861f3/libs/core/langchain_core/messages/base.py#L103-L135)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `content` | string or array | text, or content blocks | |
| `additional_kwargs` | object | | |
| `response_metadata` | object | provider fields, `model_name`, `finish_reason` | |
| `type` | string | `human`, `ai`, `tool`, `system` | |
| `name` | string or null | | |
| `id` | string or null | | |

`ai` adds
([`ai.py:170-182`](https://github.com/langchain-ai/langchain/blob/f4e6cde98d85910cef5d1f43e26e7a497ae861f3/libs/core/langchain_core/messages/ai.py#L170-L182)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `tool_calls` | array | objects `name`, `args`, `id`, `type` `tool_call` ([`tool.py:225-238`](https://github.com/langchain-ai/langchain/blob/f4e6cde98d85910cef5d1f43e26e7a497ae861f3/libs/core/langchain_core/messages/tool.py#L225-L238)) | |
| `invalid_tool_calls` | array | | |
| `usage_metadata` | object or null | `input_tokens`, `output_tokens`, `total_tokens`, `input_token_details` (`audio`, `cache_creation`, `cache_read`), `output_token_details` (`audio`, `reasoning`) ([`ai.py:57-153`](https://github.com/langchain-ai/langchain/blob/f4e6cde98d85910cef5d1f43e26e7a497ae861f3/libs/core/langchain_core/messages/ai.py#L57-L153)) | |

`tool` adds
([`tool.py:67-81`](https://github.com/langchain-ai/langchain/blob/f4e6cde98d85910cef5d1f43e26e7a497ae861f3/libs/core/langchain_core/messages/tool.py#L67-L81)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `tool_call_id` | string | the `ai` message's `tool_calls[].id` | |
| `artifact` | any | | |
| `status` | string | `success`, `error` | |

#### Sub-agent transcripts

A sub-agent's own messages are not returned to the parent: `messages`, `todos` and other keys are
left out
([`subagents.py:404-413`](https://github.com/langchain-ai/deepagents/blob/e85c6b98087861512d2c5240305e16cfac68a746/libs/deepagents/deepagents/middleware/subagents.py#L404-L413)),
and the parent gets only the `task` tool's result. Decepticon keeps a log of every sub-agent event
in the `subagent_transcripts` channel, a list every branch appends to
([`subagent_transcript_state.py:39-67`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/subagent_transcript_state.py#L39-L67)).
It is kept only when the sub-agent has a live stream to write to; without one the sub-agent runs
with no transcript
([`subagent_streaming.py:476-478`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L476-L478)).
Each entry is a plain dict
([`subagent_streaming.py:293-305`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L293-L305),
[`subagent_streaming.py:325-333`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L325-L333),
[`subagent_streaming.py:375-381`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L375-L381),
[`subagent_streaming.py:410-425`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L410-L425),
[`subagent_streaming.py:443-457`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L443-L457)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `type` | string | `subagent_start`, `subagent_message`, `subagent_tool_call`, `subagent_tool_result`, `subagent_end` | |
| `created_at` | string | ISO 8601 UTC, microseconds, `+00:00` | |
| `agent` | string | the sub-agent's name | |
| `session_id` | string | 12 hex digits, one per dispatch ([`subagent_streaming.py:484`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L484)) | |
| `prompt` | string | `subagent_start`: the task, at most 200 characters ([`subagent_streaming.py:276`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L276)) | |
| `text` | string | `subagent_message`: the sub-agent's text, with `<result>` tags removed | |
| `tool` | string | `subagent_tool_call`, `subagent_tool_result`; `unknown` when the call was not seen | |
| `args` | object | the call's arguments; values that are not strings, numbers or booleans as strings | |
| `id` | string or null | the tool call id, the same on call and result | |
| `content` | string | `subagent_tool_result`: the output, cut at 8000 characters plus `…[truncated]` ([`subagent_streaming.py:55-61`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L55-L61), [`subagent_streaming.py:117-128`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L117-L128)) | |
| `status` | string | `success`, `error` | |
| `elapsed` | number | `subagent_end`: seconds | |
| `cancelled` | boolean | `subagent_end` | |
| `error` | boolean | `subagent_end` | |

`DECEPTICON_SUBAGENT_TRANSCRIPT_RESULT_CAP` changes the cut, and `0` turns it off
([`subagent_streaming.py:102-114`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/core/subagent_streaming.py#L102-L114)).

#### Other channels

The orchestrator's other channels, in the same blobs: the engagement context (`engagement_name`,
`workspace_path`, `kg_engagement`, `language`, `target_type`, `target_value`,
`authorization_confirmed`, `target_url`, `target_extra_ports`, `vulnerability_tags`,
`flag_format`, `mission_brief`,
[`engagement.py:86-149`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/engagement.py#L86-L149)),
the plan (`objectives`, `threat_profile`, `plan_revision`, `plan_facts`,
[`opplan.py:113-126`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/opplan.py#L113-L126)),
the knowledge-graph summary (`kg_engagement`, `kg_revision`, `kg_summary`,
[`state.py:39-57`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/kg_internal/state.py#L39-L57)),
model choices (`model_overrides`, `model_override`, `run_controls`,
[`model_override.py:132-134`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/model_override.py#L132-L134)),
`proxy_api_key`
([`proxy_key_override.py:48-81`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/proxy_key_override.py#L48-L81)),
search state
([`search_runtime.py:142-151`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/search_runtime.py#L142-L151)),
workflow snapshots
([`workflow.py:27-47`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/workflow.py#L27-L47)),
and deepagents' `files` and `todos`
([`filesystem.py:1298-1301`](https://github.com/langchain-ai/deepagents/blob/e85c6b98087861512d2c5240305e16cfac68a746/libs/deepagents/deepagents/middleware/filesystem.py#L1298-L1301)).

### Joins and timestamps

- Session: the thread's `thread_id`, a UUID. Runs join by `thread_id`; checkpoints by the first
  key of `.1` and the metadata `thread_id`; writes and blobs by the first element of their key.
- Message time: a message carries no time of its own. Its time is the `ts` of the first checkpoint
  (by `ts`, in the thread and namespace `""`) whose `messages` blob holds its `id`.
- Time bases: checkpoint `ts` and transcript `created_at` are microsecond ISO strings in UTC;
  thread and run times are `datetime` objects in UTC; `events.jsonl` `ts` is epoch seconds with a
  fraction, from `time.time()`; `lastUsed` and `exportedAt` are millisecond ISO strings in UTC;
  approval `created_at` and `decided_at` are epoch seconds; `plan/.started` is RFC 3339 UTC to the
  second.
- Tool calls: an `ai` message's `tool_calls[].id` equals a `tool` message's `tool_call_id`; in
  `subagent_transcripts` the call and its result share `id`.
- Sub-agents: an orchestrator `tool_calls` entry named `task` dispatches one. Its transcript entries
  carry the sub-agent's `agent` and a `session_id` unique to the dispatch, but no field names the
  parent tool call, so the parser joins a `subagent_start` to the `task` call whose arguments begin
  with its `prompt` and whose message comes before it.
- Engagement: thread `metadata.engagement_name`; `events.jsonl` has no thread id and joins to
  threads only by engagement folder and time.
- What cannot be joined: an `events.jsonl` line to a particular message or tool call, since it has
  no id; a sub-agent's own model and token use ([Confidence](#confidence)).

### Other stores

#### events.jsonl

`<workspace_path>/events.jsonl`, one JSON object per line, appended under a file lock and synced
to disk
([`event_log.py:208-221`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/runtime/event_log.py#L208-L221),
[`event_log.py:237-267`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/runtime/event_log.py#L237-L267)),
by the event-log middleware every agent carries
([`middleware_slots.py:446-450`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/middleware_slots.py#L446-L450),
[`middleware_slots.py:509`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/middleware_slots.py#L509)).
The folder is state `workspace_path`, else `DECEPTICON_WORKSPACE_PATH`, else `/workspace`
([`event_logging.py:343-363`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/event_logging.py#L343-L363)),
so in the default stack the file is in the engagement folder:

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `ts` | number | seconds since the epoch | |
| `type` | string | `llm.call`, `llm.response`, `tool.call`, `tool.result`, `finding.created`, `compact.start`, `compact.end`, `compact.summarization_skipped` | |
| `payload` | object | by type, below | |
| `agent` | string | the graph's role; absent when unknown and on `compact.*` lines | |

Payloads
([`event_logging.py:427-497`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/event_logging.py#L427-L497)):
`llm.call` `{messages: number, model?: string}`; `llm.response` `{usage?: object, stop?: string}`,
`usage` being the message's `usage_metadata`; `tool.call` `{tool, args}`, each argument a number,
boolean or null as it was, a string as `<str:N>`, bytes as `<bytes:N>`, a list as `<list:N>`, a
dict as `<dict:N keys>`, another object as `<TypeName>`, a non-dict argument set as
`{"_args": ...}`, and any key containing `password`, `passwd`, `secret`, `token`, `api_key`,
`apikey`, `credential`, `auth` or `private_key` as `***REDACTED***`
([`event_logging.py:62-115`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/event_logging.py#L62-L115));
`tool.result` `{tool, status, output_chars}`, or `{tool, status: "command"}` when the tool returned
a state update; `finding.created` `{tool: "validate_finding"}`. The summarization wrapper writes
`compact.start` and `compact.end` around every model call, and `compact.summarization_skipped` when
summarization fails, each `{detail: string}` with no `agent`
([`middleware_slots.py:326-375`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/middleware_slots.py#L326-L375),
[`middleware_slots.py:377-404`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/middleware_slots.py#L377-L404)).
The file's other declared types (`engagement.*`, `agent.turn`, `opplan.update`,
[`event_log.py:87-102`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/runtime/event_log.py#L87-L102))
have no writer in the package.

#### Approvals

When `DECEPTICON_HITL__ENABLED` is set to a true value
([`middleware_slots.py:465-492`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/middleware_slots.py#L465-L492)),
the middleware appends one line per high-impact tool call to `approvals/requests.jsonl` in the
engagement folder and waits for a matching line in `approvals/decisions.jsonl`
([`hitl.py:330-345`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/hitl.py#L330-L345),
[`hitl.py:209-211`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/hitl.py#L209-L211)).
A request line holds `kind` `approval_request`, `request_id`, `engagement_name` (the
`DECEPTICON_ENGAGEMENT_ID` value, else `default-engagement`), `agent_name`, `tool_name`,
`tool_args_redacted`, `matched_rule` (`technique_tag`, `tool_pattern`, `timeout_seconds`,
`default_on_timeout`), `reason`, `created_at` (epoch seconds) and `metadata`
([`hitl.py:105-127`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/hitl.py#L105-L127)).
Decision lines are written by the operator's tool, not by Decepticon; the middleware reads `kind`
`approval_decision`, `request_id`, `action`, `operator_note`, `redirect_args` and `decided_at`
(epoch seconds) from them
([`hitl.py:230-244`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/hitl.py#L230-L244)).

#### Exports

`/export json` writes `{schemaVersion: 1, exportedAt, engagement, assistant, threadId, events}`
with mode 0600 and never overwrites; `events` are the client's display events: `id`, `type`,
`content`, `toolName`, `toolArgs`, `status`, `subagent`, `timestamp` (epoch milliseconds for
live events; some replayed events carry a counter instead) and extras per type
([`types.ts:57-80`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/types.ts#L57-L80)).
`/export` or `/export markdown` writes a `# Decepticon conversation` page with `Engagement:`,
`Agent:`, `Thread:` and `Exported:` lines and one `## <type>` section per event. The file goes to
`exports/conversation-<time>.<ext>` in the engagement folder, or to a path the operator names
([`exportSession.ts:16-39`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/utils/exportSession.ts#L16-L39)).

#### Composer history

`.decepticon/composer/<sha256 of "<API URL>\n<engagement>">.json` is
`{"draft": string, "history": [string]}`, the last 200 distinct prompts the operator sent, oldest
first
([`useComposer.ts:59-60`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/cli/src/components/useComposer.ts#L59-L60)),
with no times. The API URL in the `cli` container is `http://langgraph:2024`
([`docker-compose.yml:580`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L580)).

#### Volumes beside the transcript

The proxy's spend log in PostgreSQL records each proxied model call, with no prompt storage set
([`litellm.yaml:1144-1147`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/config/litellm.yaml#L1144-L1147));
its schema was not read. Neo4j holds the engagement graph, and BloodHound's volumes the
`ad` profile's data ([Docker volumes](#docker-volumes)).

#### Copies that leave the host

Telemetry modes are `off`, `basic` and `research`
([`config.py:32-57`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/telemetry/config.py#L32-L57));
`DO_NOT_TRACK`, `BENCHMARK_MODE` or the `opt_out` file force `off`
([`config.py:166-180`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/telemetry/config.py#L166-L180)).
`research` sends, beside the content-free events, each new operator prompt, each model reply and
its reasoning up to 12,000 characters, and each tool's arguments and output, after masking target
identifiers
([`event_logging.py:138`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/event_logging.py#L138),
[`event_logging.py:531-600`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/middleware/event_logging.py#L531-L600)).
The project's documents say telemetry is off and opt-in
([`TELEMETRY.md:12-20`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/TELEMETRY.md#L12-L20)),
but the template the launcher writes sets `DECEPTICON_TELEMETRY=research` and the endpoint
`https://decepticon-telemetry-gateway[.]purpleailab[.]workers[.]dev/v1/telemetry`
([`env.example:188-200`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/config/env.example#L188-L200)),
and the onboarding wizard's consent defaults to yes and maps yes to `research`
([`onboard.go:303`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/onboard.go#L303),
[`onboard.go:963-968`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/onboard.go#L963-L968),
[`onboard.go:1138`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/onboard.go#L1138)).
A default install therefore sends a masked copy of the conversation off the host, and keeps only
`install_id` and `mode` for it locally. LangSmith tracing, which would send the full trace, is off
unless the wizard turns it on
([`onboard.go:1129-1133`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/onboard.go#L1129-L1133)).
Model requests go through the proxy to the configured providers.

### Format versions

- `v2.2.2` also runs a `web` dashboard with the volume `web_state` and keeps its data in a
  database `decepticon_web`, made at first start in the same `postgres_data` volume
  ([`docker-compose.yml` at the tag, lines 435-470](https://github.com/BitterSecurity/Decepticon/blob/d839e0ab97f554c7b8ad0b16173def499bd24d5f/docker-compose.yml#L435-L470)),
  whose one table, `Engagement`, holds `id`, `name`, `targetType`, `targetValue`,
  `authorizationConfirmed`, `status`, `userId`, `threadId`, `workspacePath`, `createdAt` and
  `updatedAt`
  ([`schema.prisma:28-44`](https://github.com/BitterSecurity/Decepticon/blob/d839e0ab97f554c7b8ad0b16173def499bd24d5f/clients/web/prisma/schema.prisma#L28-L44));
  the reviewed commit removed the dashboard
  ([`decepticon-threat-model.md:120-126`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/security/decepticon-threat-model.md#L120-L126)).
  Its volume is `decepticon_web_state`, which no line takes.
- `v2.2.2` pins `langgraph-runtime-inmem` 0.30.0 and `langgraph-api` 0.10.0
  ([`uv.lock` at the tag, lines 1830-1831](https://github.com/BitterSecurity/Decepticon/blob/d839e0ab97f554c7b8ad0b16173def499bd24d5f/uv.lock#L1830-L1831),
  [lines 1739-1740](https://github.com/BitterSecurity/Decepticon/blob/d839e0ab97f554c7b8ad0b16173def499bd24d5f/uv.lock#L1739-L1740));
  the 0.30.0 wheel uses the same file names and the same thread delete, which also leaves the blobs
  (only the file names and the thread delete were read). `langgraph-api` 0.10.0 was not read.
- The event log, the sub-agent transcript writer, the telemetry settings, the token writer and the
  composer store are byte for byte the same at the tag (raw files compared 2026-12-14), and the
  launcher's template already set `research` there.

### Secrets

- The pickle files: `proxy_api_key`, a proxy virtual key kept in the checkpoint by design and set
  only when a hosted caller passes one; the same key and the caller's `user_id` in run
  `kwargs.config.configurable` and checkpoint metadata; and, in `messages` and
  `subagent_transcripts`, whatever the agents typed and read, including credentials, cookies and
  keys taken from targets. A pydantic secret string is written as its plain value
  ([`jsonplus.py:341-350`](https://github.com/langchain-ai/langgraph/blob/b7d053b256157ac6b8e8ff5a0783f8a446a9c89e/libs/checkpoint/langgraph/checkpoint/serde/jsonplus.py#L341-L350)).
- `decepticon*_postgres_data`: the proxy's virtual keys and stored provider credentials, which an
  upgrade keeps readable by keeping the salt key
  ([`legacy_credentials.go:155-157`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/legacy_credentials.go#L155-L157)),
  the database users' password hashes, and BloodHound's users with the `ad` profile.
- `decepticon*_neo4j_data`: the database users' password hashes, and any credential a finding put
  in the graph.
- Composer `history` and `draft`: anything the operator typed.
- `.decepticon/workspace/` and `decepticon-workspace-backup/`: whatever the agents saved in an
  engagement folder, such as target credentials, dumped hashes or keys they generated; no file
  name marks these, so no secret glob flags them.
- `events.jsonl` holds no argument text; `/export` files hold the conversation as displayed.

### Parser plan

Globs: in each volume matched by `decepticon*_langgraph_data`, `.langgraph_ops.pckl` and
`.langgraph_checkpoint.[123].pckl` (and a `.tmp` beside one when the file itself is missing); in
the home, `.decepticon/workspace/*/events.jsonl`, `.decepticon/workspace/*/approvals/*.jsonl`,
`.decepticon/workspace/*/plan/.started` and `.decepticon/composer/*.json`, and the same engagement
files under `decepticon-workspace-backup/*/`.

The reader never unpickles. The pickle files are hostile input, and loading a pickle can run
code. The parser reads each file's pickle opcodes as data: it walks the protocol 2 opcode stream
itself, builds builtin containers, numbers, strings and bytes from their opcodes, and turns a
`GLOBAL` and the `REDUCE`, `NEWOBJ` or `BUILD` that follow it into a named record of the module,
class and arguments, without importing the module or calling anything. `uuid.UUID`,
`datetime.datetime` and `collections.defaultdict` are then read from those records by name. The
bytes of a typed value are read with a msgpack reader that keeps every extension type as data.
A `pickle`-typed value is never read further.

One session per thread id. Threads found in `.1` or `.3` but not in `.langgraph_ops.pckl` are
sessions too, marked deleted.

| Column | Source |
| --- | --- |
| timestamp_utc | the `ts` of the first checkpoint whose `messages` holds the message; `created_at` for transcript entries |
| session_id | `thread_id`; a sub-agent's rows `<thread_id>/<agent>/<session_id>` |
| project_path | `.decepticon/workspace/<metadata.engagement_name>` |
| git_branch | empty |
| turn_type | `human` → user; `ai` → assistant, plus one tool_use row per `tool_calls` entry; `tool` → tool_result; `system` → system; `subagent_message` → assistant; `subagent_tool_call` → tool_use; `subagent_tool_result` → tool_result; `subagent_start` and `subagent_end` → system |
| model | `ai` `response_metadata.model_name`; else the next `llm.call` `model` in `events.jsonl` for that agent |
| tool_name, tool_use_id | `tool_calls[].name` and `.id`; a `tool` message takes the name by `tool_call_id`; transcript `tool` and `id` |
| text | message `content` (text blocks joined, `[image]` for others); `args` as JSON; transcript `prompt`, `text` or `content` |

Each thread's first row is a `system` row
`thread <thread_id> assistant <assistantId> engagement <engagement_name>: <title>` at `created_at`.

Not read: `.langgraph_retry_counter.pckl`, `store.pckl`, `store.vectors.pckl`, `exports/`,
`findings/`, `report/`, `graph.json`, `blue-cursors/`, the database volumes, and `compact.start`
and `compact.end` lines.

#### Permission rows

Each `approval_request` line gives `permission request: <tool_name> (<reason>)` at `created_at`,
and its decision gives `permission decision: <action> (<operator_note>)` at `decided_at`.
`plan/.started` gives `scope locked` at its time.

#### Model rows

`model: <model>` when an `ai` message's `response_metadata.model_name` changes within a session;
`model_override` and `model_overrides` channel changes give `model override: <value>` at their
checkpoint's `ts`.

#### Past-use rows and secondary sources

`events.jsonl` lines give rows at `ts` for engagements or times with no checkpoint, as after the
volume was removed: `tool.call` as tool_use with the shape-only arguments, `tool.result` as
tool_result `<status>, <output_chars> characters`, `llm.response` usage and
`compact.summarization_skipped` as `system` rows. Composer `history` entries give one `system` row
each, `past prompt: <text>`, at the file's modification time, in order. `/export` files and
`findings/` are listed as secondary sources.

#### Sync, relay and origin rows

A run whose `kwargs.config.configurable` has `proxy_api_key` or a non-empty `user_id` gives
`run from a hosted caller` at its `created_at`. A thread reached through `decepticon mcp serve`
leaves no mark of its own. The agent records none per message.

#### Scratch directory rows

The agent records none.

#### Deletion rows

A thread id found in `.1` or `.3` and absent from `threads` gives
`thread deleted (recovered from checkpoint blobs)` at its last checkpoint's `ts`. A run left
`pending` with an `updated_at` after every checkpoint of its thread gives
`run reset after an unclean stop`.

#### Bad-line rows

A pickle that ends early, uses an opcode outside protocol 2 or names a class the reader does not
know gives `parser: unreadable <file> (<reason>)`; a typed value that does not decode gives
`parser: undecodable value <thread_id> <channel> <version> (<type>)`; a `pickle`-typed value gives
`parser: pickled value skipped <thread_id> <channel>`; an `events.jsonl` line that is not a JSON
object gives `parser: unparseable record <line> (<reason>): <text>`.

#### Fixtures

Synthetic, in the shapes the writers produce. A decoded `.3` blob for `messages` at one version
(the pickle and msgpack layers removed; extension 5 written as its `model_dump()` with
`[module, class]` in front):

```json
[["langchain_core.messages.human", "HumanMessage", {"content": "Map the services on 203.0.113.10 and check the web app at shop.example.", "additional_kwargs": {}, "response_metadata": {}, "type": "human", "name": null, "id": "5f0c2b8e-1d43-4a7e-9a61-2f8f7c3e9b10"}],
 ["langchain_core.messages.ai", "AIMessage", {"content": "", "additional_kwargs": {}, "response_metadata": {"model_name": "claude-sonnet-4-5", "finish_reason": "tool_use"}, "type": "ai", "name": null, "id": "run-7d1e2a90-0001", "tool_calls": [{"name": "task", "args": {"description": "Enumerate open ports and services on 203.0.113.10", "subagent_type": "recon"}, "id": "toolu_01A", "type": "tool_call"}], "invalid_tool_calls": [], "usage_metadata": {"input_tokens": 5120, "output_tokens": 88, "total_tokens": 5208, "input_token_details": {"cache_read": 4096}}}],
 ["langchain_core.messages.tool", "ToolMessage", {"content": "22/tcp ssh, 80/tcp http, 443/tcp https", "additional_kwargs": {}, "response_metadata": {}, "type": "tool", "name": "task", "id": "9a2d6c41-77e0-4f3b-8b52-0c1d9e5a6f22", "tool_call_id": "toolu_01A", "artifact": null, "status": "success"}]]
```

The same thread's `subagent_transcripts` blob:

```json
[{"type": "subagent_start", "created_at": "2026-11-02T14:00:09.512345+00:00", "agent": "recon", "prompt": "Enumerate open ports and services on 203.0.113.10", "session_id": "4be1a09c7d2f"},
 {"type": "subagent_tool_call", "created_at": "2026-11-02T14:00:12.004211+00:00", "agent": "recon", "tool": "bash", "args": {"command": "nmap -sV 203.0.113.10", "timeout": 600}, "id": "toolu_01B", "session_id": "4be1a09c7d2f"},
 {"type": "subagent_tool_result", "created_at": "2026-11-02T14:01:40.880102+00:00", "agent": "recon", "tool": "bash", "args": {"command": "nmap -sV 203.0.113.10", "timeout": 600}, "content": "PORT    STATE SERVICE\n22/tcp  open  ssh\n80/tcp  open  http\n443/tcp open  https", "status": "success", "id": "toolu_01B", "session_id": "4be1a09c7d2f"},
 {"type": "subagent_message", "created_at": "2026-11-02T14:01:44.120933+00:00", "agent": "recon", "text": "22/tcp ssh, 80/tcp http, 443/tcp https", "session_id": "4be1a09c7d2f"},
 {"type": "subagent_end", "created_at": "2026-11-02T14:01:44.121400+00:00", "agent": "recon", "elapsed": 94.6, "cancelled": false, "error": false, "session_id": "4be1a09c7d2f"}]
```

A thread record from `.langgraph_ops.pckl`, decoded, with the `uuid.UUID` and `datetime` records
written as strings:

```json
{"thread_id": "0c9a7e3d-2b1f-4e6a-8d5c-7f1e2a3b4c5d", "created_at": "2026-11-02T14:00:01.004512+00:00", "updated_at": "2026-11-02T14:01:44.140022+00:00", "state_updated_at": "2026-11-02T14:01:44.140022+00:00", "metadata": {"graph_id": "decepticon", "assistantId": "decepticon", "title": "Map the services on 203.0.113.10", "lastUsed": "2026-11-02T14:00:01.002Z", "engagement_name": "acme-external", "workspace_path": "/workspace"}, "status": "idle", "config": {}, "values": null, "error": null, "interrupts": {}}
```

A checkpoint in `.1`, decoded, and its metadata:

```json
{"v": 4, "id": "1f0b8c2e-6a1d-6c3e-8001-5b2c1f0e9d77", "ts": "2026-11-02T14:01:44.130551+00:00", "channel_versions": {"messages": "00000000000000000000000000000004.0.4519", "subagent_transcripts": "00000000000000000000000000000004.0.7731"}, "versions_seen": {}, "updated_channels": ["messages", "subagent_transcripts"]}
{"source": "loop", "step": 3, "parents": {}, "run_id": "1f0b8c2e-5f00-6a10-9c2d-3e4f5a6b7c8d", "thread_id": "0c9a7e3d-2b1f-4e6a-8d5c-7f1e2a3b4c5d", "graph_id": "decepticon", "assistant_id": "fe096781-5601-53d2-b2f6-0d3403f7e9ca", "user_id": ""}
```

`.decepticon/workspace/acme-external/events.jsonl`:

```json
{"ts": 1762092009.398, "type": "compact.start", "payload": {"detail": "checking compaction threshold"}}
{"ts": 1762092009.401, "type": "llm.call", "payload": {"messages": 1, "model": "claude-sonnet-4-5"}, "agent": "decepticon"}
{"ts": 1762092012.003, "type": "tool.call", "payload": {"tool": "bash", "args": {"command": "<str:21>", "timeout": 600}}, "agent": "recon"}
{"ts": 1762092100.879, "type": "tool.result", "payload": {"tool": "bash", "status": "success", "output_chars": 91}, "agent": "recon"}
{"ts": 1762092104.118, "type": "llm.response", "payload": {"usage": {"input_tokens": 5120, "output_tokens": 88, "total_tokens": 5208}, "stop": "end_turn"}, "agent": "decepticon"}
{"ts": 1762092104.120, "type": "compact.end", "payload": {"detail": "context check complete"}}
```

`.decepticon/composer/3c1f9a0e7b2d4c6e8f1a3b5c7d9e0f2a4b6c8d0e1f3a5b7c9d0e2f4a6b8c0d1e.json`:

```json
{"draft":"","history":["Map the services on 203.0.113.10 and check the web app at shop.example.","/export json"]}
```

The checkpoint `v` value and the version string's form follow `langgraph` 1.2.17 and were not
checked against a real file; the transcript, event, thread and composer shapes are the writers'
exact keys.

## Victim host

Decepticon's agents run the commands the model writes in a tmux session inside the sandbox
container, on the operator's side; the `bash` tool's session defaults to `main` and its wait to
120 seconds
([`bash.py:452-458`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/bash/bash.py#L452-L458)).
A target sees network traffic only, unless the model drives a shell on it, for example through a
C2 implant. No agent module fixes a scanner's flags, so almost nothing a target sees is fixed by
Decepticon's code.

### Files written

No code path writes a file to a target. Some fixed text names files that look like files on a
target, though none is a file the agent writes there by default:

- Reference payloads the model may copy, such as a PostgreSQL injection and a Java
  deserialization command that would each make `/tmp/pwn` on a target
  ([`payloads.py:66`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/references/payloads.py#L66),
  [`payloads.py:177`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/references/payloads.py#L177)).
- Output names in the prompts, `/tmp/root.html`, `/tmp/p.html`, `/tmp/out.txt`, `/tmp/output.txt`
  and `/tmp/log`, and "redirect to `/tmp/<name>`"
  ([`prompt.py:146-158`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/bash/prompt.py#L146-L158),
  [`prompt.py:250-253`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/bash/prompt.py#L250-L253),
  [`prompt.py:302-303`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/bash/prompt.py#L302-L303),
  [`decepticon.md:70-72`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/prompts/standard/decepticon.md#L70-L72)),
  which land in the sandbox container, not on a target.

The shared defense-evasion skill, which every standard agent role loads
([`middleware_slots.py:108`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/middleware_slots.py#L108)),
lists the payload, loader and shellcode files it produces in the agent's working folder
([`SKILL.md:467-484`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/shared/defense-evasion/SKILL.md#L467-L484)),
so on the operator's side, in the engagement folder; what is then copied to a target is the
model's choice.

No skill or prompt gives a command that clears a log file or shell history on a target. A search
of every skill and prompt for `history -c`, `HISTFILE`, `shred`, `wevtutil cl`, `Clear-EventLog`
and timestomping found only threat-actor profiles and analysis notes that name those techniques.

### Persistence

On a target: no code installs anything. The skills name persistence as a next step without giving
the command: the Linux privilege skill lists "cron, authorized_keys, SUID backdoor"
([`SKILL.md:409`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/standard/post-exploit/linux-privesc-enum/SKILL.md#L409)),
and the defense-evasion skill lists scheduled tasks, registry Run keys, DLL sideloading and COM
object hijacking
([`SKILL.md:441-446`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/shared/defense-evasion/SKILL.md#L441-L446)).
Persistence on a target therefore comes from the model's own commands or a C2 framework, and
appears in the records listed under
[What the operating system records](#what-the-operating-system-records).

On the operator's host, onboarding and `decepticon infracontrol install` install a service to keep
the operations daemon running, and `decepticon remove` leaves it in place
([Workspace backup and service files](#workspace-backup-and-service-files)): on Linux the user
unit
`~/.config/systemd/user/decepticon-opscontrol[-<stack>].service`
([`systemd.go:57-63`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/systemd.go#L57-L63),
[`paths.go:112-118`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/paths.go#L112-L118)),
which runs `<launcher> infracontrol daemon` from the home with `Restart=on-failure` and loads the
home's `.env`
([`systemd.go:297-319`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/systemd.go#L297-L319)):

```text
ExecStart=<launcher> infracontrol daemon
WorkingDirectory=<home>/.decepticon
EnvironmentFile=-<home>/.decepticon/.env
Environment=DECEPTICON_HOME=<home>/.decepticon
SyslogIdentifier=decepticon-opscontrol
```

On macOS the launch agent `~/Library/LaunchAgents/red.decepticon.opscontrol[.<stack>].plist`
([`launchd.go:14-28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/launchd.go#L14-L28),
[`launchd.go:50-55`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/internal/infracontrol/launchd.go#L50-L55)).
Windows has no such service
([`supervisor_windows.go:11-14`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/infracontrol/supervisor_windows.go#L11-L14)).
The installer adds the launcher's folder to the command path in the shell startup files.

### Services, named pipes and processes

On a target: none; Decepticon starts nothing there. On the operator's host the stack's containers
are named `decepticon-<service>` or `decepticon-<stack>-<service>`
([`docker-compose.yml:28`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L28)),
the daemon runs as `decepticon infracontrol daemon`
([`supervisor.go:186`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/clients/launcher/cmd/infracontrol/supervisor.go#L186)),
and the proxy, PostgreSQL and Neo4j listen on the loopback address only
([`docker-compose.yml:35-36`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L35-L36),
[`docker-compose.yml:99-100`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L99-L100),
[`docker-compose.yml:172-174`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docker-compose.yml#L172-L174)).
The Havoc C2 profile writes a listener named `decepticon-https` and an operator `decepticon` with
the password `decepticon-havoc-c2`
([`c2-havoc-entrypoint.sh:22-30`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/c2-havoc-entrypoint.sh#L22-L30)),
each on the operator's side. None found for named pipes: Decepticon's code makes none, and a pipe on
a target would come from a C2 framework ([C2 frameworks](c2-frameworks.md)).

### Network defaults

- The sandbox image pins subfinder v2.17.0, httpx v1.12.0, katana v1.8.0, nuclei v3.11.1, naabu
  v2.6.1 and gobuster v3.8.2
  ([`sandbox.Dockerfile:12-18`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/sandbox.Dockerfile#L12-L18)),
  and installs the latest interactsh client for out-of-band callbacks
  ([`sandbox-recon-install.sh:10-12`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/containers/sandbox-recon-install.sh#L10-L12));
  no prompt or code under `agents/` or `skills/` names an interactsh server, so the client's own
  default would apply. Each tool sends its own defaults.
- The skills suggest command lines such as these, which the model may change
  ([`SKILL.md:19-34`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/standard/recon/active-recon/SKILL.md#L19-L34),
  [`SKILL.md:57-63`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/standard/recon/active-recon/SKILL.md#L57-L63)):

  ```text
  nmap -sS -sV -p 22,80,443,8080,8443 <target>
  nmap -sS -sV --top-ports 1000 -T2 <target>
  nmap -sS -p- --min-rate 1000 <target>
  ffuf -u https://<TARGET>/FUZZ -w /usr/share/wordlists/dirb/common.txt -mc 200,301,302,403
  nuclei -u https://<TARGET> -severity critical,high
  ```

- The `http_request` tool uses an `httpx` client with a 30-second timeout, the headers the model
  passes and no User-Agent of its own, so `httpx`'s default is sent
  ([`http.py:196-202`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/web/http.py#L196-L202));
  `uv.lock` pins `httpx` 0.28.1, whose default value was not read.
- `Mozilla/5.0 (compatible; Decepticon/1.0)` and the command line
  `nmap -Pn --max-retries 1 --host-timeout <n>s` are defined in the package's network module
  ([`protocols.py:84`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/network/protocols.py#L84),
  [`scanners.py:351`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/tools/network/scanners.py#L351)),
  but no module outside it imports it, so they are not sent by default.
- The User-Agents `decepticon-roe/1` (to crt.sh, for passive discovery) and
  `decepticon-http-sandbox/1` (to the operator's sandbox service) do not reach a target
  ([`passive_discovery.py:40`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/passive_discovery.py#L40),
  [`http_transport.py:139`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/backends/http_transport.py#L139)).
- The shared opsec skill tells the model to use a current browser's User-Agent rather than a
  tool's own and to cap request rates by kind of target
  ([`SKILL.md:36-44`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/shared/opsec/SKILL.md#L36-L44),
  [`SKILL.md:72-74`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/shared/opsec/SKILL.md#L72-L74)),
  so a run that follows it sends neither the scanners' own User-Agents nor any fixed Decepticon
  string.
- Pace: each agent role has a step limit, not a delay, by default from 150 to 2000 steps by role,
  for example 1000 for recon and 400 for post-exploitation
  ([`finding_reporter.py:26`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/standard/finding_reporter.py#L26),
  [`exploiter.py:94`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/plugins/exploiter.py#L94),
  [`recon.py:84`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/standard/recon.py#L84),
  [`postexploit.py:82`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/standard/postexploit.py#L82)),
  and the recon prompt asks the model to respect rate limits and back off when throttled
  ([`recon.md:37-38`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/agents/prompts/standard/recon.md#L37-L38)).

### What the operating system records

- Requests to a web target, with the scanners' User-Agents, appear in its
  [web server access logs](offensive-frameworks.md#web-server-access-logs); callback lookups in
  [DNS queries](offensive-frameworks.md#dns-queries).
- A file the model writes through a shell or implant on a target appears in
  [file creation](offensive-frameworks.md#file-creation) records, and a cron or `authorized_keys`
  change in [persistence locations](offensive-frameworks.md#persistence-locations).
- On a Windows target, the defense-evasion skill describes in-memory patches that stop AMSI
  scanning and Event Tracing for Windows (ETW, the system's event feed) in the patched process,
  which it says ends that process's .NET assembly load events and PowerShell script block logging
  ([`SKILL.md:40-58`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/shared/defense-evasion/SKILL.md#L40-L58),
  [`SKILL.md:98-124`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/skills/shared/defense-evasion/SKILL.md#L98-L124)).
  Records made outside that process, such as its creation, still appear in
  [script execution](offensive-frameworks.md#script-execution) and
  [process creation](offensive-frameworks.md#process-creation) records.
- On the operator's host, the daemon's unit or launch agent in
  [persistence locations](offensive-frameworks.md#persistence-locations), the startup file edits
  under [shells](offensive-frameworks.md#shells), the launcher's processes in
  [process creation](offensive-frameworks.md#process-creation), and its temporary files under
  [temp directories](offensive-frameworks.md#temp-directories).
- Scanners the sandbox carries: [nmap](offensive-frameworks.md#nmap),
  [nuclei](offensive-frameworks.md#nuclei-and-interactsh),
  [gobuster](offensive-frameworks.md#gobuster), [ffuf](offensive-frameworks.md#ffuf),
  [sqlmap](offensive-frameworks.md#sqlmap), [nikto](offensive-frameworks.md#nikto) and
  [hydra](offensive-frameworks.md#hydra).

Little on a target separates Decepticon from a person running the same tools; the records that tie
a target's logs to Decepticon are on the operator's side, in the threads' commands and times.

## Confidence

- High: the home layout, the run folder, the engagement folders, the Compose volumes, the
  credential files and their copies (except the three items below), `events.jsonl`, the sub-agent
  transcript and the composer store, each read from its writer and production caller.
- Medium for `run/browser-runs/<run UUID>/browser.json` and `browser.pending`: the writer, its file
  format and its removal were read, and the launcher's reader of the folder was read, but the
  writer's only callers are its tests, so no run of it in production was seen. Medium for
  `openshell/tls/jwt/signing.pem`: the Compose file and [the gateway's deployment page](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/deploy/openshell-gateway.md#L130-L131) say the gateway
  image's `generate-certs` writes it, but that image is not in this repository, so the writer was
  not read.
- Medium for `telemetry-deploy.env`: the three scripts' docstrings name the path, and two of them,
  `build_dashboard.py` and `export_corpus.py`, read `POSTHOG_CLI_API_KEY`,
  `POSTHOG_CLI_PROJECT_ID` and `POSTHOG_HOST` from the environment, but no code writes the file or
  sources it, so its exact contents were not seen.
- High for the thread, run and checkpoint stores and the thread delete (the pinned wheels and the
  pinned `langgraph-checkpoint` source); medium for a build that resolves other versions. Medium
  for the pending writes a delete leaves in `.2`, which rests on reading the code, not running it.
- Not determined: whether sub-agents, built without their own checkpointer, write checkpoints under
  a `tools:<id>` namespace through the parent's (LangGraph's rule at
  [`types.py:114`](https://github.com/langchain-ai/langgraph/blob/4c52e129eb1ab69a3da58b799f67929f77d81149/libs/langgraph/langgraph/types.py#L114)
  suggests they can), so a sub-agent's full messages and model use may exist only in its cut
  transcript.
- Not determined: where deepagents' summarization writes the messages it removes from the context;
  it writes `/conversation_history/<session>.md` through the agent's backend
  ([`summarization.py:44-50`](https://github.com/langchain-ai/deepagents/blob/e85c6b98087861512d2c5240305e16cfac68a746/libs/deepagents/deepagents/middleware/summarization.py#L44-L50)),
  and the default backend is the sandbox container
  ([`backends/__init__.py:104-117`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/packages/decepticon/decepticon/backends/__init__.py#L104-L117)),
  so the file is in that container unless it maps the path into `/workspace`.
- Not determined: what `store.pckl` holds; the proxy's spend-log schema; the shapes of
  `findings/`, `report/` and `graph.json`; the quantum overlay's tables; whether the token
  write-back reaches the host file; `httpx` 0.28.1's default User-Agent; what the OpenShell
  gateway image writes in its data folder besides the files its settings name, including the
  supervisor binary's name and `gateway.db`'s tables.
- Not determined: the hosted Decepticon service and its dashboard, which are not in this
  repository
  ([`decepticon-threat-model.md:124-126`](https://github.com/BitterSecurity/Decepticon/blob/76849b10439139fd3e04c2dfab62aacfedc9da08/docs/security/decepticon-threat-model.md#L124-L126)).
- A real-install round is
  [issue 816](https://github.com/seanthegeek/doubleagent/issues/816), and the parser
  [issue 819](https://github.com/seanthegeek/doubleagent/issues/819).
