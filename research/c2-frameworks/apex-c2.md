# ApeX C2

ApeX C2 is a commercial, closed-source command-and-control (C2) framework from PhantomSec. Its
source is not public and none of the vendor's pages could be read for this page, so its files,
implant defaults and any AI or MCP (Model Context Protocol) surface are not determined here. The
page records what was tried, so a later pass can pick up from it.

## Source and evidence

No real install. No vendor documentation could be read. Tried on 2026-12-13:

| Address | Result |
| --- | --- |
| `https://phantomsec.tools/apex` | the TLS certificate presented did not verify, so no page was fetched |
| `https://phantomsec.tools/apex/agentic-operations` | the same failure |
| `https://www.phantomsec.tools/` | the name did not resolve; this address is a guessed variant of `phantomsec.tools` and is not confirmed as the vendor's |

The certificate received for `phantomsec.tools` was issued by a Fortinet firewall appliance, not a
public certificate authority, and had expired on 2026-12-10, which points to a device on this
machine's network path rather than to the vendor's own certificate (inference). Certificate checking
was not turned off. No archive copy, third-party copy or search-engine summary was used as
evidence. A search-engine summary seen during the first pass described an AI operator reached over
MCP; it is not a page that was read, and nothing here rests on it. No build or sample was obtained.

## Operator host

### Server and client state

Not determined: no vendor page was read.

### AI and MCP surfaces

Not determined. If the product does offer an MCP server, the conversation that drives it would be
kept by whichever AI client the operator connects, such as
[Claude Code](../claude-code.md) or [Codex CLI](../codex-cli.md), and those clients' pages describe
their own transcripts; that is an inference, not a vendor statement.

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

No ApeX value is known. For the record kinds any implant can leave, see
[Process creation](../offensive-frameworks.md#process-creation),
[Service install](../offensive-frameworks.md#service-install),
[Named pipes](../offensive-frameworks.md#named-pipes) and
[Execution records](../offensive-frameworks.md#execution-records).

### When the server runs on a compromised host

Not determined.

## Attribution

Not determined. No artifact of either side is known from the vendor. What would distinguish an
AI-driven operation in ApeX's own records is not known; on the operator host, an AI client's
transcript naming ApeX tools would be the place to look (inference).

## Confidence

- Not determined: everything above. The vendor's `/apex` and `/apex/agentic-operations` pages are
  the sources to read once they can be fetched with a verified certificate.
