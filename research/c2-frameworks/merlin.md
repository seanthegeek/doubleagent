# Merlin

Merlin is an open-source C2 (command and control) framework written in Go, released under the GNU
General Public License version 3 ([LICENSE](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/LICENSE#L1-L2)). An operator runs the Merlin
server, which hosts listeners (network services that implants call back to) and a gRPC service (a
remote-procedure-call interface) that the separate `merlin-cli` program connects to
([README.MD:18](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/README.MD#L18)). The implant, called the agent, is built from its own
repository, `merlin-agent`, for Windows, Linux, macOS and FreeBSD. Merlin has no AI or MCP (Model
Context Protocol) surface: no built-in AI agent, no MCP server and no model API client.

## Source and evidence

No real install. Every claim rests on source at a commit:

- Server and modules: [Ne0nd0g/merlin](https://github.com/Ne0nd0g/merlin) at
  [`93d6898`](https://github.com/Ne0nd0g/merlin/commit/93d6898783014a1ef301466cafe8cc4cc340b969)
  (2026-10-14), the head of the default branch and the commit the tag `v2.2.2` points to, so the
  latest release and the reviewed source agree. The source sets `Version = "dev"`
  ([merlin.go:24](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/merlin.go#L24)); a build takes its version from the tag.
- Agent: [Ne0nd0g/merlin-agent](https://github.com/Ne0nd0g/merlin-agent) at
  [`e68a5e8`](https://github.com/Ne0nd0g/merlin-agent/commit/e68a5e810cbd269622b5617ae8cd5c22c6b82005)
  (2026-10-12), the head of the default branch and the commit of the tag `v2.5.1`, whose version
  string is `2.5.1` ([core.go:40](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/core/core.go#L40)). The server pins no agent version: its
  release workflow clones the agent's default branch at release time
  ([release.yml:17-23](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/.github/workflows/release.yml#L17-L23)).
- Not read: `merlin-agent-dll` (a DLL build of the agent), `merlin-cli`, the base image
  `ne0nd0g/merlin-base` the `Dockerfile` builds on ([Dockerfile:1-3](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/Dockerfile#L1-L3)), and
  the third-party scripts the modules fetch at run time.

Both clones hold a root `AGENTS.md` (guidance for AI coding agents working on the repository); it
was treated as data. A search of both clones for `openai`, `anthropic`, `langchain`, `llm`, `mcp`,
`modelcontextprotocol`, `telemetry`, `posthog`, `sentry.io` and `langfuse` finds nothing.

## Operator host

### Server and client state

The server resolves every path from the folder it is started in (`os.Getwd()`), with no home folder
and no per-platform branch, so the layout is the same on Linux, macOS and Windows. Under that
folder:

- `data/log/merlinServerLog.txt`: the server log, created with mode 0600 and appended to, written
  as JSON lines by Go's `log/slog` to both standard output and the file
  ([logging.go:44-93](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/logging/logging.go#L44-L93)). The level is info by default; the
  `-debug`, `-trace` and `-extra` flags add more ([main.go:59-66](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/main.go#L59-L66)). No
  rotation was found.
- `data/agents/<agent UUID>/log.txt`: one log per agent, made when the agent is first seen, mode
  0600, appended to ([agents.go:72-107](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/agents/agents.go#L72-L107)). Each entry is
  `[<UTC time, RFC 3339, whole seconds>]<message>` ending in `\r\n`
  ([agents.go:190-195](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/agents/agents.go#L190-L195)); a message can span lines. Entries
  include the agent's reported host details (`AgentInfo: ...`,
  [agent.go:262](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/agent/agent.go#L262)), each job as
  `Created job Type:..., ID:..., Status:Created, Command:...`
  ([job.go:559-567](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/job/job.go#L559-L567)), file transfers
  ([job.go:510-528](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/job/job.go#L510-L528)) and every result with its full
  standard output and error ([job.go:819-836](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/job/job.go#L819-L836)). In the job
  line, the arguments of a shell or run command are cut to 30 characters
  ([job.go:496-506](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/job/job.go#L496-L506)). No operator name is recorded: the
  server has no operator accounts.
- `data/agents/<agent UUID>/<file name>`: files the agent uploaded to the server, named by the base
  name of the path on the target and written with mode 0600
  ([job.go:612-639](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/job/job.go#L612-L639)).
- `data/x509/server.crt` and `server.key`: the paths an HTTPS, HTTP/2 or HTTP/3 listener offers by
  default ([http.go:441-448](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/http.go#L441-L448)). The server reads them and
  never writes them; the repository ships only a README there
  ([README.MD](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/x509/README.MD#L1-L2)).
- `data/modules/` (the module definitions, JSON files that tell the agent what to run) and
  `data/src/` (third-party source, including the SharpGen submodule) are inputs
  ([module.go:79-87](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/module.go#L79-L87),
  [sharpgen.go:165](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/modules/sharpgen/sharpgen.go#L165)).
- `sharpgen.exe`: the `sharpgen` command tells the SharpGen compiler to write the .NET assembly it
  builds to this name in the working folder ([agent.go:574-586](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/agent.go#L574-L586),
  [sharpgen.go:91-99](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/modules/sharpgen/sharpgen.go#L91-L99)); no code that removes it was
  found. The donut module writes its output file wherever the operator names
  ([donut.go:60-62](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/modules/donut/donut.go#L60-L62)).
- `data/temp/v<version>/<commit>/`: where the server's `Makefile` puts the server binaries it
  builds, named `merlinServer-<OS>-<arch>`
  ([Makefile:5-7](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/Makefile#L5-L7), [Makefile:36](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/Makefile#L36)); `.gitignore` lists
  `data/agents`, `data/temp` and `data/log` ([.gitignore:2-4](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/.gitignore#L2-L4)).
- A release is a 7-Zip archive per platform, `merlinServer-<OS>-<arch>.7z`, encrypted with the
  password `merlin`, holding the server binary, `data/modules`, `data/x509`, `data/src` and
  `data/bin`, into which the workflow copies the agent builds (`merlinAgent-*`) and the
  `merlinCLI-*` binaries ([release.yml:64-77](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/.github/workflows/release.yml#L64-L77),
  [release.yml:93-99](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/.github/workflows/release.yml#L93-L99)).

The server keeps no database. Agents, jobs, listeners, clients and messages live in in-memory
repositories ([memory.go:41-52](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/agents/memory/memory.go#L41-L52),
[rpc.go:116-124](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/rpc.go#L116-L124)) and are lost at a restart; the two logs and
the uploaded files are the only lasting record of what operators did. `data/README.MD` still lists
a `db` folder ([README.MD:7](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/README.MD#L7)), but no code creates one.

The `Dockerfile` has no Compose file beside it and declares no volume. Its comment gives the run
command `docker run -p 50051:50051 -p 443:443 -v ~/merlin:/opt/merlin/data merlin-server:latest`,
a bind mount of the host's `~/merlin` over `/opt/merlin/data`, with the working folder
`/opt/merlin` and the entry point `./merlinServer-Linux-x64 -addr 0.0.0.0:50051`
([Dockerfile:9-17](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/Dockerfile#L9-L17)). `~/merlin` is the comment's example, not a default of
the software.

The operator's client, `merlin-cli`, is in another repository that was not read; its settings,
history and paths on the operator's machine are not determined.

### AI and MCP surfaces

None found. Neither clone contains an MCP server, a model API client or AI prompts; the search
terms are listed under Source and evidence.

### Credentials and secrets

- Operator password: the server's `-password` flag, default `merlin`, a single shared password
  with no user names ([main.go:38](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/main.go#L38)). It is held in memory and checked on every
  call ([rpc.go:272-296](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/rpc.go#L272-L296)). It is visible in the process
  command line and shell history when given; the Docker entry point passes none, so the default
  applies there unless the operator appends one. A wrong password is written to the server log
  with its text at debug level, and without it at warn level
  ([rpc.go:293-294](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/rpc.go#L293-L294)).
- gRPC TLS: `-tlsKey`, `-tlsCert` and `-tlsCA` name files, and `-secure` requires client
  certificates ([main.go:39-42](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/main.go#L39-L42)). Without them the server makes a 4096-bit
  RSA key and a certificate with the organization `Merlin`, valid 371 days, in memory only, and
  logs `Created new TLS certificate` with its subject and dates
  ([rpc.go:585-617](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/rpc.go#L585-L617)).
- Listener secrets: each listener's pre-shared key (PSK, the secret that encrypts agent traffic)
  defaults to `merlin` ([http.go:161](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/listeners/http/http.go#L161),
  [smb.go:191](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/listeners/smb/smb.go#L191)), and each HTTP listener gets a random JWT
  signing key ([http.go:437](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/http.go#L437)). Both are held in memory; option
  values may reach the log at debug levels.
- Files: `data/x509/server.key`, and any `-tlsKey` file. The per-agent logs hold target host and
  user details and whatever credentials a command printed.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Working folder | the folder the server starts in | all of `data/` (logs, agent files, default certificate paths, modules), `sharpgen.exe` | no home path; the start folder decides | [logging.go:48-53](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/logging/logging.go#L48-L53), [agents.go:75-80](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/agents/agents.go#L75-L80), [http.go:441-448](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/http.go#L441-L448) |
| Command-line flags | `-tlsKey`, `-tlsCert`, `-tlsCA`, `-dotnetBin` | the gRPC TLS files and the `dotnet` program SharpGen uses; no store | none | [main.go:37-47](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/main.go#L37-L47) |
| Docker bind mount | `-v <host folder>:/opt/merlin/data` | `data/` to the host folder (`~/merlin` in the comment's example) | `/opt/merlin/data` | [Dockerfile:9-15](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/Dockerfile#L9-L15) |
| Environment variables | none | the server reads none; a search for `Getenv`, `LookupEnv`, `UserHomeDir` and `UserConfigDir` over `main.go` and `pkg/` finds no store setting | none | [main.go:37-47](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/main.go#L37-L47) |

The working folder in effect shows in a service unit's `WorkingDirectory=`, the shell history of
the start, or the container's `WORKDIR`.

### Logs and temp files

The logs are under Server and client state. The server makes no temporary files: no `TempDir`,
`CreateTemp` or `MkdirTemp` call exists in `main.go` or `pkg/` outside tests (the only hits are
`t.TempDir()` in three `_test.go` files). Build output goes to `data/temp/`
(above) and, for the agent's `Makefile`, to `bin/v<version>/<commit>/` in the agent's source
folder ([Makefile:19](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L19)).

## Victim host

### Files written

The agent is a single Go binary and writes no configuration file: its settings are compiled in with
Go linker `-X` flags ([Makefile:30-75](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L30-L75)).

- Agent binary: `merlinAgent-Windows-x64.exe` (and `merlinAgent-Windows-x64-Debug.exe`),
  `merlinAgent-Linux-x64`, `-Linux-arm`, `-Linux-arm64`, `-Linux-mips`, `-FreeBSD-x64`,
  `-Darwin-x64` and `-Darwin-arm64`, or plain `merlinAgent` from the default target
  ([Makefile:3-16](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L3-L16), [Makefile:100](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L100),
  [Makefile:106-110](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L106-L110)). The prefix is the `MAGENT` build variable, and the
  operator can rename the file when delivering it. The Windows build is linked as a GUI program
  (`-H=windowsgui`), so it opens no console window; the Debug build is not
  ([Makefile:75](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L75)).
- Uploads: the agent's `download` command writes a file the server sends to the path the operator
  gives, mode 0600 ([download.go:70](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/download.go#L70)).
- Credential dump (the `Minidump` module, Windows): the agent enables `SeDebugPrivilege`, opens the
  target process (default `lsass.exe`) and writes the dump to a temporary file named `<random>.tmp`
  in `tempLocation` or, when that is empty, Go's `os.TempDir()`; the module's help names the first
  non-empty of `%TMP%`, `%TEMP%`, `%USERPROFILE%` or the Windows folder. The file is read, sent to
  the server and removed when the function returns; an agent killed during the dump leaves it
  ([minidump.json:15-17](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/go/credentials/minidump.json#L15-L17),
  [exec_windows.go:588-629](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/exec_windows.go#L588-L629)).
- Linux modules that fetch a script with `wget` or `curl` into `/tmp` and run it:
  `/tmp/mimipenguin.sh` ([MimiPenguin.json:18](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/credentials/MimiPenguin.json#L18)),
  `/tmp/swap_digger.sh` ([SwapDigger.json:31-45](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/credentials/SwapDigger.json#L31-L45)),
  `/tmp/update.sh` for LinEnum ([LinEnum.json:26-37](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/privesc/LinEnum.json#L26-L37)),
  `/tmp/prank.sh` ([Prank.json:17](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/troll/Prank.json#L17)) and
  `/tmp/arox.py` ([arox.json:20](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/python/pivoting/arox.json#L20)). The
  SwapDigger and LinEnum commands end with `rm` of their script; the others leave it.
- Linux process hiding (the `libprocesshider` module): downloads `/tmp/libprocesshider.c`, compiles
  it with `gcc` to `/usr/local/lib/libprocesshider.so`, appends that path to `/etc/ld.so.preload`
  and removes the `.c` file; by default it hides the agent's own process
  ([libprocesshider.json:16-22](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/evasion/libprocesshider.json#L16-L22)).
- Windows module defaults that name a file: `Invoke-DCOMPowerPointPivot` writes
  `c:\Windows\Temp\NiceFile.ppam`
  ([Invoke-DCOMPowerPointPivot.json:18](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/lateral/dcom/Invoke-DCOMPowerPointPivot.json#L18)),
  `LaZagneForensic` copies into `C:\temp`
  ([LaZagneForensic.json:16](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/credentials/LaZagneForensic.json#L16)),
  and `Grouper` writes `C:\temp\gporeport.xml`
  ([Grouper.json:17](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/lateral/gpo/Grouper.json#L17)).
- Anti-forensic commands: `sdelete` overwrites a file in 1 MiB chunks and then deletes it
  ([native.go:291-371](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/native.go#L291-L371)), and `touch` sets a file's access and
  modification times to another file's modification time
  ([native.go:377-405](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/native.go#L377-L405)).
- Linux in-memory run (`memfd`): the agent makes an anonymous in-memory file with
  `memfd_create` and an empty name and runs it from `/proc/<agent PID>/fd/<n>`; nothing is
  written to a path ([memfd_linux.go:57-65](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/memfd_linux.go#L57-L65),
  [memfd_linux.go:98-103](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/memfd_linux.go#L98-L103)).

The Windows PowerShell modules do not ship their scripts to the target: each module's command line
has the target download the script itself (see Network defaults). What those third-party scripts
write was not read.

### Persistence

The agent has no persistence of its own. The modules that add it:

| Module | Platform | What it leaves | Default | Source |
| --- | --- | --- | --- | --- |
| `CrontabPersistence` | Linux | a line appended to the user's crontab through `(crontab -l 2>/dev/null; echo "<schedule> <command>") \| crontab -` | schedule `* * * * *` (every minute), command `/bin/sh -c` | [CrontabPersistence.json:16-23](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/persistence/CrontabPersistence.json#L16-L23) |
| `ShellProfilePersistence` | Linux | the command appended to a shell profile | `~/.bashrc` | [ShellProfilePersistence.json:16-23](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/persistence/ShellProfilePersistence.json#L16-L23) |
| `libprocesshider` | Linux | `/usr/local/lib/libprocesshider.so` listed in `/etc/ld.so.preload`, loaded into every new process | file name `libprocesshider` | [libprocesshider.json:16-22](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/linux/x64/bash/evasion/libprocesshider.json#L16-L22) |
| `Create-HotKeyLNK` | Windows | a shortcut (`.lnk`) bound to a hot key | the JSON sets no value; the help text says the TaskBar folder, Internet Explorer as program and icon, and `CTRL+C` | [Create-HotKeyLNK.json:15-20](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/persistence/Create-HotKeyLNK.json#L15-L20) |
| `Invoke-ADSBackdoor` | Windows | a script in an NTFS alternate data stream (a hidden second stream of a file), called through a `CurrentVersion\Run` registry value, in the module description's words | none | [Invoke-ADSBackdoor.json:16-19](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/persistence/Invoke-ADSBackdoor.json#L16-L19) |
| `Add-RemoteRegBackdoor` | Windows | registry permissions that let a trustee read the machine account hash remotely | trustee the current user, computer the local host | [Add-RemoteRegBackdoor.json:15-20](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/persistence/Add-RemoteRegBackdoor.json#L15-L20) |

Every value above is a module option the operator can change. The exact registry paths and file
names the Windows scripts write are in the third-party scripts and were not read.

### Services, named pipes and processes

- Process: the agent runs under its file name. On Windows the `shell` command starts the program in
  `COMSPEC` with `/c` (or `-Command` when `COMSPEC` names PowerShell), or `cmd.exe /c` when
  `COMSPEC` is unset ([shell_windows.go:31-46](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/shell_windows.go#L31-L46)); on Linux,
  macOS and FreeBSD it starts `/bin/sh -c <command>`
  ([shell_linux.go:33](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/shell_linux.go#L33),
  [shell_darwin.go:33](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/shell_darwin.go#L33),
  [shell_freebsd.go:33](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/shell_freebsd.go#L33)). Either way the shell's parent is the
  agent.
- Spawn-to (a sacrificial process started only to receive injected code): the `createProcess`,
  `donut` and `SharpGen` modules default to `C:\WIndows\System32\dllhost.exe`, with the capital
  `I` as the source spells it
  ([createProcess.json:16](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/go/exec/createProcess.json#L16),
  [donut.json:34](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/go/exec/donut.json#L34),
  [SharpGen.json:27](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/csharp/misc/SharpGen.json#L27),
  [agent.go:560-565](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/services/rpc/agent.go#L560-L565)). The agent starts it suspended,
  with a hidden window and its output sent to anonymous pipes, as its child (through
  `CreateProcessAsUser` when it holds a stolen token)
  ([exec_windows.go:311-372](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/exec_windows.go#L311-L372)). The `spawnto` option
  changes it.
- Shellcode injection defaults to method `self`, the agent's own process
  ([shellcodeInjection.json:17](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/go/exec/shellcodeInjection.json#L17)).
  .NET assemblies load into the agent's own process, runtime `v4` unless given
  ([clr_windows.go:105-110](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/clr_windows.go#L105-L110)).
- PowerShell modules start `powershell.exe -nop -w 0` with an `IEX ... DownloadString(...)` command
  line ([Invoke-ADSBackdoor.json:20-30](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/persistence/Invoke-ADSBackdoor.json#L20-L30));
  the generic `powershell` module defaults to `-Version 2.0` and `-WindowStyle Hidden`
  ([powershell.json:16-19](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/exec/powershell.json#L16-L19)).
- Services: no service is installed by the agent. The `Invoke-WMILM` lateral-movement module
  defaults to technique `Service` over `DCOM` with the name `WinUpdate`, which the module passes as
  the service name to techniques that need one
  ([Invoke-WMILM.json:16-19](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/lateral/wmi/Invoke-WMILM.json#L16-L19)).
  `Invoke-DCOM` defaults to the `MMC20.Application` method, command `calc.exe` and computer
  `127.0.0.1` ([Invoke-DCOM.json:16-18](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/lateral/dcom/Invoke-DCOM.json#L16-L18)).
- Named pipes: an agent built with the `smb` tag links to other agents over a Windows named pipe,
  `\\<host>\pipe\<name>` ([smb_windows.go:46](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/smb_windows.go#L46)). The server's SMB
  listener offers the pipe name `merlinpipe` by default
  ([smb.go:184-194](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/listeners/smb/smb.go#L184-L194)); the agent has none of its own, and
  its messages use `\\.\pipe\merlin` and `merlinPipe` as examples
  ([smb_windows.go:145-148](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/clients/smb/smb_windows.go#L145-L148),
  [link.go:82](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/link.go#L82)). The agent prints a started pipe as
  `\\.\pipe\<name>` ([listener.go:125](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/commands/listener.go#L125)).

### Network defaults

Agent build defaults, each a `Makefile` variable or a command-line flag of the agent
([Makefile:30-68](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/Makefile#L30-L68), [main.go:52-122](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/main.go#L52-L122),
[main.go:128-149](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/main.go#L128-L149)):

| Setting | Default | Variable |
| --- | --- | --- |
| Server URL | `https://127.0.0.1:443` | `URL` |
| Protocol | `h2` (HTTP/2 over TLS) | `PROTO` |
| User-Agent | `Mozilla/5.0 (Windows NT 6.1; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/40.0.2214.85 Safari/537.36` | `USERAGENT` |
| Pre-shared key | `merlin` | `PSK` |
| Check-in | sleep `30s`, plus up to 3000 milliseconds of random skew; up to 4096 random padding bytes per message; 7 failed tries before it quits; no kill date | `SLEEP`, `SKEW`, `PAD`, `RETRY`, `KILLDATE` |
| Message encoding and login | transforms `jwe,gob-base`; authentication `opaque` | `TRANSFORMS`, `AUTH` |
| TLS certificate check | off (`secure` is `false`) | `SECURE` |
| Peer-to-peer address | `127.0.0.1:4444` in the `Makefile`, `127.0.0.1:7777` in `main.go` | `ADDR` |
| Host header, JA3 and parrot (a chosen TLS handshake shape) | empty | `HOST`, `JA3`, `PARROT` |

- Requests: always an HTTP `POST` to the URL with
  `Content-Type: application/octet-stream; charset=utf-8` and `Authorization: Bearer <JWT>` (a
  signed JSON Web Token), plus any extra headers
  ([http.go:358-373](https://github.com/Ne0nd0g/merlin-agent/blob/e68a5e810cbd269622b5617ae8cd5c22c6b82005/clients/http/http.go#L358-L373)). The content type and the bearer form are
  not settings.
- Server answers: the listener returns HTTP 404 with an empty body to any method but `POST`, to any
  other content type, and to a missing or non-`Bearer eyJ` authorization header
  ([handler.go:82-101](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/handler.go#L82-L101),
  [handler.go:152-169](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/handler.go#L152-L169)), and it logs a warning when a
  request carries the default User-Agent with one trailing space
  ([handler.go:88-91](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/handler.go#L88-L91)).
- Listener defaults: interface `127.0.0.1`, port 80 for HTTP and h2c (HTTP/2 without TLS) and 443
  otherwise, URL path `/`, a random JWT key and one minute of leeway
  ([http.go:429-439](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/http.go#L429-L439)). The peer-to-peer listeners default
  to TCP port 7777 and UDP port 4444 on `127.0.0.1`
  ([tcp.go:195-196](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/listeners/tcp/tcp.go#L195-L196),
  [udp.go:194-195](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/listeners/udp/udp.go#L194-L195)).
- Listener certificate: when `data/x509/server.crt` is missing, the server makes a certificate in
  memory for that run: RSA 4096, an empty subject, a random serial, a start date on a random day in
  the past 360 days and an end date two years later
  ([http.go:538-554](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/http.go#L538-L554),
  [tls.go:46-113](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/tls.go#L46-L113)). It also checks whether its certificate is
  the testing certificate Merlin once distributed, by SHA-256 fingerprint, and logs a note if so
  ([tls.go:143-166](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/tls.go#L143-L166),
  [http.go:556-565](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/pkg/servers/http/http.go#L556-L565)).
- gRPC port: `127.0.0.1:50051` by default ([main.go:37](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/main.go#L37)), `0.0.0.0:50051` in the
  Docker image; its fallback certificate names the organization `Merlin` (Credentials and secrets).
- Module downloads from the target: the PowerShell modules run
  `IEX (New-Object Net.WebClient).DownloadString('<URL>')` against a third-party script on
  `raw.githubusercontent.com` (for example
  [Invoke-ADSBackdoor.json:25](https://github.com/Ne0nd0g/merlin/blob/93d6898783014a1ef301466cafe8cc4cc340b969/data/modules/windows/x64/powershell/persistence/Invoke-ADSBackdoor.json#L25)),
  and the Linux modules use `wget` or `curl` against `raw.githubusercontent.com` or
  `gist.githubusercontent.com` (Files written).

### What the operating system records

- Agent and shell starts, spawn-to processes and PowerShell module command lines:
  [Process creation](../offensive-frameworks.md#process-creation).
- PowerShell module scripts: [Script execution](../offensive-frameworks.md#script-execution).
- SMB peer-to-peer pipes: [Named pipes](../offensive-frameworks.md#named-pipes).
- The minidump temporary file and module output files:
  [File creation](../offensive-frameworks.md#file-creation) and
  [Temp directories](../offensive-frameworks.md#temp-directories).
- Crontab, `~/.bashrc`, `/etc/ld.so.preload` and Run-key persistence:
  [Persistence locations](../offensive-frameworks.md#persistence-locations).
- A service made through `Invoke-WMILM`:
  [Service install](../offensive-frameworks.md#service-install).
- Commands run through `/bin/sh -c` are not typed into an interactive shell:
  [Shells](../offensive-frameworks.md#shells).
- Agent check-ins seen by a proxy or web server in the path:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs); module script
  downloads: [DNS queries](../offensive-frameworks.md#dns-queries).
- The agent binary having run: [Execution records](../offensive-frameworks.md#execution-records).

### When the server runs on a compromised host

The folder the server was started from holds `data/log/merlinServerLog.txt`,
`data/agents/<agent UUID>/log.txt` with every command result, the files taken from targets beside
it, any `data/x509` key pair, possibly `sharpgen.exe`, and from a release archive the
`data/bin/merlinAgent-*` and `merlinCLI-*` binaries. The server binary is
`merlinServer-<OS>-<arch>` and listens on port 50051 for operators. It writes no temporary files and
nothing under a home folder; in Docker, the host folder bound to `/opt/merlin/data` holds the same
`data/` tree. In-memory state (the agent list, queued jobs, listener settings) is gone once the
process stops.

## Attribution

Framework attribution. How often operators change a value is an inference throughout.

| Artifact | Where | How distinctive | Changeable | Changed often (inference) |
| --- | --- | --- | --- | --- |
| `merlinAgent-*` file names | victim | high when kept | yes (`MAGENT`, renaming) | likely |
| `POST` with `application/octet-stream; charset=utf-8` and `Bearer eyJ...` | network | high as a pair | no | not applicable |
| Empty HTTP 404 to `GET` and to any request without that content type and bearer token | network | high as behavior | no | not applicable |
| Chrome 40 User-Agent on Windows 6.1 | network | medium: an old browser string | yes (`USERAGENT`) | sometimes |
| Spawn-to `C:\WIndows\System32\dllhost.exe`, started suspended with a hidden window by the agent | victim | medium: the spelling is a fixed module string | yes (`spawnto`) | sometimes |
| Named pipe `merlinpipe` | victim | high when kept | yes | likely |
| `WinUpdate` service from `Invoke-WMILM` | victim | low: a generic name | yes | sometimes |
| `/usr/local/lib/libprocesshider.so` in `/etc/ld.so.preload` | victim | medium: a public tool, not Merlin's own | yes | sometimes |
| gRPC certificate with organization `Merlin`; listener certificate with an empty subject | network | high and medium | yes (supply certificates) | sometimes |
| `data/log/merlinServerLog.txt`, `data/agents/<UUID>/log.txt` | operator | high | no (the folder moves with the start folder) | not applicable |

The agent is a stripped Go binary built with `-trimpath`, which alone points to no framework.

AI-driven operation. Merlin has no AI or MCP surface at these commits, and nothing in the server
log, the per-agent logs or the agent's traffic shows whether a person or an AI program issued a
command: all commands arrive over the same gRPC interface with one shared password and no operator
name. A victim host would show nothing different. Any AI involvement would have to be shown from the
operator's own machine (for example, a program driving `merlin-cli`), which this source does not
cover.

## Confidence

- High: the server's file layout, log formats, defaults and the agent's build and network defaults,
  each read from the writer code at the commits above.
- Medium: the Windows persistence and lateral-movement effects, taken from module option text and
  descriptions; the third-party scripts that do the work were not read.
- Not determined: the time format of the server log, which Go's `slog` JSON handler sets
  (`pkg/logging/logging.go` sets no time option); `merlin-cli`'s storage on the operator host
  (repository not cloned); `merlin-agent-dll`'s file names and behavior (not cloned); the contents
  of the `merlin-base` image; the registry values and files the downloaded PowerShell scripts write;
  the agent built for macOS beyond the shared defaults (`commands/shell_darwin.go` was the only
  macOS-specific file read).
