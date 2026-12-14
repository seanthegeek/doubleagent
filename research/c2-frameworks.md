# C2 frameworks

A command-and-control (C2) framework is the server, client and implant an attacker or a red team
uses to control compromised hosts; the implant is the program left running on a compromised host
to take the operator's commands. The pages below are for an investigator who finds a framework's
files or traces, or suspects one, on either host of an intrusion: the **operator host**, the
machine that ran the framework's server or client, and the **victim host**, the machine an implant
ran on. Every page records both hosts at the same depth, from the same evidence, then says which
artifacts point to the framework, what shows whether an AI agent issued the actions, and how
confident the reading is.

## Evidence

No real install. Every page rests on the framework's source code at a cited commit, or, for a
closed-source product, on the vendor's documentation, fetched on the date the page gives. Nothing
was installed, built or run, so nothing on these pages was seen on a running system; where a page
draws a conclusion the source does not state, it marks it as an inference. The pages for ApeX C2 and
Nighthawk, both closed source, record only which vendor pages could not be read.

C2 frameworks get no catalog lines and no parsers. DoubleAgent's `collect` gathers the files of AI
agents; these pages help an investigator recognize a framework's files and traces by hand. Where a
framework has an AI or MCP (Model Context Protocol, the interface an AI agent uses to call tools)
surface, its page says what that surface records and which agent it serves.

## Frameworks

The cells are short forms of the pages; each page gives the paths, values and citations in full.

