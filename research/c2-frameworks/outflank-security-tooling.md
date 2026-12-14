# Outflank Security Tooling

Outflank Security Tooling (OST) is a commercial, closed-source set of red-team tools from Outflank,
part of Fortra, built to work alongside Cobalt Strike. Its command-and-control (C2) piece is
Outflank C2, formerly Stage1 and abbreviated OC2 in the release notes: an implant (the program that
runs on a compromised host) for Windows, Linux and macOS. OST is delivered through a web portal,
and its full documentation sits behind the customer login, so this page rests on Fortra's public
release notes and datasheet, which list features rather than defaults. No AI or MCP (Model Context
Protocol) surface is documented.

## Source and evidence

No real install. Every claim is vendor documentation, fetched 2026-12-13, each page opened and the
sentence found: the
[Outflank Security Tooling (OST) release notes](https://hstechdocs.helpsystems.com/releasenotes/Content/_ProductPages/Outflank/Outflank.htm)
(2026-12-13), read as text with its markup stripped, and the
[Outflank Security Tooling datasheet](https://static.fortra.com/cobalt-strike/pdfs/datasheets/2022/fta-cbs-outflank-security-tooling-ds.pdf)
(2026-12-13), read with `pdftotext`; its footer code is `fta-cbs-0325-an-r4`. Release-note items
are cited by the date heading they sit under. No build, implant, payload or sample was obtained.
Outflank's own product pages answered HTTP 403 and Fortra's product page did not return readable
text, so neither is cited. Third-party write-ups about Outflank C2 were not used.

The release notes say of themselves: "This is a condensed version of the release notes. Full
technical release notes with bug fixes and under-the-hood enhancements are available to OST
customers via the portal." The datasheet lists "Full documentation within application portal".

## Operator host

### Server and client state

Not determined. The datasheet's technical specifications are "Cloud delivered platform", "Web
browser interface" and "Locally downloaded payloads". Where the Outflank C2 server runs, what it
stores, and what an operator's machine keeps after using the portal are not described in either
document. The release notes mention portal features (a "New Documentation Portal" on 30 April
2025, shared community content on the same date) but nothing about stored files, logs or
databases.

### AI and MCP surfaces

None found. A whole-word search of both documents for `mcp`, `llm`, `ai`, `agent` and `agentic`
finds only "Automatic User agent detection" (4 December 2024). The portal gained a guide, "the
introduction of Evil-O-4000, who will now help and guide you", giving input validation and
warnings (26 March 2025); the page does not say it is an AI. Separately, the client library that
Fortra's Cobalt Strike MCP server pins
([pyproject.toml](https://github.com/Cobalt-Strike/cobaltstrike-mcp-server/blob/267a9cad5af0219764a0761d690aca47d51785b6/pyproject.toml#L12))
is hosted in Outflank's GitHub organization:
[outflanknl/cs-sdk-python](https://github.com/outflanknl/cs-sdk-python) at
[`19b755b`](https://github.com/outflanknl/cs-sdk-python/commit/19b755bca18db6a157955fd4fd7d17a3243ef2b4),
whose
[README](https://github.com/outflanknl/cs-sdk-python/blob/19b755bca18db6a157955fd4fd7d17a3243ef2b4/README.md#L1-L4)
calls it an "Async Python SDK for the Cobalt Strike REST API". It is a Cobalt Strike client, not
part of OST; see [Cobalt Strike](cobalt-strike.md).

### Credentials and secrets

Not determined for the operator side. On the implant side, the release notes say Outflank C2 can
carry "Hardcoded proxy credentials" (7 October 2025), so a built implant may hold a proxy user name
and password.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| None documented | | | | the release notes and datasheet name no folder, variable, flag or setting for an operator-side store |

### Logs and temp files

Not determined. Neither document names a log, temporary file or folder on the operator side.

## Victim host

What follows is what the release notes say Outflank C2 and the OST tools do. None of it is a
default name, path or value.

### Files written

- **Implants by platform.** "Added configurable proxy support for Windows and Linux/macOS
  implants" (9 April 2025); "Fully static Linux implant, allowing it to function on a wide range of
  systems" (14 November 2024); "Dynamic configuration of macOS implant proxy settings" (15 January
  2025). The In-Phase Builder, a tool for initial-access payloads, gained a "Linux Python payload
  building option" (26 June 2025). Default file names and paths: not determined.
- **Dropped drivers.** KernelTool "Operators can now specify custom driver paths for dropping"
  (28 August 2025), so a vulnerable driver file is written to a path the operator chooses; the
  default path is not given.
- **Shortcut files.** A "Shortcut BOF" lets operators use Windows shortcut (`.lnk`) files (28
  August 2025). A BOF (Beacon Object File) is a small compiled module run inside the implant.
- **Lateral movement.** ShovelNG, OST's lateral-movement tool, can "upload your own executable
  (.exe) to be used as an execution context instead of one of the currently available LOLBINS"
  (17 April 2025); a LOLBIN is a program already shipped with Windows that an attacker reuses. The
  built-in LOLBINs and the upload path are not named.

### Persistence

None documented. The release notes name a "CreateService BOF for creating, stopping, and deleting
services" (8 June 2024) but no default service name, registry value, scheduled task or WMI
subscription.

### Services, named pipes and processes

- **Services.** The CreateService BOF above; names not documented.
- **Linked implants.** "Improved Linked implants DeepSleep" (4 December 2024) shows implants can be
  chained; the channel between them and any pipe name are not documented.
- **Injection and process creation.** "EarlyCascade injection is now also available in OC2 and
  ShovelNG" (25 September 2024); "Low level SpawnAs implementation based on novel research, which
  also serves as a UAC bypass at Stage 1" (8 May 2024); "PSPipeJack: a new tool using a novel
  lateral movement technique abusing tricks in PowerShell" (19 February 2024). No spawn-to
  (sacrificial) process default is given.
- **Monitoring tasks.** Asynchronous BOFs that keep running "while the implant is sleepmasked",
  including a keylogger, clipboard and login monitors (1 May 2025) and a port scanner (18
  September 2025).

### Network defaults

Not determined. The release notes mention configurable proxies tried "after direct and
system/user proxy failures" (9 April 2025), "System proxy support for Linux and macOS" and
"additional HTTP headers" (19 December 2024), and "Automatic User agent detection" (4 December
2024), with no default URI, header, port, user agent or certificate value.

### What the operating system records

- The CreateService BOF: [Service install](../offensive-frameworks.md#service-install).
- ShovelNG through a LOLBIN or an uploaded executable:
  [Process creation](../offensive-frameworks.md#process-creation) and
  [Execution records](../offensive-frameworks.md#execution-records).
- PSPipeJack's PowerShell use: [Script execution](../offensive-frameworks.md#script-execution).
- A dropped driver or shortcut file: [File creation](../offensive-frameworks.md#file-creation).
- Implant HTTP traffic through a proxy:
  [Web server access logs](../offensive-frameworks.md#web-server-access-logs).

### When the server runs on a compromised host

Not determined: the documents do not say where the Outflank C2 server runs or what it stores.

## Attribution

Every judgment of how distinctive an artifact is, or how often operators change it, is an
inference.

| Artifact | Side | How distinctive | How often changed |
| --- | --- | --- | --- |
| Implant names, paths, pipes and network values | victim | Not determined: none is documented | Not determined |
| Evasion features (sleep masks, stack spoofing, EarlyCascade injection) | victim memory | Low as indicators; the vendor describes them as ways to avoid detection | Nearly every release note entry changes one |
| Portal-delivered payloads downloaded to the operator's machine | operator | Not determined | Not determined |

AI-driven operation: no AI or MCP feature is documented for OST. Nothing in what Fortra published
distinguishes a command issued by an AI agent from one issued by a person, and a victim host would
show only the commands' effects.

## Confidence

- High: that the release notes and datasheet say what is quoted, as fetched on 2026-12-13.
- Not determined: every operator-side store, log and credential file; every implant default (file
  name, path, service, pipe, process, URI, header, port, user agent); and where the C2 server runs.
  The customer portal's documentation would answer them.
