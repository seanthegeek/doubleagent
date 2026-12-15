# Analysing

The analysis commands of `doubleagent` read what a collection run gathered,
or any directory tree you already have, and tell you which AI agents left
state in it and what those agents did. They run on the analyst's
workstation, never on the host under investigation, and they never change
the input.

| Command | Use it to | Writes |
| --- | --- | --- |
| `doubleagent detect` | See which users and agents an input holds, with file counts and sizes and whether a parser reads each agent. | stdout only; `--json` prints one JSON object |
| `doubleagent timeline` | Parse every transcript it can read into one timeline of prompts, responses, tool calls, tool results and system events, optionally cut to a time window or a text pattern. | `timeline.jsonl`, `sessions.jsonl` and `inventory.json` in the output directory, and a summary on stdout |
| `doubleagent fleet` | Merge the saved outputs of `doubleagent collect --inventory` from many hosts into one CSV. | one CSV, and a summary per agent on stdout |
| `doubleagent catalog` | Print the catalog the commands detect agents with: the table of agents and the places each keeps its state (paths under a home directory or in a project, or Docker or Podman volume names). | stdout only |

An input to `detect` or `timeline` can be the archive a collection run
wrote, that archive already extracted, or a loose tree such as a copied
home directory or a mounted disk image ([Inputs and detection](inputs.md)).

## Quick start

Options always come before the input. The paths below are an example case
directory holding one collection.

```sh
cd /cases/wsdev14

# Which users and agents does the collection hold?
doubleagent detect wsdev14_20261015T165610Z_agent-artifacts.tar.gz

# Build the timeline into a new directory
doubleagent timeline wsdev14_20261015T165610Z_agent-artifacts.tar.gz analysis

# Every shell command Claude Code ran, from the timeline
jq -r 'select(.agent == "claude-code" and .tool_name == "Bash") | .text' analysis/timeline.jsonl

# Only 1 to 3 October 2026 (UTC), or only the last three days
doubleagent timeline --since 2026-10-01 --until 2026-10-03 wsdev14_20261015T165610Z_agent-artifacts.tar.gz oct1-3
doubleagent timeline --since 3d wsdev14_20261015T165610Z_agent-artifacts.tar.gz recent

# Only rows whose text mentions curl or wget, in any case, with their tool calls and results
doubleagent timeline --match 'curl|wget' -i wsdev14_20261015T165610Z_agent-artifacts.tar.gz net

# A timeline to share, with the credentials the commands identify replaced
doubleagent timeline --no-secrets wsdev14_20261015T165610Z_agent-artifacts.tar.gz shared

# A home directory copied off a host by other means, or a mounted image
doubleagent timeline --host host02 /mnt/evidence /cases/host02/analysis

# One agent directory copied on its own, under its original name
doubleagent detect --user alice /cases/host03/alice/.claude

# A fleet audit: a directory of saved collect --inventory outputs, one per host
doubleagent fleet -o /cases/fleet/fleet-inventory.csv /cases/fleet/inventory
```

The output directory of `timeline` must be new or empty, and outside the
input. `detect` names the input and its host, then prints one line per
user, home and agent with its files, bytes and whether a parser reads it,
and one per agent of each project directory;
[detect in Output](timeline-output.md#detect) shows it over the example
collection and explains its `note:` and `problem:` lines.

## What comes out

`timeline` prints a summary and writes three files into its output
directory:

| File | What it holds |
| --- | --- |
| `timeline.jsonl` | One JSON record per line for each turn, tool call, tool result or system event, sorted by time. The `text` field holds the full text of the event, never shortened. |
| `sessions.jsonl` | One JSON record per session: first and last time, models, turn and tool-call counts, and whether the session was synced to a vendor's service, relayed through a messaging platform, started remotely or recovered from a second copy. |
| `inventory.json` | What was detected and what was parsed: the input, its notes and problems, the files per home and agent, the rows and sessions per project. |

The fields of each file, and the summary lines, are in
[Output](timeline-output.md). By default the output shows the evidence as
written, live credentials included; `--no-secrets` replaces the ones the
commands identify ([Secrets](timeline-output.md#secrets)).

## Exit codes

`0` usually means something was found and `1` that nothing was (`timeline`
and `fleet` still write their files); `2` is an error or a command-line
mistake, and `130` an interrupted run.
[Exit codes in Options](analyze-options.md#exit-codes) gives each command's
cases, and [Options](analyze-options.md) every option of `detect`,
`timeline`, `fleet` and `catalog`.

## Where to go next

| Page | Read it for |
| --- | --- |
| [Inputs and detection](inputs.md) | What an input may be, how files are attributed, the work directory, what cannot be read |
| [Options](analyze-options.md) | Every option of `detect`, `timeline`, `fleet` and `catalog`, its default, exit codes |
| [Output](timeline-output.md) | The `detect` output, the `timeline` summary, every field of the three files |
| [Filtering the timeline](filtering.md) | Time windows, `--match`, `--agent`, the time forms |
| [Reading and searching the output](searching.md) | jq, grep and DuckDB recipes, comparing times |
| [Fleet inventory](fleet.md) | `doubleagent fleet`: inputs, CSV columns, summary |
| [Supported agents](supported-agents.md) | Every catalog agent, whether it is parsed, the files read and the evidence |

The evidence behind every parser, with citations and the level each claim
rests on, is one document per agent, listed in the
[research index](../research/README.md).

## License

Copyright 2026 Sean Whalen. Licensed under the Apache License, Version 2.0.
See [LICENSE](../LICENSE).
