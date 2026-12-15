# MCP-Kali-Server

[Wh0am123/MCP-Kali-Server](https://github.com/Wh0am123/MCP-Kali-Server) at
[`00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa`](https://github.com/Wh0am123/MCP-Kali-Server/commit/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa)
(2026-03-17, no tag). A Flask server, `server.py` (578 lines), runs scanner commands on the
operator's Kali host, and an MCP client, `client.py`, forwards an AI agent's tool calls to it. The
whole repository is those two files, a sample client settings file, a README and a license.

## Operator host

### Files and logs

- Neither program writes a log file: both log to the standard streams
  ([server.py:21-26](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L21-L26),
  [client.py:16-21](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L16-L21)).
  The server logs `Executing command: <command>` for each call
  ([server.py:65](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L65)),
  so a record of the commands exists only where something kept its output: a terminal, or the
  journal when it runs as a service.
- The one file it writes is `/tmp/mks_msf_resource.rc`, a Metasploit script of `use <module>`, one
  `set <key> <value>` per option and `exploit`. It is removed right after `msfconsole` returns; a
  server killed in between leaves it, with the module and option values the model chose, any
  listener address included
  ([server.py:359-370](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L359-L370)).
  The name is fixed, so two Metasploit calls at once write the same path.
- A search of both files for `open(`, `FileHandler`, `expanduser`, `Path.home` and `/tmp/` finds
  only that file; nothing reads `HOME`, `XDG_*` or `APPDATA`.

### Processes

Each tool call is a `subprocess.Popen` child of the Flask process
([server.py:68-75](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L68-L75)).
A command built as a list runs without a shell; a string runs through one
([server.py:44](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L44)).
Every tool route builds a list, but the generic command tool sends a string
([client.py:107](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L107)),
so at this commit that call runs through `sh -c`. A call is stopped after 180 seconds: terminate,
wait 5 seconds, kill
([server.py:33](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L33),
[server.py:91-103](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L91-L103));
the line's comment says "5 minutes". The server listens on `127.0.0.1:5000` unless `--ip` or
`--port` says otherwise
([server.py:561-578](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L561-L578)).

### The Kali package

Kali packages this commit as `mcp-kali-server` `0.0~git20260317.00154c0-0kali3`
([debian/changelog](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/changelog),
fetched 2026-12-13). Every vendor file below is the `kali/master` branch as fetched on 2026-12-13.

- `server.py` and `client.py` go to `/usr/share/mcp-kali-server/`, with the commands
  `kali-server-mcp` and `mcp-server` in `/usr/bin/`
  ([debian/mcp-kali-server.install](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/mcp-kali-server.install)).
  The server wrapper runs `cd /usr/share/mcp-kali-server/` then `exec python3 server.py "$@"`
  ([debian/helper-script/kali-server-mcp](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/helper-script/kali-server-mcp)).
- Settings files `/etc/default/kali-server-mcp` (`IP="127.0.0.1"`, `PORT="5000"`, `ARGS=""`) and
  `/etc/default/mcp-server`
  ([debian/rules](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/rules),
  [debian/kali-server-mcp.default](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/kali-server-mcp.default)).
- Two systemd units, installed with `--no-start --no-enable`, so neither runs until someone enables
  it ([debian/rules](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/rules)).
  [kali-server-mcp.service](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/kali-server-mcp.service)
  runs the server as `User=_mcp-kali` with `ProtectHome=yes` and `PrivateTmp=yes`;
  [mcp-server.service](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/mcp-server.service)
  runs the client as the same user and has no `PrivateTmp` line. An enabled unit is a persistence
  entry on the operator host ([Service install](../os-traces.md#service-install)), and its output goes to the
  journal.
- The account `_mcp-kali` is a system user made with
  `--no-create-home --home /run/mcp-kali --shell /usr/sbin/nologin`
  ([debian/mcp-kali-server.postinst](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/mcp-kali-server.postinst)),
  so it leaves nothing under `/home`.
- The patch
  [0001-remove-shell-true.patch](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/patches/0001-remove-shell-true.patch)
  splits a string command with `shlex.split()` and runs every command without a shell, so on Kali
  the generic tool's process record shows the program itself, not `sh -c`.
- With `PrivateTmp=yes` the server's `/tmp/mks_msf_resource.rc` lands in the unit's private temp
  folder. The [systemd.exec page](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html)
  (fetched 2026-12-13) says "temporary files created by a service in these directories will be
  removed after the service is stopped" and that "the backing storage of the private temporary
  directories will remain on the host's /tmp/ and /var/tmp/ directories". The folder's name is not
  on that page and is not determined here.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| Environment variable | `API_PORT` | the server's port; not a store | `5000` | [server.py:31](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L31) |
| Command-line flags (server) | `--ip`, `--port`, `--debug` | the bind address and port; not a store | `127.0.0.1`, `5000` | [server.py:559-578](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L559-L578) |
| Environment variable | `DEBUG_MODE` | Flask debug output; not a store | off | [server.py:32](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L32) |
| Command-line flags (client) | `--server`, `--timeout`, `--debug` | which server the client calls; not a store | `http://localhost:5000` | [client.py:406-411](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L406-L411), [client.py:26](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L26) |
| Settings files (Kali) | `/etc/default/kali-server-mcp`, `/etc/default/mcp-server` | the service's address, port, server URL and extra arguments | the values above | [debian/rules](https://gitlab.com/kalilinux/packages/mcp-kali-server/-/raw/kali/master/debian/rules) |

The tool keeps no store, so nothing moves one.

## Victim host

### What reaches a target

The tool never talks to a target itself: `server.py` imports no HTTP client, and `client.py` uses
`requests` only to reach the operator's own server
([client.py:62](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L62)).
Every packet a target sees comes from a program the server starts, so the target-side traces are
those programs' own defaults ([Scanners the agents drive](../scanners.md)). The source
fixes no User-Agent, header, probe path, payload file, callback service or account.

### Command lines the server builds

| Tool call | Command and defaults | Source |
| --- | --- | --- |
| `nmap_scan` | `nmap -sV <target>` through the MCP client; `nmap -sCV -T4 -Pn <target>` on a direct API call without those keys | [server.py:170-194](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L170-L194), [client.py:161](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/client.py#L161) |
| `gobuster_scan`, `dirb_scan` | mode `dir`; wordlist `/usr/share/wordlists/dirb/common.txt` | [server.py:205-260](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L205-L260) |
| `nikto_scan` | `nikto -h <target>` | [server.py:271-288](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L271-L288) |
| `sqlmap_scan` | `sqlmap -u <url> --batch` | [server.py:299-320](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L299-L320) |
| `hydra_attack` | `hydra -t 4` | [server.py:405-420](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L405-L420) |
| `wpscan_analyze` | `wpscan --url <url>` | [server.py:483-486](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L483-L486) |
| `enum4linux_scan` | `enum4linux -a <target>` | [server.py:503](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L503), [server.py:511](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L511) |
| `john_crack` | `john --wordlist=/usr/share/wordlists/rockyou.txt` on a hash file on the Kali host; sends nothing to a target | [server.py:447-458](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L447-L458) |
| `metasploit_run` | `msfconsole -q -r /tmp/mks_msf_resource.rc`; module and option keys checked against fixed patterns, option values written as given | [server.py:345-364](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L345-L364) |
| `execute_command` | any string the model sends | [server.py:147-160](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L147-L160) |

The client always sends nmap's `additional_args`, so the server's `-T4 -Pn` default
([server.py:178](https://github.com/Wh0am123/MCP-Kali-Server/blob/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa/server.py#L178))
never applies through it (read from the code, not run). `-sC` runs Nmap's default scripts, which
send HTTP requests with the scripting engine's User-Agent, and
`-sV` also runs Nmap's version-category scripts
([nmap.cc:2102-2103](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nmap.cc#L2102-L2103),
[nse_main.lua:719-722](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/nse_main.lua#L719-L722)); at the default version intensity
of 7 ([NmapOps.cc:281](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/NmapOps.cc#L281)), one of them, `http-trane-info.nse`,
requests `/evox/about` from every HTTP port with the scripting engine's User-Agent
([http-trane-info.nse:67-78](https://github.com/nmap/nmap/blob/0ee561663c1d7d2d4e708cd414dccfd3d9df30d9/scripts/http-trane-info.nse#L67-L78)).
So that User-Agent does not tell `-sV` from `-sC` (inference).
Every route but `metasploit_run` and `execute_command` passes the model's `additional_args`, so
any flag, one that sets a User-Agent or a delay included, can be added. No delay or order is fixed,
and a scan ends at most 180 seconds after it began unless the model detaches it.

### Files and callbacks on a target

None fixed. Reverse shells, uploads, web shells, accounts and callback services are all the model's
choice; a search of the repository for `interactsh`, `oast`, `collaborator`, `webhook`, `reverse`,
`shell.php`, `nc -` and `/dev/tcp` finds nothing.

## Attribution

Nothing a target sees names the tool: every trace is a scanner default, the same as a person
running the scanner by hand, and the same defaults as HexStrike AI's routes (`dirb/common.txt`,
`sqlmap --batch`, `hydra -t 4`). Signs of an agent without naming one: several different
scanners from one address inside one 180-second window. On the operator host, the stdout line
`Executing command: <command>`, the file `/tmp/mks_msf_resource.rc` (HexStrike's is
`/tmp/mcp_msf_resource.rc`), the `_mcp-kali` account and its units name the tool.

## Confidence

High: the source is two short files, read whole. Not determined: what a model adds through
`additional_args`; which MCP client is in use; the path of the private temp folder of
`kali-server-mcp.service`; where the journal is stored on a given host.

**No catalog line:** the tool keeps no store. Its only file is a temporary script it removes, and
its log goes to the standard streams. The Kali package's files are system paths outside every home.
