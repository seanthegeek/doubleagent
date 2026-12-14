# Covenant

Covenant is an open-source C2 (command and control) framework, licensed under the GNU General
Public License version 3: a .NET server that an operator drives from a web interface in a
browser, with a REST API (a web programming interface) beside it, and implants that run on the
compromised host and take tasks from the server. The Windows implants are called Grunts
(`GruntHTTP`, `GruntSMB`, `GruntBridge`); a cross-platform implant built on .NET Core, `Brute`,
ships beside them. A launcher is the one-line command or small file the operator runs on a
target to start an implant. Covenant has no AI or MCP (Model Context Protocol, the interface AI
agents use to call tools) surface. Its last commit is from April 2021.

## Source and evidence

No real install. Every claim on this page rests on the source of
[cobbr/Covenant](https://github.com/cobbr/Covenant) at commit
[`5decc3c`](https://github.com/cobbr/Covenant/commit/5decc3ccfab04e6e881ed00c9de649740dac8ad1)
(2021-04-21, "Fixed missing DonutCore nuget package"), read with `git grep` and `git show` and
never built or run. The license is the GNU GPL version 3 ([LICENSE:1-2](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/LICENSE#L1-L2)). The
implants live in the same repository under `Covenant/Data/Grunt/`. The tools the tasks wrap
(SharpSploit, Rubeus, SharpDump, SharpSC and others) are Git submodules
([.gitmodules:1-8](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/.gitmodules#L1-L8)) that were not fetched, so what their library code
writes is not covered here; only the task definitions in Covenant's own files are.

The clone has no tags. The changelog has an "Unreleased" section above `v0.6` (2020-08-04)
([CHANGELOG.md:7-40](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/CHANGELOG.md#L7-L40)), so this commit is ahead of the last release the
changelog names. By that changelog, the unreleased changes include a choosable admin port and
Grunt activation times and events that no longer update when a lost Grunt reconnects; the `v0.6`
source itself was not read. The clone holds no agent instruction files (`CLAUDE.md`, `AGENTS.md`,
`GEMINI.md`, `.claude/`, `.mcp.json`).

## Operator host

### Server and client state

Nothing is written under a home folder. Every path is built on `CovenantDirectory`, the folder of
the running `Covenant.dll`, cut at the first occurrence of the text `bin` and at `Covenant.dll`
([Common.cs:25-58](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Common.cs#L25-L58)). The rule has no per-platform branch, so
it is the same on Linux, macOS and Windows. For a source checkout run with `dotnet run`, the folder
is `<checkout>/Covenant/`; for a published build, the publish folder. Because the cut is at the
first `bin`, an install path holding `bin` earlier (such as `/usr/local/bin/covenant/`) would be
cut there; this is read from the code, not tested. Everything below is under `<install>/Data/`:

| Path | What it holds | Source |
| --- | --- | --- |
| `covenant.db` | SQLite database (Entity Framework Core), schema made at start with no migrations folder | [CovenantContext.cs:57-59](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/CovenantContext.cs#L57-L59), [Covenant.cs:120](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L120) |
| `appsettings.json` | `JwtKey`, `JwtIssuer` and `JwtAudience` (both `Covenant`), `JwtExpireDays` (100), `TrustedProxies` | [appsettings.json:1-7](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/appsettings.json#L1-L7) |
| `covenant-dev-private.pfx`, `covenant-dev-public.cer` | the web interface's self-signed certificate, made at first start when either file is missing | [Covenant.cs:199-208](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L199-L208) |
| `Logs/covenant.log` | the server log (see Logs and temp files) | [Covenant.cs:153-164](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L153-L164) |
| `Downloads/<file name>` | files a Download task brought back, and screenshots as `<tasking name>.png` | [Event.cs:56-81](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Covenant/Event.cs#L56-L81), [CovenantService.cs:3060-3095](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L3060-L3095) |
| `Listeners/<listener GUID>/` | per listener: `httplistener-<GUID>-certificate.pfx` when TLS is on, and `Static/`, the files the listener hosts | [Listener.cs:74](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/Listener.cs#L74), [HttpListener.cs:52](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L52), [HttpListener.cs:101](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L101), [HttpListener.cs:132-142](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L132-L142) |
| `Launchers/<launcher name>` | each generated launcher file | [Launcher.cs:68-80](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/Launcher.cs#L68-L80) |
| `Tasks/CSharp/Compiled/{net35,net40,netcoreapp3.0}/<task>.compiled` | compiled task assemblies | [GruntTask.cs:264](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/GruntTask.cs#L264), [GruntTask.cs:331](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/GruntTask.cs#L331), [GruntTask.cs:388](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/GruntTask.cs#L388) |
| `Temp/` | build scratch (see Logs and temp files) | [Common.cs:28](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Common.cs#L28) |
| `Profiles/*.yaml`, `AssemblyReferences/`, `EmbeddedResources/`, `ReferenceSourceLibraries/` | inputs that ship with the code; the profiles are loaded into the database at first start | [DbInitializer.cs:122-128](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/DbInitializer.cs#L122-L128) |

A download is written with a sanitized file name, and a later file of the same name replaces it.

The database's sets include `Listeners`, `Profiles`, `HostedFiles`, `Launchers`, `Grunts`,
`GruntTasks`, `GruntCommands`, `CommandOutputs`, `GruntTaskings`, `Events`, `Credentials`,
`Indicators` and `Themes`, plus the ASP.NET Core Identity tables of users and roles
([CovenantContext.cs:26-48](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/CovenantContext.cs#L26-L48)). Entity Framework
names a table after its set unless told otherwise; the one override is `GruntTaskOption`
([CovenantContext.cs:63](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/CovenantContext.cs#L63)). The table names in a
created file were not checked. The records an investigator reads first:

- **Operators.** The Identity user, `CovenantUser`, holds the name and a password hash
  ([CovenantUser.cs:12-24](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Covenant/CovenantUser.cs#L12-L24)). When the
  database has no users, the server creates `ServiceUser` with a random password and, if a name
  and password were given, the first operator with the `User` and `Administrator` roles
  ([Covenant.cs:122-145](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L122-L145)).
- **Implants.** A `Grunts` row holds `Name`, `GUID`, `OriginalServerGuid`, `ListenerId`, `Note`,
  `Delay`, `JitterPercent`, `ConnectAttempts`, `KillDate`, `Status`, `Integrity`, `Process`,
  `UserDomainName`, `UserName`, `IPAddress`, `Hostname`, `OperatingSystem`, the per-implant keys
  `GruntSharedSecretPassword`, `GruntRSAPublicKey`, `GruntNegotiatedSessionKey` and
  `GruntChallenge`, `ActivationTime`, `LastCheckIn`, `PowerShellImport`, `SMBPipeName` and
  `Children` ([Grunt.cs:40-107](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/Grunt.cs#L40-L107)).
- **Commands and output.** `GruntCommands` has `Command`, `CommandTime`, `CommandOutputId`,
  `UserId` (the operator who issued it), `GruntTaskingId` and `GruntId`; `CommandOutputs` has
  `Output`; `GruntTaskings` has `Name`, `GruntId`, `GruntTaskId`, `Type`, `Parameters`, `Status`,
  `TaskingTime` and `CompletionTime`
  ([GruntTasking.cs:17-100](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/GruntTasking.cs#L17-L100)).
- **Events**, the log shown to operators: `Time`, `MessageHeader`, `MessageBody`, `Level`, `Type`
  (`Normal`, `Download`, `Screenshot`) and `Context` (`*` or the implant's name). A download event
  adds `FileName`, `FileContents` (the file in base64) and `Progress`
  ([Event.cs:12-54](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Covenant/Event.cs#L12-L54)). Nothing in the model marks
  `FileContents` as left out of the database, so downloaded bytes are probably stored there too;
  that is an inference from the model.
- **Captured credentials:** `Type`, `Domain`, `Username`, and a `Password`, `Hash` or `Ticket`
  ([CapturedCredential.cs:19-70](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Covenant/CapturedCredential.cs#L19-L70)).

Every time the server sets is UTC: `Event.Time`
([Event.cs:31](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Covenant/Event.cs#L31)), `CommandTime`
([CovenantService.cs:1313](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L1313),
[CovenantService.cs:1725](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L1725)), `ActivationTime`
([CovenantService.cs:1263](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L1263)), `CompletionTime`
([CovenantService.cs:3048](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L3048)), `TaskingTime` and
`LastCheckIn` ([InternalListener.cs:309-320](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/InternalListener.cs#L309-L320))
and a listener's `StartTime`
([CovenantService.cs:3751](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L3751)) all use
`DateTime.UtcNow`. Deleting an implant removes its `Grunts` row
([CovenantService.cs:1451-1457](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L1451-L1457)); whether its
commands and taskings go with it depends on Entity Framework's cascade rules, which were not
checked. `Events` rows name the implant only in the `Context` text.

A second, in-memory database holds the listener profiles and is not written to disk
([HttpListener.cs:277-287](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L277-L287)). There is no
client program: operators use a browser, which holds an HTTP-only application cookie that expires
after 120 minutes ([Startup.cs:74-77](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Startup.cs#L74-L77)).

In a container the data stays inside the container. The `Dockerfile` publishes to `/app`, copies
`./Data` to `/app/Data`, exposes ports 7443, 80 and 443, declares no `VOLUME` and starts
`dotnet Covenant.dll` ([Dockerfile:1-12](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Dockerfile#L1-L12)). The repository has no
Compose file and no named volume, so `/app/Data/` is in the container's writable layer unless the
operator mounted something there.

### AI and MCP surfaces

None found. `git grep -i` for `mcp`, `llm`, `openai`, `anthropic` and `langchain` over the
repository, leaving out compiled `.dll` and `.exe` files, finds nothing.

### Credentials and secrets

- `Data/covenant.db`: operator names and password hashes (Identity tables); captured target
  credentials in `Credentials`, in plain text; each implant's keys in `Grunts`; and the listener
  certificate password in `Listeners` rows.
- `Data/appsettings.json`: the key that signs API tokens. The shipped file holds a placeholder,
  which the server replaces with a generated key and writes back at start
  ([Covenant.cs:222-227](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L222-L227)).
- `Data/covenant-dev-private.pfx`: the web interface's private key, exported with no password
  ([Covenant.cs:203](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L203)).
- `Data/Listeners/<GUID>/httplistener-<GUID>-certificate.pfx`: the certificate the operator
  uploaded for a TLS listener, opened with the password `CovenantDev` unless the operator changed
  it ([HttpListener.cs:52-56](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L52-L56),
  [HttpListener.cs:211-218](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L211-L218)).
- The first operator's password, on the command line (`-p`) or in `COVENANT_PASSWORD`
  ([Covenant.cs:43-62](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L43-L62),
  [Covenant.cs:75-76](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L75-L76)); shell history or a service definition
  may hold it.

### Relocation

Nothing moves a store. The data folder follows `Covenant.dll`, and the options and variables only
set the first user, the bind address and the admin port.

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Folder of the running program | `CovenantDirectory` (`Covenant.dll`'s folder, cut at the first `bin`) | all of `Data/` | | [Common.cs:25-27](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Common.cs#L25-L27) |
| Command-line options and environment variables | `-u`/`COVENANT_USERNAME`, `-p`/`COVENANT_PASSWORD`, `-c`/`COVENANT_COMPUTER_NAME` (default `0.0.0.0`), `-a`/`COVENANT_PORT` (default 7443) | no store: the first user, the bind address, the admin port | | [Covenant.cs:43-95](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L43-L95), [Common.cs:18](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Common.cs#L18) |
| Host configuration | every process environment variable, added after `appsettings.json` | no store: a variable named like a setting (such as `JwtKey`) joins the configuration; which source wins was not checked | | [Covenant.cs:229-230](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L229-L230) |
| Working folder | `UseContentRoot(Directory.GetCurrentDirectory())` | the web host's content root only, no store | | [Covenant.cs:219](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L219) |
| Container | `WORKDIR /app` | `Data/` to `/app/Data/` inside the container | `<install>/Data/` | [Dockerfile:8-12](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Dockerfile#L8-L12) |

Where a server ran is found in the shell history (`dotnet run` or `dotnet Covenant.dll` from a
folder), a systemd unit's `ExecStart` or `WorkingDirectory`, or a container's configuration.

### Logs and temp files

`Data/Logs/covenant.log` is an NLog (a .NET logging library) file target for messages of level
Info and above, one line each in the layout
`${longdate}|<event id>|<LEVEL>|<logger>|<message> <exception>`; the same lines go to the console
([Covenant.cs:153-164](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L153-L164)). No rotation or archive is set. The
`Logs` folder is not in the repository and the code does not create it; whether NLog creates it,
and the time zone of `${longdate}`, were not checked against NLog's documentation.

The server's scratch folder is `Data/Temp/`, inside the install folder, not the system temp
folder. Neither file below is removed by the code that writes it, so the last one stays:

- `Data/Temp/confused`: the implant assembly handed to ConfuserEx (an obfuscator) and read back
  ([Compiler.cs:274-295](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Compiler.cs#L274-L295)).
- `Data/Temp/<template name>.exe` and `<template name>.bin`: the input and output of Donut (a tool
  that turns a .NET assembly into shellcode) for the shellcode launcher
  ([ShellCodeLauncher.cs:30-52](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/ShellCodeLauncher.cs#L30-L52)).

## Victim host

### Files written

The Grunts are Windows implants for .NET Framework 3.5 or 4.0; `Brute` is described as
cross-platform, built on .NET Core 3.1, and uses the same HTTP listener and profile
([DbInitializer.cs:43-108](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/DbInitializer.cs#L43-L108),
[BruteStager.cs:34-38](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/Brute/BruteStager.cs#L34-L38)). An implant's own
default is .NET Framework 3.5 and the `win_x64` runtime
([Grunt.cs:80-83](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/Grunt.cs#L80-L83)); the compiler also knows Linux and
macOS runtimes ([Compiler.cs:66-70](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Compiler.cs#L66-L70)).

What lands on the target is what the operator delivers. The server fixes the names of the files
it hands out and the shape of each launcher; when the operator hosts a file on a listener, the
last part of the hosted path replaces the `file.*` names below.

| Launcher | Default command or file | Source |
| --- | --- | --- |
| Binary | a console executable named `<template name>.exe`, such as `GruntHTTP.exe` (the rule gives `Brute.exe` for `Brute` too) | [BinaryLauncher.cs:16-31](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/BinaryLauncher.cs#L16-L31) |
| PowerShell | `powershell -Sta -Nop -Window Hidden -EncodedCommand <UTF-16 base64>`, or the same with `-Command "<code>"`; the code loads the implant with `[System.Reflection.Assembly]::Load()` | [PowerShellLauncher.cs:16-55](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/PowerShellLauncher.cs#L16-L55) |
| PowerShell, hosted | `iex (New-Object Net.WebClient).DownloadString('<listener URL and path>')` in the same wrapper | [PowerShellLauncher.cs:57-66](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/PowerShellLauncher.cs#L57-L66) |
| InstallUtil | `InstallUtil.exe /U <template name>.dll` | [InstallUtilLauncher.cs:50](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/InstallUtilLauncher.cs#L50) |
| MSBuild | `msbuild.exe <template name>.xml`, an XML project with an inline task (`CodeTaskFactory`) that loads `Microsoft.Build.Tasks.v4.0.dll` from `C:\Windows\Microsoft.Net\Framework\v4.0.30319` | [MSBuildLauncher.cs:36](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/MSBuildLauncher.cs#L36), [MSBuildLauncher.cs:59](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/MSBuildLauncher.cs#L59) |
| Mshta, Cscript, Wscript | `mshta file.hta`, `cscript file.js`, `wscript file.js` | [MshtaLauncher.cs:27](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/MshtaLauncher.cs#L27), [CscriptLauncher.cs:27](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/CscriptLauncher.cs#L27), [WscriptLauncher.cs:26](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/WscriptLauncher.cs#L26) |
| Regsvr32 | `regsvr32 /u /s /i:file.sct scrobj.dll`, a scriptlet that starts the implant through a COM-activated .NET delegate (the DotNetToJScript technique) | [Regsvr32Launcher.cs:15-31](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/Regsvr32Launcher.cs#L15-L31) |
| Wmic | `wmic os get /format:"file.xsl"` | [WmicLauncher.cs:26](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/WmicLauncher.cs#L26) |
| Shellcode | a file named `<template name>.bin` | [ShellCodeLauncher.cs:50](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Launchers/ShellCodeLauncher.cs#L50) |

The operator can change the PowerShell and Regsvr32 parameter strings, the Regsvr32 DLL name and
the hosted path.

Tasks that write files on the target:

- `PersistStartup` writes a file into the current user's startup folder (see Persistence).
- `SharpDump`, which dumps a process's memory (LSASS, the Windows process that holds logon
  secrets, when no process id is given), checks that `%SystemRoot%\Temp\` exists first
  ([GhostPack.yaml:460-472](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/GhostPack.yaml#L460-L472)). That the dump is
  written there is an inference from that check; the dump's file name is in the SharpDump library,
  which is a submodule and was not read.
- `SafetyKatz` dumps LSASS to `C:\WINDOWS\Temp\debug<number>.bin`, where the number is drawn
  from 999 to 9998 (`random.Next(999, 9999)`), reads the dump with Mimikatz, then deletes it. The
  delete is the last step inside the `try` block, so the dump is left behind if the Mimikatz step
  throws
  ([SharpSploit.Credentials.yaml:1402](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Credentials.yaml#L1402),
  [SharpSploit.Credentials.yaml:1427-1436](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Credentials.yaml#L1427-L1436)).
- No other temp-file path was found in the implant templates or task definitions: a
  case-insensitive `git grep` for `GetTempPath`, `GetTempFileName`, `%TEMP%` and `\Temp` over
  `Covenant/Data/Grunt` and `Covenant/Data/Tasks` finds only the `SharpDump` and `SafetyKatz`
  lines above.

### Persistence

Covenant's persistence tasks wrap SharpSploit and run on the target from the implant. Each task
definition fills some options with a value, and the server sends an option's stored value unless
the operator replaces it ([CovenantService.cs:2741](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L2741)).
The values below are those prefilled values; each is an editable option.

| Task | What it creates (the task's own description) | Prefilled values | Source |
| --- | --- | --- | --- |
| `PersistStartup` | a payload file in the current user's startup folder | file name `startup.bat`; payload text `powershell -Sta -Nop -Window Hidden -EncodedCommand <blah>` | [SharpSploit.Persistence.yaml:1-7](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L1-L7), [SharpSploit.Persistence.yaml:41-50](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L41-L50) |
| `PersistCOMHijack` | a hijacked COM class (CLSID) registry key that runs a payload | none (CLSID and path empty) | [SharpSploit.Persistence.yaml:111-113](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L111-L113), [SharpSploit.Persistence.yaml:143-152](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L143-L152) |
| `PersistWMI` | a WMI (Windows Management Instrumentation) event filter, consumer and binding | event name `Evil Persistence`; filter `ProcessStart` on `notepad.exe`; consumer `CommandLine`; scripting engine `VBScript` | [SharpSploit.Persistence.yaml:211-213](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L211-L213), [SharpSploit.Persistence.yaml:262-311](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L262-L311) |
| `PersistAutorun` | an autorun registry value in `HKCU` or `HKLM` | hive `CurrentUser`; value name `Updater`; value `C:\Example\GruntStager.exe` | [SharpSploit.Persistence.yaml:370-377](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L370-L377), [SharpSploit.Persistence.yaml:417-434](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Persistence.yaml#L417-L434) |

Which registry key under the hive `PersistAutorun` writes, and how SharpSploit names the WMI
filter and consumer from the event name, are in the SharpSploit library, which was not read.

### Services, named pipes and processes

- **Named pipe.** `GruntSMB` talks to its parent over an SMB named pipe (a channel between
  processes that other hosts can reach over SMB), `gruntsvc` by default
  ([Grunt.cs:61-62](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/Grunt.cs#L61-L62)). The server writes the name into
  the stager ([CovenantService.cs:1601](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/CovenantService.cs#L1601),
  [GruntSMBStager.cs:38](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/GruntSMB/GruntSMBStager.cs#L38)), which opens it
  as a pipe server ([GruntSMBStager.cs:63](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/GruntSMB/GruntSMBStager.cs#L63));
  a parent implant connects to `\\<host>\pipe\<name>` with the `Connect` task
  ([GruntSMB.cs:728-739](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/GruntSMB/GruntSMB.cs#L728-L739)). The name is
  the implant's `SMBPipeName` field.
- **Processes.** The implant runs inside the process its launcher started (`powershell.exe`,
  `InstallUtil.exe`, `msbuild.exe`, `mshta.exe`, `regsvr32.exe` and the rest). No spawn-to
  setting (a sacrificial process started to host a task) exists: `git grep -i` for `spawnto` and
  `sacrificial` finds nothing. The `ShellCode` task runs shellcode in the implant's own memory
  ([SharpSploit.Execution.yaml:955-957](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Execution.yaml#L955-L957)).
  `ShellCmd` runs `cmd.exe /c <command>`
  ([SharpSploit.Execution.yaml:96-100](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Execution.yaml#L96-L100));
  its .NET Core version (`netcoreapp3.0`, which by its target is the one `Brute` runs, an
  inference) runs `bash -c <command>` on Linux and macOS and `cmd.exe /c <command>` on Windows
  ([ShellCmd.task:53-62](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/CSharp/netcoreapp3.0/ShellCmd.task#L53-L62)).
  `CreateProcessWithToken` starts its process in `C:\Windows\System32` unless told otherwise
  ([SharpSploit.Execution.yaml:467-470](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.Execution.yaml#L467-L470)).
- **Lateral movement** (moving to another host). `WMIGrunt` and `WMICommand` run a launcher or a
  process on a remote host through `Win32_Process Create`; `PowerShellRemotingGrunt` and
  `PowerShellRemotingCommand` use PowerShell Remoting; `DCOMGrunt` and `DCOMCommand` use DCOM, with
  the method `MMC20.Application` prefilled
  ([SharpSploit.LateralMovement.yaml:1-3](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L1-L3),
  [SharpSploit.LateralMovement.yaml:129-131](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L129-L131),
  [SharpSploit.LateralMovement.yaml:255-257](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L255-L257),
  [SharpSploit.LateralMovement.yaml:379-381](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L379-L381),
  [SharpSploit.LateralMovement.yaml:503-505](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L503-L505),
  [SharpSploit.LateralMovement.yaml:564-566](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L564-L566)).
  The `...Grunt` variants have the `PowerShell` launcher prefilled, so the remote host would run the
  PowerShell launcher command above
  ([SharpSploit.LateralMovement.yaml:51-52](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L51-L52),
  [SharpSploit.LateralMovement.yaml:295-296](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L295-L296),
  [SharpSploit.LateralMovement.yaml:556-557](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L556-L557)).
  `DCOMCommand` looks for its program in `C:\Windows\System32\` by default
  ([SharpSploit.LateralMovement.yaml:693-695](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSploit.LateralMovement.yaml#L693-L695)).
- **Services and scheduled tasks.** No task fixes a service name or a scheduled-task name.
  `SharpSC` wraps the SharpSC service-control tool, whose arguments the operator supplies
  ([SharpSC.yaml:1-3](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Tasks/SharpSC.yaml#L1-L3)).

### Network defaults

The HTTP listener and the shipped profile `DefaultHttpProfile` fix these values. Every profile
value is changeable in the profile; listener values in the listener form.

| Item | Default | Source |
| --- | --- | --- |
| URL paths | `/en-us/index.html`, `/en-us/docs.html`, `/en-us/test.html`, one picked at random per request | [DefaultHttpProfile.yaml:18-21](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Profiles/DefaultHttpProfile.yaml#L18-L21), [GruntHTTPStager.cs:98](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/GruntHTTP/GruntHTTPStager.cs#L98) |
| User-Agent | `Mozilla/5.0 (Windows NT 6.1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/41.0.2228.0 Safari/537.36` | [DefaultHttpProfile.yaml:22-24](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Profiles/DefaultHttpProfile.yaml#L22-L24) |
| Cookie | `ASPSESSIONID={GUID}; SESSIONID=1552332971750`; the stager's first request leaves `{GUID}` empty, later ones put a random 10-character hex value there | [DefaultHttpProfile.yaml:25-26](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Profiles/DefaultHttpProfile.yaml#L25-L26), [GruntHTTPStager.cs:44](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/GruntHTTP/GruntHTTPStager.cs#L44), [GruntHTTPStager.cs:87-110](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Grunt/GruntHTTP/GruntHTTPStager.cs#L87-L110) |
| POST body | `i=a19ea23062db990386a3a478cb89d52e&data={DATA}&session=75db-99b1-25fe4e9afbe58696-320bea73`, `{DATA}` the base64 of the encrypted message | [DefaultHttpProfile.yaml:7-17](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Profiles/DefaultHttpProfile.yaml#L7-L17), [DefaultHttpProfile.yaml:27-28](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Profiles/DefaultHttpProfile.yaml#L27-L28) |
| Response | header `Server: Microsoft-IIS/7.5`; an HTML page titled "Hello World!" that carries `// Hello World! {DATA}` | [DefaultHttpProfile.yaml:29-51](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Data/Profiles/DefaultHttpProfile.yaml#L29-L51) |
| Methods and errors | `GET` and `POST`; any other method gets 404, and a failed request gets 404 with the GET page, the error text in the data slot | [HttpListenerController.cs:49-78](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Controllers/ListenerControllers/HttpListenerController.cs#L49-L78) |
| Web server header | the server's own `Server` header is off, so only the profile's is sent | [HttpListener.cs:210](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L210) |
| Listener address and port | binds `0.0.0.0` port 80, implants connect to port 80 of the server's first IPv4 address; TLS off | [Listener.cs:48-55](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/Listener.cs#L48-L55), [HttpListener.cs:51](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L51), [HttpListener.cs:112-118](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L112-L118) |
| Listener TLS | no default certificate, so no default subject; the operator uploads one; TLS 1.0, 1.1 and 1.2 are allowed | [HttpListenerForm.razor:156-166](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Components/Listeners/HttpListenerForm.razor#L156-L166), [HttpListener.cs:211-221](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Listeners/HttpListener.cs#L211-L221) |
| Check-in timing | every 10 seconds with 10 percent jitter; 5000 connect attempts; no kill date | [Grunt.cs:70-77](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/Grunt.cs#L70-L77) |
| Certificate checks in the implant | validation and pinning both on | [Grunt.cs:57-60](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Models/Grunts/Grunt.cs#L57-L60) |
| Admin web interface (operator side) | port 7443, TLS 1.2, a self-signed certificate with subject `CN=Covenant`, 2048-bit RSA, valid from one day before creation until 3650 days after it | [Common.cs:18](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Common.cs#L18), [Covenant.cs:199-214](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Covenant.cs#L199-L214), [Utilities.cs:110-124](https://github.com/cobbr/Covenant/blob/5decc3ccfab04e6e881ed00c9de649740dac8ad1/Covenant/Core/Utilities.cs#L110-L124) |

An example request, with a reserved address standing in for the server:

```text
POST http://192.0.2.10/en-us/docs.html
User-Agent: Mozilla/5.0 (Windows NT 6.1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/41.0.2228.0 Safari/537.36
Cookie: ASPSESSIONID=3f2a9c01be; SESSIONID=1552332971750
```

### What the operating system records

- The launchers' command lines (`powershell -Sta -Nop -Window Hidden -EncodedCommand`,
  `InstallUtil.exe /U`, `msbuild.exe`, `mshta`, `cscript`, `wscript`, `regsvr32 ... scrobj.dll`,
  `wmic os get /format:`) and `ShellCmd`'s `cmd.exe /c` or `bash -c`:
  [Process creation](../offensive-frameworks.md#process-creation) and, for PowerShell,
  [Script execution](../offensive-frameworks.md#script-execution).
- The `gruntsvc` pipe: [Named pipes](../offensive-frameworks.md#named-pipes).
- The persistence tasks (startup folder file, autorun value, COM key, WMI subscription):
  [Persistence locations](../offensive-frameworks.md#persistence-locations) and
  [File creation](../offensive-frameworks.md#file-creation).
- Lateral movement over WMI, PowerShell Remoting and DCOM:
  [Authentication logs](../offensive-frameworks.md#authentication-logs) and
  [Process creation](../offensive-frameworks.md#process-creation) on the remote host; a service
  made with `SharpSC`: [Service install](../offensive-frameworks.md#service-install).
- A memory dump in `%SystemRoot%\Temp`: [File creation](../offensive-frameworks.md#file-creation)
  and [Temp directories](../offensive-frameworks.md#temp-directories).
- The launcher programs run: [Execution records](../offensive-frameworks.md#execution-records).
- The URL paths, User-Agent and cookie, where a proxy or web server in the path logs them:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs).

### When the server runs on a compromised host

An attacker may run the server on a host they took over. Everything then sits in one install
folder, wherever `Covenant.dll` was placed (or `/app` in a container): `Data/covenant.db`,
`Data/Logs/covenant.log`, `Data/Downloads/`, `Data/Temp/`, `Data/Launchers/`,
`Data/Listeners/<GUID>/`, `Data/appsettings.json` with its generated key, and
`Data/covenant-dev-private.pfx` and `covenant-dev-public.cer`, as listed under Server and client
state. Nothing goes under a home folder or the system temp folder. The host listens on port 7443
for the web interface and on each listener's port, 80 by default. The first operator's name and
password may be in the shell history or a service definition, as `-u` and `-p` or the
`COVENANT_USERNAME` and `COVENANT_PASSWORD` variables.

## Attribution

Framework attribution. How distinctive each artifact is follows from the source; how often
operators change it is an inference, since Covenant keeps no record of it.

- **Strong, if left at the default:** the profile's set of three `/en-us/*.html` paths with the
  `Server: Microsoft-IIS/7.5` header, the "Hello World!" page and the fixed `i=`, `data=` and
  `session=` POST body; the cookie `SESSIONID=1552332971750`; the pipe name `gruntsvc`; file names
  that carry the template name (`GruntHTTP.exe`, `GruntSMB.exe`, `GruntHTTP.bin`, `Brute.exe`);
  a leftover LSASS dump named `C:\WINDOWS\Temp\debug<999-9998>.bin` from `SafetyKatz`;
  the prefilled persistence values `Evil Persistence` and `Updater`; on the operator side, the
  `CN=Covenant` certificate on port 7443, the `Data/` folder layout with `covenant.db`, and the
  listener certificate password `CovenantDev`. All of these are editable options, so their absence
  says nothing; that a careful operator replaces the network profile is an inference.
- **Weak alone:** the launcher command shapes (`-Sta -Nop -Window Hidden -EncodedCommand`,
  `InstallUtil.exe /U`, `msbuild.exe` with an inline task, `regsvr32 /u /s /i:... scrobj.dll`,
  `wmic os get /format:`), which other tools share; the Chrome 41 User-Agent; the allowance of
  TLS 1.0 and 1.1 on a listener.

AI-driven operation. Covenant has no AI or MCP surface at this commit. Its records (`GruntCommands`
with the issuing operator's `UserId`, `Events`, the log) look the same whoever typed the command,
and nothing distinguishes an AI-issued action from a person's, on the server or on the victim. A
program driving Covenant would have to use the REST API or the web interface with an operator
account; tying an account to an AI would need evidence from outside Covenant.

## Confidence

- High for every path, default and field cited above: each was read at the commit's source line.
- Not determined: what the tagged `v0.6` build writes (only its changelog entry was read,
  `CHANGELOG.md`); the code of the submodule libraries (SharpSploit, SharpDump, SharpSC and the
  rest, listed in `.gitmodules`), and so the registry key `PersistAutorun` writes, the WMI object
  names, the dump file name and what `SharpSC` installs; the table names in a created
  `covenant.db` and whether deleting an implant cascades to its commands
  (`Covenant/Models/CovenantContext.cs`, `Covenant/Core/CovenantService.cs`); whether NLog creates
  the `Logs` folder and the time zone of its `${longdate}` (`Covenant/Covenant.cs`); which
  configuration source wins when an environment variable repeats an `appsettings.json` key
  (`Covenant/Covenant.cs`); which launchers work for `Brute` on Linux and macOS
  (`Covenant/Core/DbInitializer.cs`, `Covenant/Models/Launchers/`).
- Not determined, and needing documentation not read here: which Windows events each action
  above causes; the linked OS map holds that.
