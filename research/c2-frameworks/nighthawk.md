# Nighthawk

Nighthawk is a commercial, closed-source command-and-control (C2) framework from MDSec. Its source
is not public and none of the vendor's pages could be read for this page, so nothing about its
files, implant defaults or any AI or MCP (Model Context Protocol) surface is determined here. The
page records what was tried, so a later pass can pick up from it.

## Source and evidence

No real install. No vendor documentation could be read. Tried with `curl` on 2026-12-13, twice
during the day:

| Address | Result |
| --- | --- |
| `https://www.mdsec.co.uk/nighthawk/` | HTTP 522 (the vendor's content-delivery network reports that the site did not answer), no content |
| `https://www.mdsec.co.uk/` | HTTP 522, or no answer within the time limit |
| `https://nighthawkc2.io/` | the name did not resolve; this address came from a search-engine summary and is not confirmed as the vendor's |

No archive copy, third-party copy, leaked material or search-engine summary was used as evidence.
No build or sample was obtained.

## Operator host

### Server and client state

Not determined: no vendor page was read.

### AI and MCP surfaces

Not determined: no vendor page was read, so the absence of such a surface is not established
either.

### Credentials and secrets

Not determined.

### Relocation

| Method | Name | Moves | Replaces | Source |
| --- | --- | --- | --- | --- |
| None determined | | | | no vendor page was read |

### Logs and temp files

Not determined.

## Victim host

### Files written

Not determined.

### Persistence

Not determined.

### Services, named pipes and processes

Not determined.

### Network defaults

Not determined.

### What the operating system records

No Nighthawk value is known. For the record kinds any implant can leave, see
[Process creation](../offensive-frameworks.md#process-creation),
[Service install](../offensive-frameworks.md#service-install),
[Named pipes](../offensive-frameworks.md#named-pipes) and
[Execution records](../offensive-frameworks.md#execution-records).

### When the server runs on a compromised host

Not determined.

## Attribution

Not determined. No artifact of either side is known from the vendor, and nothing is known about
how an AI-driven operation would differ from a person's.

## Confidence

- Not determined: everything above. The vendor's product page and release posts on
  `www.mdsec.co.uk` are the sources to read once they answer.
