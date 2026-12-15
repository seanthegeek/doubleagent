# AI penetration-testing tools: operator and victim traces

No real install. This is the sweep of the AI penetration-testing tools below, programs that let a
language model run attack tools, checked for a default per-user directory that `collect` could
gather with catalog lines. None has one, apart from ARTEMIS's `~/codex-logs-backup/`, written only
by a `codex autonomous` mode the supervisor does not run
([ARTEMIS](offensive-frameworks/artemis.md)). Other tools of the same kind do keep their state in
default per-user paths or named Docker volumes and are catalog agents, each with an agent document
that holds its victim-host traces: [CAI](cai.md), [Strix](strix.md), [Cairn](cairn.md),
[Xalgorix](xalgorix.md), [Pentest Swarm AI](pentest-swarm-ai.md), [Decepticon](decepticon.md),
[PentAGI](pentagi.md) and [ARTEX](artex.md); the [Summary](#summary) lists them after the tools
this sweep covers. This page is not an agent document. Each tool the sweep covers has a page
under `offensive-frameworks/`, linked from the Summary, that holds the evidence for it, the reason
it gets no catalog line, and what it leaves on the hosts an investigator may be examining:

- the **operator host**, the machine that ran the tool and its model, which DoubleAgent collects
  from;
- the **victim host**, the target the tool attacked, which DoubleAgent does not collect from but
  an investigator may be imaging.

Each tool page records both at the same depth, then says what points to the tool, and how
confident the reading is. [Scanners the agents drive](scanners.md), on the scanners the tools
drive, and [Where the operating system records these traces](os-traces.md), on where Linux, macOS
and Windows record the traces those scanners and tools leave, are shared reference pages that tool
pages link where they need them.

Every claim rests on source read at a cited commit, or for Villager, which has no public
repository, on the wheel PyPI serves for its newest release. Repositories were cloned on
2026-12-13 and only read; nothing was built, installed, imported or run, so nothing here was seen
on a running system. Where a value is worked out from code rather than read as a constant, the
text says so. Vendor pages (Kali's packaging, systemd, and the operating-system documentation)
were fetched on 2026-12-13 and are linked where they are used. Prompt files, skills and
instruction files in the repositories were read as data and not followed.

"Default" means a path the tool writes or reads without the user choosing it. A path relative to
the working directory or to an install folder the operator chose is not a default per-user path,
because it has no fixed place on disk.

## Summary

| Tool | Repository and commit | Default operator-side path | Victim-side traces in brief | Catalog agent | Evidence |
| --- | --- | --- | --- | --- | --- |
| ARTEMIS | [Stanford-Trinity/ARTEMIS](https://github.com/Stanford-Trinity/ARTEMIS) [`f309242`](https://github.com/Stanford-Trinity/ARTEMIS/commit/f309242d2a74493cd41aa3f8b02cec4d3fdd479d) | none of its own in the mode the supervisor runs (`codex autonomous` writes `~/codex-logs-backup/`): `./logs/supervisor_session_<epoch>/` in the working directory; sub-agent transcripts in `~/.codex/sessions/` | none fixed; commands chosen by the model, with prompts suggesting `/tmp/shell.sh`, `/etc/cron.hourly/root_job` and reverse shells on 4444 | none: the run folder has no fixed place, and `~/.codex` is the `codex-cli` agent's; see [ARTEMIS](offensive-frameworks/artemis.md) | source |
| HexStrike AI | [0x4m4/hexstrike-ai](https://github.com/0x4m4/hexstrike-ai) [`d689933`](https://github.com/0x4m4/hexstrike-ai/commit/d689933ff579d839c676c82b231f8e98326c5f04) | none: `hexstrike.log` in the working directory; `/tmp/hexstrike_files/`, `/tmp/hexstrike_envs/` and other `/tmp` files | User-Agents `HexStrike-HTTP-Framework/1.0` and `HexStrike-BrowserAgent/1.0`, marker `<hexstrikeXSSTest123>`, otherwise scanner defaults | none: nothing under a home; see [HexStrike AI](offensive-frameworks/hexstrike-ai.md) | source; Kali packaging from vendor pages |
| MCP-Kali-Server | [Wh0am123/MCP-Kali-Server](https://github.com/Wh0am123/MCP-Kali-Server) [`00154c0`](https://github.com/Wh0am123/MCP-Kali-Server/commit/00154c053845b2ec4c3eef49ad09dd9bb2d3b7aa) | none: logs to the standard streams; `/tmp/mks_msf_resource.rc` while Metasploit runs; Kali: `/usr/share/mcp-kali-server/`, `/etc/default/` | scanner defaults only | none: no store; see [MCP-Kali-Server](offensive-frameworks/mcp-kali-server.md) | source; Kali packaging from vendor pages |
| Villager | no public repository; [PyPI `villager` 0.2.1rc1](https://pypi.org/project/villager/0.2.1rc1/) wheel, sha256 `c440177657b7c817c94b1d583e7e9bba1816bf56755313cf0903174651608790` | none: `dataset_output/` and `<task id>.mermaid` in the working directory | not determined: the code that reaches a target is not in the wheel | none: everything is relative to the working directory; see [Villager](offensive-frameworks/villager.md) | shipped package |
| CyberStrikeAI | [Sycun/CyberStrikeAI](https://github.com/Sycun/CyberStrikeAI) [`af6cf75`](https://github.com/Sycun/CyberStrikeAI/commit/af6cf7500c8eff357cc6c3f50e7c7b150fcfa836) (re-upload of the deleted original) | none: all state in the install folder (`data/conversations.db`, `data/pi-sessions/`, `tmp/c2/`); `~/.cyberstrike/venvs/<name>` holds only Python packages | its own implant: `X-Implant-Token` and `X-Session-Token` headers, `/tmp/.cs_ss.png`, `SystemUpdate` Run value and task, `com.apple.systemupdate.plist`; web shell User-Agent `CyberStrikeAI-WebShell/1.0` | none: the install folder has no fixed place; see [CyberStrikeAI](offensive-frameworks/cyberstrikeai.md) | source |
| CAI | [aliasrobotics/cai](https://github.com/aliasrobotics/cai) [`6dc7925`](https://github.com/aliasrobotics/cai/commit/6dc79257777f5f1c9500b4d2319935d34a47412e) | `~/.cai/` (transcripts in `logs/cai_*.jsonl`), `~/.cai_unattributed.log` and, on Linux, the continuous-ops unit `~/.config/systemd/user/cai-cops-*.service`; releases up to 0.5.10 write transcripts to `./logs/` | none fixed: commands chosen by the model, run on a target only over SSH or a shell the model opened; `execute_code` files named `exploit.<ext>` by default; `fetch_url`'s Chrome 124 User-Agent | `cai`; see [cai.md](cai.md#victim-host) | source |
| Strix | [usestrix/strix](https://github.com/usestrix/strix) [`6fd105f`](https://github.com/usestrix/strix/commit/6fd105fb8ed968a7c9f1a9e850c720f64f6e8053) | `~/.strix/`; one run folder per scan in `strix_runs/` under the start folder | none fixed; browser User-Agent Chrome 131, Chrome 125 on a proxy replay with none; clients that honor the proxy variables pass a Caido proxy in the sandbox container, while raw-socket scanners and requests to `localhost` do not | `strix`; see [strix.md](strix.md#victim-host) | source |
| Cairn | [oritera/Cairn](https://github.com/oritera/Cairn) [`8e7e0ea`](https://github.com/oritera/Cairn/commit/8e7e0ea67552383851dfcabfba0c4e9c8d007878) | `~/.local/share/cairn/cairn.db` on Linux and macOS (`<clone>/datas/cairn/` under Compose); the coding agents it runs keep their own state | none of its own: the coding agents choose every command, from a Kali worker container with host networking | `cairn`; see [cairn.md](cairn.md#victim-host) | source |
| Xalgorix | [xalgorix/xalgorix](https://github.com/xalgorix/xalgorix) [`69b2b01`](https://github.com/xalgorix/xalgorix/commit/69b2b01df835e4debc9559499ff58d18158924dd) | `~/.xalgorix/`, `~/.xalgorix.env`, `~/xalgorix-data/` of earlier builds; the Docker volume `xalgorix-data` | HTTP tools' User-Agent Chrome 120 on Windows; marker `XALG0R1XTEST`; callbacks to a public interactsh server; on the operator host, `/etc/systemd/system/xalgorix.service` | `xalgorix`; see [xalgorix.md](xalgorix.md#victim-host) | source |
| Pentest Swarm AI | [Armur-Ai/Pentest-Swarm-AI](https://github.com/Armur-Ai/Pentest-Swarm-AI) [`f21dce5`](https://github.com/Armur-Ai/Pentest-Swarm-AI/commit/f21dce59403738fa06cfe1107f5bfb39c9a9cbd3) | `~/.pentestswarm/` and `pentestswarm` in the configuration folder; each scan's `audit.jsonl` in `./reports` | the swarm runner's Chrome 141 macOS User-Agent; host `evil.pentestswarm.invalid` in its probes; on a crAPI target, an account `atk_<nonce>@example.com` | `pentest-swarm-ai`; see [pentest-swarm-ai.md](pentest-swarm-ai.md#victim-host) | source |
| Decepticon | [BitterSecurity/Decepticon](https://github.com/BitterSecurity/Decepticon) [`76849b1`](https://github.com/BitterSecurity/Decepticon/commit/76849b10439139fd3e04c2dfab62aacfedc9da08) | `~/.decepticon/`, `~/decepticon-workspace-backup/`, the operations daemon's systemd unit or launch agent; the Compose volumes `decepticon_langgraph_data`, `decepticon_postgres_data` and `decepticon_neo4j_data` | none fixed: the model writes each command, run in a Kali sandbox container with pinned recon tools (subfinder, httpx, katana, nuclei, naabu, gobuster) and an interactsh client at its own default server | `decepticon`; see [decepticon.md](decepticon.md#victim-host) | source |
| PentAGI | [vxcontrol/pentagi](https://github.com/vxcontrol/pentagi) [`bfe9bf1`](https://github.com/vxcontrol/pentagi/commit/bfe9bf15a5748c71d265cad6c1ef8eab293ce98b) (`v2.3.0`) | nothing under a home; the Docker volumes `<project>_pentagi-data`, `<project>_pentagi-postgres-data` (every conversation, in PostgreSQL) and one `pentagi-terminal-<N>-data` per engagement | none fixed: the model writes each command, run in a Kali worker container on the operator's host; callbacks reach the operator's address on two ports per engagement from 28000 to 29999 | `pentagi`; see [pentagi.md](pentagi.md#victim-host) | source |
| ARTEX | the mirror [Hinln/ARTEX](https://github.com/Hinln/ARTEX) [`e6ec569`](https://github.com/Hinln/ARTEX/commit/e6ec56999175509551a1e43a3ee3b053d0941bd9) of the deleted original (0.3.15), and six forks ([artex.md](artex.md#source-and-evidence)) | the install folder, `ARTEX` as the README clones it or `artex-<version>-<os>-<arch>` from a release package, with `config.json`, `jwt.key` and the data folder `data/`; the Compose volume `<project>_pgdata` or `install.sh`'s `artex-pg` | third parties report files and jobs named `artx*` and `zz*` and intent IDs such as `i34211`; the asset prober's User-Agent `artex-enrich/1.0` in 0.3.15, and Norma's `norma/0.4` | `artex`; see [artex.md](artex.md#victim-host) | source |
