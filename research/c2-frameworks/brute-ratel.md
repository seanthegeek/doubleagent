# Brute Ratel C4

Brute Ratel C4 (BRC4) is a commercial, closed-source command-and-control (C2) framework sold by
Dark Vortex. It has three parts: the Ratel server, the Commander (the operator's desktop client)
and the Badger (the implant, the program that runs on a compromised Windows host). Its source is
not public and its manual ships only inside the licensed download, so this page rests on the
vendor's public release posts and release notes, which describe changes rather than defaults; much
of what an investigator would match on is therefore not determined. No AI or MCP (Model Context
Protocol) surface is documented.

## Source and evidence

No real install. Every claim is the vendor's documentation, fetched 2026-12-13 with `curl`, its
markup stripped and the text searched with `grep`; each page cited was opened and the sentence
found. No build, Badger, sample, profile or leaked copy was obtained, and third-party detection
write-ups were not used. The manual is not public:
[Features & Documentation](https://bruteratel.com/tabs/features/) (2026-12-13) says "To access this
offline documentation package, please open the PDF document Brute-Ratel-docs.pdf from the
downloaded package", and [Brute Ratel C4 Tutorials](https://bruteratel.com/tabs/tutorials/)
(2026-12-13) says "A comprehensive offline documentation for Brute Ratel is available in the
download package".

The pages read are the release posts
[Release v0.6 - Resurrection](https://bruteratel.com/release/2021/09/21/Release-Resurrection/),
[Release v1.4 (Blitzkrieg)](https://bruteratel.com/release/2023/01/04/Release-Blitzkrieg/),
[Release v1.5 (Nightmare)](https://bruteratel.com/release/2023/03/19/Release-Nightmare/),
[Release v1.6 - Reboot](https://bruteratel.com/release/2023/05/30/Release-Reboot/),
[Release v1.7 - Pandemonium](https://bruteratel.com/release/2023/07/27/Release-Pandemonium/),
[Release v1.8 - Mirage](https://bruteratel.com/release/2023/12/19/Release-Mirage/),
[Release v1.9 - Eclipse](https://bruteratel.com/release/2024/03/07/Release-Eclipse/),
[Release v2.0 - Everything Everywhere All At Once](https://bruteratel.com/release/2024/06/27/Release-Metamorphosis/),
[Release v2.2 - Rinnegan](https://bruteratel.com/release/2025/05/15/Release-Rinnegan/) and
[Release v2.3 - Flux](https://bruteratel.com/release/2025/10/07/Release-Flux/) (each 2026-12-13),
and the plain-text [Brute Ratel release notes](https://bruteratel.com/release_notes/releases.txt)
(2026-12-13; 68,944 bytes, sha256
`f823175fbe54cad8461c7f117ac121a3ffb85529eb7c88b3cc6817122d9fa9b0`), cited below as "release
notes" with its line numbers. A post is cited by its version number after its first link.

## Operator host

### Server and client state

The vendor names the server's stores by folder name only, never by path, so where they sit is not
determined; the unpacked package folder is the likely place, since the posts speak of directories
"in the brc4 package" (inference).

- **`logs` directory.** Release v0.6: "For every upload and download, the MD5 hashes, path and the
  hostname are now logged ... The logs are stored in the logs directory of the ratel server and can
  also be viewed from the Commander in the logs section." Per-Badger command logs are kept there:
  removing a dead Badger "does not delete any command logs or entries; these are retained in the
  logs directory" (v2.0), and "Logs will not be deleted" (v1.6). Since v2.3 "the Badger terminal now
  logs invalid commands as well, instead of storing only successfully executed ones". Since v1.9 the
  server logs record each Badger's kill date when it is generated. SOCKS and reverse port-forward
  use is "logged seperately in sockets.log file in the logs directory" (release notes, line 130).
- **`deauth.log` and the initial access log.** A removed Badger that checks in again "typically
  appears in the 'deauth.log' file", and "The data from 'deauth.log' or the initial access log can
  be used to retrieve the badger's token" (v2.0). A profile setting `validate_useragent` sends
  invalid user agents to the deauth log (release notes, line 11).
- **`badger_tokens.conf`.** "The Ratel server now stores badger configurations seperately in the
  logs directory under 'badger_tokens.conf'" (v0.6).
- **Profiles.** "An operator can create a badger profile or use one from the automatically
  generated autosave.profile, and import this JSON file into the server", and `badger_counter` was
  added to `autosave.profile` (v2.0). An `Autosave` button saves "Brute Ratel's configuration file.
  All badger initialization information will be stored in the config file inclusive of tokens used
  by badgers for authentication" (release notes, line 919). Profile sections named in the release
  notes include `click_scripts`, `webhook_listener`, `autosave`, `register_dll`, `register_pe`,
  `register_pe_inline` and `register_obj` (line 581).
- **`downloads` directory.** Files taken from targets; "when downloading a file with an existing
  name in the downloads directory the old file is now deleted and replaced with the new one" (v2.3),
  and "The download tab supports perma-delete of downloaded files" (v1.6).
- **Package folders.** An `api` directory holding the Python library `bruteratel.py` and the API
  scripts (v2.2); a `sample_config` directory with an example object file (v2.3); a sample webhook
  listener script in an `adhoc_scripts` directory (release notes, line 20).
- **Commander.** The operator can change the theme and font "as well as store them in a local json
  file, so that the configuration of the Commander can be auto-read during startup" (v1.7); the
  file's name and
  folder are not given. "The Pivot, Mitre and Team Graphs are now directly exported to html for
  reporting purposes" (v1.7); where the exports go is not given. The Commander runs on Linux (v0.6
  names Kali, Debian 11 and Ubuntu 20.04), on Windows through `commander-runme.bat` (v1.6), and on
  macOS including Apple Silicon (v1.7).
- **Server privilege.** "The Brute Ratel server binary now requires the operator to run the server
  as a root user" (v2.0), so its files are likely owned by root (inference).

What a delete leaves: removing Badgers in the Commander "perma-deletes dead badgers" and "will
delete their authentication information from the server", while the logs stay (v1.6, v2.0). No
database is mentioned on any page read.

### AI and MCP surfaces

None found. A whole-word search of every page read and of the release notes for `mcp`, `llm`,
`openai`, `claude`, `artificial` and `agentic` finds nothing. The one automation surface is the
Python library and API scripts of v2.2: the library "uses AsyncIO to establish a WebSocket
connection with the Ratel server". A person or an AI agent could drive the server through it; what
the server records about such a connection (account, source address) is not documented.

### Credentials and secrets

- `badger_tokens.conf`, `autosave.profile`, the Autosave configuration file, `deauth.log` and the
  initial access log all hold Badger authentication tokens, by the vendor's descriptions above.
  Their record shapes are not documented.
- Operator logins. The v2.2 API scripts take the account on the command line; the vendor's usage
  example has the shape `api_list_listener.py -user <name> -password <password> -handler
  192.0.2.10:8443` (address replaced here with a reserved one). So an operator's user name,
  password and the server's address can appear in shell history and process lists. Where the server
  keeps operator accounts is not documented.
- Licensing. Since v2.0 a license is tied "to the specific host on which it is activated ...
  through hardware checks on the host", and the vendor is "moving away from supporting offline
  activation" (v2.0). An activated server has therefore been in contact with the vendor (inference);
  what it sends and stores is not documented.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Server arguments | `-sp` (write a sample profile) and `-b` (load a Badger configuration file) | no store is documented as moving; `-b` names an input file | none | v0.6: "An -sp which can generate a sample profile for beginners and learners and a -b argument which can accepts the badger configuration file" |
| Commander argument | a stylesheet passed to `commander-runme.sh` | the Commander's theme only | none | v1.6: "The generated stylesheet file can be passed as a command line argument to the shellscript 'commander-runme.sh'" |

No environment variable, home-folder path, registry value or container volume is named on any page
read.

### Logs and temp files

The logs are those under [Server and client state](#server-and-client-state). Copies that leave
the host: a webhook "forwards the command name alongside the output received from the badger",
meant for data "forwarded to logstash or elasticsearch" (v1.5); its setting and default are not
documented. No temporary file or folder of the server, Commander or Badger is named on any page
read.

## Victim host

The Badger runs on Windows. No Linux or macOS Badger is described on any page read.

### Files written

- **Payload forms.** The vendor names service and DLL executable payloads ("Updated service and
  DLL executable shellcodes", v2.0), service DLLs (release notes, line 359), and PowerShell payload
  generation (line 926), later dropped: "Removed official support for payload generation for PS1,
  Exe and pivot_winrm" (line 557). Default file names: not determined.
- **Custom service executables.** "Custom service executables can be added via 'register_psexec'
  profile ... Only service executables with 'Service Main' entrypoint are supported" (v1.8). The
  default service executable's name: not determined.
- **Uploads.** `psexec`, upload and download each log "the name, path and hashes for every file
  uploaded or downloaded" on the server (release notes, line 876), so the server's log names every
  file placed on a target.
- **In memory rather than on disk.** "Badger can run any unmanaged executables compiled in Clang or
  Mingw within its own memory. This helps to avoid process creation events" (v1.4); `sharpinline`
  runs .NET code "without new process generation", and "Sharpreflect and Sharpinline now use a
  randomly generated appdomain everytime instead of the default app domain" (release notes, lines
  857-858).

### Persistence

None documented. A search of the pages and release notes for persistence, scheduled tasks,
startup folders, `HKCU` and `HKLM` finds one command, `schtquery`, which only queries scheduled
tasks (release notes, line 728).

### Services, named pipes and processes

- **Service and WMI commands.** `scstart` and `scstop` start and stop services "over RPC" (remote
  procedure call), `scquery` reports service details, `wmiexec` runs commands through WMI (Windows
  Management Instrumentation), and `wmispawn` was renamed `wmiquery` (release notes, lines 371,
  577, 582, 719, 729). No default service name is stated.
- **SMB Badger pipe.** The Badger that talks over SMB (Windows file sharing) uses a named pipe whose
  name the operator sets; the profiler no longer adds `\\.\pipe\` itself (release notes, line 958).
  The pipe is open to everyone: "This release disables SMB authentication on the named pipes and
  allows all users to connect to the Badger's named pipe" (v1.6), and "Added 'Everyone ACL' on SMB
  payload so that unauthenticated users can also connect to the pipe without a token" (release
  notes, line 122). Pipes are reused on reconnection (line 588). A default pipe name: not
  determined.
- **Child process.** Injection commands target "the child process that was set using the
  set_child command" (v0.6); `set_malloc` and `set_threadex` change the memory-allocation and
  execution method (release notes, line 980), and parent process ID spoofing is supported (line
  755). The default child process: not determined.
- **Memory behavior.** "All badger's now load only required DLLs on initial execution" (line 503);
  "Start address and Stack of all badgers are by default spoofed on initial execution" (line 504);
  module stomping hides the Badger's code region while it sleeps (line 216); `ws2_32.dll` was
  removed "from the default set of preloaded libraries" (v2.2).

### Network defaults

| Item | What the vendor says | Changed by | Source |
| --- | --- | --- | --- |
| HTTP values | URIs, user agent and headers come from the profile; `extra_headers` became `request_headers` and `response_headers` | profile | release notes, line 294 |
| DNS | DNS and DNS-over-HTTPS listeners with fallback profiles; a DNS interval setting | listener or profile | release notes, lines 88 and 296 |
| Kill date | "The default validity of the badger is set to 60 days from the generation of the badger, if nothing else has been configured here" | listener or payload profile | v1.9 |
| SOCKS | the SOCKS server "can also be customized to listen on a given IP address instead of 0.0.0.0" | command | release notes, line 130 |
| Encryption | "All payloads staged or stageless are by default encrypted with randomly generated keys"; an older release "Removed default Rc4 key from 'bYXJm/3#M?:XyMBF' everywhere in the code", a value that names old builds only | none | release notes, lines 478 and 304 |
| API connection | the API scripts reach the server over a WebSocket at an address and port the operator gives | command line | v2.2 |

Default URIs, user agents, ports and certificate fields: not determined.

### What the operating system records

- Services started or created through `psexec`, `scstart` or a custom service executable:
  [Service install](../offensive-frameworks.md#service-install).
- The SMB Badger's pipe: [Named pipes](../offensive-frameworks.md#named-pipes).
- The child process and any process the Badger starts:
  [Process creation](../offensive-frameworks.md#process-creation); code run inside the Badger's own
  memory creates no such record.
- A payload file run on the host: [Execution records](../offensive-frameworks.md#execution-records)
  and [File creation](../offensive-frameworks.md#file-creation).
- HTTP traffic through a proxy or web server:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs); DNS listeners:
  [DNS queries](../offensive-frameworks.md#dns-queries).

### When the server runs on a compromised host

The Ratel server runs as root. On such a host look for the unpacked package folder with its
`logs` directory (`badger_tokens.conf`, `deauth.log`, `sockets.log`, the per-Badger command logs),
`downloads`, `autosave.profile`, `api`, `sample_config` and `adhoc_scripts`, and shell history
holding `-user` and `-password` arguments of the API scripts. Folder paths and file formats are not
documented.

## Attribution

Every judgment of how distinctive an artifact is, or how often operators change it, is an
inference.

| Artifact | Side | How distinctive | How often changed |
| --- | --- | --- | --- |
| `logs` folder with `badger_tokens.conf`, `deauth.log`, `sockets.log`; `autosave.profile`; `downloads` | operator | High: names the vendor gives | Fixed by the product |
| API scripts named `api_*.py` beside `bruteratel.py`, run with `-user`, `-password` and `-handler` | operator | High | Fixed by the product |
| A named pipe any user can open without authentication, from a Badger | victim | Medium: the open access list, not the name | The access list is not described as a setting |
| Service-based execution, injection into a set child process, in-memory execution | victim | Low: no Brute Ratel default is documented | Per operation |
| The old RC4 key string | payload | High, for old builds only | Removed by the vendor |
| Memory-evasion features (stack spoofing, module stomping, sleep masking) | victim memory | Medium; the vendor reworks them often, for example "Updated badger to evade targetted BRC4 detection traps from various EDR solutions" (release notes, line 7) | Each release |

AI-driven operation: no AI or MCP feature is documented. Commands sent through the Python API and
commands typed in the Commander are not distinguished in anything the vendor describes, and a victim
host shows only the commands' effects. Nothing found tells the two apart.

## Confidence

- High: that the vendor's pages say what is quoted; each sentence was found in the page fetched on
  2026-12-13.
- Low: the folder of every server store, the Commander settings file, and the record shapes of the
  logs, since the vendor names them without paths or formats.
- Not determined: every default file name, service name, pipe name, child process, URI, user agent,
  port and certificate field; where operator accounts are kept; what the licensing check sends; and
  what the server records for an API connection. The offline manual in the licensed package would
  answer most of these.
