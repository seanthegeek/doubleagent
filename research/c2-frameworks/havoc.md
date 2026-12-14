# Havoc

Havoc is an open-source C2 (command and control) framework: a teamserver written in Go that
operators connect to, a desktop client written in C++ with Qt, and a Windows implant called Demon
(the program that runs on a compromised host and takes the operator's tasks). Its license is the
GNU General Public License version 3
([LICENSE](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/LICENSE#L1-L2)).
It has no AI or MCP surface: no built-in AI agent, no MCP (Model Context Protocol, the interface AI
agents use to call outside tools) server, and no store of an AI's actions. Every file the
teamserver and the client keep sits under the folder each program was started from, never under a
fixed place in the home folder.

## Source and evidence

No real install. Every claim rests on source at
[`c84f775`](https://github.com/HavocFramework/Havoc/commit/c84f7755a8b1c0f737576bdd3a0e982a296012f1)
of HavocFramework/Havoc, the head of the default branch on 2025-12-18, read with `git grep` and
`git show` and never built or run. The repository has no release tags, so no tagged build is
compared. The source names itself version 0.7, "Bites The Dust"
([cmd.go:14-15](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/cmd.go#L14-L15)). The implant's source is in the same
repository (`payloads/Demon/`, `payloads/DllLdr/` and `payloads/Shellcode/`). The client's
optional Python modules come from a separate repository, HavocFramework/Modules, which the build
clones into `client/Modules/` ([makefile:34](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/makefile#L34)); that repository was not read.
The repository holds no `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.mcp.json` or other instruction
file for an AI agent.

## Operator host

### Server and client state

Neither program resolves a home, XDG or AppData folder. `QDir::homePath()` appears only as the
starting folder of file-open dialogs ([global.cc:52](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/global.cc#L52),
[Payload.cc:260](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Payload.cc#L260),
[ScriptManager.cc:164](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Widgets/ScriptManager.cc#L164)). Every path
below is relative to the working folder, and the code has no platform branches for paths, so the
layout is the same on Linux, macOS and Windows. The build puts the teamserver binary, `havoc`, at
the repository root and unpacks the compilers into `data/` there
([makefile:9-13](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/makefile#L9-L13), [Install.sh:6-21](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/Install.sh#L6-L21)), and
the teamserver reads its fake 404 page from `teamserver/pkg/handlers/404.html` by a relative path
([http.go:79-90](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L79-L90)). So the usual working folder is the
repository checkout; that is an inference from the build, not something the code requires.

#### Teamserver

The teamserver takes its working folder from `os.Getwd()`
([server.go:23](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L23),
[teamserver.go:57](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L57),
[utils.go:104-116](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/utils/utils.go#L104-L116)). Under it:

- `data/teamserver.db`, a SQLite database
  ([cmd.go:16](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/cmd.go#L16),
  [teamserver.go:210-211](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L210-L211)). Its tables are
  created only when the file did not exist ([db.go:35-43](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/db.go#L35-L43)),
  and there is no operator, task, output or chat table:
  - `TS_Listeners` (`Name` unique, `Protocol`, `Config`): each listener's settings as JSON
    ([db.go:51](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/db.go#L51), written at
    [listener.go:324-326](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/listener.go#L324-L326)).
  - `TS_Agents` (`AgentID`, `Active`, `Reason`, `AESKey`, `AESIv`, `Hostname`, `Username`,
    `DomainName`, `ExternalIP`, `InternalIP`, `ProcessName`, `BaseAddress`, `ProcessPID`,
    `ProcessTID`, `ProcessPPID`, `ProcessArch`, `Elevated`, `OSVersion`, `OSArch`, `SleepDelay`,
    `SleepJitter`, `KillDate`, `WorkingHours`, `FirstCallIn`, `LastCallIn`): one row per implant
    session, with the victim host's name, user, domain and addresses
    ([db.go:56](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/db.go#L56)). Rows with `Active = 1` are loaded back at the
    next start ([agents.go:215](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/agents.go#L215),
    [teamserver.go:461-465](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L461-L465)).
  - `TS_Links` (`ParentAgentID`, `LinkAgentID`): pivot links, where one implant reaches the
    teamserver through another ([db.go:61](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/db.go#L61)).
- `data/loot/<YYYY.MM.DD._HH:MM:SS>/`, one folder per teamserver start, named from the start time
  in the host's local time with no zone ([server.go:24-25](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L24-L25)).
  If a folder of that name exists (a second start within the same second), it is deleted and made
  again; folders of earlier starts are left alone
  ([logr.go:27-47](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/logr.go#L27-L47)). It holds:
  - `teamserver.log`, a copy of the teamserver's standard output with color codes removed, opened
    for append ([logr/server.go:21-52](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/server.go#L21-L52)). Each line
    starts with a level tag such as `[INFO]` or `[WARN]`; a time prefix, `[HH:MM:SS]` in the host's
    local time with no date, is added only when the teamserver runs with `--verbose` or `-v`
    ([logger.go:43-49](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logger/logger.go#L43-L49),
    [server.go:62](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L62)). It records the start time in full
    ([server.go:80](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L80)), each operator login as
    `User <name> Authenticated`, where the angle brackets are literal and surround the name
    ([teamserver.go:569](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L569)),
    each listener started, and a warning for each HTTP request a listener turned away, naming the
    bad header, path or User-Agent it carried
    ([http.go:143-170](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L143-L170)).
  - `agents/<AgentID>/Console_<AgentID>.log`, the per-implant console transcript, append only. A
    command is written as
    `[Time: <t>] [User: <operator>] [TaskID: <id>] <AgentType> => <command line>` between newlines ([demon.go:41](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/demon.go#L41)); output as
    `[<t>] [+|-|*|^] <message>` followed by the raw output text
    ([demon.go:109-125](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/demon.go#L109-L125)). `<t>` is UTC, day first,
    to the second: `time.Now().UTC().Format("02/01/2006 15:04:05")`
    ([dispatch.go:90](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/dispatch.go#L90),
    [events/demons.go:87-89](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/events/demons.go#L87-L89)). Only output that
    parses as a JSON object, and is not the "no job" reply, is logged.
  - `agents/<AgentID>/Download/<agent-side folders>/<file>`: a download keeps the victim-side path,
    split at the backslashes ([agent.go:827-858](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/agent/agent.go#L827-L858)); a
    download relayed through the service interface lands directly in `Download/<file>`
    ([demon.go:136-162](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/demon.go#L136-L162),
    [service.go:397](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/service/service.go#L397)).
  - `agents/<AgentID>/Screenshots/<name>`, screenshots converted to PNG
    ([demon.go:179-213](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/demon.go#L179-L213)).
  - `listener/<listener name with everything but letters and digits removed>/server.crt` and
    `server.key`, made when an HTTPS listener starts
    ([http.go:40-60](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L40-L60)).
- `data/server.cert` and `data/server.key`, the certificate and key of the teamserver's own
  connection with the client, made again and overwritten at every start
  ([teamserver.go:128-151](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L128-L151)).
- `data/havoc.yaotl`, the profile (the teamserver's settings file) that `--default` or `-d` loads;
  otherwise `--profile <path>` names it ([server.go:66-69](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L66-L69)).
  The repository ships sample profiles in `profiles/`.
- `payloads/Demon/`, the implant source the teamserver compiles for each build
  ([builder.go:144](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L144)).
- `data/x86_64-w64-mingw32-cross/` and `data/i686-w64-mingw32-cross/`, the cross-compilers the
  install script unpacks, a large subtree of no evidential value
  ([Install.sh:10-21](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/Install.sh#L10-L21)).

The teamserver keeps no record of an operator's actions in the database. The console logs are the
transcript. Retiring an implant only sets `Active = 0`
([agents.go:147](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/agents.go#L147)); the code also has a
`DELETE FROM TS_Agents` statement ([agents.go:192-194](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/db/agents.go#L192-L194)),
but nothing in the teamserver calls it. Removing a listener deletes its `TS_Listeners` row
([listener.go:163](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/listener.go#L163)) and unlinking a pivot its
`TS_Links` row ([agent.go:94](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/agent.go#L94)). No teamserver code deletes
a loot folder; the build's cleanup target does, with `rm -rf ./data/loot`
([makefile:19-27](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/makefile#L19-L27)), and it also removes `data/server.*`. The two time columns
of `TS_Agents` are local time with no zone in different shapes: `FirstCallIn` as
`dd/mm/yyyy hh:mm:ss` and `LastCallIn` as `dd-mm-yyyy hh:mm:ss`
([agent.go:317-319](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/agent/agent.go#L317-L319),
[agent.go:740](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/agent/agent.go#L740)). A comment says the loot folder holds
"user chat" too ([logr.go:10](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/logr/logr.go#L10)), but no call writes chat:
`git grep -n 'LogrInstance\.' -- teamserver` finds only the writers cited above.

#### Client

The client reads its settings from `--config <path>`, else `client/config.toml`, else
`config.toml`, relative to its working folder ([Havoc.cc:29-58](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Havoc.cc#L29-L58)).
The shipped file holds a font and a list of Python module paths under `client/Modules/`
([config.toml:1-22](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/config.toml#L1-L22)). The client creates `data/client.db`, a SQLite
database, if it is missing ([Havoc.cc:19](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Havoc.cc#L19),
[DBManager.cc:9-66](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/DBManger/DBManager.cc#L9-L66)), with the tables
`Teamservers` (`ID`, `ProfileName`, `Host`, `Port`, `User`, `Password`) and `Scripts` (`ID`,
`Path`). Extensions from the Havoc store are fetched with `wget` or `git clone` into
`data/extensions/` under the working folder
([Store.cc:185-214](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Widgets/Store.cc#L185-L214)). The client keeps its
command history in memory only ([DemonInteracted.cc:49-57](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Widgets/DemonInteracted.cc#L49-L57))
and writes no transcript of its own.

### AI and MCP surfaces

None found. `git grep -i` over the whole repository for `mcp`, `openai`, `anthropic`, `llm` and
`langchain` finds nothing in source or documentation (the only matches are inside binary images).

### Credentials and secrets

- Operator names and passwords are plain text in the profile, as
  `Operators { user "<name>" { Password = "..." } }`
  ([config.go:42-49](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/profile/config.go#L42-L49)). The shipped profiles define
  the operators `5pider` and `Neo`, both with the password `password1234`
  ([data/havoc.yaotl:6-14](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/data/havoc.yaotl#L6-L14)). The client sends a SHA3-256 hash, which
  the teamserver compares with the hash of the profile's password
  ([Connector.cc:85](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Connector.cc#L85),
  [teamserver.go:640-666](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L640-L666)).
- The profile can also hold a `Service` endpoint and password, and a Discord webhook URL
  ([config.go:12-31](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/profile/config.go#L12-L31)); the sample profiles use
  `service-endpoint` and `service-password` ([havoc.yaotl:23-26](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/havoc.yaotl#L23-L26)).
- `TS_Listeners.Config` holds a listener's proxy user name and password when a proxy is set
  ([listener.go:245-251](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/listener.go#L245-L251)).
- `TS_Agents.AESKey` and `TS_Agents.AESIv` hold each session's encryption key, which decrypts that
  implant's captured traffic.
- `data/server.key` and `data/loot/<run>/listener/<name>/server.key` are private keys, written with
  mode 0644, readable by every local user ([teamserver.go:147](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L147),
  [http.go:68](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L68)).
- `data/client.db`, table `Teamservers`, holds each saved connection's host, port, user and
  password in plain text ([Teamserver.cc:12-18](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/DBManger/Teamserver.cc#L12-L18),
  [Connect.cc:194](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Connect.cc#L194)). The connection dialog's
  defaults are host `127.0.0.1`, port `40056`, user `5pider` and password `password`
  ([Connect.cc:350-353](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Connect.cc#L350-L353)).
- Identities: the operator's name is in every command line of `Console_<id>.log` and in the login
  lines of `teamserver.log`; the victim's host name, user and addresses are in `TS_Agents`.

### Relocation

No environment variable, home folder or registry value moves a store; `Getenv` and `os.environ`
have no hit in `teamserver/`, `client/src/` or `payloads/` outside a vendored documentation script,
whose only hits read `READTHEDOCS_VERSION`
([conf.py:11-12](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/profile/yaotl/guide/conf.py#L11-L12)). The working folder decides every path,
so on a disk image look for the start command in shell history, a service unit or a start script.

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working folder (teamserver) | `os.Getwd()` at start | `data/teamserver.db`, `data/loot/`, `data/server.cert`, `data/server.key`, the `--default` profile and the `payloads/` source | none | [server.go:22-25](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L22-L25), [server.go:67](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L67), [teamserver.go:128-129](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L128-L129), [teamserver.go:211](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L211), [builder.go:144](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L144) |
| Flag (teamserver) | `--profile <path>` | the profile only, not the database, loot or certificates | `data/havoc.yaotl` | [server.go:66-72](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server.go#L66-L72), [cmd.go:34-39](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/cmd.go#L34-L39) |
| Working folder (client) | the client's start folder | `data/client.db` and `data/extensions/`, with no flag or variable for either | none | [Havoc.cc:19](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Havoc.cc#L19), [Store.cc:185-191](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Widgets/Store.cc#L185-L191) |
| Flag (client) | `--config <path>` | the client settings file, used only if it exists | `client/config.toml` | [Havoc.cc:29-58](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Havoc.cc#L29-L58) |
| Docker volume | `havoc-c2-data`, `havoc-teamserver-data`, `havoc-c2-client` (documentation examples, mounted at `/data`) | not determined: nothing in the repository ties `/data` to the folder the teamserver writes | none | [teamserver/README.md:20-22](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/README.md#L20-L22), [Teamserver-Dockerfile:7-15](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/Teamserver-Dockerfile#L7-L15), [WIKI.MD:199-203](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/WIKI.MD#L199-L203) |

The Docker names come from `docker volume create` and `docker run -v` examples, not a Compose
file, so no project prefix is added. The teamserver Dockerfile sets no `WORKDIR` or `VOLUME` and
clones the repository into the image's default folder
([Teamserver-Dockerfile:24-58](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/Teamserver-Dockerfile#L24-L58)); the wiki says all
files are stored under `/Havoc/data/*` ([WIKI.MD:191](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/WIKI.MD#L191)).

### Logs and temp files

The logs are `teamserver.log` and the console logs under the loot folder (see
[Server and client state](#server-and-client-state)). Temporary files on the operator host:

| Path | What | Removed |
| --- | --- | --- |
| `/tmp/<10 random characters>/` | one folder per payload build, holding objects named `<10 random characters>.o` and the output `demon<extension>` ([builder.go:223-231](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L223-L231), [builder.go:324](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L324)) | `DeletePayload()` removes the output and the folder but skips any path ending `.bin` ([builder.go:1122-1131](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L1122-L1131)); `os.Remove` removes a folder only when it is empty, so a shellcode build or a failed build can leave the folder (inference from the call) |
| `/tmp/TextEdit-dump.txt`, `/tmp/TextEdit-dump-html.html` | a console's text, appended by the client's `dump-text` and `dump-html` commands | never ([ConsoleInput.cc:1289-1300](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Demon/ConsoleInput.cc#L1289-L1300)) |
| `/tmp/mingw-musl-64.tgz`, `/tmp/mingw-musl-32.tgz` | compiler archives the install script downloads | never ([Install.sh:10-21](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/Install.sh#L10-L21)) |

The build folder is the literal `/tmp`, not the system's temporary-folder setting. Whether a file
in `/tmp` survives a reboot depends on the host: see
[Temp directories](../offensive-frameworks.md#temp-directories).

## Victim host

Demon is Windows only: the payload folder holds only Windows code, and the builder offers only
Windows formats ([builder.go:32-36](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L32-L36)).
Everything below is a default of the source, and each row says what changes it.

### Files written

A built payload is sent to the client as `demon` + `.x64` or `.x86` + an extension: `.exe` for
"Windows Exe" and "Windows Service Exe", `.dll` for "Windows Dll" and "Windows Reflective Dll",
`.bin` for "Windows Shellcode" ([dispatch.go:876-918](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/dispatch.go#L876-L918)).
So an unrenamed file is `demon.x64.exe`, `demon.x64.dll` or `demon.x64.bin`; the name is not a
setting, but the operator may rename the file before delivery, and the source fixes no path on the
victim. Demon writes no temporary files: `GetTempPath`, `GetTempFileName` and `%TEMP%` have no hit
in `payloads/`, and it captures a child process's output through anonymous pipes, not files
([Win32.c:579-613](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Win32.c#L579-L613)). Files the operator uploads go
wherever the operator names.

### Persistence

The core has no persistence module: `schtasks`, `CurrentVersion\Run`, `OpenSCManager`,
`CreateServiceW` and `psexec` have no hit in `payloads/`, `client/src/` or `teamserver/`. The
"Windows Service Exe" format is the only output shaped for persistence, and the operator installs
it. It passes the name compiled into it to `StartServiceCtrlDispatcherA` and
`RegisterServiceCtrlHandlerA`, then starts the implant; it does not create a service itself
([MainSvc.c:17-37](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/main/MainSvc.c#L17-L37)).
For a service installed as own-process, Microsoft says the dispatch-table name "is ignored, but
cannot be NULL"
([SERVICE_TABLE_ENTRYW](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_table_entryw), 2026-12-13)
and that `RegisterServiceCtrlHandler` "does not verify that the specified name is valid"
([RegisterServiceCtrlHandlerA](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-registerservicectrlhandlera), 2026-12-13).
So the installed service need not carry the compiled name below: its name is whatever the
installer chose (inference).

| Artifact | Default | Changed by | Source |
| --- | --- | --- | --- |
| Name compiled into a service build | `DemonSvc`, pre-filled in the payload dialog | the "Service Name" field | [Payload.cc:485-486](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Payload.cc#L485-L486), [Payload.cc:617](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Payload.cc#L617) |
| Compiled name when the field is empty | a random string of six characters | the same field | [builder.go:616-626](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L616-L626) |
| Compiled name in a developer build | `DemonService`, in a CMake file the teamserver does not use | not used by the teamserver's builds | [CMakeLists.txt:75](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/CMakeLists.txt#L75) |

The shipped client settings load Python modules for lateral movement by service creation, PsExec
style and WMI (`client/Modules/Jump-exec/ScShell/scshell.py`, `Psexec/psexec.py`, `WMI/wmi.py`,
[config.toml:14-16](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/config.toml#L14-L16)). They live in the separate Modules repository,
which was not read, so the services, tasks or files they create are not determined.

### Services, named pipes and processes

| Artifact | Default | Changed by | Source |
| --- | --- | --- | --- |
| SMB listener pipe (`\\.\pipe\<name>`, which a second Demon connects to for a pivot) | no code default; the client refuses an empty name; the sample profile uses `demon_pipe` | `PipeName` in the profile's `Smb` block, or the dialog field | [Listener.cc:896-900](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Listener.cc#L896-L900), [http_smb.yaotl:65-68](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L65-L68), [builder.go:1004](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L1004) |
| Pipe that returns the output of `dotnet inline-execute` (a .NET program run inside the implant) | one template chosen at random per task: `Winsock2\\CatalogChangeListener-$#-0`, `mojo.{pid}.{tid}.####################`, `crashpad_{pid}_@@@@@@@@@@@@@@@@`, `chrome.sync.{pid}.{tid}.########` | `DotNetNamePipe` in the profile's `Demon` block | [agent.go:237-255](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/agent.go#L237-L255), [config.go:149](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/profile/config.go#L149) |
| .NET host settings for `dotnet inline-execute` | app domain `DefaultDomain`, runtime `v4.0.30319` | not a setting | [demons.go:736-741](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/agent/demons.go#L736-L741) |
| Spawn-to process (a sacrificial process started to receive injected code) | no code default: a build fails without `Spawn64` and `Spawn32`. Sample profiles: `C:\Windows\System32\notepad.exe` and `C:\Windows\SysWOW64\notepad.exe`, or `Werfault.exe` in the same folders | `Demon { Injection { Spawn64, Spawn32 } }`; at run time the `inject.spawn64` and `inject.spawn32` commands | [builder.go:676-686](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L676-L686), [data/havoc.yaotl:19-22](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/data/havoc.yaotl#L19-L22), [http_smb.yaotl:83-86](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L83-L86), [Command.c:2012-2029](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Command.c#L2012-L2029) |
| How the spawn-to process starts | `CREATE_NO_WINDOW`, `CREATE_NEW_CONSOLE` and `CREATE_SUSPENDED`, the spawn-to path as the command line; the code is then injected | not a setting | [Command.c:1311-1323](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Command.c#L1311-L1323) |
| `shell <cmd>` | application `c:\windows\system32\cmd.exe`, argument string `/c <cmd>` | the command typed | [ConsoleInput.cc:872-882](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Demon/ConsoleInput.cc#L872-L882), [demons.go:530-541](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/agent/demons.go#L530-L541) |
| `powershell <cmd>` | application `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, argument string `-C <cmd>` | the command typed | [ConsoleInput.cc:1815-1822](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Demon/ConsoleInput.cc#L1815-L1822) |
| Child process window and output | hidden window (`SW_HIDE`), output through anonymous pipes | not a setting | [Win32.c:597-613](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Win32.c#L597-L613) |
| Parent of a child process | the process hosting Demon: no parent-process spoofing (`PROC_THREAD_ATTRIBUTE_PARENT_PROCESS` has no hit in `payloads/Demon/src`), though a comment mentions it | not determined for extensions | [Win32.c:576](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Win32.c#L576) |
| Process run with stolen or made credentials | `CreateProcessWithTokenW` or `CreateProcessWithLogonW`, both with `LOGON_NETCREDENTIALS_ONLY` | the `token` commands | [Win32.c:672-676](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Win32.c#L672-L676), [Win32.c:695-699](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/Win32.c#L695-L699) |

`GeneratePipeName` fills `{pid}` and `{tid}` with the implant's process and thread IDs, `$` with a
hex digit, `#` with a digit, `@` with an uppercase letter and `!` with a lowercase letter, and adds
`\\.\pipe\` in front when missing ([util.go:226-277](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/util.go#L226-L277),
[demons.go:740](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/agent/demons.go#L740)). The first template is a Go string whose
value holds two backslashes after `Winsock2`; how Windows reports such a pipe name was not
determined. The parent-child shapes that follow: the Demon host process starting `cmd.exe` or
`powershell.exe`, and the Demon host process starting the spawn-to program suspended with no
window. `shell` and `powershell` pass the program as the application name and only the argument
string as the command line, so a process record may show a command line that starts with `/c` or
`-C` rather than the program's path (inference from the call; not checked on a host). Lateral
movement in the core is the SMB pivot, which the parent reaches as `\\<host>\pipe\<name>`
([ConsoleInput.cc:2156](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/Havoc/Demon/ConsoleInput.cc#L2156)).

### Network defaults

| Artifact | Default | Changed by | Source |
| --- | --- | --- | --- |
| User-Agent | `Mozilla/5.0 (Windows NT 6.1; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/96.0.4664.110 Safari/537.36`, the listener dialog's default and the sample profile's value | `UserAgent` in the profile's `Http` block, or the dialog | [Listener.cc:127](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Listener.cc#L127), [http_smb.yaotl:34](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L34) |
| Ports | 443 for HTTPS and 80 for HTTP, bind and connect | `PortBind`, `PortConn` | [Listener.cc:410-420](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Listener.cc#L410-L420) |
| Method | `POST` only; a `GET` setting is refused | not changeable | [builder.go:890-894](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L890-L894) |
| URI path | `/` when the listener lists none; the sample profile uses `/Collector/2.0/settings/` | `Uris` | [builder.go:976-985](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L976-L985), [http_smb.yaotl:36-38](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L36-L38) |
| Request headers | none; the sample profile imitates Microsoft Teams (`Referer` and `Origin` on `teams.microsoft.com`, `x-ms-*` names) | `Headers` | [http_smb.yaotl:40-48](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L40-L48) |
| Response headers on an accepted request | none; the sample profile sets `Server: Microsoft-HTTPAPI/2.0` and other Teams-like headers | `Response { Headers }` | [http.go:179-184](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L179-L184), [http_smb.yaotl:50-61](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L50-L61) |
| Answer to any `GET`, and to a `POST` that fails the header, path or User-Agent check or cannot be parsed | HTTP 404 with an nginx-style page and the headers `Server: nginx`, `Content-Type: text/html` and `X-Havoc: true`; if the page file cannot be read from the working folder, a bare 404 without those headers | source edit only | [http.go:79-90](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L79-L90), [http.go:143-195](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L143-L195), [http.go:211-212](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L211-L212), [404.html:1-7](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/404.html#L1-L7) |
| HTTPS listener certificate | made per listener: RSA 2048, marked as a CA, random serial, random organization, country `US`, random state, locality, street and postal code, Common Name the bind IPv4 address, valid three years from a start up to a year in the past | not a setting | [https.go:30-33](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/certs/https.go#L30-L33), [https.go:153-164](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/certs/https.go#L153-L164), [https.go:216-257](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/certs/https.go#L216-L257), [https.go:299-316](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/certs/https.go#L299-L316), [http.go:60](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/handlers/http.go#L60) |
| Certificate checking by the implant | ignores an unknown CA, a bad date, a wrong name and a wrong usage | not a setting | [TransportHttp.c:112-116](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/payloads/Demon/src/core/TransportHttp.c#L112-L116) |
| Sleep and jitter | the sample profiles set `Sleep = 2` seconds and `Jitter = 15` or `20` percent; `data/havoc.yaotl` sets no jitter, and the builder then uses 0 | `Demon { Sleep, Jitter }` | [havoc.yaotl:28-31](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/havoc.yaotl#L28-L31), [http_smb.yaotl:77-80](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/profiles/http_smb.yaotl#L77-L80), [data/havoc.yaotl:16-17](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/data/havoc.yaotl#L16-L17), [builder.go:591-604](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/pkg/common/builder/builder.go#L591-L604) |
| Teamserver port for operators | `40056` in the sample profiles and the client dialog; WebSocket at `/havoc/` over TLS, and `GET /` answers with a redirect to `home/` | `Teamserver { Port }` | [data/havoc.yaotl:1-4](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/data/havoc.yaotl#L1-L4), [teamserver.go:78-83](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L78-L83) |

The listeners are HTTPS, HTTP, SMB and External; there is no DNS listener
([Listener.cc:319-322](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/client/src/UserInterface/Dialogs/Listener.cc#L319-L322)). The teamserver's
own certificate for the client connection comes from the same generator, with the teamserver's
host as its Common Name ([teamserver.go:135](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/teamserver.go#L135)).

### What the operating system records

- `shell`, `powershell` and the spawn-to process are process starts:
  [Process creation](../offensive-frameworks.md#process-creation); PowerShell run with script
  logging on: [Script execution](../offensive-frameworks.md#script-execution).
- The SMB pivot pipe and the .NET output pipe:
  [Named pipes](../offensive-frameworks.md#named-pipes).
- `CreateProcessWithLogonW` and `CreateProcessWithTokenW`:
  [Authentication logs](../offensive-frameworks.md#authentication-logs).
- A service executable installed by the operator or a module:
  [Service install](../offensive-frameworks.md#service-install) and
  [Persistence locations](../offensive-frameworks.md#persistence-locations).
- A delivered `.exe` or `.dll` that runs:
  [Execution records](../offensive-frameworks.md#execution-records) and
  [File creation](../offensive-frameworks.md#file-creation).
- The User-Agent, method and path on a web proxy or redirector in front of the teamserver:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs).

### When the server runs on a compromised host

Everything in [Operator host](#operator-host) sits under the folder the teamserver or client was
started from, usually a checkout of the repository with the `havoc` binary at its root. Look for
`data/teamserver.db`, `data/loot/*/agents/*/Console_*.log`, `data/server.key`, a `.yaotl` profile
with plain-text operator passwords, `data/client.db`, and the build folders and dumps in `/tmp`
listed under [Logs and temp files](#logs-and-temp-files). The build grants the binary the
`cap_net_bind_service` capability with `sudo setcap` so it can bind low ports
([makefile:13](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/makefile#L13)). The start command, from shell history or a service
definition, shows which folder was the working folder; see
[Shells](../offensive-frameworks.md#shells).

## Attribution

*Framework attribution.* How often operators change a value is an inference throughout; the source
says only whether a setting exists.

| Artifact | Where | How distinctive | Changeable | Likely changed (inference) |
| --- | --- | --- | --- | --- |
| `X-Havoc: true` with an nginx 404 page | teamserver's HTTP answer | high: the header names the framework | source edit only | low |
| `data/loot/<time>/agents/<id>/Console_<id>.log`, `data/teamserver.db` with `TS_Agents` | operator host | high | follows the working folder | not applicable |
| Operators `5pider` and `Neo`, password `password1234`; port `40056` | profile, client database, teamserver network | high if kept | yes | high for careful operators |
| .NET pipe names `Winsock2\\CatalogChangeListener-*`, `mojo.*`, `crashpad_*`, `chrome.sync.*` | victim host | medium: they imitate real software; a random suffix from an unexpected process is the lead | yes | low to medium |
| `demon_pipe` | victim host | high where seen, but only a sample value | yes | medium |
| `DemonSvc` as the installed service name, where the installer reused it | victim host | high if kept | yes | medium |
| `demon.x64.exe` and similar file names | delivered file | medium | renamed by hand | high |
| Self-signed CA certificate with a random US subject and a bare IP as its Common Name | network | medium as a shape | no | low |
| Spawn-to `notepad.exe` or `Werfault.exe` started suspended and hidden by an unusual parent | victim host | low to medium | yes | high |
| Chrome 96 User-Agent on Windows NT 6.1 | network | low alone | yes | high |

*AI-driven operation.* Havoc has no AI or MCP surface at this commit, and nothing in its records
tells an AI-issued action from a person's: a console log line records the operator account and
the command line the same way for both, and a victim host shows the same processes and pipes. Any
sign of AI use would come from outside the framework, such as commands issued faster than a person
types; that is an inference, not something the source shows. No external tool that drives Havoc
was read.

## Confidence

- High: the operator-side paths, tables, log line shapes and time bases, each read from the
  writing code.
- High: the victim-side defaults in the tables, read from the implant and builder source; how
  Windows records each one is not checked on a host.
- Not determined: what the HavocFramework/Modules scripts (service creation, PsExec style, WMI,
  credential dumping) and store extensions leave on a victim.
- Not determined: which folder holds `data/` in a container, since nothing ties the documented
  `/data` volume to the teamserver's working folder.
- Not determined: what a profile's `Demon { Binary }` block changes in the built image
  ([dispatch.go:909-911](https://github.com/HavocFramework/Havoc/blob/c84f7755a8b1c0f737576bdd3a0e982a296012f1/teamserver/cmd/server/dispatch.go#L909-L911)).
- Not determined: how Windows shows the double backslash in the `Winsock2` pipe template, and the
  command line a process record shows for `shell` and `powershell`.
