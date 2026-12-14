# NimPlant

NimPlant is an open-source C2 (command and control) framework under the MIT license
([LICENSE:1-3](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/LICENSE#L1-L3)): a Python server that the operator runs, and an implant (the
program planted on a victim to take commands) for 64-bit Windows, written in Nim with a second
implementation in Rust. The server has a text console, a management API with a web interface,
and an HTTP or HTTPS listener that the implants call back to. The project calls itself "a
light-weight stage 1 implant", meaning a first foothold used before heavier tools
([nimplant.py:46](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L46)). It has no AI or MCP (Model Context Protocol, the
interface AI agents use to call tools) surface.

## Source and evidence

No real install. Every claim on this page rests on the source of
[chvancooten/NimPlant](https://github.com/chvancooten/NimPlant) at commit
[`af61429`](https://github.com/chvancooten/NimPlant/commit/af61429e758ce22ef2c21a06650170e7e4c96ce9)
(2025-03-09, the head of the default branch), read with `git show` and `git grep` and never built
or run. The clone is shallow and holds no tags, so no release tag is compared with that commit. The
clone holds no agent instruction file (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `.claude/`,
`.mcp.json` or Copilot instructions). The packed `client-rs/dist/libsodium.a` library and the
compiled web interface under `server/web/` were not read, apart from one string in the latter.

## Operator host

### Server and client state

The server is started as `python3 nimplant.py server [name]` and builds implants with
`python3 nimplant.py compile <type> [nim|rust] [-r]`
([nimplant.py:307-339](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L307-L339)). It writes nothing under a home folder.
Its files fall under two different base folders, so a server started from a folder other than the
one holding `nimplant.py` splits its files between the two:

- Relative to the **working folder** (the folder the command is run from):
  - `server/nimplant.db`, the SQLite database
    ([db.py:5-7](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/db.py#L5-L7)).
  - `server/downloads/server-<server id>/nimplant-<implant id>/<file name>`: files taken from
    victims, and screenshots as `screenshot_<dd-mm-YYYY_HH-MM-SS>.png` in the server's local time
    ([func.py:461-467](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L461-L467),
    [func.py:489-495](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L489-L495)). A `download` with a second argument
    writes to any path the operator gives
    ([func.py:468-470](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L468-L470)).
  - `server/uploads/server-<server id>/<name>`: files the operator uploads through the web
    interface to send on to an implant
    ([server.py:107-124](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/api/server.py#L107-L124)).
  - `.xorkey`: the build's XOR key (a number used to mask the implant's settings and first key
    exchange) as decimal text, created on first use and replaced by `compile -r`
    ([nimplant.py:52-66](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L52-L66)).
  - Build output: `client/bin/NimPlant.exe`, `NimPlant-selfdelete.exe`, `NimPlant.dll` and
    `NimPlant.bin`, and for Rust `client-rs/bin/nimplant.exe`, `nimplant-selfdelete.exe`,
    `nimplant.dll` and `nimplant.bin`
    ([nimplant.py:179-192](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L179-L192),
    [nimplant.py:95-99](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L95-L99),
    [nimplant.py:292-304](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L292-L304)).
- Relative to the **script folder** (the folder of `nimplant.py`, taken from the command line):
  - `config.toml`, the settings the server reads and the builder embeds in each implant
    ([config.py:6](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/config.py#L6),
    [nimplant.py:105-108](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L105-L108)). `nimplant.py` separately refuses to
    start unless a `config.toml` also exists in the working folder
    ([nimplant.py:347-352](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L347-L352)).
  - `server/logs/server-<server name>/console.log` and
    `server/logs/server-<server name>/session-<implant number>-<implant id>.log`: plain text,
    appended, one line per message in the form `[dd/mm/YYYY HH:MM:SS] <message>`, with each
    operator command as `NimPlant <number> $ > <command>`
    ([func.py:53-70](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L53-L70),
    [func.py:97](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L97),
    [commands.py:25](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/commands.py#L25)). The server name is the optional word
    after `server`; without it, the name is the server's random 8-character id
    ([nimplant.py:363-371](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L363-L371),
    [nimplant.py (server):72-81](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/nimplant.py#L72-L81)).

The database has four tables ([db.py:21-67](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/db.py#L21-L67)):

| Table | What a row holds | Key columns |
| --- | --- | --- |
| `server` | one server session and its settings | `guid`, `name`, `dateCreated`, `xorKey`, `managementIp`, `managementPort`, `listenerType`, `listenerIp`, `listenerHost`, `listenerPort`, `registerPath`, `taskPath`, `resultPath`, `riskyMode`, `sleepTime`, `sleepJitter`, `killDate`, `userAgent`, `killed` |
| `nimplant` | one implant and the victim it runs on | `id`, `guid`, `serverGuid`, `active`, `late`, `cryptKey`, `ipAddrExt`, `ipAddrInt`, `username`, `hostname`, `osBuild`, `pid`, `pname`, `riskyMode`, `sleepTime`, `sleepJitter`, `killDate`, `firstCheckin`, `lastCheckin`, `pendingTasks`, `hostingFile`, `receivingFile`, `lastUpdate` |
| `server_history` | one console message | `id`, `serverGuid`, `result`, `resultTime` |
| `nimplant_history` | one task and its result, or one message about an implant | `id`, `nimplantGuid`, `taskGuid`, `task`, `taskFriendly`, `taskTime`, `result`, `resultTime` |

A task row is inserted when the task is queued and updated with the result when it returns
([db.py:244-300](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/db.py#L244-L300)). Every text time is the server's local time
as `%d/%m/%Y %H:%M:%S`, day first, to the second and with no zone
([func.py:34-42](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L34-L42)); the one exception is `server.dateCreated`,
filled by SQLite's `CURRENT_TIMESTAMP`
([db.py:139-147](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/db.py#L139-L147)). A server start reuses the newest `server`
row that is not killed when its settings and XOR key are unchanged, and otherwise adds a new row,
leaving the old rows in place ([server.py:42-49](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/server.py#L42-L49),
[db.py:74-106](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/db.py#L74-L106)).

The `cleanup` command deletes `server/nimplant.db`, `server/downloads`, `server/logs` and
`server/uploads` after a yes-or-no prompt, all relative to the working folder; it leaves
`.xorkey`, `config.toml` and the build output
([nimplant.py:373-410](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L373-L410)). Because the logs are written under the script
folder, a `cleanup` run from another working folder leaves the logs in place (an inference from
the two bases above).

The web interface keeps one value in the browser, the color scheme under the `localStorage` key
`mantine-color-scheme-value` ([index.html:2](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/web/index.html#L2)); everything else it
shows comes from the server.

### AI and MCP surfaces

None found. `git grep` over the whole tree for `openai`, `anthropic`, `llm`, `langchain`, `mcp`,
`telemetry`, `posthog` and `sentry` matched only parts of unrelated words (`DllMain`,
`PROCESSENTRY32`).

### Credentials and secrets

- The management API and web interface have no login: `git grep` for `auth`, `password`, `token`
  and `login` in `server/api/` and `server/util/listener.py` finds nothing. They listen on
  `127.0.0.1:31337` by default ([config.toml.example:3-7](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L3-L7)).
- `config.toml` holds the paths of the HTTPS certificate and key (`sslCertPath`, `sslKeyPath`),
  not their contents, and no password
  ([config.toml.example:9-43](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L9-L43)).
- `.xorkey` and the `server.xorKey` column hold the build's XOR key; the `nimplant.cryptKey`
  column holds each implant's 16-character session key, from which its traffic can be decrypted
  ([nimplant.py (server):212-215](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/nimplant.py#L212-L215)).
- Victim identities are in the `nimplant` table (`username`, `hostname`, `ipAddrExt`,
  `ipAddrInt`, `osBuild`, `pid`, `pname`). No operator identity is recorded anywhere.
- `TELEGRAM_CHAT_ID` and `TELEGRAM_BOT_TOKEN` are read from the server's environment and stored
  nowhere ([notify.py:22-28](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/notify.py#L22-L28)).

### Relocation

No variable or flag moves a store. The start folder and the path used to start `nimplant.py`
decide where the files land.

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working folder | bare relative paths | `server/nimplant.db`, `server/downloads/`, `server/uploads/`, `.xorkey`, `client/bin/`, `client-rs/bin/`, and the `config.toml` existence check | nothing under a home | [db.py:5-7](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/db.py#L5-L7), [nimplant.py:52-66](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L52-L66), [nimplant.py:347-352](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L347-L352) |
| Script folder | `os.path.dirname(sys.argv[0])` | `config.toml` as read by the server and the builder, `server/logs/`, and the bundled `client-rs/dist/` library path | nothing under a home | [config.py:6](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/config.py#L6), [func.py:56-61](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L56-L61), [nimplant.py:240-242](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L240-L242) |
| Command-line argument | the optional `server_name` of `nimplant.py server` | the log folder name `server/logs/server-<name>/` | the server's random id | [nimplant.py:332-334](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L332-L334), [nimplant.py (server):78-81](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/nimplant.py#L78-L81) |
| Docker bind mount | `..:/nimplant` in the example Compose file | the image's working folder `/nimplant` becomes the host folder above `docker-example/`, the repository, so every working-folder file lands there; no named volume is declared | the container's own folder | [docker-compose.yml:14-18](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/docker-example/docker-compose.yml#L14-L18), [Dockerfile:5](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/Dockerfile#L5) |
| Home folder | `~/.cargo/config.toml` | read, never written, by the Rust build to see whether Cargo's build flags are set; follows `HOME` | none (not a NimPlant store) | [nimplant.py:266-276](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L266-L276) |

The example Compose file also mounts `/etc/localtime` read-only, which sets the time zone of the
log and database times inside the container, and runs an `nginx` reverse proxy with
`./nginx.conf`, `./html` and `./certs` bind-mounted
([docker-compose.yml:25-39](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/docker-example/docker-compose.yml#L25-L39)). A plain
`docker run` of the image keeps the state in the container's own layer, as the `Dockerfile`
declares no volume ([Dockerfile:1-40](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/Dockerfile#L1-L40)).

### Logs and temp files

The logs are the per-server files under `server/logs/` described above; they repeat what the
database holds. The listener and the management API run with request logging turned off
(`log=None`), so the server writes no web access log of its own
([listener.py:373-376](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L373-L376),
[server.py:205](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/api/server.py#L205)). A request the listener rejects (wrong user
agent, unknown implant id, bad key) is written to the console log and the database with the
source address, path, user agent, a reason and every request header
([listener.py:82-100](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L82-L100)); the source address is the first
`X-Forwarded-For` entry when that header is present
([func.py:552-556](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L552-L556)).

`git grep` for `tempfile`, `mkstemp`, `mkdtemp`, `gettempdir`, `getTempDir`, `GetTempPath`,
`%TEMP%`, `/tmp/` and `/dev/shm` over the whole tree finds nothing, so neither the server nor the
implants create temp files.

When both Telegram variables are set, each new implant's user name, host name, OS build and
addresses are sent to `api.telegram.org` ([notify.py:11-40](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/notify.py#L11-L40)).
No other copy leaves the host.

## Victim host

NimPlant runs only on 64-bit Windows. The repository has no dropper, stager or installer: how
the file reaches the victim and first runs is the operator's choice.

### Files written

- The implant file itself, under whatever name the operator gives it. The builder's names are
  `NimPlant.exe`, `NimPlant-selfdelete.exe`, `NimPlant.dll` and `NimPlant.bin` (Nim), or
  `nimplant.exe`, `nimplant-selfdelete.exe`, `nimplant.dll` and `nimplant.bin` (Rust). The
  executables are GUI programs with no console window, except a debug build of the Nim implant
  ([nimplant.py:166-192](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L166-L192),
  [nimplant.py:171-174](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L171-L174),
  [main.rs:1-2](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client-rs/src/main.rs#L1-L2)). The DLL's entry point is the export
  `Update` ([NimPlant.nim:189-197](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/NimPlant.nim#L189-L197),
  [lib.rs:10-15](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client-rs/src/lib.rs#L10-L15)), and the README suggests starting it with
  `rundll32 .\NimPlant.dll,Update` ([README.md:93](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/README.md#L93)). The `.bin` file is
  shellcode (position-independent machine code) made from the DLL with sRDI, a public
  converter ([nimplant.py:94-99](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L94-L99)).
- Self-deleting builds (`-selfdelete`): at start the implant renames its own file's main data
  stream to an alternate data stream (a named side stream of an NTFS file) called `:msrpcsv`
  (Nim) or `:nimpln` (Rust), then marks the file for deletion, so the file leaves its folder
  while the process keeps running
  ([selfDelete.nim:17-27](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/selfDelete.nim#L17-L27),
  [selfDelete.nim:37-86](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/selfDelete.nim#L37-L86),
  [NimPlant.nim:200-203](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/NimPlant.nim#L200-L203),
  [self_delete.rs:19-20](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client-rs/src/app/self_delete.rs#L19-L20)).
- `upload` writes a file the operator sends to the operator's path, or else into the implant's
  current folder; `wget` saves a URL's last path segment into the current folder, or to the
  operator's path ([upload.nim:17-24](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/upload.nim#L17-L24),
  [wget.nim:13-18](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/wget.nim#L13-L18)).
- `screenshot` keeps the image in memory and writes nothing to disk
  ([screenshot.nim:49-50](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/screenshot.nim#L49-L50)).
- No temp file is created (see Logs and temp files).

### Persistence

None by default. The source has no persistence, service, scheduled task or startup feature. The
one registry write is the operator's `reg add`, which sets a string value under any key the
operator names; its error message gives the `Run` key as its example path
([reg.nim:40-60](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/reg.nim#L40-L60),
[reg.nim:46](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/reg.nim#L46)). Anything that keeps an implant across a restart
was set up by the operator with `reg`, `run` or `shell`.

### Services, named pipes and processes

The implant installs no service and opens no named pipe. Most commands run inside the implant's
own process, which is the dropped executable or whatever process loaded the DLL or shellcode.
The exceptions and in-process actions an investigator may see:

| Command | What it does on the victim | Source |
| --- | --- | --- |
| `shell <command>` | starts `cmd /c <command>` with no window and captures its output | [shell.nim:10-12](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/risky/shell.nim#L10-L12) |
| `run <program> <args>` | starts the program, found on `PATH`, with no window | [run.nim:17](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/run.nim#L17) |
| `powershell` | loads `System.Management.Automation` into the implant's own process and runs the script there, with no `powershell.exe` child | [powershell.nim:39-54](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/risky/powershell.nim#L39-L54) |
| `execute-assembly` | loads the .NET runtime into the implant's own process and runs the .NET program there | [executeAssembly.nim:40-54](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/risky/executeAssembly.nim#L40-L54) |
| `powershell` and `execute-assembly` | by default first patch `AmsiScanBuffer` in `amsi.dll` and `EtwEventWrite` in `ntdll.dll` in memory, which blinds the antimalware scan interface (AMSI) and event tracing (ETW) in that process | [func.py:174-186](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L174-L186), [func.py:368-380](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/func.py#L368-L380), [patches.nim:16-20](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/patches.nim#L16-L20), [patches.nim:47-51](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/patches.nim#L47-L51) |
| `inline-execute` | runs a Beacon object file (a small compiled module in Cobalt Strike's format) in the implant's own process, in memory allocated readable, writable and executable | [inlineExecute.nim:162](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/risky/inlineExecute.nim#L162) |
| Object files that ask for a sacrificial process (Nim only) | starts `C:\Windows\System32\rundll32.exe`, or `C:\Windows\SysWOW64\rundll32.exe` for 32-bit, with no window and no arguments; the Rust implant leaves this unimplemented | [beaconFunctions.nim:259-282](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/risky/beaconFunctions.nim#L259-L282), [beacon_api.rs:643-646](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client-rs/src/app/coff_loader/beacon_api.rs#L643-L646) |
| `shinject <pid> <file>` | opens another process, allocates writable memory in it, writes shellcode, makes it executable and starts a thread there, through system calls made directly rather than through the usual Windows libraries | [shinject.nim:33-62](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/risky/shinject.nim#L33-L62), [shinject.nim:84-128](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/risky/shinject.nim#L84-L128) |
| `getAv`, `getLocalAdm` | WMI (Windows Management Instrumentation) queries for `AntiVirusProduct` in `root\securitycenter2` and `Win32_GroupUser` in `root\cimv2`, read only | [getAv.nim:6-7](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/getAv.nim#L6-L7), [getLocalAdm.nim:6-7](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/getLocalAdm.nim#L6-L7) |
| Sleep mask (`sleepMask = true`, Nim executables only, off by default) | encrypts the implant's memory image while it sleeps, using `NtContinue` and `SystemFunction032`; the Rust builder refuses it | [config.toml.example:30-32](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L30-L32), [ekko.nim:67-68](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/ekko.nim#L67-L68), [nimplant.py:278-283](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L278-L283) |

The commands marked risky (`shell`, `powershell`, `execute-assembly`, `inline-execute`,
`shinject`) are built in only when `riskyMode` is true, which is the example setting
([config.toml.example:28-29](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L28-L29),
[nimplant.py:199-202](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/nimplant.py#L199-L202)).

At registration the implant sends the victim's internal address, user name, host name, Windows
version, process id and process name ([NimPlant.nim:116](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/NimPlant.nim#L116),
[webClient.nim:98-113](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/webClient.nim#L98-L113)).

### Network defaults

The defaults come from `config.toml.example`, which the builder embeds, XOR-masked, in each
implant ([functions.nim:17-21](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/functions.nim#L17-L21)); each is a setting in
`config.toml` unless the table says it is fixed in code.

| Value | Default | Set by | Source |
| --- | --- | --- | --- |
| Listener | HTTP on `0.0.0.0` port 80; HTTPS uses the operator's certificate (none is shipped); `hostname`, when set, replaces address and port in the implant's URL | `[listener]` | [config.toml.example:9-21](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L9-L21), [listener.py:373-393](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L373-L393) |
| Registration | `/register`: a `GET` with no body, answered with JSON `{"id": ..., "k": ...}` (an implant id and a masked key), then a `POST` | `registerPath` | [config.toml.example:23](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L23), [webClient.nim:85-119](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/webClient.nim#L85-L119), [listener.py:105-157](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L105-L157) |
| Task | `/task`: a `GET` answered with `{"t": ...}` or, when idle, `{"status":"OK"}` | `taskPath` | [config.toml.example:24](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L24), [listener.py:162-187](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L162-L187) |
| Result | `/result`: a `POST` | `resultPath` | [config.toml.example:25](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L25), [listener.py:330-347](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L330-L347) |
| File transfer | `GET <task path>/<32 hex digits>` sends a file to the victim; `POST <task path>/u` takes one from it | follows `taskPath` | [listener.py:197-207](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L197-L207), [listener.py:273-285](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L273-L285), [upload.nim:35](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/upload.nim#L35), [download.nim:29](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/download.nim#L29) |
| User agent | `NimPlant C2 Client`; the listener answers any other with 404 and `{"status":"Not found"}` | `userAgent` | [config.toml.example:40-43](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L40-L43), [listener.py:108](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L108), [listener.py:158-160](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L158-L160) |
| Request headers | `X-Identifier: <implant id>` once registered, `Content-Type: application/json` on a `POST`, and `X-Unique-ID: <task id>` on file transfers | fixed in code | [webClient.nim:43-71](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/webClient.nim#L43-L71), [upload.nim:40-43](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/upload.nim#L40-L43), [http.rs:9-17](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client-rs/src/app/http.rs#L9-L17) |
| `POST` body | `{"data":"<base64>"}`: a 16-character random prefix followed by AES-CTR ciphertext; a file sent with `download` is the raw ciphertext instead | fixed in code | [webClient.nim:73](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/webClient.nim#L73), [crypto.py:29-38](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/crypto.py#L29-L38), [download.nim:33-48](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/download.nim#L33-L48) |
| Server header | every reply carries `Server: NimPlant C2 Server`, stored as a zlib-compressed hex string | fixed in code | [listener.py:44](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L44), [listener.py:53](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L53), [listener.py:367-370](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/server/util/listener.py#L367-L370) |
| Certificate check | the implant accepts any HTTPS certificate | fixed in code | [webClient.nim:57](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/webClient.nim#L57) |
| Timing | sleep 10 seconds, jitter 0 percent, kill date `2050-12-31`; after failed calls it waits 3 to the power of the attempt times longer, and gives up (first registration) or registers again (later) on the sixth failure (`currentAttempt > maxAttempts`, with `maxAttempts` 5) | `sleepTime`, `sleepJitter`, `killDate`, the `sleep` command | [config.toml.example:33-39](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/config.toml.example#L33-L39), [NimPlant.nim:48-101](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/NimPlant.nim#L48-L101), [NimPlant.nim:176-187](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/NimPlant.nim#L176-L187) |
| `curl`, `wget` | send only the configured user agent | follows `userAgent` | [curl.nim:13-15](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/curl.nim#L13-L15), [wget.nim:23-25](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/commands/wget.nim#L23-L25) |

So a default implant calling a server at `192.0.2.10` would request
`http://192.0.2.10/register` and then poll `http://192.0.2.10/task` every 10 seconds with the
user agent `NimPlant C2 Client`. The example reverse proxy forwards only paths under `/api/v1/`
to the listener and serves a placeholder page for the rest
([nginx.conf:19-32](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/docker-example/nginx.conf#L19-L32)).

### What the operating system records

- Running the dropped executable or DLL, and the self-delete's stream rename:
  [Execution records](../offensive-frameworks.md#execution-records) and
  [File creation](../offensive-frameworks.md#file-creation).
- `shell`, `run` and the `rundll32.exe` sacrificial process:
  [Process creation](../offensive-frameworks.md#process-creation).
- `powershell` run in the implant's own process:
  [Script execution](../offensive-frameworks.md#script-execution), keeping in mind that the
  default AMSI and ETW patches act inside that process.
- A `reg add` under a startup key, or anything the operator sets up by hand:
  [Persistence locations](../offensive-frameworks.md#persistence-locations),
  [Scheduled tasks](../offensive-frameworks.md#scheduled-tasks) and
  [Service install](../offensive-frameworks.md#service-install).
- The callbacks, where they pass a proxy or web server that logs them:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs) and, for a
  `hostname` setting, [DNS queries](../offensive-frameworks.md#dns-queries).
- Temp folders are untouched: [Temp directories](../offensive-frameworks.md#temp-directories)
  applies only to files the operator placed there.

### When the server runs on a compromised host

Then the host holds, under the folder the server was started from and the folder of
`nimplant.py`: `server/nimplant.db` with every victim, task, result and session key;
`server/downloads/` with files and screenshots taken from victims; `server/uploads/`;
`server/logs/server-<name>/` with the operator's commands; `.xorkey`; `config.toml`; and any
implants built in `client/bin/` or `client-rs/bin/`. The management interface listens on
`127.0.0.1:31337` with no login, and the listener on port 80 or 443. With the example Docker
setup the same files sit in the repository folder on the host. No temp file is left. See
[Shells](../offensive-frameworks.md#shells) for the shell history that would record the
`nimplant.py` command lines.

## Attribution

Framework attribution rests on fixed values more than on settings. Judgments of how often
operators change a value are inferences.

| Artifact | Where seen | How distinctive | Changed by operators |
| --- | --- | --- | --- |
| User agent `NimPlant C2 Client` | proxy and web logs, implant memory | high | a setting, and the example's own comment advises an uncommon one, so likely often changed (inference) |
| Paths `/register`, `/task`, `/result`, `/task/u` | proxy and web logs | medium alone, high together | settings |
| Headers `X-Identifier` and `X-Unique-ID` | proxy logs, packet captures | high | fixed in code |
| `Server: NimPlant C2 Server` on replies, and 404 with `{"status":"Not found"}` to a request with another user agent | scanning or capturing the server | high | fixed in code |
| The `GET` then `POST` registration with `{"id","k"}` and `{"data"}` bodies | packet captures | high as a sequence | fixed in code |
| Alternate data stream `:msrpcsv` or `:nimpln` on a file that then disappears | file system auditing | high where recorded | fixed in code |
| `rundll32.exe` started with no arguments and no window by an unusual parent | process records | low alone | fixed in code |
| Strings `BeaconGetSpawnTo`, `BeaconInjectProcess`, `X-Identifier`, `NimPlant` and the Nim module names `parsetoml.nim` and `zippy.nim`, listed by the YARA rule shipped in the repository (not run here) | the implant file or memory | high | most implant strings are encoded at build time ([strenc.nim:17-24](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/util/strenc.nim#L17-L24)), so file hits vary by build (inference) |
| Operator files `server/nimplant.db`, `.xorkey`, `config.toml`, `NimPlant*.exe`, port `31337` | operator host | high | folder and settings |

The YARA rule is [nimplant_detection.yar:1-30](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/detection/nimplant_detection.yar#L1-L30). The
implant's version string `NimPlant v1.4` is a plain constant in the Nim source
([NimPlant.nim:29-31](https://github.com/chvancooten/NimPlant/blob/af61429e758ce22ef2c21a06650170e7e4c96ce9/client/NimPlant.nim#L29-L31)).

AI-driven operation: nothing distinguishes an AI from a person. NimPlant has no AI or MCP
surface, records no operator identity, and logs every console or web command the same way. Any
local process that can reach the management interface can queue commands without a login, so a
tool or agent driving it would leave the same `nimplant_history` rows and log lines as a person
(inference). A victim host shows nothing that tells the two apart.

## Confidence

- High for paths, table and column names, network values and command behavior: each was read
  from the writer code at the commit above.
- Not determined: how an implant is kept across a restart, since the source has no feature for
  it (checked `client/`, `client-rs/src/`, `server/` and `nimplant.py`).
- Not determined: whether the Rust `shinject` matches the Nim one step for step; only the Nim
  file `client/commands/risky/shinject.nim` was read in full.
- Not determined: what the released builds write differently, since the clone holds no tags.
- Not determined: the contents of `client-rs/dist/libsodium.a` and of the compiled web interface
  under `server/web/static/`, which were not read.
- Not determined: whether a file name or user agent appears in clear text in a compiled implant;
  the settings are XOR-masked at build time (`client/util/functions.nim`) and most strings are
  encoded (`client/util/strenc.nim`), and no build was made.
- Not determined: which address the listener records behind the example `nginx` proxy, which
  sets no forwarding header (`docker-example/nginx.conf`).