| Framework | Open or closed source | Source and commit, or vendor documentation | AI or MCP surface | Main operator-side store | Main victim-side traces | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| [AdaptixC2](c2-frameworks/adaptixc2.md) | open (GPL-3.0) | [Adaptix-Framework/AdaptixC2](https://github.com/Adaptix-Framework/AdaptixC2) [`e99535c`](https://github.com/Adaptix-Framework/AdaptixC2/commit/e99535c9ef4642190f7ea125c2983d1611f1a3f3), with Extension-Kit | none | `data/adaptixserver.db` in the teamserver's working folder; client `~/.adaptix/storage-v1.db` | `X-Beacon-Id` header, Beacon DNS name shape, `agent.x64.exe`, service `AgentService` | source |
| [ApeX C2](c2-frameworks/apex-c2.md) | closed | none: the vendor's pages could not be read | not determined | not determined | not determined | none |
| [Brute Ratel C4](c2-frameworks/brute-ratel.md) | closed | Dark Vortex release posts and release notes (fetched 2026-12-13) | none documented | the Ratel server's `logs` folder (`badger_tokens.conf`, `deauth.log`, `sockets.log`), `autosave.profile` | mostly not documented; a Badger named pipe any user can open | vendor documentation |
| [C3](c2-frameworks/c3.md) | open (BSD 3-Clause) | [FSecureLABS/C3](https://github.com/FSecureLABS/C3) [`3add6ee`](https://github.com/FSecureLABS/C3/commit/3add6eee3f503792cd58cac73b3f485a567c5353) (`v1.5.3`) | none | `C3API.db` in the web controller's folder; `GatewayConfiguration.json`, `GatewayKeys.json` | DLL exporting only `ListVersionEx`, service `C3NodeRelayServiceName_Change_That`, `somepipe<ID>` pipes | source |
| [Cobalt Strike](c2-frameworks/cobalt-strike.md) | closed; the MCP server is open | Fortra's user guide 4.13 (fetched 2026-12-13); [Cobalt-Strike/cobaltstrike-mcp-server](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server) [`267a9ca`](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/commit/267a9cad5af0219764a0761d690aca47d51785b6) | Fortra's MCP server, which calls the team server's REST API | `logs/<YYMMDD>/` (`beacon_<id>.log`, `events.log`) and `data/` in the team server's start folder | pipes `msagent_##`, `status_##`, `postex_ssh_####`; `rundll32.exe` with no arguments | vendor documentation; MCP server source |
| [Covenant](c2-frameworks/covenant.md) | open (GPL-3.0) | [cobbr/Covenant](https://github.com/cobbr/Covenant) [`5decc3c`](https://github.com/cobbr/Covenant/commit/5decc3ccfab04e6e881ed00c9de649740dac8ad1) | none | `Data/covenant.db` in the install folder | `/en-us/*.html` paths, pipe `gruntsvc`, `GruntHTTP.exe`, persistence named `Updater` | source |
| [Empire](c2-frameworks/empire.md) | open (BSD 3-Clause) | [BC-SECURITY/Empire](https://github.com/BC-SECURITY/Empire) [`51d6a6a`](https://github.com/BC-SECURITY/Empire/commit/51d6a6a59c6b596b11acf8d305887c58c89b9a2e) (`v7.1.0`) | none found | MySQL as shipped, or `empire.db` in the platformdirs data folder (`~/.local/share/empire` on Linux) | `/admin/get.php` path set, pipe `empire_pipe`, `Updater` Run value, task or service | source |
| [Havoc](c2-frameworks/havoc.md) | open (GPL-3.0) | [HavocFramework/Havoc](https://github.com/HavocFramework/Havoc) [`c84f775`](https://github.com/HavocFramework/Havoc/commit/c84f7755a8b1c0f737576bdd3a0e982a296012f1) | none | `data/teamserver.db` and `data/loot/` in the teamserver's working folder | service `DemonSvc`, `demon.x64.exe`; sample-profile values, not code defaults: pipe `demon_pipe`, spawn-to `notepad.exe` or `Werfault.exe` | source |
| [Merlin](c2-frameworks/merlin.md) | open (GPL-3.0) | [Ne0nd0g/merlin](https://github.com/Ne0nd0g/merlin) [`93d6898`](https://github.com/Ne0nd0g/merlin/commit/93d6898783014a1ef301466cafe8cc4cc340b969) (`v2.2.2`), with merlin-agent | none | `data/log/merlinServerLog.txt` and `data/agents/<UUID>/log.txt` in the server's working folder | `merlinAgent-*` files, pipe `merlinpipe`, spawn-to `dllhost.exe` | source |
| [Metasploit](c2-frameworks/metasploit.md) | open (BSD-style) | [rapid7/metasploit-framework](https://github.com/rapid7/metasploit-framework) [`0cb6139`](https://github.com/rapid7/metasploit-framework/commit/0cb61395ce76dbc5e286b20308cb152b308c4571), with metasploit-payloads and mettle | `msfmcpd` and the `mcp` console plugin; the third-party MetasploitMCP | `~/.msf4` (histories, logs, loot) and the PostgreSQL database `msfdb` makes | staging URL paths with a fixed checksum, `It works!` page, pipe `msf-pipe`, `com.system.update` launch item | source |
| [Mythic](c2-frameworks/mythic.md) | open (BSD 3-Clause) | [its-a-feature/Mythic](https://github.com/its-a-feature/Mythic) [`94fc3df`](https://github.com/its-a-feature/Mythic/commit/94fc3df4dbfe78c7e8208099d157f48c9723b5d8) (`v3.4.0.62`), with Apollo, Poseidon and the `http` profile | the outside MCP server `xpn/mythic_mcp` | the install folder (`.env`, PostgreSQL under `postgres-docker/database/`) or `mythic_*` Docker volumes | `apollo.exe`, `ApolloTask`, a UUID-named service, launch agent `com.apple.mdmupdateagent` | source |
| [Nighthawk](c2-frameworks/nighthawk.md) | closed | none: the vendor's pages could not be read | not determined | not determined | not determined | none |
| [NimPlant](c2-frameworks/nimplant.md) | open (MIT) | [chvancooten/NimPlant](https://github.com/chvancooten/NimPlant) [`af61429`](https://github.com/chvancooten/NimPlant/commit/af61429e758ce22ef2c21a06650170e7e4c96ce9) | none | `server/nimplant.db` in the server's working folder | User-Agent `NimPlant C2 Client`, `X-Identifier` header, streams `:msrpcsv` and `:nimpln` | source |
| [Outflank Security Tooling](c2-frameworks/outflank-security-tooling.md) | closed | Fortra's release notes and datasheet (fetched 2026-12-13) | none documented | not determined | not determined | vendor documentation |
| [PoshC2](c2-frameworks/poshc2.md) | open (BSD 3-Clause) | [nettitude/PoshC2](https://github.com/nettitude/PoshC2) [`44ed6c0`](https://github.com/nettitude/PoshC2/commit/44ed6c056bab73c9326e536fa64322c1bbb812fc) | none | `/var/poshc2/<project>/PoshC2.SQLite` | `C:\Users\Public\Public.ost`, pipe `jaccdpqnvbrrxlaf`, services `CPUpdater` and `CPUpdaterMisc` | source |
| [Sliver](c2-frameworks/sliver.md) | open (GPL-3.0) | [BishopFox/sliver](https://github.com/BishopFox/sliver) [`3811cd8`](https://github.com/BishopFox/sliver/commit/3811cd819c475ef0f76d080721e9c0129b77e78e) | the client's MCP server; a built-in AI agent whose conversations are kept in `sliver.db` | `~/.sliver/` (`sliver.db`, `logs/audit.json`) and `~/.sliver-client/` | `psexec` service `Sliver`, implant names of two upper-case words joined by `_` | source |
| [Villain](c2-frameworks/villain.md) | open (CC BY-NC-ND 4.0) | [t3l3machus/Villain](https://github.com/t3l3machus/Villain) [`87e5dd1`](https://github.com/t3l3machus/Villain/commit/87e5dd18927febcd0fbad91bb1ebc10583be1766) | none | `~/.local/Villain_meta/hoaxshell_generated_implants.txt` | `Authorization` header of three hex groups, `.local\haxor.ps1`, hidden `powershell.exe` polling loop | source |

## Shared sections

What Linux, macOS and Windows record for each kind of trace these frameworks leave (a service
install, a scheduled task, a named pipe, a DNS query, a web server log line) is described once, in
[Where the operating system records these traces in `offensive-frameworks.md`](offensive-frameworks.md#where-the-operating-system-records-these-traces);
each page links the sections it needs. The scanners that AI penetration-testing tools drive against
a target, often beside a C2 framework, and the traces each leaves are in
[Scanners the agents drive in `offensive-frameworks.md`](offensive-frameworks.md#scanners-the-agents-drive).
