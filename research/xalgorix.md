# xalgorix

Xalgorix (catalog agent `xalgorix`) is an open-source AI penetration-testing agent written in Go:
a language model drives a root agent and delegated sub-agents that run shell commands, send HTTP
requests and drive a headless Chromium against a target. Its surfaces are a web dashboard
(`xalgorix --web`, port 9137), a one-shot terminal run (`xalgorix --target`), a Docker image and a
Helm chart; the dashboard can also install itself as a systemd service. It supports Linux and macOS
only and shares no storage with another agent, though it reads Claude Code's and Codex's sign-in
files to copy their tokens. Everything lives in `~/.xalgorix/` and `~/.xalgorix.env`, or on the
`/data` volume of the container. No parser exists; each dashboard scan's `events.jsonl` with its
`scan.json` and `token-usage.jsonl` can be parsed ([Parser plan](#parser-plan)).

## Source and evidence

[xalgorix/xalgorix](https://github.com/xalgorix/xalgorix), commit
[`69b2b01`](https://github.com/xalgorix/xalgorix/commit/69b2b01df835e4debc9559499ff58d18158924dd)
(2026-12-12, "fix(proxy): make list_requests work with Caido's schema"). The Go module path is
`github.com/xalgord/xalgorix/v4` ([`go.mod:1`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/go.mod#L1)) and the license is Apache 2.0
([`LICENSE:1-3`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/LICENSE#L1-L3)). The README names Linux and macOS as the only platforms
([`README.md:65`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L65), [`README.md:309`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L309)), so no Windows path
is described. Every claim rests on the source at that commit, read with `git grep` and `git show`;
nothing was built or run. The version is set at build time from the release tag
([`main.go:174`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L174)), so the tree names none.

### Observed

- No real install: nothing was installed or run. Every row and shape rests on the source at
  [`69b2b01`](https://github.com/xalgorix/xalgorix/commit/69b2b01df835e4debc9559499ff58d18158924dd)
  named in [Source and evidence](#source-and-evidence).

### Source reviews

- 2026-12-14: first review, of
  [`69b2b01`](https://github.com/xalgorix/xalgorix/commit/69b2b01df835e4debc9559499ff58d18158924dd):
  the home and volume layouts, the per-scan stores and their record shapes, the credential files,
  what a delete or the retention sweeps remove, and what the agent leaves on the hosts it attacks
  ([Victim host](#victim-host)).

## Collection

### Per-user storage

Everything is under the home that `os.UserHomeDir()` returns, `/root` when it fails
([`config.go:533-540`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L533-L540)); there is no platform branching,
so the layout is the same on Linux and macOS. The update marker alone reads `$HOME` directly
([`main.go:857-865`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L857-L865)).

| Path | What it holds |
| --- | --- |
| `~/.xalgorix/` | The program's home (`HomeDir`) ([`config.go:719-720`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L719-L720)); collected whole by `xalgorix\|.xalgorix` |
| `~/.xalgorix/data/` | The data folder: every scan and the dashboard's state, made with mode 0700 ([`config.go:851-866`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L851-L866)); moved by `XALGORIX_DATA_DIR` ([Relocation variables](#relocation-variables)) |
| `~/.xalgorix/browser/` | The browser cache: a Chromium build downloaded only when no system browser is found ([`browser.go:364-383`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L364-L383)), and `extension/`, the files of the built-in browser extension written out on each launch ([`browser.go:36-41`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L36-L41)) |
| `~/.xalgorix/last_update_check` | Empty marker whose modification time is the last update check, made every 6 hours unless `XALGORIX_NO_AUTO_UPDATE` is set ([`main.go:852-865`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L852-L865), [`main.go:892`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L892)) |
| `~/.xalgorix.env` | The settings file: `KEY=value` lines the dashboard's Settings page writes and every start reads ([`envfile.go:72-80`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/envfile.go#L72-L80), [`config.go:538`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L538)); collected with the temporary copy a save killed partway leaves beside it by `xalgorix\|.xalgorix.env*` and flagged ([Credentials](#credentials)) |
| `~/xalgorix-data/` | The data folder of earlier builds: `_saved/`, `logos/`, `queue_state.json` and one `<target>/<date>/<scan id>/` folder per scan ([`README.md:812-826`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L812-L826)); a later build copies its scans into the data folder once and leaves it in place ([Format versions](#format-versions)); collected whole by `xalgorix\|xalgorix-data` |

`~/.xalgorix/skills` is configured as `SkillsDir`
([`config.go:720`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L720)) but never used: the skill registry ignores
the argument ([`skills.go:57`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/skills/skills.go#L57)) and serves its pages from
the binary.

#### The data folder

At the top of the data folder, beside the scan folders
([`retention.go:20-52`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/retention.go#L20-L52)):

| Name | What it holds |
| --- | --- |
| `llm_keys.json` | Model provider API keys ([Credentials](#credentials)) |
| `auth-profiles.json`, `auth-profiles.json.lock` | Provider sign-in profiles and the empty lock file beside them ([Credentials](#credentials)) |
| `queue_state.json`, `queue_state_<instance>.json` | The scan queue of each dashboard run, removed when the server clears the queue ([`queue_state.go:191-199`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/queue_state.go#L191-L199), [`queue_state.go:616-656`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/queue_state.go#L616-L656)) |
| `_schedules/<id>.json` | One file per scheduled scan ([`scheduler.go:216-218`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scheduler.go#L216-L218)) |
| `_saved/<instance>/scan.json` | A scan saved in the dashboard but not started, with `status` `saved` ([`server.go:1929-1955`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L1929-L1955)) |
| `.dispatches/<instance>.json` | A copy of a queued run's scan record ([`dispatch_state.go:16-18`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/dispatch_state.go#L16-L18)) |
| `context/` | Files uploaded as scan context: OpenAPI, HAR, Postman, Burp, Android packages, text ([`uploads.go:206`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/uploads.go#L206)) |
| `sources/<unix ms>_<name>/` | An uploaded source archive, unpacked ([`uploads_source.go:79`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/uploads_source.go#L79)) |
| `logos/` | Report logos ([`uploads.go:116`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/uploads.go#L116)) |
| `.legacy-imported` | Marker of the one-time import from `~/xalgorix-data/` ([Format versions](#format-versions)) |
| `<target path>/<date>/<scan id>/` | One folder per scan ([Transcript stores](#transcript-stores)) |

In terminal mode the data folder's root is also the working folder of every command the agent runs,
so `tmp/`, `.cache/`, `.config/`, `.local/share/` and `.xalgorix-rate/` appear there
([Scratch directories](#scratch-directories)).

#### Docker volume

The image sets `XALGORIX_DATA_DIR=/data` and declares `/data` a volume
([`Dockerfile:301-314`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/Dockerfile#L301-L314)), so the data folder is the volume's root.
Compose mounts the named volume `xalgorix-data` there with no `name:`, so Compose prefixes it with
the project name ([`docker-compose.yml:48-53`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/docker-compose.yml#L48-L53)); the README's
`docker run` mounts the unprefixed `xalgorix-data`
([`README.md:269-274`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L269-L274)). Both match `xalgorix|*xalgorix-data` in
`DOCKER_VOLUMES`. A `docker run` without `-v` gets an anonymous volume, which no line matches. The
entrypoint moves the settings file onto the volume as `/data/.xalgorix.env` and links
`/root/.xalgorix.env` to it ([`docker-entrypoint.sh:11-23`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/docker-entrypoint.sh#L11-L23)),
so the volume's root holds the settings file, `llm_keys.json`, `auth-profiles.json` and its lock
file. The `volume|` secret lines flag them: `volume|.xalgorix.env*`, `volume|llm_keys.json*` and
`volume|auth-profiles.json*`, whose `*` also takes the lock file and the temporary copies a crash
leaves beside the JSON files ([Credentials](#credentials)); the home line `.xalgorix.env*`, which
has no `volume|` prefix, matches the volume's root too. A save from the Settings page writes to
`/root/.xalgorix.env`
([`settings_env.go:1141-1142`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/settings_env.go#L1141-L1142),
[`envfile.go:74-80`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/envfile.go#L74-L80)): it makes its temporary copy in
that file's own folder, `/root`
([`envfile.go:210`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/envfile.go#L210)), and renames the copy over the link
([`envfile.go:234`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/envfile.go#L234)). So the temporary copy is never on the
volume, and after the first save the settings file on the volume is out of date: the saved
settings are in `/root/.xalgorix.env`, in the container's own layer, until the next start of the
container replaces that file with the link again
([`docker-entrypoint.sh:16-23`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/docker-entrypoint.sh#L16-L23)). The rest of the root
is as in [The data folder](#the-data-folder): `queue_state.json`, `_schedules/`, `_saved/`,
`.dispatches/`, `context/`, `sources/`, `logos/`, `.legacy-imported`, the scan folders and, from
terminal mode, `tmp/`, `.cache/`, `.config/`, `.local/share/` and `.xalgorix-rate/`. In each scan
folder the `volume|` exclusion, here relative to the volume's root,
`?*/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]/*_????????????????????????????????/source`
leaves out the cloned source, and the `volume|` exclusion
`sources/[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]_*`
leaves out the uploaded sources ([Exclusions](#exclusions)). Other tools' lines also match below
these names, as they would in a home: the exclusions and secret globs of files under `.config/`,
`.cache/` and `.local/share/` (such as `.config/gh/*` and `volume|.config/gcloud/*`),
`volume|tmp/playwright` and `volume|tmp/memory/embeddings` below `tmp/`, and every line that
opens with `*/`, at any depth. So a credential file that a command the agent ran wrote into
`.config/` is flagged, and a cache it wrote may be excluded. The container's home is `/root`, so
`~/.xalgorix/browser/` stays in the container's own layer and is lost with it.
The Helm chart keeps the same folder on a persistent volume claim at `/data`
([`README.md:301`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L301)), which is cluster storage: not collected.

#### Outside the home

Not collected, each outside any home or volume:

- `/root/.xalgorix.env` in a container's own layer: after a save from the Settings page, the
  settings with every key saved since the container started ([Docker volume](#docker-volume)).
- `/etc/systemd/system/xalgorix.service`, written by `xalgorix --start`
  ([Persistence](#persistence)).
- `/tmp/xalgorix.log`, the output of a dashboard started in the background when systemd is absent
  ([`main.go:668-688`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L668-L688)), and `/tmp/xalgorix-crash.log`, which
  gets a `=== CRASH @ <RFC 3339 time> ===` block with a stack trace on a crash
  ([`main.go:66-70`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L66-L70)).
- `/tmp/send_request_<16 hex>.txt`: the full body of a response over 10,000 characters to the
  proxy tool that sends a request, named from a hash of method and URL
  ([`proxy.go:223-233`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/proxy/proxy.go#L223-L233)).
- `/tmp/xalgorix-rate/`, the request-rate lock folder used when the rate wrapper runs without its
  per-folder setting ([`terminal.go:674`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L674)).
- A source cloned in terminal mode goes to `<system temp>/source`
  ([`agent.go:3143-3148`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L3143-L3148)); an uploaded archive passes
  through `<system temp>/xalgorix-src-*.zip`
  ([`uploads_source.go:55`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/uploads_source.go#L55)).
- `~/go/bin` and the Go module cache, written when an update falls back to `go install`
  ([`main.go:171-174`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L171-L174)), belong to the Go toolchain.

#### Scratch directories

Every command the agent runs works in one folder, chosen in this order: a folder set for the scan
context, the scan folder, the data folder, then `/tmp/xalgorix-workspace`
([`terminal.go:1380-1411`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L1380-L1411)). A dashboard scan
therefore works in its own scan folder, and terminal mode, which has no scan folder
([`context.go:327`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/context.go#L327)), works in the data folder's root. In that
folder each command gets `tmp/`, `.cache/`, `.config/` and `.local/share/`
([`terminal.go:1428-1443`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L1428-L1443)), with `HOME` set
to the folder itself, `TMPDIR` to its `tmp/` and the XDG folders below it
([`terminal.go:1524-1526`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L1524-L1526)), and
`.xalgorix-rate/` holds the `curl` and `wget` wrappers that pace requests
([`terminal.go:641`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L641)). Files the scanners and the
model's scripts write, such as `tmp/main_page.html` from the prompt's example
([`agent_prompt.go:979-980`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L979-L980)), land there. All of
it is inside the data folder, so `xalgorix|.xalgorix` and the volume line collect it.

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `XALGORIX_DATA_DIR` | the data folder, in place of `~/.xalgorix/data` ([`config.go:851-855`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L851-L855)) | `.xalgorix/data` | `xalgorix` |
| `XALGORIX_WORKSPACE` | the data folder, when `XALGORIX_DATA_DIR` is unset; deprecated, with a warning ([`config.go:553-562`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L553-L562)) | `.xalgorix/data` | `xalgorix` |

Both are also read from the settings files, which are loaded into the environment before the
folder is chosen ([`config.go:527-538`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L527-L538)), and the systemd
unit loads `~/.xalgorix.env` the same way ([Persistence](#persistence)). So the startup file lines
`home|.xalgorix.env` and `system|/etc/xalgorix.env` have `collect` search both settings files for
the variable names, and a file that names one gives a relocation hint
([Startup and environment files in `research/shared.md`](shared.md#startup-and-environment-files)).
When the folder cannot be made, the process's working folder is used instead
([`config.go:567-571`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L567-L571)). `XALGORIX_CODEX_AUTH_FILE` and
`CODEX_HOME` move only the Codex file Xalgorix reads ([Credentials](#credentials)). No command-line
option moves a store.

### Credentials

| File | What it holds | Flagged by |
| --- | --- | --- |
| `~/.xalgorix.env` | `KEY=value` settings: the model key (`XALGORIX_API_KEY`), dashboard user and password, Discord webhook, Telegram bot token, AgentMail key, scan headers and every other setting the Settings page saves ([`settings_env.go:246`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/settings_env.go#L246) shows the row form) | `.xalgorix.env*`, and `volume\|.xalgorix.env*` on the volume |
| `~/.xalgorix.env.tmp-<random>` | The copy a save writes beside the settings file and renames over it ([`envfile.go:207-241`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/envfile.go#L207-L241)), holding the same keys; a save that fails removes it ([`envfile.go:215-217`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/envfile.go#L215-L217)), so only a process killed during a save leaves it. In the container it is made in `/root`, not on the volume ([Docker volume](#docker-volume)) | `.xalgorix.env*` |
| `~/.xalgorix/data/llm_keys.json` | A JSON array of `{provider_id, api_key, header_style, base_url}` ([`keystore.go:21-26`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/llm/keystore.go#L21-L26)), written through `llm_keys.json.tmp` ([`keystore.go:170-186`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/llm/keystore.go#L170-L186)) | `.xalgorix/data/llm_keys.json*`, and `volume\|llm_keys.json*` |
| `~/.xalgorix/data/auth-profiles.json` | A JSON array of provider profiles with `apiKey`, `accessToken` and `refreshToken` in plain text ([`profile.go:56-89`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/auth/profile.go#L56-L89), [`store.go:314-328`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/auth/store.go#L314-L328)) | `.xalgorix/data/auth-profiles.json*`, and `volume\|auth-profiles.json*` |
| `~/.xalgorix/data/auth-profiles.json.lock` | The lock file writers hold while they replace the profiles ([`store.go:29-35`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/auth/store.go#L29-L35)) | `.xalgorix/data/auth-profiles.json*`, and `volume\|auth-profiles.json*` |

A run started with `sudo` reads `/home/$SUDO_USER/.xalgorix.env`
([`config.go:530-532`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L530-L532)), which is that user's own
`~/.xalgorix.env`. `/etc/xalgorix.env` is collected only when it names a relocation variable
(below).
The `*` of the JSON files' globs also flags the temporary files a crash leaves beside them,
`llm_keys.json.tmp` and `auth-profiles.json.tmp.<16 hex>`
([`atomic.go:37-40`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/storage/atomic.go#L37-L40)), and, since a secret
glob's `*` crosses `/`, the nested `llm_keys.json/llm_keys.json` of one prerelease
([Format versions](#format-versions)). A secret glob covers every copy the agent makes of a
credential file: `.xalgorix.env*` takes the temporary copy a save killed partway leaves beside
the settings file. The browser tool can save the target's cookies to `session.json` or
`<name>_session.json` in a session folder, but no production code sets that folder at this
commit, so no cookie file is written ([Browser cookies](#browser-cookies)).

The README's layout of `~/xalgorix-data/` names no credential file
([`README.md:812-826`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L812-L826)), and the repository's history is one
squashed commit, so it cannot show whether an earlier build kept `llm_keys.json` or
`auth-profiles.json` there. The secret globs `xalgorix-data/llm_keys.json*` and
`xalgorix-data/auth-profiles.json*` flag them in case one did.

`/etc/xalgorix.env`, the first settings file every start reads
([`config.go:528`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L528)), can hold every key the home's file
can. It is outside every home, so no secret glob reaches it; `collect` collects it only when it
names `XALGORIX_DATA_DIR` or `XALGORIX_WORKSPACE`, as a startup file
([Relocation variables](#relocation-variables)), and then the row has the agent `shared` and is
flagged `secret: true`, as every collected startup file is. Otherwise it is not collected.

A white-box scan of a private repository can be given a clone URL that holds a token
([`agent.go:3148-3152`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L3148-L3152)), and git keeps that URL in
the clone's `source/.git/config`. The clone is excluded ([Exclusions](#exclusions)), so the token
is not collected with it.

Xalgorix reads other agents' sign-in files to copy their tokens into `auth-profiles.json`: Claude
Code's `~/.claude/.credentials.json`, else `~/.config/anthropic/credentials.json`
([`driver_claude.go:76-77`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/auth/driver_claude.go#L76-L77)), and Codex's
`XALGORIX_CODEX_AUTH_FILE`, else `$CODEX_HOME/auth.json`, else `~/.codex/auth.json`
([`driver_codex.go:60-70`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/auth/driver_codex.go#L60-L70)). It writes nothing to
those files. The Settings page's export is a browser download holding the settings, profiles and
keys in clear text ([`settings_export.go:32-38`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/settings_export.go#L32-L38));
where the browser saves it is not fixed, so it is not collected.

Identity values to redact: the dashboard user name; the target's own credentials, which the
scan's auth settings pass to the agent and which it replaces with `***REDACTED***` in events
([`agent.go:2890-2912`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2890-L2912)); and, in the stores, the values
[Secrets](#secrets) lists.

### Exclusions

- `.xalgorix/browser`: a Chromium build of a few hundred megabytes when one was downloaded, and
  copies of files compiled into the binary ([Per-user storage](#per-user-storage)). On the volume
  there is no browser folder, so no volume exclusion.
- `source/` in a scan folder: the white-box source the agent cloned, with `git clone --depth 1`,
  into the scan folder
  ([`agent.go:3142-3148`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L3142-L3148),
  [`codesearch.go:553`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/codesearch/codesearch.go#L553)), a copy of
  someone else's repository whose `.git/config` can hold the token of the clone URL
  ([Credentials](#credentials)). The scan folder is `<target path>/<YYYY-MM-DD>/<name>_<32 hex>/`
  ([Transcript stores](#transcript-stores)), so the globs are
  `.xalgorix/data/*/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]/*_????????????????????????????????/source`,
  `xalgorix-data/*/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]/*_????????????????????????????????/source`
  and
  `volume|?*/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]/*_????????????????????????????????/source`.
  A local `--source` folder is read in place, not copied
  ([`codesearch.go:541-545`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/codesearch/codesearch.go#L541-L545)).
- `sources/<unix ms>_<name>/`: an uploaded source archive the dashboard unpacked, up to 800 MB, a
  copy of the operator's code
  ([`uploads_source.go:19-24`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/uploads_source.go#L19-L24),
  [`uploads_source.go:79`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/uploads_source.go#L79)). The globs are
  `.xalgorix/data/sources/[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]_*`
  and
  `volume|sources/[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]_*`;
  the [README's layout](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L812-L826) of `~/xalgorix-data/` has no `sources/`,
  so no line is written for it. The context files under `context/` are collected.

[Issue 806](https://github.com/seanthegeek/doubleagent/issues/806) tracks the layouts these
exclusions do not cover: `~/xalgorix-data` used as the live data folder, and scans imported from it
whose folder names are not `<name>_<32 hex>`.

The scan folders' `.cache/`, `.config/` and `.local/share/` are not excluded: what they hold
depends on the tools the agent ran ([Scratch directories](#scratch-directories)).

### Project-local files

None written. Since the data folder moved to `~/.xalgorix/data`, nothing is written in the folder
Xalgorix is started from unless the data folder cannot be made
([Relocation variables](#relocation-variables)); earlier builds wrote there
([Format versions](#format-versions)). A source for a white-box scan is cloned into the scan
folder's `source/` ([`agent.go:3142-3148`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L3142-L3148)) or
uploaded into `sources/` ([The data folder](#the-data-folder)).

### Where the project path is recorded

No key records a project folder; a scan's subject is its `target` URL or host
([Record schema](#record-schema)). A white-box source, from `--source` or the dashboard's
`source_repo` ([`main.go:369-373`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L369-L373),
[`server.go:438`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L438)), is named only in a `message` event,
`📦 Whitebox: resolving source (<source>)…`
([`agent.go:3155`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L3155)), with any token in the URL redacted.

## Parsing

### Transcript stores

Only dashboard scans keep a record. Each scan gets a folder
`<data>/<target path>/<YYYY-MM-DD>/<name>_<32 hex>/`
([`orchestrator.go:765-789`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/orchestrator.go#L765-L789)): the target path is the
target split at `/` with empty and dot-only parts dropped, so `https://app.example/login` becomes
`https:/app.example/login`; a first part that names a reserved entry gets the prefix `target-`
([`orchestrator.go:825-847`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/orchestrator.go#L825-L847)). The date is the host's
local date. `<name>` is the target with every character outside `[A-Za-z0-9._-]` replaced by `_`,
a leading `https___` or `http___` removed and at most 60 characters kept
([`server.go:3336-3346`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L3336-L3346)), and the 32 hex characters are
random ([`server.go:3324-3333`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L3324-L3333)). A target whose folder
cannot be made is stored under `unknown/<date>/`. The folder's base name is the scan id
([`orchestrator.go:986-987`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/orchestrator.go#L986-L987)).

A scan folder holds:

| File | What it holds |
| --- | --- |
| `events.jsonl` | The transcript: one event per line ([Record schema](#record-schema)) |
| `scan.json` | The scan record, with the last 300 events ([Record schema](#record-schema)) |
| `scan.meta.json` | A compact copy of `scan.json` for the dashboard ([Other stores](#other-stores)) |
| `tool-outputs/to_<6 digits>` | The full output of long tool results ([Record schema](#record-schema)) |
| `findings.json`, `ledger.json`, `coverage.json`, `notes.json` | Findings, hypotheses and evidence, coverage, the agent's notes ([Other stores](#other-stores)) |
| `token-usage.jsonl`, `token-usage.json` | One line per model request, and a summary ([Other stores](#other-stores)) |
| `execution.json`, `execution-agent-<sha256>.json`, `execution-budget.json`, `execution-graph.json` | Resume checkpoints ([Other stores](#other-stores)) |
| `session.json`, `<name>_session.json` | Not written at this commit: the browser's cookie files, whose folder no production code sets ([Browser cookies](#browser-cookies)) |
| `advisory-replay/<CVE>.request.txt` | A request built to replay an advisory ([`ledger_hooks.go:595`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/ledger_hooks.go#L595)) |
| `source/` | A cloned white-box source, excluded ([Exclusions](#exclusions)) |
| `tmp/`, `.cache/`, `.config/`, `.local/share/`, `.xalgorix-rate/` | The commands' scratch space ([Scratch directories](#scratch-directories)) |

A wildcard target gives one child scan per subdomain, each in its own folder, with
`parent_target` naming the parent. Terminal mode (`--target`) writes no transcript: its scan
context has no folder ([`context.go:327`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/context.go#L327)), and its output
goes only to the terminal.

#### What survives a delete

These remove scan folders, each with `os.RemoveAll`:

- Deleting a scan in the dashboard removes its folder and its child scans' folders
  ([`server.go:3741-3758`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L3741-L3758)).
- Deleting a top-level folder of the data folder removes it whole, refused while a scan under it
  runs ([`data_dirs.go:236-260`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/data_dirs.go#L236-L260)).
- The retention sweep, hourly and at start, removes finished scans whose `finished_at`, else
  `started_at`, else folder time is older than `XALGORIX_SCAN_RETENTION_DAYS`, with their children
  ([`retention.go:183-245`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/retention.go#L183-L245)); the default is 0, which
  keeps everything ([`config.go:657`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L657)).
- Every dashboard start also removes each top-level folder of the data folder whose own
  modification time is over 30 days old and that holds a `scan.json` up to 8 levels down, whatever
  the retention setting ([`server.go:1755-1781`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L1755-L1781),
  [`data_dirs.go:143-173`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/data_dirs.go#L143-L173)). The top-level folder is the
  target's first part, `https:` for every HTTPS target, and its time changes only when a new entry
  is made directly in it, so scans of any age below it can go at once.

None of them touches the reserved entries. What remains after a scan is deleted: the copy in
`~/xalgorix-data/` when the scan came from the legacy import; `queue_state*.json` and
`.dispatches/<instance>.json` while their run is pending, which name the scan folder and id;
`_schedules/` entries that started it; uploads under `context/` and `sources/`;
`/tmp/send_request_*.txt` bodies; lines in `/tmp/xalgorix.log` or the systemd journal; and
findings already sent to Discord, Telegram or AgentMail ([Other stores](#other-stores)). On a
target, the scan's requests remain in its logs ([Victim host](#victim-host)). A deleted scan
leaves no marker. See [Secondary sources](../docs/timeline-output.md#secondary-sources).

### Record schema

#### Events

`events.jsonl` holds one compact JSON object per line, appended and synced
([`scan_event_journal.go:128-142`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_event_journal.go#L128-L142)). The object
is the dashboard's event ([`server.go:503-532`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L503-L532)); every key
but `type` is left out when empty or zero.

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `event_id` | string | `<scan id>:<n>`, `n` counting from 1 | |
| `type` | string | `tool_call`, `tool_result`, `message`, `error`, `finished`, `paused`, `recovery` | |
| `content` | string | | |
| `tool_name` | string | | |
| `tool_args` | object | argument name to string value | |
| `output` | string | at most 500 bytes, then `...` | |
| `error` | string | | |
| `agent_id` | string | `agent_<ns>`, `sub_<n>_<ns>`, `sync_<n>_<ns>` | |
| `instance_id` | string | | |
| `timestamp` | string | RFC 3339, seconds, host-local offset | |
| `vulns` | array | finding summaries | |
| `target_index`, `total_targets`, `sub_target_index`, `sub_target_total` | number | | |
| `target`, `parent_target` | string | | |
| `total_tokens` | number | | |
| `current_phase` | number | methodology phase | |
| `aborted` | boolean | `true` | |
| `abort_reason` | string | | |
| `result_meta` | object | the tool result's metadata | |

The scan writes only events the agent emits: the event is built from the agent's event with
`type`, `content`, `tool_name`, `tool_args`, `agent_id`, `timestamp`, `total_tokens`, `aborted` and
`abort_reason`, plus `output`, `error` and `result_meta` for a `tool_result`
([`scan_session.go:577-603`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L577-L603)); `output` is cut to 500
bytes before it is written ([`scan_session.go:850-868`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L850-L868)).
So a written event has no `instance_id`, `target` or queue keys; the queue's own events
(`instance_started` and the like) go only to the live dashboard. `thinking` events, which carry only
`Iteration <n>`, are counted and dropped ([`scan_session.go:845-848`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L845-L848)).

- `tool_call` names the tool and its arguments, for example `terminal_execute` with `command`
  ([`terminal.go:1210`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L1210),
  [`terminal.go:1270`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L1270)), `http_request`,
  `send_request` or `report_vulnerability`. It has no call id.
- `tool_result` follows its call from the same agent. A call blocked by the scan's guards (scope,
  activity policy, phase) is still written as a `tool_call` and a `tool_result` holding the reason
  ([`agent.go:2567-2572`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2567-L2572)).
- `message` holds both the model's text ([`agent.go:2394`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2394)) and
  the engine's notices, which open with an emoji (`⏱️`, `⚠️`, `🔧`, `📦`). A message the operator
  types into a running scan is written as `📨 User message received: <text>`
  ([`agent.go:2876`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2876)).
- `finished` ends an agent; `aborted` and `abort_reason` mark a forced end.

The root agent's id is `agent_<Unix nanoseconds>`
([`agent.go:500`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L500)); delegated agents are `sub_<n>_<ns>` and
`sync_<n>_<ns>` ([`agentsgraph.go:200-203`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/agentsgraph/agentsgraph.go#L200-L203)).

#### Tool outputs

When bounded context is on (the default, `XALGORIX_BOUNDED_CONTEXT`), a tool result of at least
1500 bytes with no error is also kept whole in `tool-outputs/to_<6 digits>`, numbered from 1 per
scan, as `tool: <name>`, a blank line and the output, written through `<id>.tmp`
([`toolarchive.go:66-99`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/toolarchive.go#L66-L99),
[`config.go:604-612`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L604-L612)). The file does not name its event;
it pairs with the `tool_result` whose cut `output` it starts with.

#### Scan record

`scan.json` is the scan record, indented JSON, rewritten every 10 events and at the end
([`server.go:3349-3375`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L3349-L3375),
[`scan_session.go:873-876`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L873-L876)). Its keys
([`server.go:586-667`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L586-L667)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `id` | string | the scan id | |
| `instance_id` | string | the dashboard run, 32 hex | |
| `name` | string | the operator's scan name | |
| `target`, `parent_target` | string | | |
| `started_at`, `finished_at`, `admitted_at`, `resumed_at` | string | RFC 3339, host-local offset, with or without fractional seconds | |
| `status` | string | `saved`, `running`, `paused`, `finished`, `stopped`, `failed` | |
| `stop_reason` | string | | |
| `completion` | string | `full`, `partial` | |
| `plan_present` | boolean | | |
| `assessment_progress` | number | | |
| `usage_by_session` | object | agent id to `{tokens, progress}` | |
| `plan_tasks_total`, `plan_tasks_completed`, `plan_tasks_skipped`, `plan_tasks_unfinished` | number | | |
| `scan_mode` | string | `single`, `wildcard`, `dast` | |
| `instruction` | string | the operator's instructions | |
| `severity_filter` | array | | |
| `discord_webhook` | string | a webhook URL | |
| `discord_webhook_configured`, `machine_origin`, `telegram_configured` | boolean | | |
| `recon_mode`, `scan_intensity` | string | `active`, `passive` | |
| `events` | array | the last 300 events | |
| `events_journal` | boolean | `true` when `events.jsonl` holds the events | |
| `events_total` | number | | |
| `events_truncated` | boolean | | |
| `vulns` | array | finding summaries | |
| `total_tokens`, `iterations`, `tool_calls` | number | | |
| `delegation_defer_noted` | boolean | | |
| `company_name`, `logo_path` | string | report branding | |
| `phases`, `phases_worked` | array | phase numbers | |
| `current_phase` | number | | |
| `phase_status`, `phase_reasons` | object | phase number to string | |
| `sub_scans` | array | child summaries | |
| `sub_scan_total`, `sub_scan_completed`, `sub_scan_running`, `sub_scan_remaining`, `sub_scan_skipped` | number | | |
| `discovery` | object | a child summary | |
| `work_started` | boolean | | |

A finding summary in `vulns` has `replaces`, `id`, `source_scan_id`, `title`, `severity`,
`target`, `endpoint`, `cvss`, `cvss_vector`, `description`, `impact`, `method`, `cve`, `cwe_id`,
`owasp`, `technical_analysis`, `poc_description`, `poc_script`, `remediation`, `fix`,
`exploitation_proof`, `verification_method`, `verified` and `tags`
([`server.go:535-560`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L535-L560)). A child summary has `id`, `target`,
`started_at`, `finished_at`, `status`, `vuln_count`, `total_tokens`, `completion`, `stop_reason`
and the `plan_` counts ([`server.go:563-578`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L563-L578)).

### Joins and timestamps

- The scan id is the folder name; `event_id`, the `sd` of `token-usage.jsonl` and `scan_id` of the
  checkpoints repeat it. `instance_id` in `scan.json` joins the scan to its dashboard run, its
  `queue_state_<instance>.json` and `.dispatches/<instance>.json`.
- `agent_id` joins events to `token-usage.jsonl` (`a`), `execution-graph.json` (`agents[].id`) and
  the ledger's `agent_id`. A `tool_call` and its `tool_result` have no shared id; they pair in
  order within one `agent_id` and `tool_name`, an inference from the emit order.
- Event `timestamp` is the agent's clock when it emitted the event
  ([`agent.go:2888-2889`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2888-L2889)), written as RFC 3339 in the
  host's time zone with its offset, to the second
  ([`scan_session.go:583`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L583)); in the container the zone is
  the container's, normally UTC (`Z`). `scan.json` times are RFC 3339, host-local, some with
  nanoseconds ([`orchestrator.go:167`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/orchestrator.go#L167),
  [`scan_session.go:370`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L370)). `token-usage.jsonl` `s` is Unix
  milliseconds ([`token_tracker.go:925`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/token_tracker.go#L925)). The
  checkpoints and ledger use Go's time format, RFC 3339 with nanoseconds and the host's offset;
  `execution-budget.json` `updated_at` is UTC.
- The scan folder's date part is the host's local date at the start.

### Other stores

#### Findings

`findings.json` is `{version: 1, scan_id, sequence, findings}`, compact, replaced whole on each
change ([`checkpoint.go:14-46`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/reporting/checkpoint.go#L14-L46)); finding ids
are `XALG-<n>` ([`checkpoint.go:31`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/reporting/checkpoint.go#L31)). Each
finding has `replaces`, `id`, `title`, `severity`, `original_severity`, `description`, `impact`,
`target`, `endpoint`, `method`, `cve`, `cwe_id`, `owasp`, `cvss`, `cvss_vector`,
`technical_analysis`, `poc_description`, `poc_script_code`, `remediation_steps`, `fix`,
`exploitation_proof`, `verification_method`, `verified`, `tags` (`verified`, `exploit-proven`,
`needs-manual-verification`), `timestamp` (RFC 3339, host-local) and `agent_name`
([`reporting.go:68-115`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/reporting/reporting.go#L68-L115),
[`reporting.go:922`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/reporting/reporting.go#L922)). `replaces` is `{id, title,
target, endpoint, method, cve}` ([`upgrade_identity.go:6-13`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/reporting/upgrade_identity.go#L6-L13)).

#### Token usage

`token-usage.jsonl` gets one compact line per model request, appended with mode 0600
([`token_tracker.go:893-921`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/token_tracker.go#L893-L921)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `s` | number | Unix milliseconds | |
| `q` | number | sequence | |
| `a` | string | agent id | |
| `t` | string | `coordinator/root`, `authz-logic`, `injection-serverside`, `client-source`, `verifier`, `other` | |
| `i` | number | iteration | |
| `c` | string | `normal`, `verifier`, `retry`, `malformed-tool`, `no-tool`, `finish-rejection` | |
| `r` | number | retry attempt | |
| `m` | string | model | |
| `p` | string | provider | |
| `pt`, `ct`, `tt`, `cd` | number | prompt, completion, total and cached tokens | |
| `cr` | boolean | whether the provider reported cached tokens | |
| `n`, `mb`, `sy`, `us`, `as`, `tn`, `tb`, `sn`, `sb`, `x` | number | message count and sizes, tool and skill result counts and sizes, compactions | |
| `ap`, `ao` | number | the agent's running prompt and output totals | |
| `sd` | string | scan id | |

The values of `t` and `c` are at
[`token_tracker.go:19-34`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/token_tracker.go#L19-L34).
`token-usage.json` is an indented summary rewritten every 20 records and at the end.

#### Ledger, coverage and notes

- `ledger.json`: `{seq, ev_seq, order, hypotheses}`, indented
  ([`ledger.go:692-735`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/ledger.go#L692-L735)). A hypothesis has `id`
  (`H-<n>`), `dedup_key`, `title`, `vuln_class`, `target`, `endpoint`, `parameter`, `role`,
  `data_flow`, `preconditions`, `required_privilege`, `baseline`, `status`, `confidence`,
  `assigned_to`, `next_action`, `attempts`, `evidence`, `origin`, `created_at` and `updated_at`;
  an evidence item has `id` (`EV-<n>`), `kind`, `summary`, `request`, `response`, `finding_id`,
  `agent_id`, `source`, `confidence` and `created_at`
  ([`ledger.go:86-153`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/ledger.go#L86-L153)). `request` and `response` hold
  raw HTTP exchanges with the target.
- `coverage.json`: `{version: 1, executed, verified}`, lists of `{endpoint, class}`
  ([`coverage_checkpoint.go:13-52`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/coverage_checkpoint.go#L13-L52)).
- `notes.json`: one object of note name to text, written by the notes tool
  ([`scan_session.go:227-228`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L227-L228)).

#### Checkpoints

- `execution.json` (the root agent) and `execution-agent-<sha256 of the agent id>.json` (a
  delegated agent): `{version, scan_id, agent_id, updated_at, state, terminal}`, where `state` is
  the agent's plan and counters and `terminal` is `{content, aborted, reason}`
  ([`execution_checkpoint.go:18-31`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/execution_checkpoint.go#L18-L31),
  [`execution_checkpoint.go:69-76`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/execution_checkpoint.go#L69-L76)). It holds
  no conversation.
- `execution-budget.json`: `{version, scan_id, started_at, iterations, tool_calls, tokens,
  progress, progress_facts, progress_at, updated_at}`
  ([`execution_checkpoint.go:33-44`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/execution_checkpoint.go#L33-L44),
  [`execution_checkpoint.go:119-126`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/execution_checkpoint.go#L119-L126)).
- `execution-graph.json`: `{version, counter, delegated, agents}`, each agent `{id, name, task,
  targets, status, started_at, completed_at, result, error, observed, partial}`
  ([`checkpoint.go:14-32`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/agentsgraph/checkpoint.go#L14-L32),
  [`checkpoint.go:84`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/agentsgraph/checkpoint.go#L84)). `task` is the
  instruction the root agent gave, and `result` the delegated agent's answer.

#### Browser cookies

None written at this commit. The browser tool's save-session action writes the target's cookies as
a JSON array, with mode 0600, to `session.json`, or `<name>_session.json` for a named browser
session, in its session folder
([`browser.go:148-157`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L148-L157),
[`browser.go:1080-1110`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L1080-L1110)),
and writes nothing when that folder is not set. Only `SetSessionPathForCtx` sets it
([`browser.go:124-135`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L124-L135)),
and no production code calls it or its wrapper `SetSessionPath`. A dashboard scan passes its scan
folder to the scan context's own browser state instead
([`scan_session.go:258`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_session.go#L258)),
a value only tests read back
([`browserstate.go:40-52`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanctx/browserstate.go#L40-L52)).
So no scan folder gets a cookie file.

#### Dashboard state

- `scan.meta.json`: `scan.json` with only the last 300 events, compact, written after each
  `scan.json` through `.scanmeta-*.tmp`
  ([`scan_detail_load.go:144-197`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_detail_load.go#L144-L197)).
- `queue_state*.json`: `instance_id`, `targets`, `current_idx`, `instruction`, `scan_mode`,
  `started_at`, `active`, `name`, `severity_filter`, `phases`, `recon_mode`, `scan_intensity`,
  `company_name`, `logo_path`, `discord_webhook`, `machine_origin`, `exclude_subdomains`, `paused`,
  the `active_` and `wildcard_` keys naming the running scan's folder and id, `iterations`,
  `total_tokens` and `tool_calls` ([`server.go:670-701`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L670-L701)).
- `_schedules/<id>.json`: `id`, `name`, `interval`, `run_at`, `run_day`, `timezone`, `next_run`,
  `last_run`, `enabled`, `targets`, `instruction`, `scan_mode`, `severity_filter`, `phases`,
  `recon_mode`, `scan_intensity`, `company_name`, `logo_path`, `discord_webhook`, `model` and
  `machine_origin` ([`scheduler.go:21-55`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scheduler.go#L21-L55)).
- `.legacy-imported`: `nothing-to-import`, or `imported=<n> skipped=<n> at=<RFC 3339>`
  ([`legacy_import.go:44`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/legacy_import.go#L44),
  [`legacy_import.go:124`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/legacy_import.go#L124)).
- Chat about a finished scan lives only in the server's memory and is not written.

#### Copies that leave the host

- Model requests go to the configured provider; Claude and Codex profiles use those vendors'
  tokens ([Credentials](#credentials)).
- Findings go to a Discord webhook and a Telegram chat when configured
  ([`server.go:1021-1025`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/server.go#L1021-L1025)); AgentMail mail goes through
  `https://api.agentmail.to/v0` ([`agentmail.go:19`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/agentmail/agentmail.go#L19)).
- The update check asks `api.github.com` for the latest release
  ([`main.go:1014`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L1014)); `XALGORIX_NO_AUTO_UPDATE` turns it off.
- `XALGORIX_TELEMETRY` (default on) and `XALGORIX_OTEL_ENDPOINT`
  ([`config.go:671-672`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L671-L672)) have no exporter in the source:
  no OpenTelemetry, PostHog, Sentry or Langfuse module appears in `go.mod` or `go.sum`.
- Out-of-band callbacks ([Network defaults](#network-defaults)).

### Format versions

- Earlier builds kept the events inside `scan.json` (`events` with every event). Opening such a
  scan to resume it moves them into `events.jsonl`, giving each an `event_id` of
  `<scan id>:<n>`, and sets `events_journal`
  ([`scan_event_journal.go:57-126`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_event_journal.go#L57-L126)). A scan that
  was never resumed keeps the old form: `scan.json` with every event and no `events.jsonl`.
- Earlier builds used `~/xalgorix-data/` as the data folder, as the README still says
  ([`README.md:812-826`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L812-L826)). The first dashboard start of a later build
  copies its scans into the data folder, leaves it in place and writes `.legacy-imported`
  ([`legacy_import.go:14-40`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/legacy_import.go#L14-L40),
  [`CHANGELOG.md:581`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/CHANGELOG.md#L581)). The
  [changelog entry](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/CHANGELOG.md#L570-L581) is under "Unreleased", so the first build that
  imports is not determined.
- Before the data folder moved to `~/.xalgorix/data/`, a build kept its output in the folder it
  was started from ([`README.md:430-437`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L430-L437)).
- A prerelease of 4.4.22 made `llm_keys.json` a folder holding `llm_keys.json`; later builds keep
  using that nested file when the folder exists
  ([`keystore.go:37-47`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/llm/keystore.go#L37-L47)).

### Secrets

- `scan.json`, `queue_state*.json`, `.dispatches/*.json` and `_schedules/*.json`: `discord_webhook`,
  a webhook URL that posts to the operator's channel.
- `events.jsonl`, `scan.json` `events`, `tool-outputs/`, `ledger.json` `request` and `response`,
  and `findings.json` proofs: whatever the target returned, which can include its users'
  credentials, session tokens and data. Target credentials the operator configured are replaced
  with `***REDACTED***` in events, but not in tool outputs the target echoes back.
- `context/`: uploaded API collections and HAR files, which often hold tokens.

### Parser plan

Globs: `events.jsonl` in each scan folder below `.xalgorix/data/` (or a relocated data folder, or
the volume root), with `scan.json`, `token-usage.jsonl` and `tool-outputs/` beside it; a scan
folder with `scan.json` and no `events.jsonl` is read from `scan.json` `events`. Folders under
`_saved/` give one row each and no transcript. Lines are read in order. `session_id` is the scan
id (the folder name), `project_path` is empty and `git_branch` is empty. Every timestamp is
converted to UTC with its own offset.

| Record | Row | timestamp_utc | Other columns |
| --- | --- | --- | --- |
| `scan.json` | `user`, `text` = `target`, then `instruction` when set | `started_at` | |
| `tool_call` | `tool_use` | `timestamp` | `tool_name`; `text` = `tool_args.command` when present, else `tool_args` as JSON; `tool_use_id` = `event_id` |
| `tool_result` | `tool_result`, `text` = `output`, or `error`; the matching `tool-outputs` file's text replaces a cut `output` | `timestamp` | `tool_use_id` = the paired call's `event_id` |
| `message` opening `📨 User message received: ` | `user`, `text` = the rest | `timestamp` | |
| other `message` | `assistant`, `text` = `content` | `timestamp` | `model` from `token-usage.jsonl` |
| `error`, `paused`, `recovery` | `system` `<type>: <content>` | `timestamp` | |
| `finished` | `system` `finished` and `abort_reason` when `aborted` | `timestamp` | |
| `scan.json` end | `system` `scan <status>: <stop_reason>` | `finished_at` | |

`agent_id` goes into the row's agent column, so delegated agents' rows can be told apart. A
`tool_result` pairs with the earliest unpaired `tool_call` of the same `agent_id` and `tool_name`.
`vulns` on an event gives one `system` row per finding, `finding <id>: <severity> <title>`.

Not read: `scan.meta.json`, `execution.json`, `execution-agent-*.json`, `execution-budget.json`,
`coverage.json`, `notes.json`, `token-usage.json`, `session.json`, `queue_state*.json`,
`_schedules`, `context/`, `sources/`, `logos/`, `result_meta`, `current_phase`, `phase_status`.

#### Permission rows

The agent records none: Xalgorix asks no confirmation. A call its guards block is a `tool_result`
holding the reason ([Events](#events)), which the parser writes as it is.

#### Model rows

A `system` row `model: <m>` at the first `token-usage.jsonl` line of each agent (`a`), and
`model: <old> -> <new>` when a later line's `m` differs, at its `s`; the agent type `t` follows in
brackets.

#### Past-use rows and secondary sources

`.legacy-imported` with `imported=` gives one `system` row
`legacy import: <n> scans from ~/xalgorix-data` at its `at` time. A scan folder under
`~/xalgorix-data/`, which `xalgorix|xalgorix-data` collects, is read as a scan folder and marked as
a secondary source ([Secondary sources](../docs/timeline-output.md#secondary-sources)).

#### Sync, relay and origin rows

`machine_origin` `true` in `scan.json` gives a `system` row `scan started by an API token` at
`started_at`. Findings sent to Discord, Telegram or AgentMail leave no record on disk, so they give
no row.

#### Scratch directory rows

The agent records none ([Scratch directories](#scratch-directories)).

#### Deletion rows

The agent records none ([What survives a delete](#what-survives-a-delete)).

#### Bad-line rows

A line of `events.jsonl` that does not parse as a JSON object is one `system` row
`parser: line <n> is not a JSON object` holding the line. Xalgorix itself stops reading the file at
such a line, and on resume cuts a partial last line away
([`scan_event_journal.go:16-43`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_event_journal.go#L16-L43),
[`scan_event_journal.go:59-69`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/web/scan_event_journal.go#L59-L69)), so a partial last
line means the server stopped mid-write and was not restarted on that scan. Events can also be
missing without a mark: the agent drops an event other than `finished` or `error` when the queue to
the server is full ([`agent.go:2913-2925`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2913-L2925)). A
`scan.json` that cannot be read is one row `parser: <file> could not be read (<reason>)`.

#### Fixtures

Synthetic, in the shape the source writes, for a scan of `https://app.example` in
`~/.xalgorix/data/https:/app.example/2026-12-12/app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708/`.

`events.jsonl`:

```json
{"event_id":"app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708:1","type":"message","content":"Starting with the open ports and the login form.","agent_id":"agent_1797071399812345678","timestamp":"2026-12-12T10:30:00Z","total_tokens":5321}
{"event_id":"app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708:2","type":"tool_call","tool_name":"terminal_execute","tool_args":{"command":"nmap -sV -sC -T2 --max-rate 10 --scan-delay 100ms --top-ports 200 --open app.example"},"agent_id":"agent_1797071399812345678","timestamp":"2026-12-12T10:30:01Z"}
{"event_id":"app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708:3","type":"tool_result","tool_name":"terminal_execute","output":"Nmap scan report for app.example (203.0.113.10)\nPORT    STATE SERVICE\n443/tcp open  https\n","agent_id":"agent_1797071399812345678","timestamp":"2026-12-12T10:31:12Z","total_tokens":5321}
{"event_id":"app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708:4","type":"message","content":"📨 User message received: skip the admin panel","agent_id":"agent_1797071399812345678","timestamp":"2026-12-12T10:31:30Z"}
```

`token-usage.jsonl`:

```json
{"s":1797071401250,"q":1,"a":"agent_1797071399812345678","t":"coordinator/root","i":1,"c":"normal","r":0,"m":"gpt-5.6","p":"openai","pt":4800,"ct":521,"tt":5321,"cd":0,"cr":false,"n":3,"mb":19000,"sy":15000,"us":300,"as":0,"tn":0,"tb":0,"sn":0,"sb":0,"x":0,"ap":4800,"ao":521,"sd":"app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708"}
```

`scan.json`, cut to the keys the parser reads (`events`, which holds the same four events
indented, is left out):

```json
{
  "id": "app.example_3f9c2a7b1d4e6f8091a2b3c4d5e6f708",
  "instance_id": "9b8a7c6d5e4f30211203a4b5c6d7e8f9",
  "target": "https://app.example",
  "started_at": "2026-12-12T10:29:58.123456789Z",
  "finished_at": "2026-12-12T11:02:40Z",
  "status": "finished",
  "instruction": "Focus on authentication",
  "events_journal": true,
  "events_total": 4,
  "vulns": [],
  "total_tokens": 5321,
  "iterations": 1,
  "tool_calls": 1
}
```

The value of `m` is the model name as the provider client passes it; whether a `provider/` prefix
stays on it is not determined ([Confidence](#confidence)).

## Victim host

Xalgorix runs on the operator's host or in its container and reaches targets only over the
network: its HTTP tools, its browser and the commands the model writes, which run in the scan
folder on the operator's side ([Scratch directories](#scratch-directories)). Nothing in its code
logs in to a target or runs a command there; what lands on a target comes from the model following
the prompt's recipes. On the operator's host, where the dashboard may itself be the thing
investigated, it installs a service ([Persistence](#persistence)).

### Files written

No code path writes a file to a target. The prompt steers the model toward these, each a
suggestion it may or may not follow:

- Upload tests with the names `shell.php`, `shell.pHp`, `shell.php5`, `shell.phtml`,
  `shell.php.jpg`, `shell.jpg.php`, `shell.php%00.jpg`, an `.htaccess` that enables PHP, SVG and
  PDF files with script, and a traversal name ending `/var/www/html/shell.php`
  ([`agent_prompt.go:1750-1760`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L1750-L1760)).
- PHP code in a request's `User-Agent` or `Referer` to poison the web server's access log, and in a
  session value to poison `/var/lib/php/sessions/sess_<id>` or `/tmp/sess_<id>`
  ([`agent_prompt.go:1612-1613`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L1612-L1613)).
- Command output redirected to a readable web path, for example `/var/www/html/x.txt`, and a phar
  archive written through an upload ([`agent_prompt.go:1608-1610`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L1608-L1610)).
- The skill pages the agent can load describe writing `~/.ssh/authorized_keys` through Redis, for
  example ([`SKILL.md:39-40`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/skills/data/network-services-pentesting/pentesting-redis/SKILL.md#L39-L40));
  a search of the skill pages found `crontab` or `authorized_keys` in some of them.

No step removes what it wrote: a search of `agent_prompt.go` for `cleanup`, `clean up` and
`remove the uploaded` found none.

### Persistence

On a target: none found. A search of `agent_prompt.go` for `crontab`, `authorized_keys`,
`reverse shell`, `nc -e`, `bash -i` and `persistence` found only "persistence" in the sense of
trying again ([`agent_prompt.go:266-267`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L266-L267)); the skill
pages above are the one source of such techniques.

On the operator's host, `xalgorix --start` writes `/etc/systemd/system/xalgorix.service`, falling
back to `sudo tee`, then runs `systemctl daemon-reload`, `enable` and `start`
([`main.go:545-599`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L545-L599)). The unit runs as `root` with
`WorkingDirectory` the home, `EnvironmentFile=<home>/.xalgorix.env`, `ExecStart=<binary> --web`,
`Restart=always` and `OOMScoreAdjust=-500`
([`main.go:605-625`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L605-L625)). Without systemd it starts the dashboard
in the background with its output in `/tmp/xalgorix.log`
([`main.go:668-688`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L668-L688)); `xalgorix --stop` and `xalgorix --restart` use
`sudo systemctl` ([`main.go:705-721`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L705-L721)).

### Services, named pipes and processes

On a target: none; Xalgorix starts nothing there. On the operator's host the dashboard listens on
port 9137 ([`main.go:31`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/cmd/xalgorix/main.go#L31)), on `127.0.0.1` by default, which the
operator can change ([`config.go:698`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L698)); the image binds `0.0.0.0`
and runs privileged in Compose ([`docker-compose.yml:27`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/docker-compose.yml#L27)). The
self-hosted callback listener is off by default; when the operator turns it on, it listens on
every address ([`server.go:10-15`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/oob/server.go#L10-L15)).
Commands run as children of `xalgorix` with `HOME` set to the scan folder; the browser is a
headless Chromium started with arguments that include these, which Xalgorix sets
([`browser.go:501-509`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L501-L509)):

```text
--no-sandbox
--disable-dev-shm-usage
--disable-gpu
--disable-web-security
--allow-running-insecure-content
--window-size=1920,1080
```

None found for named pipes: a search for `mkfifo` and `Mkfifo` in the Go source found none.

### Network defaults

- `http_request` and `send_raw` send the `User-Agent`
  `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36`
  ([`httpclient.go:70`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/httpclient/httpclient.go#L70),
  [`sendraw.go:15-17`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/httpclient/sendraw.go#L15-L17)); the browser sends
  `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36`
  ([`browser.go:863-864`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/browser/browser.go#L863-L864)). Commands the model
  writes send their own tools' defaults.
- No identifying header by default. Headers the operator sets (for example
  `X-Bug-Bounty: <user>`) go on the agent's requests and are added to every `httpx`,
  `nuclei`, `curl` and `wget` command ([`scanheaders.go:1-10`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/scanheaders/scanheaders.go#L1-L10),
  [`scanheaders.go:31-52`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/scanheaders.go#L31-L52)).
- Requests are paced to 10 per second by default, which the operator can change
  ([`config.go:662`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L662)), and a bare `curl` gets a 10-second
  connect timeout and a 180-second limit
  ([`terminal.go:283-289`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/tools/terminal/terminal.go#L283-L289)). The prompt's
  scanner lines carry rate and thread flags filled from these settings
  ([`agent_prompt.go:186-192`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L186-L192)).
- The prompt's reflection test sends the marker `XALG0R1XTEST` in a query string
  ([`agent_prompt.go:1238`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L1238)).
- Out-of-band callbacks use a public interactsh server by default, unless the operator turns
  callbacks off or names another server
  ([`interactsh.go:45-64`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/oob/interactsh.go#L45-L64),
  [`config.go:643-645`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/config/config.go#L643-L645)); a target that calls back makes
  DNS or HTTP requests to that server's domains. The client library is
  `github.com/projectdiscovery/interactsh` v1.3.1 ([`go.mod:13`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/go.mod#L13)), whose server
  list was not read. A calibration request to the callback service carries
  `X-Xalgorix-Origin-Calibration` and `User-Agent: xalgorix-origin-calibration/1`
  ([`server.go:244-250`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/oob/server.go#L244-L250)); it goes from the operator's host
  to the callback service, not to a target.
- The recon-only guard refuses commands naming listed scanners and payloads when the scan is set
  to passive ([`agent_guard.go:290-297`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_guard.go#L290-L297)).

### What the operating system records

- Requests to a web target, the upload names and the poisoning payloads appear in the target's
  [web server access logs](offensive-frameworks.md#web-server-access-logs), with the User-Agents
  and marker above.
- Callback lookups appear as [DNS queries](offensive-frameworks.md#dns-queries) from the target to
  the callback domains.
- Uploaded files on a target appear in [file creation](offensive-frameworks.md#file-creation)
  records; an `authorized_keys` or cron change in the
  [persistence locations](offensive-frameworks.md#persistence-locations).
- On the operator's host, the unit in [service install](offensive-frameworks.md#service-install)
  and [persistence locations](offensive-frameworks.md#persistence-locations), the commands in
  [process creation](offensive-frameworks.md#process-creation), and the `/tmp` files under
  [temp directories](offensive-frameworks.md#temp-directories).
- Scanners the prompt names, with flags the model completes:
  [nmap](offensive-frameworks.md#nmap), [ffuf](offensive-frameworks.md#ffuf),
  [nuclei](offensive-frameworks.md#nuclei-and-interactsh) ([`agent_prompt.go:186-192`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L186-L192)),
  [sqlmap](offensive-frameworks.md#sqlmap) ([`agent_prompt.go:176`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L176)),
  [gobuster](offensive-frameworks.md#gobuster), [nikto](offensive-frameworks.md#nikto)
  ([`agent_prompt.go:815`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L815)) and
  [wpscan](offensive-frameworks.md#wpscan) ([`agent_prompt.go:873`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent_prompt.go#L873)).

What points to Xalgorix on a target is the pair of fixed User-Agents, the `XALG0R1XTEST` marker and
the shell file names, all of which a person can also send. The records that tie a target's logs to
Xalgorix are on the operator's side: the events' commands and times.

## Confidence

- High: the home and data folder paths, the scan folder name, the record shapes of `events.jsonl`,
  `scan.json`, `token-usage.jsonl` and the checkpoints, and the deletion paths, each read from its
  writer.
- Medium: the pairing of `tool_call` and `tool_result` by order, which no id supports; it rests on
  each agent waiting for one tool before the next
  ([`agent.go:2619-2626`](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/internal/agent/agent.go#L2619-L2626)), and delegated agents having
  their own ids.
- Medium: that `message` events are the model's text except those opening with an engine emoji;
  the engine writes many kinds of `message` in `agent.go` alone and the parser cannot tell all
  apart.
- Not determined: which release tag, if any, points at this commit; the subfolder layout the
  browser library gives a downloaded Chromium (`github.com/go-rod/rod`, not read); the interactsh
  library's default server list; whether `m` keeps a `provider/` prefix; the first build that
  writes `events.jsonl` and the first that imports `~/xalgorix-data/`.
- Not determined: what the Helm chart's other resources write, since `deploy/` was not read beyond
  the [README's description](https://github.com/xalgorix/xalgorix/blob/69b2b01df835e4debc9559499ff58d18158924dd/README.md#L299-L303).
