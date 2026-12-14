# Metasploit

Metasploit Framework is Rapid7's open-source exploitation and post-exploitation framework, written
in Ruby under a BSD-style license. An operator works in the `msfconsole` console or drives the
`msfrpcd` RPC server (a remote-control interface other programs call), builds payloads with
`msfvenom`, and keeps findings in a PostgreSQL database that `msfdb` sets up. Its implant is
Meterpreter (the in-memory agent a payload loads on the compromised host); the Linux and macOS
build of it is called Mettle. Metasploit has an AI surface of its own: `msfmcpd`, an MCP server
(Model Context Protocol, the interface an AI client uses to call tools), and an `mcp` console
plugin that runs the same server inside `msfconsole`. MetasploitMCP, a separate third-party MCP
server, also drives Metasploit for an AI client and is described here too.

## Source and evidence

No real install. Every claim rests on source read with `git show` and `git grep`, never built or
run, at these commits:

- [rapid7/metasploit-framework](https://github.com/rapid7/metasploit-framework) at
  [`0cb6139`](https://github.com/rapid7/metasploit-framework/commit/0cb61395ce76dbc5e286b20308cb152b308c4571)
  (2026-12-12, development version 6.5.15). The latest release tag is `6.5.14`, commit
  [`7884774`](https://github.com/rapid7/metasploit-framework/commit/788477458d38d49f4e98ac28cdeb61e28a5a375b).
  The files that hold the config root, the persistence mixin, the framework's event reporting and
  the whole MCP server (`msfmcpd`, its configuration loader, application, server and log writer)
  are byte for byte the same at that tag, so a released build writes what this page describes.
- [rapid7/metasploit-payloads](https://github.com/rapid7/metasploit-payloads) at tag `v2.0.260`,
  [`b70cc15`](https://github.com/rapid7/metasploit-payloads/commit/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6),
  the version the framework pins ([Gemfile.lock:64](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/Gemfile.lock#L64)).
- [rapid7/mettle](https://github.com/rapid7/mettle) at
  [`262a858`](https://github.com/rapid7/mettle/commit/262a858aaf86c62cf7e600e87010888435ec2ffe),
  the default branch of 2026-12-01. The framework pins the gem `metasploit_payloads-mettle 1.0.49`
  ([Gemfile.lock:66](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/Gemfile.lock#L66)), and no tag of the repository matches it, so the Mettle lines below come
  from source that may differ from the shipped gem.
- [modelcontextprotocol/ruby-sdk](https://github.com/modelcontextprotocol/ruby-sdk) at tag
  `v1.9.0`,
  [`2cd02af`](https://github.com/modelcontextprotocol/ruby-sdk/commit/2cd02afd61d096354ffc6a029edde1dae57d4312),
  the MCP library that builds part of each `msfmcpd` log entry; the framework pins `mcp (1.9.0)`
  ([Gemfile.lock:344](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/Gemfile.lock#L344)).
- [GH05TCREW/MetasploitMCP](https://github.com/GH05TCREW/MetasploitMCP) at
  [`afc792d`](https://github.com/GH05TCREW/MetasploitMCP/commit/afc792d9ee17540f8a94349b20a3b203e6961a92)
  (2026-02-05); the repository has no tag.

Packaged installs rest on vendor pages: Kali's packaging repository at commit
`8c5952d948760001dc709d288d5617b292c64d0a` (package `6.5.12-0kali2`) and Rapid7's
[Nightly Installers](https://docs.metasploit.com/docs/using-metasploit/getting-started/nightly-installers.html)
page (both fetched 2026-12-13).

## Operator host

### Server and client state

Every framework program keeps its state in one config root. The root is the directory named by
`MSF_CFGROOT_CONFIG` if that directory exists; otherwise `.msf4` under the first of `HOME`,
`LOCALAPPDATA`, `APPDATA` and `USERPROFILE` that is set and is a directory; otherwise `~/.msf4`
([config.rb:28-55](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L28-L55)). The list is commented "Windows-specific" but runs on every
platform, so:

- Linux and macOS: `~/.msf4`.
- Windows: `AppData\Local\.msf4` when `HOME` is unset (the usual case), `~\.msf4` when a shell such
  as Git Bash sets `HOME`, and `AppData\Roaming\.msf4` only when `LOCALAPPDATA` is missing.

A framework process creates `logs/`, `logs/sessions/`, `loot/`, `local/`, `modules/`, `plugins/`,
`data/` and `histories/` under the root when it starts
([config.rb:496-508](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L496-L508)). What the root holds:

| Path under `.msf4` | Holds | Source |
| --- | --- | --- |
| `history` | `msfconsole` command history, one command per line, no timestamps | [config.rb:350-352](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L350-L352) |
| `meterpreter_history`, `smb_session_history`, `ldap_session_history`, `pry_history` | command history inside Meterpreter, SMB and LDAP sessions and the Ruby debugging shell | [config.rb:354-364](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L354-L364), [386-388](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L386-L388) |
| `histories/<type>_session[_interactive]_history` | SQL session histories (MySQL, PostgreSQL, MSSQL) | [config.rb:377-384](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L377-L384) |
| `config` | INI file: saved global and per-module options, database connections | [config.rb:343-345](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L343-L345) |
| `persist` | JSON list of payload handlers restarted at every console start | [config.rb:400-402](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L400-L402), [jobs.rb:259-278](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/ui/console/command_dispatcher/jobs.rb#L259-L278) |
| `fav_modules` | favorite module names | [config.rb:393-395](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L393-L395) |
| `msfconsole.rc` | resource script run at every console start, if present | [driver.rb:194-197](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/ui/console/driver.rb#L194-L197) |
| `loot/` | files taken from targets | [report.rb:419-451](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/auxiliary/report.rb#L419-L451) |
| `local/` | files modules generate locally, scan imports and exports | [report.rb:494-534](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/auxiliary/report.rb#L494-L534) |
| `logs/persistence/<computer>_<YYYYmmdd>.<MMSS>/<same>.rc` | cleanup script listing what a persistence module planted on a target | [persistence.rb:60-70](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/local/persistence.rb#L60-L70) |
| `john.pot` | passwords the built-in crackers recovered | [cracker.rb:570-572](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/metasploit/framework/password_crackers/cracker.rb#L570-L572) |
| `db/` | the private PostgreSQL cluster `msfdb` makes | [msfdb:37-39](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L37-L39) |
| `store/module_metadata_cache.json`, `javacache/` | rebuildable caches | [store.rb:114](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/modules/metadata/store.rb#L114), [java.rb:24-25](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/java.rb#L24-L25) |

Loot files are named `<YYYYmmddHHMMSS>_<workspace>_<target address>_<loot type>_<6 random
digits>.<extension>`, in local time ([report.rb:439-445](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/auxiliary/report.rb#L439-L445)). The
persistence cleanup folder uses the target's computer name and `%Y%m%d.%M%S`, minutes and seconds
with no hour, and is written unless the module's `CleanUpRc` option is false
([persistence.rb:18-34](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/local/persistence.rb#L18-L34)).

When a database is connected, the framework records actions in PostgreSQL. The `events` table
([schema.rb:109-119](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/db/schema.rb#L109-L119)) gets a `ui_command` row for every command typed into a console, and
`module_run`, `module_complete` and `module_error` rows whose `username` is the module's owner
([framework.rb:337-379](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/framework.rb#L337-L379)). The `session_events` table
([schema.rb:551-559](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/db/schema.rb#L551-L559)) gets a `command` row for each command sent into a session
([framework.rb:493-500](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/framework.rb#L493-L500)). The owner is the `MODULE_OWNER` option, else
`PROUSER`, else the `LOGNAME`, `USERNAME` or `USER` of the framework process, else `unknown`
([module.rb:257-270](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/module.rb#L257-L270)).

The database lives in one of these places:

- Upstream `msfdb` (source checkouts and Rapid7's installer) runs a private cluster in `.msf4/db`
  ([msfdb:37-48](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L37-L48)).
- Kali's `msfdb` uses the system PostgreSQL service on port 5432 (or `PGPORT`) with database and
  user `msf`, and writes `/usr/share/metasploit-framework/config/database.yml`, outside every home
  ([Kali `debian/extra/msfdb`](https://gitlab.com/kalilinux/packages/metasploit-framework/-/blob/8c5952d948760001dc709d288d5617b292c64d0a/debian/extra/msfdb),
  fetched 2026-12-13).
- The Docker Compose file stores it in the named volume `pg_data`, mounted at
  `/var/lib/postgresql/data` in the `db` service ([docker-compose.yml:13-22](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/docker-compose.yml#L13-L22)). The volume has
  no `name:` key, so Compose prefixes it with the project name (by default the folder's name), for
  example `metasploit-framework_pg_data`. The same file bind-mounts the host's `$HOME/.msf4` at
  `/home/msf/.msf4` and publishes port 4444 ([docker-compose.yml:8-11](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/docker-compose.yml#L8-L11)).

Install folders hold the shipped modules but no operator state: Kali installs to
`/usr/share/metasploit-framework`
([Kali `debian/metasploit-framework.install`](https://gitlab.com/kalilinux/packages/metasploit-framework/-/blob/8c5952d948760001dc709d288d5617b292c64d0a/debian/metasploit-framework.install),
fetched 2026-12-13); Rapid7's Linux and macOS installer puts `msfconsole` at
`/opt/metasploit-framework/bin/msfconsole`, and its Windows installer uses
`c:\metasploit-framework`
([Nightly Installers](https://docs.metasploit.com/docs/using-metasploit/getting-started/nightly-installers.html),
fetched 2026-12-13).

### AI and MCP surfaces

**`msfmcpd`**, shipped with the framework, serves these tools to an AI client:
`msf_search_modules`, `msf_module_info`, `msf_module_execute`, `msf_module_check`,
`msf_module_results`, `msf_running_stats`, `msf_host_info`, `msf_service_info`,
`msf_vulnerability_info`, `msf_note_info`, `msf_credential_info`, `msf_loot_info`,
`msf_session_list`, `msf_session_stop`, `msf_session_read` and `msf_session_write`
([server.rb:46-69](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/server.rb#L46-L69)). The ones that act on a target (`msf_module_execute`,
`msf_module_check`, `msf_session_stop`, `msf_session_write`) return an error unless dangerous
actions are turned on by `--enable-dangerous-actions`, `MSF_MCP_DANGEROUS_ACTIONS=true` or
`dangerous_actions: true` ([mcp_config.yaml.example:24-29](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/config/mcp_config.yaml.example#L24-L29)). When no RPC server is
listening, `msfmcpd` starts `msfrpcd` itself, with random credentials passed in `MSF_RPC_USER` and
`MSF_RPC_PASS` and its output sent to the null device ([rpc_manager.rb:77-103](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/rpc_manager.rb#L77-L103)),
so the module runs and their database rows come from that `msfrpcd` under the same user's
`.msf4`.

Its log, `msfmcp.log`, is off by default; `--enable-logging` or `logging.enabled: true` turns it
on ([application.rb:147-148](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/application.rb#L147-L148)). The path defaults to `logs/msfmcp.log` under
the config root ([loader.rb:94-97](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/config/loader.rb#L94-L97)); the file is opened for append and
never rotated ([json_flatfile.rb:17-19](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/logging/sinks/json_flatfile.rb#L17-L19)). The example
configuration writes `log_file: ~/.msf4/logs/msfmcp.log`
([mcp_config.yaml.example:40-45](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/config/mcp_config.yaml.example#L40-L45)), but neither the loader nor `--log-file` expands `~`
([application.rb:100-102](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/application.rb#L100-L102)), so by a reading of the code that value is taken
as a folder named `~` under the folder `msfmcpd` was started from; this was not run.

Each line is one JSON object with `timestamp` (`MM/DD/YYYY HH:MM:SS`, local time with no offset),
`severity`, `level`, `source` (`mcp`), `message`, and `context` and `exception` when present
([json_stream.rb:23-56](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/logging/sinks/json_stream.rb#L23-L56),
[log_sink.rb:32-34](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/logging/log_sink.rb#L32-L34)). A tool call is logged after it returns, with the message
`Tool call: <tool>` (with ` (ERROR)` appended when the result is an error) and a context holding
the JSON-RPC `method`, `tool_name`, the AI client's `tool_arguments`, the `client` name and version
it sent at `initialize`, and the `result` ([server.rb:232-265](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/server.rb#L232-L265),
[server.rb:1397-1408](https://github.com/modelcontextprotocol/ruby-sdk/blob/2cd02afd61d096354ffc6a029edde1dae57d4312/lib/mcp/server.rb#L1397-L1408)). Below the DEBUG level, `result`, `body` and `error` are cut to
1000 characters ([json_stream.rb:68-118](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/logging/sinks/json_stream.rb#L68-L118)). Unless
`logging.sanitize` is false, keys named `password`, `token`, `secret`, `api_key`, `api_secret`,
`credential`, `auth_token`, `bearer`, `access_token` or `private_key`, and values that match
patterns such as `password=` or `bearer <value>`, are replaced with `[REDACTED]`
([sanitizing.rb:18-31](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/logging/sinks/sanitizing.rb#L18-L31)); a module option named `SMBPass` is not
a whole-word match and passes through. The server never sees the AI's prompts or replies, only its
tool calls. A rate limiter allows 60 requests a minute by default
([rate_limiter.rb:12](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/security/rate_limiter.rb#L12)).

The **`mcp` console plugin** (`load mcp`, then `mcp start`) runs the same server inside
`msfconsole` ([mcp.rb:275-315](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/plugins/mcp.rb#L275-L315)) but registers no log sink for the `mcp` source, and
the framework drops messages from a source with no sink
([log_dispatcher.rb:89-97](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/logging/log_dispatcher.rb#L89-L97)), so it writes no tool-call log. Its calls land
only in the database, loot and `framework.log`; the console history keeps the `load mcp` and
`mcp start` lines. The plugin prints the password of an RPC server it starts to the console
([mcp.rb:579](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/plugins/mcp.rb#L579)).

**MetasploitMCP** is a single Python file that drives `msfrpcd` through the `pymetasploit3`
library. It keeps no record of its calls: it logs to standard error only
([MetasploitMCP.py:35-40](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L35-L40)), which reaches the MCP client when it runs over standard input and
output. Its one place under a home is the folder `~/payloads`, where `generate_payload` writes
`payload_<payload type>_<YYYYmmdd_HHMMSS>.<format>` in local time, or a sanitized name the AI
chose ([MetasploitMCP.py:32](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L32), [MetasploitMCP.py:939-957](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L939-L957)). Its default transport is HTTP on
127.0.0.1, port 8085 or the next free one ([MetasploitMCP.py:1716-1729](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L1716-L1729)). For `run_exploit`
and the other module tools it opens an RPC console and types `use <module>`, one
`set <option> <value>` per option, `set PAYLOAD <name>` and then `exploit`, `run` or `check`, with
a 0.1-second pause between lines ([MetasploitMCP.py:603-735](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L603-L735)).

### Credentials and secrets

- `.msf4/database.yml`: the database passwords in clear text ([msfdb:271-298](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L271-L298)); Kali's copy is
  `/usr/share/metasploit-framework/config/database.yml`.
- `.msf4/.msfdb-initialization.json` holds the bootstrap and database passwords while an
  `msfdb init` is unfinished ([managed_cluster.rb:289-306](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msfdb_helpers/managed_cluster.rb#L289-L306)).
- `.msf4/msf-ws-key.pem`: the web service's TLS private key ([msfdb:45-46](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L45-L46)).
- `.msf4/config`: database URLs with passwords and the web service `api_token`, and any saved
  option ([db.rb:2202-2227](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/ui/console/command_dispatcher/db.rb#L2202-L2227)).
- `.msf4/persist`, `loot/` and `john.pot`: handler options (`LHOST`, ports), hashes, keys and
  cracked passwords taken from targets.
- The `msfmcpd` configuration file (`--config`): the RPC user and password and the MCP bearer token
  ([mcp_config.yaml.example:1-18](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/config/mcp_config.yaml.example#L1-L18)).
- MetasploitMCP takes its RPC password from `MSF_PASSWORD` (default `yourpassword`)
  ([MetasploitMCP.py:28](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L28)); its README puts it in the MCP client's settings file under `env`
  ([README.md:96-116](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/README.md#L96-L116)), and at DEBUG it logs the password ([MetasploitMCP.py:40](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L40)).

Identity values: the operator's login name as the module owner in `events.username` and as the
web service user ([msfdb:50-51](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L50-L51)); the operator's `LHOST` in `config` and `persist`; target
addresses in loot and session log names; target computer names in the persistence log folders.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Environment variable | `MSF_CFGROOT_CONFIG` | the whole config root, only if the directory exists | `~/.msf4` | [config.rb:31-34](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L31-L34) |
| Environment variables | `HOME`, `LOCALAPPDATA`, `APPDATA`, `USERPROFILE` | the parent of `.msf4`, first set directory wins on every platform | the home | [config.rb:40-46](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/config.rb#L40-L46) |
| Environment variable | `MSF_DATABASE_CONFIG` | the `database.yml` the console reads | `.msf4/database.yml` | [database.rb:71-81](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/metasploit/framework/database.rb#L71-L81) |
| Command-line flag | `msfconsole -y` / `--yaml` | `database.yml` for one run | `.msf4/database.yml` | [base.rb:137-143](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/metasploit/framework/parsed_options/base.rb#L137-L143) |
| Command-line flag | `msfconsole -c` | the framework configuration file for one run | `.msf4/config` | [base.rb:149-151](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/metasploit/framework/parsed_options/base.rb#L149-L151) |
| Command-line flag | `msfdb --connection-string` | uses an existing PostgreSQL server instead of the private cluster | `.msf4/db` | [msfdb:1102-1111](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L1102-L1111) |
| Command-line flag and config key | `msfmcpd --log-file`, `logging.log_file` | the MCP tool-call log | `.msf4/logs/msfmcp.log` | [application.rb:100-102](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/application.rb#L100-L102), [application.rb:150](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/mcp/application.rb#L150) |
| Compose bind mount | `$HOME/.msf4:/home/msf/.msf4` | the container's config root, taken from the host's `HOME` | `~/.msf4` | [docker-compose.yml:10-11](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/docker-compose.yml#L10-L11) |
| Compose project name | `<project>_pg_data` | the database volume's name | `metasploit-framework_pg_data` | [docker-compose.yml:13-22](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/docker-compose.yml#L13-L22) |
| Environment variable (MetasploitMCP) | `PAYLOAD_SAVE_DIR` | the generated-payload folder | `~/payloads` | [MetasploitMCP.py:32](https://github.com/GH05TCREW/MetasploitMCP/blob/afc792d9ee17540f8a94349b20a3b203e6961a92/MetasploitMCP.py#L32) |

The value in effect is found in shell startup files, a systemd unit or Compose file, shell
history, or the MCP client's settings entry that launches `msfmcpd` or MetasploitMCP.

### Logs and temp files

- `logs/framework.log` is always on; lines are `[MM/DD/YYYY HH:MM:SS] [<e|w|i|d>(<level>)]
  <source>: <message>` in local time ([logging.rb:19-37](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/logging.rb#L19-L37),
  [stream.rb:23-31](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/logging/sinks/stream.rb#L23-L31)).
- `logs/console.log`, when `ConsoleLogging` is set, holds every typed and printed line with no
  timestamps ([shell.rb:385-393](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/ui/text/shell.rb#L385-L393)).
- `logs/sessions/<YYYYMMDD>_<session name>_<host>_<type>.log`, when `SessionLogging` is set, holds
  a session's transcript, each chunk prefixed with a local timestamp
  ([session.rb:155-163](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/session.rb#L155-L163), [logging.rb:83-100](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/logging.rb#L83-L100)).
- `logs/msf-ws.log` and `logs/msf-json-rpc.log`, with `.pid` files in the root, for the web and
  JSON-RPC services ([msfdb:43-48](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfdb#L43-L48)).
- Nothing in the console deletes these logs; `history -c` empties only `history`
  ([core.rb:790-803](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/ui/console/command_dispatcher/core.rb#L790-L803)).

Temp files on the operator host include `msf-db-nmap-*.xml` under `.msf4/local`
([db.rb:1920](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/ui/console/command_dispatcher/db.rb#L1920)), `msf3-nmap-*`
([nmap.rb:134](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/auxiliary/nmap.rb#L134)), `msf-zip-import-*`
([zip.rb:171-174](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/db_manager/import/metasploit_framework/zip.rb#L171-L174)), `jtrtmp*`
([wordlist.rb:377](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/metasploit/framework/password_crackers/wordlist.rb#L377)), and, when the cluster's socket
path would be too long, `/tmp/msfdb-<uid>-<16 hex digits>`
([managed_cluster.rb:434-441](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msfdb_helpers/managed_cluster.rb#L434-L441)). Whether each is removed when the program
exits was not traced; a killed process leaves them. See
[Temp directories](../offensive-frameworks.md#temp-directories) for whether a temp file survives a
reboot.

## Victim host

### Files written

- **psexec** (`exploit/windows/smb/psexec`) copies a service executable to the `ADMIN$` share,
  which is `%SYSTEMROOT%\<name>.exe`, or to `C$`; the name defaults to eight random letters
  ([psexec.rb:102-110](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/windows/smb/psexec.rb#L102-L110),
  [psexec.rb:146-153](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/windows/smb/psexec.rb#L146-L153),
  [psexec.rb:333-336](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/remote/smb/client/psexec.rb#L333-L336)). The executable is built from
  `template_x64_windows_svc.exe` or `template_x86_windows_svc.exe` in the install's
  `data/templates/` ([common.rb:20-51](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/util/exe/windows/common.rb#L20-L51)) and is deleted afterward
  unless `SERVICE_PERSIST` is set ([psexec.rb:34](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/remote/smb/client/psexec.rb#L34)).
  Its Command target writes `\Windows\Temp\<8 to 16 random letters>.bat` and a `.txt` output file
  of the same shape ([psexec.rb:221-223](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/remote/smb/client/psexec.rb#L221-L223)), runs
  `%COMSPEC% /C echo <command> ^> %SYSTEMDRIVE%<txt> > <bat> & %COMSPEC% /C start %COMSPEC% /C
  <bat>` ([psexec.rb:244](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/remote/smb/client/psexec.rb#L244)) and then removes the batch
  file ([psexec.rb:270](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/remote/smb/client/psexec.rb#L270)).
- **`getsystem`** in Meterpreter on Windows: one technique writes a service DLL to the temp folder
  as `<service name>.dll` and runs `rundll32.exe <path>,a /p:<service name>`
  ([namedpipe.c:282-292](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/priv/namedpipe.c#L282-L292)).
- The Meterpreter UI extension writes `%TEMP%\hook.dll`
  ([ui.c:22](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/stdapi/server/ui/ui.c#L22)), and the memory-capture
  extension writes its driver to a temp file whose name Windows builds from the service name `pmem`
  ([winpmem_meterpreter.cpp:155-172](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/winpmem/winpmem_meterpreter.cpp#L155-L172),
  [winpmem.h:12](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/winpmem/winpmem.h#L12)).
- The Java payload creates a folder `<Java temp folder>/~spawn<random>.tmp.dir/` holding
  `metasploit.dat`, its class files and any dropped executable
  ([Payload.java:80-110](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/java/javapayload/src/main/java/metasploit/Payload.java#L80-L110)).
- `msfvenom` builds executables from the templates in `data/templates/`
  ([common.rb:46-48](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/util/exe/common.rb#L46-L48)); `-x` gives another template
  ([msfvenom:183-187](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/msfvenom#L183-L187)). When the payload is added as a new PE section with no name given, the
  section is named `.` plus four random lowercase letters
  ([segment_appender.rb:74-94](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exe/segment_appender.rb#L74-L94)).
- Persistence modules write their payload to `WritableDir`, which defaults to `%TEMP%` for a
  Windows module and `/tmp/` for a Linux or macOS one; for a `multi/` module it has no default and
  the operator must set it ([persistence.rb:39-54](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/local/persistence.rb#L39-L54)).

Removal of the `getsystem` DLL, `hook.dll` and the `pmem` driver was not found in the code read.

### Persistence

Names are random per run unless the operator sets the option named.

| Module | What it leaves | Source |
| --- | --- | --- |
| `windows/persistence/registry` | a `Run` (default) or `RunOnce` value under `Software\Microsoft\Windows\CurrentVersion\` in HKCU (default) or HKLM, value name 8 random letters and digits (`RUN_NAME`); the payload stored as a value under `Software\<8 random letters and digits>` (`BLOB_REG_KEY`) | [registry.rb:58-117](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/windows/persistence/registry.rb#L58-L117) |
| `windows/persistence/service` | `<4 to 8 letters>.exe`; service name 8 to 12 letters, display name 4 to 8, description 8 to 12; created by API, PowerShell or `sc.exe create <name> binPath= <path> start= auto DisplayName= <name>` | [service.rb:61-141](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/windows/persistence/service.rb#L61-L141) |
| `windows/persistence/task_scheduler` | `<WritableDir>\<6 to 13 letters>.exe` and a task of 6 to 13 letters, by default `ONSTART` as `SYSTEM` | [task_scheduler.rb:84-92](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/windows/persistence/task_scheduler.rb#L84-L92), [mixin:29-31](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/post/windows/task_scheduler.rb#L29-L31) |
| `windows/persistence/startup_folder` | `<6 to 13 letters>.exe` in the user's (default) or all users' Startup folder | [startup_folder.rb:54-90](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/windows/persistence/startup_folder.rb#L54-L90) |
| `multi/persistence/cron` | default target the user crontab in `/var/spool/cron/crontabs`; other targets `/etc/cron.d/<8 to 15 letters>`, `/etc/crontab` and macOS `/var/at/tabs/`; timing `* * * * *`; payload `<5 to 10 letters>` | [cron.rb:34-40](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/multi/persistence/cron.rb#L34-L40), [cron.rb:68](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/multi/persistence/cron.rb#L68), [cron.rb:136-146](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/multi/persistence/cron.rb#L136-L146) |
| `linux/persistence/init_systemd` | `/lib/systemd/system/<7 to 12 letters>.service`, enabled and started; or a user unit under `~/.config/systemd/user/` or `~/.local/share/systemd/user/` | [init_systemd.rb:161-201](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/linux/persistence/init_systemd.rb#L161-L201) |
| `linux/persistence/rc_local` | an added line in `/etc/rc.local`, the old file saved as loot | [rc_local.rb:82-106](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/linux/persistence/rc_local.rb#L82-L106) |
| `linux/persistence/bash_profile` | an added line in `.bashrc` (default) and a payload of 5 to 10 letters and digits | [bash_profile.rb:68-69](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/linux/persistence/bash_profile.rb#L68-L69), [bash_profile.rb:120](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/linux/persistence/bash_profile.rb#L120) |
| `linux/persistence/autostart` | `~/.config/autostart/<5 to 8 letters>.desktop` | [autostart.rb:91-116](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/linux/persistence/autostart.rb#L91-L116) |
| `multi/persistence/ssh_key` | a key appended to each user's `.ssh/authorized_keys` (or `administrators_authorized_keys` on Windows), the old file saved as loot | [ssh_key.rb:138-147](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/multi/persistence/ssh_key.rb#L138-L147), [ssh_key.rb:222-242](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/multi/persistence/ssh_key.rb#L222-L242) |
| `osx/persistence/launch_plist` | the payload at `~/Library/.<8 random letters>/com.system.update` and `/Users/<user>/Library/LaunchAgents/com.system.update.plist` (or `LaunchDaemons`) | [launch_plist.rb:58-68](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/osx/persistence/launch_plist.rb#L58-L68), [launch_plist.rb:152](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/osx/persistence/launch_plist.rb#L152), [launch_plist.rb:171](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/exploits/osx/persistence/launch_plist.rb#L171) |

Each persistence module also leaves the operator-side cleanup script under
`logs/persistence/` ([Server and client state](#server-and-client-state)). The WMI subscription,
BITS, image-file-execution-options, accessibility-feature, print-processor, PowerShell-profile and
time-provider persistence modules were not read.

### Services, named pipes and processes

- psexec creates a service through the service control manager over the `\svcctl` pipe; the
  service name defaults to 8 random letters and the display name to 16
  ([psexec.rb:27-55](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/exploit/remote/smb/client/psexec.rb#L27-L55)).
- `getsystem` names its service with 6 random lowercase letters
  ([priv.rb:63](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/post/meterpreter/extensions/priv/priv.rb#L63)). One technique's service command is
  `cmd.exe /c echo <name> > \\.\pipe\<name>`
  ([namedpipe.c:172-176](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/priv/namedpipe.c#L172-L176)); others create pipes named
  `\\.\pipe\<16 hex digits>`, `\\.\pipe\<16 hex digits>\pipe\spoolss` and
  `\\.\pipe\<16 hex digits>\pipe\srvsvc`
  ([namedpipe_rpcss.c:339](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/priv/namedpipe_rpcss.c#L339),
  [namedpipe_printspooler.c:65](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/priv/namedpipe_printspooler.c#L65),
  [namedpipe_efs.c:108](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/priv/namedpipe_efs.c#L108)). The screenshot and desktop
  helpers use `\\.\pipe\<8 hex digits>`
  ([screenshot.c:86](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/screenshot/screenshot.c#L86),
  [desktop.c:455](https://github.com/rapid7/metasploit-payloads/blob/b70cc157b87edcc6f236bcbe8a2cf92f9f3d30d6/c/meterpreter/source/extensions/stdapi/server/ui/desktop.c#L455)).
- The named-pipe payloads use `msf-pipe` unless `PIPENAME` is set
  ([bind_named_pipe.rb:207](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/bind_named_pipe.rb#L207),
  [reverse_named_pipe.rb:39](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_named_pipe.rb#L39)).
- `PrependMigrate` is off by default; when on, the payload starts `rundll32` unless
  `PrependMigrateProc` names another process ([prepend_migrate.rb:18-19](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/payload/windows/prepend_migrate.rb#L18-L19),
  [prepend_migrate.rb:60](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/payload/windows/prepend_migrate.rb#L60)).
- `post/windows/manage/migrate` starts `notepad.exe` from `System32`, `Sysnative` or `SysWOW64` to
  move into, by default ([migrate.rb:48](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/modules/post/windows/manage/migrate.rb#L48),
  [process.rb:49-58](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/post/windows/process.rb#L49-L58)).
- Mettle keeps its file's process name unless started with `-n`, which renames it `mettle`
  ([main.c:75](https://github.com/rapid7/mettle/blob/262a858aaf86c62cf7e600e87010888435ec2ffe/mettle/src/main.c#L75), [main.c:156-159](https://github.com/rapid7/mettle/blob/262a858aaf86c62cf7e600e87010888435ec2ffe/mettle/src/main.c#L156-L159)). On Windows its background mode runs
  `cmd.exe /q /c "start /b <path> <args>"` ([service_win.c:14-21](https://github.com/rapid7/mettle/blob/262a858aaf86c62cf7e600e87010888435ec2ffe/mettle/src/service_win.c#L14-L21)); its persistence
  install is not implemented ([service.c:65-76](https://github.com/rapid7/mettle/blob/262a858aaf86c62cf7e600e87010888435ec2ffe/mettle/src/service.c#L65-L76)).

### Network defaults

- Listener ports: 4444 for reverse and bind TCP ([reverse.rb:18](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse.rb#L18),
  [bind_tcp.rb:49](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/bind_tcp.rb#L49)), 8080 for reverse HTTP
  ([reverse_http.rb:49](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_http.rb#L49)) and 8443 for reverse HTTPS
  ([reverse_https.rb:41](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_https.rb#L41)).
- Request paths: `/` followed by 5 to 128 random URL-safe base64 characters whose character codes
  add up, modulo 256, to a fixed value for each kind of request: 92 for Windows and native
  stagers, 80 Python, 88 Java, 84 PHP, 95 a new stageless session and 98 an existing session
  ([uri_checksum.rb:12-36](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/payloads/meterpreter/uri_checksum.rb#L12-L36)). With payload UUIDs on, the path
  starts with a 22-character identifier ([uuid.rb:86](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/payload/uuid.rb#L86)). `LURI` adds a
  prefix and is empty by default ([reverse_http.rb:50](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_http.rb#L50)).
- `HttpUserAgent` defaults to one picked at random from a fixed built-in list of browser strings,
  whose Chrome strings are pinned at Chrome 131
  ([reverse_http.rb:70-74](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_http.rb#L70-L74), [user_agent.rb:11-17](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/user_agent.rb#L11-L17),
  [user_agent.rb:12-15](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/rex/user_agent.rb#L12-L15)).
- The handler answers with `Server: Apache`, and a request that is not from a payload gets
  `<html><body><h1>It works!</h1></body></html>` ([reverse_http.rb:75-83](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_http.rb#L75-L83));
  stages are sent as `application/octet-stream` ([reverse_http.rb:539](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/handler/reverse_http.rb#L539)).
- The default TLS certificate is self-signed, RSA 2048 with SHA-256, a random 64-bit serial,
  starting one to four years in the past and valid for four to nine years, with a subject built from
  fake-data generators:
  `/C=US/ST=<state>/O=<company>/OU=<word>/CN=<company>.<suffix>/emailAddress=<word>@<cn>`
  ([cert_provider.rb:7-28](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/cert_provider.rb#L7-L28),
  [cert_provider.rb:47-93](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/core/cert_provider.rb#L47-L93)).
  By the grouping of the expression on line 53, a certificate made with no issuing certificate is
  marked `CA:TRUE`; that is a reading of the code, not a run. `HandlerSSLCert` replaces it
  ([common.rb:46-49](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/sessions/meterpreter_options/common.rb#L46-L49)).
- Meterpreter session timing: the session ends after one week, a silent session after 300 seconds,
  and a lost connection is retried every 10 seconds for an hour
  ([common.rb:12-15](https://github.com/rapid7/metasploit-framework/blob/0cb61395ce76dbc5e286b20308cb152b308c4571/lib/msf/base/sessions/meterpreter_options/common.rb#L12-L15)).
- Mettle's HTTP transport skips certificate checks and sends `Connection: close`
  ([c2_http.c:668-670](https://github.com/rapid7/mettle/blob/262a858aaf86c62cf7e600e87010888435ec2ffe/mettle/src/c2_http.c#L668-L670)).

Every value above is an option the operator can set.

### What the operating system records

- Service creation by psexec, `getsystem` and the `service` module:
  [Service install](../offensive-frameworks.md#service-install).
- The `task_scheduler` module: [Scheduled tasks](../offensive-frameworks.md#scheduled-tasks).
- `rundll32.exe <temp>\<name>.dll,a /p:<name>`, `cmd.exe /c echo ... > \\.\pipe\<name>`,
  `notepad.exe` started to migrate into, and the psexec batch file:
  [Process creation](../offensive-frameworks.md#process-creation).
- The `getsystem` and `msf-pipe` pipes: [Named pipes](../offensive-frameworks.md#named-pipes).
- Files dropped in `%TEMP%`, `\Windows\Temp`, `ADMIN$` and `/tmp`:
  [File creation](../offensive-frameworks.md#file-creation) and
  [Temp directories](../offensive-frameworks.md#temp-directories).
- PowerShell-based delivery and the registry module's launcher:
  [Script execution](../offensive-frameworks.md#script-execution).
- Run keys, Startup folder, cron, systemd, `rc.local`, `.bashrc`, autostart and launchd entries:
  [Persistence locations](../offensive-frameworks.md#persistence-locations) and
  [Shells](../offensive-frameworks.md#shells).
- Running the dropped executables:
  [Execution records](../offensive-frameworks.md#execution-records).
- The staging paths and User-Agent in a web or proxy log:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs). psexec and
  `ssh_key` log in to the target:
  [Authentication logs](../offensive-frameworks.md#authentication-logs).

### When the server runs on a compromised host

An attacker who runs Metasploit on a host they took over leaves the operator-side state above on
it: the config root (`~/.msf4`, or `AppData\Local\.msf4` on Windows) with its histories, `config`,
`persist`, logs, loot and `logs/persistence/` cleanup scripts naming other victims; `db/` or
`database.yml` if a database was set up; `msfmcp.log` if an AI drove it through `msfmcpd`;
`~/payloads` if MetasploitMCP was used; and the temp files in
[Logs and temp files](#logs-and-temp-files). A packaged install adds
`/usr/share/metasploit-framework` (Kali) or `/opt/metasploit-framework` (Rapid7's installer).

## Attribution

**Framework attribution.** The most distinctive defaults are the staging paths whose characters
add up to a fixed checksum, the `It works!` page with `Server: Apache`, the fake-data self-signed
certificate, the `msf-pipe` pipe name, the `getsystem` pipe and service shapes, the macOS
`com.system.update` launch item and, on the operator host, the `.msf4` tree. Random service, task
and file names of fixed length ranges narrow a search but do not name the framework. Every value
is an option, and how often operators change each one is not in the source.

**AI-driven operation.** The one record that shows an AI issued an action is `msfmcp.log`, and
only when `msfmcpd` logging was on: each line names the tool, its arguments and the client that
called it. The `mcp` plugin and MetasploitMCP leave no such log. By a reading of the code, not a
run: a module that `msfmcpd` starts through the RPC interface gets a `module_run` event with no
`ui_command` row before it, while MetasploitMCP types into an RPC console and so leaves
`ui_command` rows for `use`, `set` and `exploit` about 0.1 seconds apart, faster than a person
types. The `events.username` column is the operating-system user in each case, so it does
not separate a person from an AI. MetasploitMCP's `payload_<type>_<YYYYmmdd_HHMMSS>.<format>` file
names in `~/payloads` mark that tool on the operator host. On a victim host nothing in what the
payloads and modules write distinguishes an AI-driven run from a person's.

## Confidence

- Operator paths, the `msfmcpd` log shape and the framework's victim-side defaults: high, from
  source at the commit and unchanged at the release tag.
- Windows config root: medium; the lookup order is in the source, but the environment lookup
  itself is in the `rex-core` gem, which was not read.
- Mettle: medium; the source read is not the pinned gem.
- The handling of a `~` in the `msfmcpd` log path, the `CA:TRUE` default certificate and the
  `ui_command` difference between the AI paths: inferences from the code, not run.
- Not determined: the PowerShell command lines (built in the `rex-powershell` gem, not read);
  template binaries' contents; the persistence modules named as not read; the data folder of Kali's
  system PostgreSQL; whether RPC console commands reach `~/.msf4/history`; the time zone of the
  database's `created_at` columns; and which temp files each program removes.
