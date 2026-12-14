# AdaptixC2

AdaptixC2 is an open-source C2 (command and control) framework, licensed under the GNU General
Public License version 3 ([LICENSE:1-2](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/LICENSE#L1-L2)). An operator runs a Go teamserver (the
server that holds every session and relays the operators' commands), connects to it with a Qt
desktop client, and builds implants (the programs left running on a compromised host) through
plug-ins the project calls extenders: Beacon, a Windows-only C++ implant with HTTP, SMB, TCP and DNS
transports, and Gopher, a Go implant for Windows, Linux and macOS with a TCP transport. Many
post-exploitation and lateral-movement commands come from a separate add-on, Extension-Kit, as
BOFs (Beacon Object Files: small compiled object files that the implant loads and runs inside its
own process). AdaptixC2 has no AI or MCP (Model Context Protocol, the interface AI agents use to
call tools) surface.

## Source and evidence

No real install. Every claim rests on source code at a named commit; nothing was built or run.

- [Adaptix-Framework/AdaptixC2](https://github.com/Adaptix-Framework/AdaptixC2) at
  [`e99535c`](https://github.com/Adaptix-Framework/AdaptixC2/commit/e99535c9ef4642190f7ea125c2983d1611f1a3f3),
  the head of the default branch on 2026-09-25. The repository has no release tags, so no tagged
  build is compared.
- [Adaptix-Framework/Extension-Kit](https://github.com/Adaptix-Framework/Extension-Kit) at
  [`31283a7`](https://github.com/Adaptix-Framework/Extension-Kit/commit/31283a722d0254df0e0db9d8c30d1bffba365466),
  the head of its default branch, also GPL version 3. The teamserver pins no version of it: the
  sample profile only names it, commented out
  ([profile.yaml:20-21](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/profile.yaml#L20-L21)).
- Qt's [QDir class reference, `homePath()`](https://doc.qt.io/qt-6/qdir.html#homePath) (fetched
  2026-12-13) for where the client's home folder resolves. The Qt version the client is built with
  was not determined.

Neither repository holds an agent instruction file (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`,
`.claude/`, `.mcp.json` or Copilot instructions).

## Operator host

### Server and client state

#### Teamserver, in its working folder

The teamserver keeps nothing under a home. At start it takes the folder it was started from
(`os.Getwd()`) and creates `data/` and its subfolders there
([repo.go:20-75](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/utils/logs/repo.go#L20-L75)). A native build places the
`adaptixserver` binary, `profile.yaml`, `ssl_gen.sh` and `404page.html` in `dist/`
([Makefile:68-72](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/Makefile#L68-L72)); the operator starts it with
`adaptixserver -profile <profile.yaml> [-debug]`
([main.go:17-27](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/main.go#L17-L27)).

| Path, relative to the working folder | What it holds | Source |
| --- | --- | --- |
| `data/adaptixserver.db` | SQLite database of every agent, task, console line, download, screenshot, credential, target, pivot and the chat, opened in WAL mode (write-ahead logging), so `adaptixserver.db-wal` and `-shm` files sit beside it while the server runs | [repo.go:26](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/utils/logs/repo.go#L26), [database.go:27](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/database/database.go#L27) |
| `data/download/<md5>_<file name>` | files downloaded from implants; the MD5 is of the download's start time in Unix seconds, so two downloads in one second share a prefix | [ts_downloads.go:58-71](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_downloads.go#L58-L71) |
| `data/screenshot/<md5>.<format>` | screenshots; the MD5 is of the server's local-time string `15:04:05 02.01.2006` followed by the image bytes | [ts_screenshots.go:84-97](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_screenshots.go#L84-L97) |
| `data/listener/<listener name>/listener.crt`, `listener.key` | the TLS pair of an HTTPS Beacon listener: a generated pair is written with mode 0644 (readable by every local user), a pair the operator supplied with mode 0600 | [pl_transport.go:187-215](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/pl_transport.go#L187-L215), [pl_transport.go:492-504](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/pl_transport.go#L492-L504) |
| `data/tmp_upload/` | uploads in progress; deleted and recreated at every start, so nothing survives a restart | [repo.go:57-64](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/utils/logs/repo.go#L57-L64) |
| `profile.yaml`, `server.rsa.crt`, `server.rsa.key` | the profile (passed with `-profile`) and the teamserver's TLS pair, which the sample profile names by relative path; `ssl_gen.sh` makes the pair | [profile.yaml:1-23](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/profile.yaml#L1-L23), [ssl_gen.sh:6](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/ssl_gen.sh#L6) |

The database tables, from `DatabaseInit()`
([database.go:80-233](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/database/database.go#L80-L233)). Every time column is
whole Unix seconds (for example [mgr_task.go:62](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/mgr_task.go#L62),
[ts_chat.go:14](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_chat.go#L14)), so the server's time zone does not
change them.

| Table | What a row is | Columns an investigator reads first |
| --- | --- | --- |
| `Tasks` | one command sent to an implant, with its result | `TaskId`, `AgentId`, `Client` (the operator's login name), `User` and `Computer` (the target's user and host, with an impersonated user appended in brackets), `StartDate`, `FinishDate`, `CommandLine`, `Message`, `ClearText` (full output), `Completed` |
| `Consoles` | one console packet as the operators saw it, in insert order (`Id`) | `AgentId`, `Packet` (JSON: `type` 105 is output, 106 a task start, 107 a task update; start packets carry `a_client` and `a_cmdline`) |
| `Agents` | one implant session | `Id`, `Name` (implant type), `Listener`, `ExternalIP`, `InternalIP`, `Computer`, `Domain`, `Username`, `Process`, `Pid`, `Elevated`, `CreateTime`, `LastTick` (last check-in), `SessionKey` |
| `Downloads`, `Screenshots` | one collected file or image | `RemotePath` (the path on the target), `LocalPath` (the absolute path on the server, which shows the folder the server ran from), `Date` |
| `Credentials`, `Targets`, `Pivots`, `Listeners`, `ExtenderData` | stored credentials, known hosts, implant-to-implant links, listener settings, plug-in data | `Username`, `Password`, `Realm`, `Host`; `Address`, `Computer`; `ParentAgentId`, `ChildAgentId`; `ListenerConfig` |
| `Chat` | one message in the operators' chat | `Username`, `Message`, `Date` |

The `Client` value is the login name of the operator who sent the command
([tc_agents.go:115](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/connector/tc_agents.go#L115)); a command issued by a
server-side AxScript (the framework's JavaScript-based scripting) is recorded with the client name
`server` ([manager.go:559](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/axscript/manager.go#L559)). Packet types are
defined in [ts_syncpacket.go:70-74](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_syncpacket.go#L70-L74), and
task start and update packets are stored for every task type except browser tasks
([mgr_task.go:74-104](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/mgr_task.go#L74-L104)).

What a delete leaves: removing an agent deletes its `Agents` row and, only if that succeeds, its
`Tasks` and `Consoles` rows ([ts_agent.go:808-814](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_agent.go#L808-L814));
its downloads, screenshots, credentials and targets, and their files, remain. Clearing a console
deletes only `Consoles` rows ([ts_agent.go:731-737](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_agent.go#L731-L737)).
Deleting a download or a screenshot removes the file and its row
([ts_downloads.go:337-342](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_downloads.go#L337-L342),
[ts_screenshots.go:149-151](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/server/ts_screenshots.go#L149-L151)). No vacuum
call was found, so deleted SQLite rows may remain in free pages of the file.

#### Docker deployment

The Compose file names the project `AdaptixC2`
([docker-compose.yml:1](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/docker-compose.yml#L1)). Its runtime service, `adaptix-server-runtime`,
runs on the host network and bind-mounts `./AdaptixServer/server-dist/data` at `/app/data` and the
profile read-only at `/app/profile.yaml`
([docker-compose.yml:54-67](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/docker-compose.yml#L54-L67)); the image's working folder is `/app`
([Dockerfile:183](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/Dockerfile#L183)). So the database and the collected files survive on the
host under `AdaptixServer/server-dist/data/` in the folder the repository was cloned to. The
teamserver TLS pair the container generates at first start, `/app/server.rsa.crt` and `.key`, is
outside the mount and is lost when the container is recreated
([Dockerfile:195-198](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/Dockerfile#L195-L198)). A top-level volume `adaptix-data` is declared but
no service mounts it ([docker-compose.yml:77-79](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/docker-compose.yml#L77-L79)).

#### Client, under the home

The Qt client writes under the operator's home through `QDir::homePath()`, with no per-platform
branch, so the same names apply on Linux, macOS and Windows.

- `~/.adaptix/storage-v1.db`, a SQLite file
  ([Storage.cpp:10-27](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/Storage.cpp#L10-L27)) with the tables
  `Projects`, `Extensions`, `Settings`, `ListenerProfiles` and `AgentProfiles`
  ([Storage.cpp:43-94](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/Storage.cpp#L43-L94)). Each `Projects` row
  is a saved connection, a JSON object with `host`, `port`, `endpoint`, `username`, `password`,
  `projectDir`, `subscriptions` and `consoleMultiuser`
  ([Storage.cpp:192-211](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/Storage.cpp#L192-L211)): it names the
  teamserver the operator used. `ListenerProfiles` and `AgentProfiles` hold saved listener and
  implant build settings per project.
- `~/.adaptix/themes/app/<theme>.json` and `~/.adaptix/themes/console/`, user themes
  ([MainAdaptix.cpp:221](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/MainAdaptix.cpp#L221),
  [ConsoleTheme.cpp:144](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/ConsoleTheme.cpp#L144)).
- `~/AdaptixProjects/<project>/`, created as the default project folder when the connection's
  project folder is empty ([AuthProfile.cpp:24-36](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/AuthProfile.cpp#L24-L36)).
  The client offers it as the starting folder for saving build files, configurations and
  `.adaptixProfile` exports ([DialogAgent.cpp:370](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/UI/Dialogs/DialogAgent.cpp#L370),
  [DialogConnect.cpp:584-591](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/UI/Dialogs/DialogConnect.cpp#L584-L591)), so
  built implants the operator saved are often found here.

The client keeps no console transcript of its own: the console is replayed from the teamserver,
and the session's access and refresh tokens are held only in memory
([AuthProfile.cpp:48-59](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/AuthProfile.cpp#L48-L59)).

### AI and MCP surfaces

None found. `git grep` for `mcp`, `openai`, `anthropic`, `llm` and `langchain` over the source,
script, configuration and documentation files of both repositories finds no match.

### Credentials and secrets

- `profile.yaml` holds the shared teamserver password and an `operators` map of user names to
  passwords in plain text; the sample values are `pass`, `pass1` and `pass2`, with
  `only_password: true`, which checks only the shared password
  ([profile.yaml:5-11](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/profile.yaml#L5-L11),
  [tc_client.go:48-60](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/connector/tc_client.go#L48-L60)). The server hashes
  them in memory only ([connector.go:260-264](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/connector/connector.go#L260-L264)).
- The client's `~/.adaptix/storage-v1.db`, table `Projects`, holds the operator's teamserver
  password in plain text beside the user name, host and port.
- Private keys: the teamserver's `server.rsa.key` and each `data/listener/<name>/listener.key`.
  The session-token signing keys are random per start and never written
  ([jwt.go:26-31](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/utils/token/jwt.go#L26-L31)).
- In `adaptixserver.db`: `Credentials.Password` (credentials collected from targets, in plain
  text), `Agents.SessionKey`, `Listeners.ListenerConfig` (which holds each listener's encryption
  key) and `ExtenderData.Value`.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working folder | the folder the teamserver is started from | the whole `data/` tree and the relative paths in the profile (`cert`, `key`, `extenders`, `axscripts`) | none: there is no default path | [repo.go:22-31](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/utils/logs/repo.go#L22-L31) |
| Command-line flag | `-profile <path>` | the profile file only | `profile.yaml` | [main.go:18](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/main.go#L18) |
| Compose bind mount | `./AdaptixServer/server-dist/data:/app/data` | the container's `data/` to the clone's folder on the host | the container's `/app/data` | [docker-compose.yml:62-64](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/docker-compose.yml#L62-L64) |
| Environment variable | `HOME` (Linux, macOS); on Windows the user's profile folder, then `USERPROFILE`, `HOMEDRIVE` with `HOMEPATH`, `HOME` | the client's `.adaptix/` and `AdaptixProjects/` | `~/.adaptix`, `~/AdaptixProjects` | [Storage.cpp:10-12](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/Client/Storage.cpp#L10-L12); Qt's [QDir class reference, `homePath()`](https://doc.qt.io/qt-6/qdir.html#homePath) (fetched 2026-12-13) |
| Per-project setting | the project folder typed in the connect dialog, saved as `projectDir` in `Projects` | one project's folder | `~/AdaptixProjects/<project>` | [DialogConnect.cpp:14-17](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixClient/Source/UI/Dialogs/DialogConnect.cpp#L14-L17) |

The teamserver reads no environment variable: `git grep` for `Getenv`, `LookupEnv` and
`UserHomeDir` under `AdaptixServer` finds none. The Compose variable `TZ` (`UTC` by default) sets
only the container's time zone ([docker-compose.yml:65-66](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/docker-compose.yml#L65-L66)).

### Logs and temp files

- The teamserver writes no log file: it prints to standard output with a local-time
  `dd/mm hh:mm:ss` stamp ([logs.go:21-26](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/core/utils/logs/logs.go#L21-L26)). Its
  output survives only where the operator redirected it or a service manager kept it.
- Implant builds run in a temporary folder `ax-<random>` in the operating system's temp directory
  ([pl_main.go:576](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L576) for Beacon,
  [pl_main.go:392](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_agent/pl_main.go#L392) for Gopher). A
  successful build removes it ([pl_main.go:726](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L726),
  [pl_main.go:462](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_agent/pl_main.go#L462)); some failed Beacon
  builds return without removing it, such as an unknown protocol or a bad side-loading DLL
  ([pl_main.go:591-595](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L591-L595),
  [pl_main.go:678-686](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L678-L686)), and an
  interrupted build leaves it too.
- `data/tmp_upload/` is cleared at every start (above).

## Victim host

### Files written

| Origin | Default file | Operator control | Source |
| --- | --- | --- | --- |
| Beacon build (Windows only, compiled with MinGW) | the build hands back `agent.x64` or `agent.x86` with `.exe`, `.dll` or `.bin` (shellcode); the service format is `svc_agent.x64.exe`. The name on a victim is whatever the operator delivered it as | the Format and Arch fields | [pl_main.go:599-609](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L599-L609), [pl_main.go:642-693](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L642-L693), [ax_config.axs:308-310](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L308-L310) |
| Gopher build | `agent.exe` on Windows (a GUI-subsystem build, so no console window); `agent.bin` on Linux and macOS, though the file is an ELF or Mach-O program | the OS and Arch fields | [pl_main.go:406-416](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_agent/pl_main.go#L406-L416) |
| `jump psexec` (Extension-Kit) | the payload copied to `\\<target>\ADMIN$\<8 random letters>.exe`; the BOF's own fallback name, used only for an empty value, is `service.exe`. The service it creates points at `C:\Windows\<name>`. The BOF's cleanup code is commented out, so the file stays | `-b`, `-s`, `-p` | [lateral.axs:6-23](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/lateral.axs#L6-L23), [psexec.c:33-43](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/psexec/psexec.c#L33-L43), [psexec.c:80-84](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/psexec/psexec.c#L80-L84), [psexec.c:117-137](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/psexec/psexec.c#L117-L137) |
| `jump scshell` (Extension-Kit) | the payload copied to `\\<target>\ADMIN$\<8 random letters>.exe`, which stays after a successful run | `-b`, `-s` | [lateral.axs:51-56](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/lateral.axs#L51-L56), [scshell.c:70-93](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/scshell/scshell.c#L70-L93) |
| `nanodump` (Extension-Kit, a dump of LSASS, the Windows process that holds logon secrets) | no file by default: the dump is sent back to the teamserver. With `-w <path>` it is written to that path; the command's help example is `C:\Windows\Temp\report.docx`. The dump has an invalid file signature unless `--valid` is given | `-w`, `--valid` | [nanodump.axs:1-3](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Creds-BOF/nanodump/nanodump.axs#L1-L3), [nanodump.axs:32-37](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Creds-BOF/nanodump/nanodump.axs#L32-L37), [nanodump.axs:67-70](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Creds-BOF/nanodump/nanodump.axs#L67-L70) |
| `cookie-monster` (Extension-Kit) | with a copy folder given, browser cookie and login databases copied to `<folder>\<database name>` | the folder argument | [cookie-monster-bof.c:665-672](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Creds-BOF/cookie-monster/cookie-monster-bof.c#L665-L672) |
| ADCS request BOF (Extension-Kit) | `debug.csr`, the certificate request, in the implant's current folder | none | [adcs_request.c:429-434](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/AD-BOF/ADCS-BOF/src/request/adcs_request.c#L429-L434) |

Neither implant's own source writes a temp file: `git grep` for `TempDir`, `CreateTemp`,
`GetTempPath`, `GetTempFileName` and `mkstemp` in the Beacon and Gopher source folders finds none.
Extension-Kit's `nanodump` PPL helper calls `GetTempPathW` and `GetTempFileNameW`
([ppl_utils.c:901-920](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Creds-BOF/nanodump/source/ppl/ppl_utils.c#L901-L920)); the file it makes
was not traced.

### Persistence

Neither implant installs persistence. `git grep -i` for `schtasks`, `crontab`, `LaunchAgent`,
`CurrentVersion\Run`, `OpenSCManager`, `CreateService` and `autorun` under
`AdaptixServer/extenders` finds no persistence code. The Beacon's Service Exe format is a program
that can run as a Windows service, compiled with the service name `AgentService` from the build
form ([ax_config.axs:333-335](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L333-L335),
[pl_main.go:611-618](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L611-L618)); the
operator installs it. The Beacon passes that name to `StartServiceCtrlDispatcherA` and
`RegisterServiceCtrlHandlerA`
([main.cpp:23](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/main.cpp#L23),
[main.cpp:58-66](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/main.cpp#L58-L66)).
For a service installed as own-process, Microsoft says the dispatch-table name "is ignored, but
cannot be NULL"
([SERVICE_TABLE_ENTRYW](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_table_entryw), 2026-12-13)
and that `RegisterServiceCtrlHandler` "does not verify that the specified name is valid"
([RegisterServiceCtrlHandlerA](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-registerservicectrlhandlera), 2026-12-13),
so the installed service need not be named `AgentService` (inference).

Extension-Kit's lateral-movement BOFs leave service entries on the target:

- `jump psexec` creates a service with `CreateServiceA`: own-process, demand start, error control
  "ignore", binary path `C:\Windows\<name>.exe`, and starts it
  ([psexec.c:68-101](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/psexec/psexec.c#L68-L101)). The service name and
  display name default to the word `random`: the script's replacement test compares a string's
  length with the text `"random"`, which by JavaScript's comparison rules is never true, so the
  word itself is passed on ([lateral.axs:10-11](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/lateral.axs#L10-L11),
  [lateral.axs:24-25](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/lateral.axs#L24-L25)); this is a reading of the code,
  not a run. The BOF's fallbacks for an empty value are `WindowsUpdateService` and
  `Windows Update Service` ([psexec.c:36-37](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/psexec/psexec.c#L36-L37)).
  The service is not deleted afterwards (the deletion code is commented out).
- `jump scshell` changes an existing service, `defragsvc` by default, to run
  `\\<target>\ADMIN$\<name>.exe`, starts it, then sets the original binary path back, leaving the
  start type at demand start ([lateral.axs:36-56](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/lateral.axs#L36-L56),
  [scshell.c:138-171](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/scshell/scshell.c#L138-L171)). The `-p` path is
  computed by the script but not passed to the BOF.
- `uacbybass regshellcmd` (a UAC bypass, which raises the implant from a standard to an
  administrator token without a prompt) writes the default value and an empty `DelegateExecute`
  value under `HKCU\Software\Classes\ms-settings\Shell\Open\command`, runs `ComputerDefaults.exe`,
  then deletes the `ms-settings` key
  ([elevate.axs:35](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Elevation-BOF/elevate.axs#L35),
  [RegistryShellCommandBOF.c:41-59](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Elevation-BOF/uac_regshellcmd/RegistryShellCommandBOF.c#L41-L59),
  [RegistryShellCommandBOF.c:97-107](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/Elevation-BOF/uac_regshellcmd/RegistryShellCommandBOF.c#L97-L107)).

### Services, named pipes and processes

- Beacon `shell <cmd>` runs `C:\Windows\System32\cmd.exe /c <cmd>`, and `powershell <cmd>` runs
  `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe -c <cmd>`
  ([ax_config.axs:257-269](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L257-L269)),
  each as a child of the Beacon's process, with a hidden window and `CREATE_NO_WINDOW`, and with
  `CreateProcessAsUserA` or `CreateProcessWithTokenW` when a stolen or made token is in use
  ([Commander.cpp:862-901](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/Commander.cpp#L862-L901)).
  No parent-process spoofing was found in the Beacon source.
- Beacon has no spawn-to (sacrificial) process setting: `execute bof` runs the object file in the
  Beacon's own memory ([ax_config.axs:134](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L134)).
- Gopher `shell` runs `C:\Windows\System32\cmd.exe /c <cmd>` on Windows and `/bin/sh -c <cmd>` on
  Linux and macOS ([pl_main.go:843-850](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_agent/pl_main.go#L843-L850)).
- Named pipes: the Beacon's SMB transport has no default pipe name. The listener field starts
  empty and accepts only letters, digits, `-`, `_` and `.`; the implant creates
  `\\.\pipe\<name>` as a two-way message pipe with unlimited instances and 1 MiB buffers
  ([smb ax_config.axs:7-8](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_smb/ax_config.axs#L7-L8),
  [smb pl_transport.go:32](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_smb/pl_transport.go#L32),
  [pl_main.go:476-477](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L476-L477),
  [ConnectorSMB.cpp:80](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorSMB.cpp#L80)).
  The `link smb` help example uses `pipe_a1b2`
  ([ax_config.axs:154](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L154)).
- The Beacon's TCP transport listens on the victim: it binds all interfaces on port 9000 by
  default and waits for a parent implant to connect
  ([tcp ax_config.axs:10-14](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_tcp/ax_config.axs#L10-L14),
  [ConnectorTCP.cpp:67-76](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorTCP.cpp#L67-L76)).
- Services: `AgentService` for the Service Exe format where the installer reused the compiled
  name, and the psexec and scshell services above.

### Network defaults

Beacon over HTTP (each value is a default in the listener's form and can be changed there):

| Item | Default | Source |
| --- | --- | --- |
| Port and TLS | 443, with the "Use SSL (HTTPS)" box unchecked, so a default listener speaks plain HTTP on 443 | [http ax_config.axs:12-15](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L12-L15), [http ax_config.axs:55-57](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L55-L57) |
| Method and URI paths | `POST`; `/api/v1/status`, `/updates/check.php`, `/content.html` | [http ax_config.axs:22-30](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L22-L30) |
| User-Agent | `Mozilla/5.0 (Windows NT 6.2; rv:20.0) Gecko/20121202 Firefox/20.0`; the listener answers only requests carrying a listed User-Agent, URI and, if set, Host | [http ax_config.axs:35](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L35), [pl_transport.go:304-345](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/pl_transport.go#L304-L345) |
| Heartbeat header | `X-Beacon-Id: <encoded value>` added to each request | [http ax_config.axs:38](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L38), [ConnectorHTTP.cpp:100-111](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorHTTP.cpp#L100-L111) |
| Reply to a valid request | `{"status": "ok", "data": "<payload>", "metrics": "sync"}`; the listener refuses a template without its payload placeholder | [http ax_config.axs:120](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L120), [pl_transport.go:153-155](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/pl_transport.go#L153-L155) |
| Reply to any other request | HTTP 404 with an HTML page titled `ERROR 404 - Nothing Found` and the heading `ERROR 404 - PAGE NOT FOUND` | [http ax_config.axs:111](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/ax_config.axs#L111), [pl_transport.go:512-516](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/pl_transport.go#L512-L516) |
| Generated TLS certificate | self-signed RSA 2048, valid 365 days, server-authentication use, no subject fields; names `localhost`, `127.0.0.1` and `::1` when bound to all interfaces, else the bind address | [pl_transport.go:440-481](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_http/pl_transport.go#L440-L481) |
| Proxy | off; when turned on, type `http` and port 3128 are offered | [ax_config.axs:413-446](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L413-L446) |
| Sleep and jitter | 4 seconds, jitter 0 | [ax_config.axs:312-317](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L312-L317) |

Beacon over DNS: the listener defaults to port 53, packet size 4096 and TTL 5, with an empty domain
field whose placeholder is `ns1.c2[.]com,ns2.backup[.]com` (defanged here; the source has the
plain domains)
([dns ax_config.axs:15-30](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_dns/ax_config.axs#L15-L30)).
Each query name has the fixed shape `<session id>.<op>.<seq>.<idx>.<data>.<domain>`, where `op` is
`hb`, `www`, `cdn` or `api`, `seq` and `idx` are eight hex digits XORed with `0x39913991`, and
each label is at most 63 characters
([DnsCodec.cpp:123-137](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/DnsCodec.cpp#L123-L137),
[DnsCodec.h:9-10](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/DnsCodec.h#L9-L10),
[ConnectorDNS.cpp:1128](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorDNS.cpp#L1128),
[ConnectorDNS.cpp:1266](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorDNS.cpp#L1266),
[ConnectorDNS.cpp:1347](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorDNS.cpp#L1347),
[ConnectorDNS.cpp:1501](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/src_beacon/beacon/ConnectorDNS.cpp#L1501)).
The implant's DNS mode defaults to direct UDP through the public resolvers of Google, Cloudflare
and Quad9, with DNS over HTTPS (DoH) to the same providers as an option, and DoH requests use the
User-Agent above ([ax_config.axs:350-362](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/ax_config.axs#L350-L362),
[pl_main.go:488-492](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_agent/pl_main.go#L488-L492)).

Beacon over TCP: the listener's "prepend data" field defaults to `\x12\xabSimple\x20word\xa`
([tcp ax_config.axs:13-14](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/beacon_listener_tcp/ax_config.axs#L13-L14)).

Gopher over TCP: the listener defaults to port 4444 and a 10-second timeout, and sends every
connecting client the banner `AdaptixC2 server` followed by a newline, and `Connection error...`
on a failed handshake
([gopher tcp ax_config.axs:13-29](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_listener_tcp/ax_config.axs#L13-L29),
[gopher pl_transport.go:234-236](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_listener_tcp/pl_transport.go#L234-L236),
[gopher pl_transport.go:566-568](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_listener_tcp/pl_transport.go#L566-L568)).
Mutual TLS is optional; its help text shows `openssl` commands with the subject `/CN=Test CA` as an
example, not a generated default
([gopher tcp ax_config.axs:110](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_listener_tcp/ax_config.axs#L110)).
Its reconnect defaults are a 10-second timeout and a count of 1,000,000,000
([gopher ax_config.axs:213-220](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/extenders/gopher_agent/ax_config.axs#L213-L220)).

Teamserver (the operators' port, not an implant channel): the sample profile listens on 4321 at
`/endpoint` over HTTPS ([profile.yaml:2-4](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/profile.yaml#L2-L4)), and answers
unknown requests with 404, the headers `Server: AdaptixC2` and `Adaptix-Version: v1.2`, and a page
whose heading is `AdaptixC2 404`
([profile.yaml:25-32](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/profile.yaml#L25-L32),
[404page.html:44](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/404page.html#L44)). The Docker image generates the teamserver
certificate with the subject `/C=US/ST=State/L=City/O=AdaptixC2/CN=localhost`
([Dockerfile:197](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/Dockerfile#L197)).

### What the operating system records

- `shell`, `powershell` and Gopher `shell` start processes:
  [Process creation](../offensive-frameworks.md#process-creation) and, for PowerShell,
  [Script execution](../offensive-frameworks.md#script-execution).
- `jump psexec` and `jump scshell` create or change a service and write a file over the `ADMIN$`
  share: [Service install](../offensive-frameworks.md#service-install),
  [File creation](../offensive-frameworks.md#file-creation) and
  [Authentication logs](../offensive-frameworks.md#authentication-logs).
- `token make`, `token steal`, `runas-user` and `invoke winrm` log on with other credentials:
  [Authentication logs](../offensive-frameworks.md#authentication-logs)
  ([lateral.axs:70-182](https://github.com/Adaptix-Framework/Extension-Kit/blob/31283a722d0254df0e0db9d8c30d1bffba365466/LateralMovement-BOF/lateral.axs#L70-L182)).
- An SMB pipe: [Named pipes](../offensive-frameworks.md#named-pipes).
- Beacon DNS traffic: [DNS queries](../offensive-frameworks.md#dns-queries).
- HTTP Beacon requests, where they pass a proxy or web server that logs:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs).
- A delivered implant that runs: [Execution records](../offensive-frameworks.md#execution-records);
  Gopher's `sh -c` on Linux and macOS: [Shells](../offensive-frameworks.md#shells).
- The UAC bypass registry key:
  [Persistence locations](../offensive-frameworks.md#persistence-locations).
- Temporary folders on a teamserver host:
  [Temp directories](../offensive-frameworks.md#temp-directories).

### When the server runs on a compromised host

A teamserver started on a compromised host leaves the `data/` tree in the folder it was started
from, with `adaptixserver.db` (and its `-wal` and `-shm` files while running), the downloaded
files and screenshots, and the listener key pairs; the profile and its TLS pair beside it; and
`ax-*` folders in the temp directory from interrupted or failed builds. Its log goes to standard
output only. A client run on that host leaves `~/.adaptix/` and `~/AdaptixProjects/`.

## Attribution

Framework attribution. Every "likely changed" judgment is an inference.

| Artifact | Where seen | How distinctive | Likely changed by operators |
| --- | --- | --- | --- |
| `data/adaptixserver.db` with its table set, `~/.adaptix/storage-v1.db`, `~/AdaptixProjects/` | operator host | names the framework | no setting changes them |
| Teamserver headers `Server: AdaptixC2`, `Adaptix-Version`, page `AdaptixC2 404`, port 4321, `/endpoint`, certificate `O=AdaptixC2` | network, teamserver | names the framework | profile values; likely by careful operators |
| Gopher TCP banner `AdaptixC2 server` | network | names the framework | a listener field |
| Beacon DNS name shape with `hb`, `www`, `cdn`, `api` labels and XORed hex counters | DNS logs | high: the shape is fixed in code | not a setting |
| `X-Beacon-Id` header, the three default URI paths, the Firefox 20 User-Agent, the JSON reply and 404 page | network, web logs | medium together, low alone | listener fields; likely |
| Self-signed listener certificate with an empty subject | network | medium | replaced only by supplying a certificate |
| File names `agent.x64.exe`, `svc_agent.x64.exe`, `agent.bin`; service `AgentService` where the installer reused it | victim host | medium when not renamed | renamed on delivery; likely |
| Services named `random` or `WindowsUpdateService`, a changed `defragsvc`, an 8-letter `.exe` in `C:\Windows` | victim host | medium | flags; sometimes |

AI-driven operation. Nothing distinguishes an AI-issued command from a person's. AdaptixC2 has no
AI or MCP surface, and its records carry only the operator's login name in `Tasks.Client` and in
start packets in `Consoles`, or `server` for a command from a server-side script. A victim host
shows nothing different. An AI agent driving the client or the teamserver's API from outside would
appear as an ordinary operator login (inference; no such integration was found).

## Confidence

- High for every operator-side path, table and column, and for the victim-side defaults listed:
  each was read in the writer code at the cited commit.
- Medium for the psexec service name `random`: it rests on reading the script's comparison under
  JavaScript rules, not on a run.
- Not determined: the numeric values of the task and message enums, defined in the `axc2` Go
  module the teamserver imports ([go.mod:6](https://github.com/Adaptix-Framework/AdaptixC2/blob/e99535c9ef4642190f7ea125c2983d1611f1a3f3/AdaptixServer/go.mod#L6)), which was not cloned.
- Not determined: default process, pipe or file names of the Extension-Kit injection, execution,
  process, post-exploitation and other elevation BOFs; their folders were listed but not read.
- Not determined: the temporary file `nanodump`'s PPL helper creates and whether it is removed
  (`Creds-BOF/nanodump/source/ppl/ppl_utils.c` was read only at the cited lines).
- Not determined: what the `.adaptixProfile` export contains (the client's export code was not
  read), and whether `ListenerProfiles` and `AgentProfiles` rows hold secrets.
- Not determined: the name Compose would give the unused `adaptix-data` volume.
