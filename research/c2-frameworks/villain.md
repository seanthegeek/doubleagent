# Villain

Villain is an open-source C2 (command and control: the server an attacker uses to send commands to
compromised machines and collect the results) framework written in Python by Panagiotis Chartas
(t3l3machus), licensed under Creative Commons Attribution-NonCommercial-NoDerivatives 4.0 with an
added contribution clause ([LICENSE.md:1-4](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/LICENSE.md#L1-L4)). It has no compiled implant
(the program an attacker leaves running on a victim). Instead it generates one-line commands, which
the source calls payloads, that the operator pastes into a shell on the target: either a reverse
shell (a shell on the victim that connects out to the attacker over a raw TCP connection) or a
HoaxShell beacon, an HTTP loop that polls the Villain server for commands, named after the author's
earlier [hoaxshell](https://github.com/t3l3machus/hoaxshell) project
([powershell_iex.py:5-10](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_iex.py#L5-L10)).
Several operators can link their Villain instances as "siblings" (peer team servers that share
sessions). Villain has no AI or MCP (Model Context Protocol, the interface AI agents use to call
tools) surface.

## Source and evidence

No real install. Every claim rests on the source of
[t3l3machus/Villain](https://github.com/t3l3machus/Villain) at commit
[`87e5dd1`](https://github.com/t3l3machus/Villain/commit/87e5dd18927febcd0fbad91bb1ebc10583be1766),
dated 2025-05-21, read without building or running it. The version string at that commit is
`2.2.1` ([settings.py:20-21](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L20-L21)). The clone is shallow and holds no
tags, so whether a release tag differs from this commit in what it writes was not determined. The
clone holds no `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `.claude/`, `.mcp.json` or
`copilot-instructions.md` file. What Python's `os.path.expanduser` does is taken from the
[os.path documentation](https://docs.python.org/3/library/os.path.html) (fetched 2026-12-13).

## Operator host

### Server and client state

Villain is one program, `Villain.py` with the `Core/` package, which is both the team server and
the console; there is no separate client. It writes one folder under the home of the account that
runs it, `~/.local/Villain_meta/`, and creates it whenever `Core/logging.py` is imported, so it
exists after any start even if no payload was ever generated
([logging.py:79-83](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L79-L83),
[villain_core.py:15](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L15)). The source has a Unix and a Windows string for
the folder, and they are identical
([settings.py:103-106](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L103-L106),
[logging.py:12](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L12)), so the path is `~/.local/Villain_meta/` on Linux and
macOS and `%USERPROFILE%\.local\Villain_meta\` on Windows (written with a forward slash in the
code).

The folder holds one file, `hoaxshell_generated_implants.txt`
([logging.py:17](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L17)). Each time the operator generates a HoaxShell payload, one
line is appended to it and never rewritten
([logging.py:22-33](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L22-L33),
[villain_core.py:103-104](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L103-L104)). Reverse-shell payloads add nothing.
The line has the form `"<id>" : <dict>,`, where the dictionary is printed by Python's `str()`, so it
uses single quotes and `True` or `False` and is not JSON. The `<id>` is three six-digit hexadecimal
parts joined by `-` ([villain_core.py:85-89](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L85-L89)). The dictionary has
these keys, in this order ([villain_core.py:93-101](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L93-L101)):

| Key | Type | Values |
| --- | --- | --- |
| `OS Type` | string | `Windows` or `Linux` |
| `constraint_mode` | boolean | `True` for the types listed in [villain_core.py:36](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L36) |
| `frequency` | number | the template's poll interval: `0.8`, or `1` for the `cmd-curl` types |
| `exec_outfile` | boolean | `True` for the `ps-outfile` types ([villain_core.py:37](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L37)) |
| `payload_type` | string | `cmd-curl`, `cmd-curl-ssl`, `ps-iex`, `ps-iex-cm`, `ps-iex-ssl`, `ps-iex-cm-ssl`, `ps-outfile`, `ps-outfile-cm`, `ps-outfile-cm-ssl`, `sh-curl`, `sh-curl-ssl` |
| `Shell` | string | `cmd.exe`, `powershell.exe` or `unix` |
| `iface` | string | the `lhost` value the operator typed: the address or name targets call back to |

The file has no timestamp, no target name and no command or output. At start Villain reads it back
by wrapping the lines in braces and parsing them with `ast.literal_eval`, so payloads generated in
an earlier run still authenticate when their beacons call in
([logging.py:41-57](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L41-L57),
[villain_core.py:581-596](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L581-L596)). The writer guards the file with a
plain flag rather than a lock and ignores every error, so two Villain processes on one home can
interleave or lose lines ([logging.py:24-37](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L24-L37)). The console command
`purge` deletes the file, not the folder, after a yes-or-no prompt
([Villain.py:1189-1199](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L1189-L1199),
[logging.py:67-75](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/logging.py#L67-L75)); it is the only removal in the source.

Everything else lives in memory only: the session list, the command queue for each session,
command output, the sibling servers and the server's own identifier. The only other file writes in
`Villain.py` and `Core/` are the `--update` path, which rewrites Villain's own source files in its
install folder ([Villain.py:427-460](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L427-L460)). The install folder is wherever the
operator put the checkout; `Core/common.py` finds the templates relative to its own file
([common.py:62](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/common.py#L62), [villain_core.py:188](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L188)), and
it holds `Villain.py`, `Core/`, `requirements.txt` and the third-party script
`Core/resources/external/scripts/Invoke-ConPtyShell.ps1`.

### AI and MCP surfaces

None found. `git grep` over the Python files for `openai`, `anthropic`, `llm`, `langchain`, `mcp`,
`claude`, `ollama` and `gpt` finds nothing.

### Credentials and secrets

- `~/.local/Villain_meta/hoaxshell_generated_implants.txt` is a secret store: each `<id>` is the
  value a HoaxShell beacon must send in its `Authorization` header, so the file lists live beacon
  secrets, and its `iface` values are the operator's callback address
  ([settings.py:52-53](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L52-L53),
  [villain_core.py:1188-1189](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1188-L1189)).
- The HTTPS certificate and key are files the operator made elsewhere and passes with `-c` and
  `-k`; Villain neither generates nor copies them, and the settings file only carries an
  `openssl req` hint in a comment ([Villain.py:26-27](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L26-L27),
  [settings.py:55-58](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L55-L58)).
- The team server has no password in the source read. By default it asks the operator to approve
  each connecting sibling; `-i` (`--insecure`) accepts any sibling without asking
  ([Villain.py:25](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L25), [settings.py:35-37](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L35-L37)). The
  sibling key exchange was not traced.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Home lookup on Linux and macOS | `HOME` | `.local/Villain_meta/`, through `os.path.expanduser("~")`, which uses `HOME` when set and otherwise the password database | the home | [settings.py:105](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L105); [os.path documentation](https://docs.python.org/3/library/os.path.html) (fetched 2026-12-13) |
| Home lookup on Windows | `USERPROFILE` | the same folder; Python uses `USERPROFILE` when set, otherwise `HOMEDRIVE` with `HOMEPATH`, and since Python 3.8 never `HOME` | the user profile | [settings.py:106](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L106); [os.path documentation](https://docs.python.org/3/library/os.path.html) (fetched 2026-12-13) |
| Checkout folder | location of `Villain.py` | the templates and scripts Villain reads, and the files `--update` rewrites | none (no fixed install folder) | [common.py:62](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/common.py#L62), [Villain.py:427](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L427) |

No Villain-specific environment variable exists: `getenv` and `environ` appear in `Villain.py` and
`Core/` only inside one payload template's text. The command-line flags change ports and the
certificate files, not any store ([Villain.py:21-30](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L21-L30)). There is no
Compose file, no registry value and no XDG lookup.

### Logs and temp files

Villain writes no log file. Both HTTP servers silence Python's request log by overriding
`log_message` ([villain_core.py:1364-1365](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1364-L1365),
[villain_core.py:3239-3240](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3239-L3240)), and messages go only to the
console. The console uses Python's `readline` for completion but writes no history file (no
`write_history_file` call in the source), so typed commands survive only in the terminal's own
scrollback or a terminal logger outside the tool. A search for `tempfile`, `mkstemp`, `mkdtemp`,
`/tmp/` and `/dev/shm` finds no temporary file on the operator side.

## Victim host

Villain's payloads support Windows and Linux; no template targets macOS (each template's `os` is
`windows` or `linux`). A payload runs only as long as the process it started stays alive.

### Files written

Most payloads write nothing to disk. The exceptions:

- **`ps-outfile` types (Windows PowerShell).** Each command received is first written to
  `C:\Users\<user>\.local\haxor.ps1` and run with `powershell -ep bypass <file>`. The path is a
  literal in the template's settings, the same in all four outfile templates
  ([powershell_outfile.py:21](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_outfile.py#L21),
  [villain_core.py:115-116](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L115-L116)), and is changed only by editing
  the template. The file holds the last command run. The loop deletes it only when it receives the
  command `quit`
  ([powershell_outfile.py:33](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_outfile.py#L33));
  a session that ends any other way leaves it (inference from the template).
- **`cmd-curl` and `cmd-curl-ssl` (Windows `cmd.exe`).** Every poll saves the server's reply to
  `!temp!cmd.bat`, and when the reply is a command, runs it with its output redirected to
  `!tmp!out.txt` and posts `!temp!out.txt`
  ([cmd_curl.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/cmd_curl.py#L29),
  [cmd_curl_https.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/cmd_curl_https.py#L29)).
  The template appends the file names to the `TEMP` and `TMP` values with no separator, so where
  the files land depends on whether those values end in a backslash (inference; not checked on
  Windows). The template has no delete step, so both files remain, holding the last reply and the
  last output.
- **`sh-curl` (Linux, HTTP).** The template starts `nohup bash -c '...' & disown` without
  redirecting its output, and the loop prints each command's result with `echo $r`
  ([sh_curl.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/hoaxshell/sh_curl.py#L29)).
  POSIX says that when standard output is a terminal, `nohup` appends it "to the end of the file
  nohup.out in the current directory", or to `nohup.out` "in the directory specified by the HOME
  environment variable" when that fails, and a file it creates gets permission bits
  "S_IRUSR | S_IWUSR"
  ([POSIX: nohup](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/nohup.html),
  2026-12-13). So a payload pasted into a terminal can leave `nohup.out`, holding the results of
  the commands it ran, in the folder it was started from or in the home (inference; not run). The
  HTTPS form runs its loop inside backticks, so its output never reaches `nohup`
  ([sh_curl_https.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/hoaxshell/sh_curl_https.py#L29)).
- **File transfer.** The console's `upload` command makes the target download a file from the
  file smuggler (Villain's one-use HTTP file server) to the path the operator typed, or to the
  file's base name in the shell's current folder when none is given
  ([villain_core.py:929-936](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L929-L936)). The download command is
  `curl.exe`, then `wget.exe`, then `certutil.exe -urlcache -split -f` for `cmd.exe`
  ([upload src.bat:1](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/Utilities/Shell/upload/http/src.bat#L1)); `IRM ... -OutFile` for
  PowerShell ([upload src.ps1:1](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/Utilities/Shell/upload/http/src.ps1#L1)); and
  `curl -s ... -o`, then `wget -q`, for a Unix shell
  ([upload src.sh:1](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/Utilities/Shell/upload/http/src.sh#L1)). A `certutil -urlcache`
  download also leaves a copy in the Windows URL cache (inference from that tool's documented
  purpose; not checked here). The `inject` command pipes a downloaded script straight into
  `cmd.exe`, PowerShell's `IEX` or `sh`, without a file
  ([fileless src.bat:2](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/Utilities/Shell/fileless_exec/http/src.bat#L2),
  [fileless src.ps1:2](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/Utilities/Shell/fileless_exec/http/src.ps1#L2),
  [fileless src.sh:1](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/Utilities/Shell/fileless_exec/http/src.sh#L1)).
- **`conptyshell` (PowerShell sessions).** This command, which upgrades a session to a full
  interactive console, stores the whole third-party `Invoke-ConPtyShell.ps1` script in the
  registry for a few seconds: it creates `HKCU:\SOFTWARE\<5 random characters>` with a string value
  whose name is another five random characters, runs the script from the value with `IEX`, starts
  it again in a new hidden `powershell.exe`, and then removes the key
  ([Villain.py:1125-1132](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L1125-L1132),
  [villain_core.py:3151-3152](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3151-L3152)). The names are lowercase
  letters and digits drawn at random each time ([common.py:126-130](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/common.py#L126-L130)),
  and the script's function is renamed to ten such characters
  ([Villain.py:1110-1111](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L1110-L1111)).

### Persistence

None. A search of `Villain.py`, `Core/`, the templates and the utility scripts for `schtasks`,
`crontab`, `bashrc`, `reg add`, `persist`, `New-Service`, `sc.exe`, `systemctl` and `launchd`
finds nothing; the only registry write is the short-lived `conptyshell` key above. The console's
`backdoors` command lists the shell types of open sessions and installs nothing
([villain_core.py:657](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L657)). Persistence on a host reached through
Villain is the operator's own doing.

### Services, named pipes and processes

Villain creates no service, named pipe, scheduled task or WMI subscription. What a victim shows is
the process the pasted command starts:

- **PowerShell HoaxShell (`ps-iex` and `ps-outfile` types).** The pasted command runs
  `Start-Process $PSHOME\powershell.exe -ArgumentList {...} -WindowStyle Hidden`, so a hidden
  child `powershell.exe` runs a loop of `Invoke-RestMethod` calls and runs each reply with
  `Invoke-Expression`
  ([powershell_iex.py:32](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_iex.py#L32)).
  The `-ssl` types first define a `TrustAllCertsPolicy` class that accepts any certificate
  ([powershell_iex_https.py:32-37](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_iex_https.py#L32-L37)).
  With the operator's `encode` option the whole command becomes
  `powershell -ep bypass -e <base64 of the UTF-16 text>`, and with `obfuscate` the text is first
  masked by Villain's obfuscator
  ([villain_core.py:41-43](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L41-L43),
  [villain_core.py:241-242](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L241-L242)).
- **`cmd-curl` types.** `cmd /V:ON /C` runs an endless `for /L` loop that calls `curl`, `findstr`
  and `timeout` every second ([cmd_curl.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/cmd_curl.py#L29)).
- **`sh-curl` types (Linux).** `nohup bash -c '...' & disown` (or a `nohup` backtick form over
  HTTPS with `curl -s -k`) loops on `curl` and runs each reply with `eval`; when a command's output
  is `byee`, it ends with `pkill -P $$`
  ([sh_curl.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/hoaxshell/sh_curl.py#L29),
  [sh_curl_https.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/hoaxshell/sh_curl_https.py#L29)).
- **Reverse shells.** On Windows, a hidden `powershell.exe` started the same way with a
  `TCPClient`, whose prompt is `PS <folder>> `
  ([powershell.py:28](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/reverse_tcp/powershell.py#L28)), or
  `python.exe -c` starting a child `powershell.exe` wired to a socket
  ([windows python3.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/reverse_tcp/python3.py#L26)). On
  Linux, one-liners for `bash`, `python3`, `awk`, `php`, `perl` and `ruby`, most wrapped in
  `nohup ... & disown` with output sent to `/dev/null`; the Python ones run `pty.spawn("bash")`,
  the `awk` one prints the prompt `shell>`, the `perl` one runs `/bin/bash -i`, and one Python
  form exports `LHOST` and `LPORT` into the shell's environment first
  ([bash_read_line.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/bash_read_line.py#L26),
  [linux python3.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/python3.py#L26),
  [python3_v2.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/python3_v2.py#L26),
  [awk_rshell.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/awk_rshell.py#L26),
  [perl_no_sh.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/perl_no_sh.py#L26),
  [php_popen.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/php_popen.py#L26),
  [ruby.py:26](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/reverse_tcp/ruby.py#L26)).
- **First commands on a reverse shell.** When a reverse shell connects, Villain itself sends
  `whoami`, an empty line, sometimes `uname`, and `hostname`, to identify the user, system and
  shell ([villain_core.py:2508-2519](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L2508-L2519),
  [villain_core.py:2467](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L2467),
  [villain_core.py:2562](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L2562)).
- **Commands Villain wraps.** Commands Villain issues on its own end with an echoed marker: a
  32-character hexadecimal value chosen once per Villain start, sent as `; echo <value>` in
  PowerShell, `& echo <value>` in `cmd.exe`, and base64 piped to `base64 -d` in a Unix shell
  ([villain_core.py:3142](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3142),
  [villain_core.py:3172-3187](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3172-L3187)). Commands it starts in a new
  process use `Start-Process $PSHOME\powershell.exe ... -WindowStyle Hidden` or
  `start "" cmd /k` ([villain_core.py:3145-3158](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3145-L3158)).

### Network defaults

Every listener binds `0.0.0.0`. The ports are set in `Core/settings.py` and changed with flags.

| Value | Default | Changed by | Source |
| --- | --- | --- | --- |
| HoaxShell server port | `8080` over HTTP, `443` over HTTPS | `-x`; HTTPS only when both `-c` and `-k` are given | [settings.py:43-45](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L43-L45), [Villain.py:41-45](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L41-L45) |
| Reverse-shell handler port | `4443` | `-n` | [settings.py:77-78](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L77-L78), [Villain.py:23](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L23) |
| File smuggler port | `8888` | `-f` | [settings.py:64-65](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L64-L65), [Villain.py:24](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L24) |
| Team server port (siblings) | `6501` | `-p` | [settings.py:26-27](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L26-L27), [Villain.py:21](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L21) |
| Session header | `Authorization: <6hex>-<6hex>-<6hex>`, with no scheme word; the header name is a setting with no flag | `_header` in `settings.py` | [settings.py:52-53](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L52-L53), [villain_core.py:88](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L88) |
| Check-in request | `GET /<part 1>/<computer name>/<user name>`, answered `OK` | fixed | [powershell_iex.py:32](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_iex.py#L32), [villain_core.py:1193-1211](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1193-L1211) |
| Poll request | `GET /<part 2>`, answered with the command text or the word `None` | fixed | [villain_core.py:1234-1259](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1234-L1259) |
| Result request | `POST /<part 3>` with the output as the body, answered `OK` | fixed | [villain_core.py:1288-1295](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1288-L1295) |
| Poll interval | `0.8` seconds, `1` for `cmd-curl` | the template's `frequency`; no flag | [powershell_iex.py:19-21](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_iex.py#L19-L21), [cmd_curl.py:19-21](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/cmd_curl.py#L19-L21) |
| HoaxShell response headers | `Server: Apache/2.4.1` (Python's version suffix blanked), and on check-in and poll replies `Content-type: text/javascript; charset=UTF-8` and `Access-Control-Allow-Origin: *` | `server_version` in `settings.py` | [settings.py:50](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/settings.py#L50), [villain_core.py:1186-1187](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1186-L1187), [villain_core.py:1202-1205](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1202-L1205) |
| Unrecognized requests | a `GET` gets an empty `200`; a `POST` without a known session gets `200` with the body `Move on mate.` | fixed | [villain_core.py:1265-1268](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1265-L1268), [villain_core.py:1343-1346](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1343-L1346) |
| User agent | none set by Villain; PowerShell's `Invoke-RestMethod` and `curl` send their own | not a setting | [powershell_iex.py:32](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_iex.py#L32), [sh_curl.py:29](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/linux/hoaxshell/sh_curl.py#L29) |
| File smuggler URL | `http://<lhost>:8888/<UUID>`, a 36-character UUID with hyphens, served once | port by `-f` | [villain_core.py:3283-3284](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3283-L3284), [villain_core.py:3216-3231](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3216-L3231) |
| TLS certificate | none by default; the operator's own pair, so no default subject | `-c`, `-k` | [villain_core.py:1481-1484](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L1481-L1484) |

The three parts of the session id are generated anew for every payload, and are both the URL paths
and the header value ([villain_core.py:85-89](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L85-L89),
[villain_core.py:111-112](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L111-L112)). The file smuggler sets no server
name of its own, so it answers with the Python standard library's default `Server` header
(inference from the handler class at
[villain_core.py:3207](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L3207)).

### What the operating system records

- The hidden `powershell.exe` and `cmd.exe` loops, the `curl`, `wget` and `certutil` downloads, and
  the Linux one-liners are process starts with their command lines:
  [Process creation](../offensive-frameworks.md#process-creation).
- The PowerShell payloads, the `inject` scripts and `conptyshell` run script text:
  [Script execution](../offensive-frameworks.md#script-execution).
- `haxor.ps1`, `cmd.bat`, `out.txt` and uploaded files:
  [File creation](../offensive-frameworks.md#file-creation) and
  [Temp directories](../offensive-frameworks.md#temp-directories).
- A Linux one-liner typed into an interactive shell can reach that shell's history:
  [Shells](../offensive-frameworks.md#shells).
- `curl.exe`, `certutil.exe`, `powershell.exe` and `python.exe` runs:
  [Execution records](../offensive-frameworks.md#execution-records).
- HoaxShell and file smuggler requests seen by a proxy or a web server in the path:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs).
- Name lookups when the operator gave a host name as `lhost`:
  [DNS queries](../offensive-frameworks.md#dns-queries).

Villain creates no service, task, named pipe or persistence entry, so those records apply only to
what the operator does by hand.

### When the server runs on a compromised host

If Villain runs on a host the investigator is examining, look for the checkout folder
(`Villain.py`, `Core/`, `Core/payload_templates/`), the folder
`~/.local/Villain_meta/` with `hoaxshell_generated_implants.txt` under the account that ran it, and
listening sockets on ports 6501, 8080 or 443, 4443 and 8888. The `conptyshell` command opens a
`gnome-terminal` running `nc -lvnp <port>` on the server host
([Villain.py:1147](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L1147)), and `--update` contacts `api.github.com` and
`raw.githubusercontent.com` and rewrites files in the checkout
([Villain.py:435-436](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Villain.py#L435-L436)). Villain leaves no log, history or temporary
file of its own there.

## Attribution

Framework attribution. Every judgment of how distinctive a value is, or how often operators change
it, is an inference.

| Artifact | Where seen | Distinctiveness | Changed by operators |
| --- | --- | --- | --- |
| `Authorization` header holding `<6hex>-<6hex>-<6hex>`, with requests to `/<6hex>/<computer>/<user>`, `/<6hex>` and `POST /<6hex>` | proxy and network logs | high as a combination | header name is a settings constant; the id shape is fixed in code |
| `Server: Apache/2.4.1` with `text/javascript` replies, `None` when idle, `Move on mate.` to a stray `POST` | network captures of the server | high | `server_version` setting; the body text is fixed |
| A poll every 0.8 or 1 second | network timing | medium | template constant only |
| Hidden `powershell.exe` whose command line holds `Invoke-RestMethod ... -Headers @{"Authorization"=...}`, or the encoded form `powershell -ep bypass -e` | process creation records | plain form high, encoded form low | the operator's `encode` and `obfuscate` options |
| `C:\Users\<user>\.local\haxor.ps1` | victim disk | high | template literal |
| A `TEMP`-adjacent `cmd.bat` and `out.txt` rewritten every second by `cmd /V:ON` | victim disk | medium | template literal |
| `HKCU:\SOFTWARE\<5 random characters>` created and removed within seconds | registry change records | medium | fixed behavior |
| One-use download from port 8888 at a UUID path by `curl.exe`, `wget.exe`, `certutil -urlcache` or `IRM` | process and network records | medium | port by `-f` |
| `nohup ... & disown` reverse-shell one-liners to port 4443, followed by `whoami` and `hostname` | process records | low alone (common reverse-shell forms) | port by `-n` |
| `~/.local/Villain_meta/hoaxshell_generated_implants.txt` | operator host | high | not changeable except through the home |

AI-driven operation. Villain has no AI or MCP surface, and its only record on the operator host is
the payload metadata file, which shows neither who issued commands nor what they were. Nothing in
the source distinguishes a person typing in the console from an AI agent driving it, and a victim
host shows the same payload shapes either way.

## Confidence

- High: the operator-side path, the line shape and key set of the metadata file (read from both the
  writer and the reader), the ports, the HoaxShell request and response shapes, and the files the
  `ps-outfile` and `cmd-curl` templates write.
- Medium: the value lists of the metadata keys, taken from the templates at this commit; a template
  added later would extend them.
- Not determined: whether a release tag writes anything different (the clone has no tags); the
  sibling-server protocol and key exchange (`Core/villain_core.py` not traced past the port); the
  content of the third-party `Invoke-ConPtyShell.ps1` (not read); what the obfuscator produces for
  a given payload (`Core/villain_core.py`, read as a function, not run); where `cmd.bat` lands for a
  given `TEMP` value (`Core/payload_templates/windows/hoaxshell/cmd_curl.py`, not run on Windows).
- Source quirk: `powershell_outfile_https.py` declares the type `ps-outfile-cm-ssl`, the same as
  the constrained-language HTTPS template, so no payload has the type `ps-outfile-ssl` even though
  the outfile list names it
  ([powershell_outfile_https.py:14](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/payload_templates/windows/hoaxshell/powershell_outfile_https.py#L14),
  [villain_core.py:37](https://github.com/t3l3machus/Villain/blob/87e5dd18927febcd0fbad91bb1ebc10583be1766/Core/villain_core.py#L37)).
