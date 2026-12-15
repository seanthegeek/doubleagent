# Analysis output

The analysis commands read a collection, or any directory tree, and answer
two questions. `doubleagent detect` says which agents left state in the
input, for which users and projects, and whether DoubleAgent can parse each
one; it prints to stdout and writes nothing. `doubleagent timeline` parses
every transcript it can and writes three files into its output directory:
`timeline.jsonl`, one record per prompt, reply, tool call, tool result or
system event; `sessions.jsonl`, one record per session; and
`inventory.json`, what was found and what was parsed. `doubleagent catalog`
prints the catalog of agent paths the other commands match against.

Read this page to find out what a line of output means. The commands'
options are on the [analysis options page](analyze-options.md), the
[filtering page](filtering.md) explains `--since`, `--until`, `--agent`
and `--match`, and [searching.md](searching.md) has recipes for reading
the files with `jq` and `grep`.

| Output | Written by | What it holds | Reference |
| --- | --- | --- | --- |
| stdout of `detect` | `doubleagent detect INPUT` | The input, its kind and host, notes, unreadable files, and a table of homes and of projects with the agents in each | [detect](#detect) |
| stdout of `detect --json` | `doubleagent detect --json INPUT` | The same as one JSON object | [detect --json](#detect---json) |
| stdout of `timeline` | `doubleagent timeline INPUT OUTPUT_DIR` | The input, notes and problems, filter and deduplication counts, the agents parsed, and row and session counts | [timeline](#timeline) |
| `timeline.jsonl` | `doubleagent timeline` | One record per event, sorted by time | [timeline.jsonl](#timelinejsonl) |
| `sessions.jsonl` | `doubleagent timeline` | One record per session: its times, models and counts | [sessions.jsonl](#sessionsjsonl) |
| `inventory.json` | `doubleagent timeline` | What `detect --json` prints, plus row and session counts per project and per agent | [inventory.json](#inventoryjson) |
| stdout of `catalog` | `doubleagent catalog` | The catalog tables, or with `--agents` each agent and whether it is parsed | [catalog](#catalog) |

The two JSONL files and `inventory.json` are an interface
([Compatibility](#compatibility)), and every record has every field.

By default the output shows secrets as the evidence holds them: a token in
a transcript, a password in a repository's remote URL. `--no-secrets`
replaces the ones DoubleAgent identifies; [Secrets](#secrets) says which
those are and which are shown either way.

## The example collection

The examples on this page are the real output of the commands over one
collection, kept in the source tree as
[`internal/input/testdata/fixtures/example.tar.gz`](../internal/input/testdata/fixtures/example.tar.gz)
and shown here at the path a responder would give it,
`/cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz`. Each
example's command line is shown just above it; the `timeline` runs write
into `out`, a directory below the current one. The version recorded in
`inventory.json` reads
`0.0.0-dev`, the version of a build no release stamped, here the tests that
make the examples; a build made from a checkout adds `+` and the first
twelve hex digits of its commit (`0.0.0-dev+90723564ea03`), then
`-modified` when the tree had uncommitted changes.

The collection is synthetic: its agents' files were written from the
record shapes of the agents' research documents, with invented contents,
and its `collection.json` and `manifest.jsonl` record a collection run on
`wsdev14`, a Linux workstation, on 2026-10-15, with the users `alice` and
`bob` and the repository `/srv/proj`. A file whose record sets no
modification time has 15:56:10 UTC that day, an hour before the
collection. It holds:

- alice's Claude Code files: transcripts whose tool calls are `tool_use`
  rows joined to their `tool_result` rows on `tool_use_id`, with
  `permission decision:` rows beside the calls, `permission mode:` rows
  (one from a record with no time, so its row has no timestamp), `/model`
  commands as `slash command:` rows and `model: <old> -> <new>` rows on a
  switch, and scratchpads as `scratch directory:` rows. A session bound to
  Remote Control (Claude Code's feature for driving a local session from
  claude.ai or a phone), the session another process's registry file under
  `.claude/sessions/` names, a session the Remote Control server spawned
  and a cloud session brought to the host with `claude --teleport` give
  the `remote control:`, `session synced:` and `session origin: remote`
  rows listed under [Claude Code](#claude-code).
  `.claude/history.jsonl` repeats prompts the transcripts hold, which are
  dropped as duplicates and counted on the `dropped:` line
  ([Secondary sources](#secondary-sources)), and keeps one prompt of a
  session whose transcript is gone, in `/srv/old`, whose row reads
  `recovered` `yes`. `.claude/settings.json` gives `permission setting:`
  rows with an empty `project_path`, and `.claude.json` rows for
  `/srv/proj`.
- alice's Codex CLI files: a rollout (Codex's transcript file) with a
  `git remote:` row naming the repository's URL, `model:` and
  `permission mode: approval=... sandbox=...` rows and an `apply_patch`
  call; its prompt history; the state database, whose `threads` rows give
  `thread record:` rows; and the thread history database, whose turns of a
  thread with no rollout read `recovered` `yes`.
- alice's Cursor files: the editor's state database, with
  `source host: github` rows and cloud agents whose sessions read `origin`
  `remote`; the CLI's settings, as `permission setting:` rows; and agent
  transcripts, one of whose last line was cut mid-write, as a copy taken
  while the agent runs can catch it: a `parser: unparseable line` row with
  an empty `timestamp_utc`, so it sorts after every timed row, with every
  row before it kept.
- alice's Aider history files, and an Amp settings file: DoubleAgent has
  no parser for Amp, so it is listed under `detected but not parsed`.
- bob's Gemini CLI and Ollama files. The Gemini CLI home also holds the
  stores of past use beside its chats (the activity log, a tool
  checkpoint, `memory/` files, a clipboard image and a copied error
  report), whose rows are `system` rows or second copies of the chats'
  turns. A Gemini CLI chat the manifest lists as collected is missing from
  `fs/`, which gives a `problem:` line, and the manifest row of an Ollama
  model file is cut short, which gives the `manifest row did not parse`
  note. Ollama's prompt history records no times, so its rows have an
  empty `timestamp_utc`.
- The files of `/srv/proj`: `.git/HEAD` and `.git/config`, which names the
  remotes `origin` and `upstream`, are shared files, and
  `.claude/settings.local.json` gives `permission setting:` rows with
  `project_path` `/srv/proj`.
- Two excluded directories, alice's `.claude/cache` and bob's
  `.ollama/models/blobs`, recorded as `skipped_excluded` rows of a used
  install's size.

The [timeline.jsonl](#timelinejsonl) example is a filtered run, so that it
stays short; the other examples are those of the unfiltered run.

## detect

`doubleagent detect` prints, one per line: `input:`, the input as given;
`kind:`, how it was read (for a loose input,
`loose (no manifest; user and home inferred from paths)`); `host:`, the
host name (`(unknown)` when neither `--host` nor the collection names
one); one `note:` line per note; and one `problem:` line for each
directory or file inside the input that could not be read and each
manifest row whose file is missing from the collection
([Unreadable inputs](inputs.md#unreadable-inputs)). Then come up to two
tables, each after a blank line. `--files` adds, after them, one
`user<TAB>agent<TAB>path` line per attributed file, in manifest order.

| Kind | Input |
| --- | --- |
| `archive` | An archive that unpacked to a collection: a tar (plain, or gzip- or bzip2-compressed) or a zip, recognised by its first bytes, which `detect` extracts into a temporary directory and removes afterwards |
| `collected` | An extracted collection: a directory holding `manifest.jsonl` and `fs/` |
| `loose` | Any other directory, such as a home copied from a disk image, or an archive that did not unpack to a collection |

| Note | Meaning |
| --- | --- |
| `archive sha256 verified against <name>` | The archive's SHA-256 digest equals the first word of `<archive>.sha256` beside it |
| `WARNING archive sha256 <digest> does not match <name> (<expected>)` | The digests differ: the archive is not the one the collection run wrote |
| `WARNING archive sha256 not checked: <path>: <reason>` | The `.sha256` file beside the archive could not be read |
| `collection.json unreadable: <reason>` | The collection's summary did not read; the host and project list it gives are missing |
| `<n> manifest row did not parse`, `<n> manifest rows did not parse` | Lines of `manifest.jsonl` that are not valid records; their files are not attributed |
| `fs/ found without manifest.jsonl; treating fs/ as the root` | A collection without its manifest, read as a loose tree |
| `root is a <agent> directory; treating its parent as the home` | A loose input that is one agent's directory, such as a copied `.claude` |

The first table has one line per user, home and agent outside any project
directory, in the order each one's first file was met, with the columns
`user`, `home` (cut to 32 characters), `agent`, `files`, `bytes` and
`parser` (`yes`, or `detect only` for an agent DoubleAgent finds but has
no parser for). Its homes are user homes and Docker or Podman volumes,
never a project directory. `files` counts the collected files present in
the collection (in a loose input, the files under a catalog path), and
`bytes` adds up their manifest `size` (in a loose input, their size on
disk).

The second table, printed when there is a project directory to list, has
one line per agent of each project, sorted by project path and then by
agent, with the columns `project` (cut to 40 characters), `users` (the
users whose manifest rows name the directory, sorted and joined by `,`),
`agent`, `files`, `bytes` and `parser`; the path and users are printed on
a project's first line only. A `(shared)` line with an empty `parser`
column follows when the project holds shared files, and a
`  remotes: ` line when its `.git/config` names remotes: per remote,
sorted by name and joined by `, `, the name and its `url` values separated
by spaces, then ` (push <pushurl> ...)` when the remote sets push URLs.

The second table counts each file present in the collection whose row's
`home` is a project directory: a path `collection.json` `projects` lists
(the directories the collection run collected from, found or given with
`-p`), or the `home` of a collected file row of the same user with agent
`project`. A project directory none of whose files is in the collection is
therefore not listed, and a loose input holds no project directory, so the
second table is not printed for it.

A project file belongs to the agent that owns it: a repository's
`.claude/` to `claude-code`, its `.aider.chat.history.md` to `aider`. A
manifest row with agent `project` is given the agent of the most specific
entry of the catalog's project table whose glob matches the file's path
relative to the project directory (the `# project artifacts` section of
`doubleagent catalog`). Some project files are read by several agents and
belong to none: these shared files keep agent `project`, are counted on
the project's `(shared)` line, and are the `project|` lines of that
table. [`research/shared.md`](../research/shared.md) and the agents'
research documents cite each reader:

- `AGENTS.md`, the repository instruction file read by Codex CLI, Copilot
  CLI, Amp, OpenCode, Crush, Factory Droid, Kilo Code, Zed and pi, and its
  variants `AGENTS.override.md` (Codex CLI, pi, Hermes) and `AGENT.md`
  (Amp, Zed).
- `.agents/`, the cross-tool skills directory that Codex CLI, Copilot CLI,
  Amp and Muse Code read.
- `.mcp.json`, the project's list of MCP (Model Context Protocol) servers,
  read by Claude Code, Copilot CLI and Muse Code.
- `.github/copilot-instructions.md`, `.github/git-commit-instructions.md`
  and `.github/instructions/`, the GitHub Copilot instruction files, read
  by the Copilot editor extensions, Copilot CLI, Crush and Zed.
- `SOUL.md` and `USER.md`, the persona and user-profile files of an
  OpenClaw or nanobot workspace; Hermes reads `SOUL.md` too.
- The repository's git metadata: `.git/HEAD`, `.git/config`,
  `.git/FETCH_HEAD`, `.git/packed-refs`, `.git/refs/`, `.git/logs/`,
  `.git/worktrees/` and `.git/info/exclude`, the checked-out branch, the
  remotes, the branches, the reflog and the local ignore rules, which say
  where the code came from and where it may have been pushed rather than
  which agent worked there.
  [Git metadata in `docs/coverage.md`](coverage.md#git-metadata) says what
  each file holds and what under `.git/` is not collected.

`project` is not an agent, so it never appears as one in either table. A
shared file cannot say which agent used it: a repository holding only
`AGENTS.md` shows that some agent was set up there, not which one.

`no agent artifacts found` is printed, with exit code 1, when both tables
are empty. Otherwise the exit code is 0.

The example collection gives the `note:` line of its cut manifest row and
the `problem:` line of bob's missing Gemini CLI chat; alice's and bob's
homes, with `amp` marked `detect only`; and `/srv/proj`, with its Claude
Code settings file, a `(shared)` line for its `.git/` files and the
`remotes:` line of its `.git/config`:

```sh
doubleagent detect /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz
```

<!-- example output: detect-text -->
```text
input:   /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz
kind:    archive
host:    wsdev14
note:    1 manifest row did not parse
problem: /home/bob/.gemini/tmp/6b9af143446a411aefa3edb76e4693799bd7513e7ed8d919962d6713d3d3b972/chats/session-2026-09-30T08-00-b2c3d4e5.json: missing from the collection

user           home                             agent                 files        bytes  parser
alice          /home/alice                      claude-code              23        40040  yes
alice          /home/alice                      codex-cli                 8        59166  yes
alice          /home/alice                      cursor                   11       100667  yes
alice          /home/alice                      aider                     4         1379  yes
alice          /home/alice                      amp                       1           96  detect only
bob            /home/bob                        gemini-cli               17        20363  yes
bob            /home/bob                        ollama                    6          300  yes

project                                  users          agent                 files        bytes  parser
/srv/proj                                alice          claude-code               1           70  yes
                                                        (shared)                  2          486
  remotes: origin git@github.com:alice/proj.git https://mirror.example.com/alice/proj.git (push https://alice:FIXTURE-TOKEN@github.com/alice/proj.git), upstream https://github.com/upstream/proj.git
```
<!-- end example output: detect-text -->

### detect --json

With `--json`, `doubleagent detect` prints the same data as one JSON
object, indented by two spaces, and exits 0 even when nothing was found.
`homes` holds the first table grouped by home, with each home's agents
sorted by name, where the table lists them in the order their first file
was met. `projects` adds each project's `remotes` and `head`:

```sh
doubleagent detect --json /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz
```

<!-- example output: detect-json -->
```json
{
  "input": "/cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz",
  "kind": "archive",
  "host": "wsdev14",
  "notes": [
    "1 manifest row did not parse"
  ],
  "homes": [
    {
      "user": "alice",
      "home": "/home/alice",
      "inferred": false,
      "agents": [
        {
          "agent": "aider",
          "files": 4,
          "bytes": 1379,
          "parser": true
        },
        {
          "agent": "amp",
          "files": 1,
          "bytes": 96,
          "parser": false
        },
        {
          "agent": "claude-code",
          "files": 23,
          "bytes": 40040,
          "parser": true
        },
        {
          "agent": "codex-cli",
          "files": 8,
          "bytes": 59166,
          "parser": true
        },
        {
          "agent": "cursor",
          "files": 11,
          "bytes": 100667,
          "parser": true
        }
      ]
    },
    {
      "user": "bob",
      "home": "/home/bob",
      "inferred": false,
      "agents": [
        {
          "agent": "gemini-cli",
          "files": 17,
          "bytes": 20363,
          "parser": true
        },
        {
          "agent": "ollama",
          "files": 6,
          "bytes": 300,
          "parser": true
        }
      ]
    }
  ],
  "projects": [
    {
      "path": "/srv/proj",
      "users": [
        "alice"
      ],
      "agents": [
        {
          "agent": "claude-code",
          "files": 1,
          "bytes": 70,
          "parser": true
        }
      ],
      "shared_files": 2,
      "shared_bytes": 486,
      "remotes": [
        {
          "name": "origin",
          "urls": [
            "git@github.com:alice/proj.git",
            "https://mirror.example.com/alice/proj.git"
          ],
          "pushurls": [
            "https://alice:FIXTURE-TOKEN@github.com/alice/proj.git"
          ]
        },
        {
          "name": "upstream",
          "urls": [
            "https://github.com/upstream/proj.git"
          ],
          "pushurls": []
        }
      ],
      "head": "main"
    }
  ],
  "problems": [
    "/home/bob/.gemini/tmp/6b9af143446a411aefa3edb76e4693799bd7513e7ed8d919962d6713d3d3b972/chats/session-2026-09-30T08-00-b2c3d4e5.json: missing from the collection"
  ]
}
```
<!-- end example output: detect-json -->

`inferred` is `true` only in a loose input, where `projects` is always
`[]`, so no one run shows both. With `--files` the object also holds the
`files` key, which the example leaves out. Its keys, in order:

| Key | Type | Meaning |
| --- | --- | --- |
| `input` | string | The input path as given on the command line, as on the `input:` line. |
| `kind` | string | `archive`, `collected` or `loose`, the kinds [detect](#detect) describes. |
| `host` | string | `--host` when given, else `collection.json` `hostname`, else `""`. |
| `notes` | array of strings | The `note:` lines without their prefix, in the order they were made ([detect](#detect) lists them). `[]` when there are none. |
| `homes` | array of objects | The first table, grouped by home: one per user home and Docker or Podman volume, in the order its first collected row was met; project directories are left out (they are `projects`). |
| `homes[].user` | string | The home's owner: the manifest `user`, or in a loose input the user inferred from the path; `--user` when neither names one; `""` when unknown. |
| `homes[].home` | string | The manifest `home`, the path on the source host: a user's home or a Docker volume's `_data`, never a project directory. In a loose input the home's path relative to the input root with a leading `/`, or `""` when the input root is the home or an agent directory; the text table prints the home's path on the analyst's disk there instead. |
| `homes[].inferred` | boolean | `true` in a loose input, where user and home come from the path; `false` when they come from a manifest. |
| `homes[].agents` | array of objects | One per agent with at least one file in this home, sorted by `agent`; `[]` when every file of the home is missing from the collection. Never holds `project`. |
| `homes[].agents[].agent` | string | Catalog agent name. |
| `homes[].agents[].files` | integer | Files attributed to this agent in this home: collected manifest rows of type `file` whose file is present under `fs/`, or files under a matched catalog path in a loose input. |
| `homes[].agents[].bytes` | integer | Their total size: the sum of the manifest `size` values, or of the sizes on disk in a loose input. |
| `homes[].agents[].parser` | boolean | `true` when DoubleAgent has a parser for this agent, `false` when it is detected only. |
| `projects` | array of objects | The second table: one per project directory it lists ([detect](#detect) says which), sorted by `path`. `[]` when there is none, always in a loose input. |
| `projects[].path` | string | The project directory as the manifest's `home` records it, the path the collection run recorded; for a collection of a mounted disk image it still starts with the image root the run was given with `-r`. |
| `projects[].users` | array of strings | The distinct users whose rows name the directory, sorted. |
| `projects[].agents` | array of objects | One per agent that owns at least one file in the directory, sorted by `agent`. Never holds `project`; `[]` when the directory holds only shared files, such as a repository with an `AGENTS.md` and nothing else. |
| `projects[].agents[].agent` | string | Catalog agent name. |
| `projects[].agents[].files` | integer | Files of this agent in the directory, counted as for `homes[].agents[].files`. |
| `projects[].agents[].bytes` | integer | Their total manifest `size`. |
| `projects[].agents[].parser` | boolean | `true` when DoubleAgent has a parser for this agent, `false` when it is detected only. |
| `projects[].shared_files` | integer | The shared files in the directory: files several agents read, which the manifest records with agent `project` rather than an owner ([detect](#detect) lists them and their readers). 0 when there is none. |
| `projects[].shared_bytes` | integer | The total manifest `size` of those shared files. |
| `projects[].remotes` | array of objects | The remotes of the directory's `.git/config`, one per `[remote "<name>"]` section that sets a non-empty `url` or `pushurl`, sorted by `name`; `[]` when the collection holds no `.git/config` there (a directory that is not a repository, or a linked worktree or submodule whose `.git` is a file). The file is read as git reads it ([Readers of evidence formats in `docs/internals.md`](internals.md#readers-of-evidence-formats)); a value git rejects (a quoted one the file ends inside, or one holding an escape git does not define) is left out and listed under `problems` as `<path>: line <n>: unterminated quoted value` or `<path>: line <n>: unsupported escape \q`. The deprecated `[remote.name]` header form names the same remote as `[remote "name"]`. A `.git/config` or `.git/HEAD` that cannot be read (not a regular file, a permission or I/O error) leaves `remotes` `[]` and `head` `""` and is listed under `problems` as `<path>: <reason>`. |
| `projects[].remotes[].name` | string | The remote's name, as the section header spells it (`origin`, `upstream`). |
| `projects[].remotes[].urls` | array of strings | Every `url` value of the section, in file order; `[]` when it sets none. Git fetches from the first and, when the section sets no `pushurl`, pushes to every one. A URL may carry credentials in its user part (`https://<user>:<token>@<host>/...`; [Secrets](#secrets)). |
| `projects[].remotes[].pushurls` | array of strings | Every `pushurl` value of the section, in file order; `[]` when it sets none. Git pushes to every one, so a second value is a second destination of each push. These are the values the file records, not git's fallback to `urls`, and they may carry credentials as `urls` can. |
| `projects[].head` | string | What the directory's `.git/HEAD` names: the checked-out branch (`main` for `ref: refs/heads/main`), the full ref for any other symbolic ref, or the commit hash of a detached HEAD; `""` when the collection holds no `.git/HEAD` there. Last key of the object. |
| `problems` | array of strings | The `problem:` lines without their prefix, `<path>: <reason>`: each directory or file inside the input that could not be read while it was opened, and each collected manifest row whose file is missing from `fs/` (see [Unreadable inputs](inputs.md#unreadable-inputs)). `[]` when there are none. |
| `files` | array of objects | Only with `--files`: one per attributed file, in the order the manifest lists them (the order the walk met them in a loose input). It mirrors the manifest file by file, so a shared file such as `AGENTS.md` appears here with agent `project`. |
| `files[].user` | string | As `homes[].user`. |
| `files[].agent` | string | The attributed agent: the manifest `agent`, or for a project file the manifest records with agent `project` the agent of the project table entry that matches it ([detect](#detect)); `project` for a shared file (`AGENTS.md`, `.mcp.json`). |
| `files[].path` | string | The file's path on the source host, as the manifest records it. |

## timeline

`doubleagent timeline [options] INPUT OUTPUT_DIR` writes `timeline.jsonl`,
`sessions.jsonl` and `inventory.json` into `OUTPUT_DIR`, and writes them
even when no rows were produced. `OUTPUT_DIR` must be a new or empty
directory outside the input: the command creates it when it is missing,
and refuses, with exit code 2, a path that is not a directory (a symbolic
link is not one) and a directory that is not empty, both before reading
the input, and a directory inside the input directory.

Its stdout lines, in order:

| Line | When | What it says |
| --- | --- | --- |
| `input:` | always | The input as given, then its kind in parentheses ([detect](#detect)) |
| `host:` | always | The host name, `(unknown)` when nothing names one |
| `note:` | per note | As in [detect](#detect) |
| `problem:` | per problem | A directory or file of the input that could not be read, a manifest row whose file is missing, and a file a parser could not read whose error no `parser:` row reports ([Unreadable inputs](inputs.md#unreadable-inputs)) |
| `window:` | with `--since` or `--until` | `<since> to <until>`, the bounds resolved to UTC, `(start)` or `(end)` for an open side, then `, undated rows kept` with `--keep-undated` |
| `match:` | with `--match` | The patterns joined by ` \| `, then ` (ignore case)` with `-i` |
| `filtered:` | with `--since`, `--until` or `--match` | `<n> outside the window, <n> without a timestamp, <n> not matching`: the rows each filter dropped |
| `dropped:` | always | `<n> duplicate rows from secondary sources`, then per agent with any, sorted, `(<agent> <n>, ...)`: second copies of an event dropped because the agent's primary store, or another copy, records it ([Secondary sources](#secondary-sources)) |
| `agents:` | always | The agents of the input in groups, below |
| `rows:` | always | `<n> in <OUTPUT_DIR>/timeline.jsonl`, then one indented line per agent and `turn_type` with its count, sorted by agent and type |
| `sessions:` | always | `<n> in <OUTPUT_DIR>/sessions.jsonl`, then in parentheses the counts of sessions that are synced, relayed, remote and recovered, each part only when its count is above 0 and the parentheses only when one is ([sessions.jsonl](#sessionsjsonl)) |
| `inventory:` | always | `<OUTPUT_DIR>/inventory.json (homes, projects, scratch directories, counts per agent, problems)` |

The paths on the `rows:`, `sessions:` and `inventory:` lines are
`OUTPUT_DIR` as given, joined with the file name. The exit code is 0 when
at least one row was written and 1 when none was; the files are written
either way.

The `agents:` line reads `none were found` when the input holds no agent
data (where `detect` prints `no agent artifacts found`). Otherwise it
lists, each group sorted and comma-separated:

| Group | Agents |
| --- | --- |
| `parsed:` | The agents whose parsers produced rows, before the filters; `none` when there is none |
| `detected but not parsed:` | The agents of the input, in a home or a project, that have no parser and whose files hold records a parser is wanted for: the `backlog` rows of the [agents page](supported-agents.md); `none` when there is none |
| `collected only:` | The agents of the input whose files hold nothing to parse, such as a token store or configuration: the `collected` rows of the agents page; present only when it has an entry |
| `parser found no rows:` | The agents of the input whose parser read their files and produced no rows, such as a data directory holding only an empty database; with `--agent`, only the agents selected; present only when it has an entry |

Shared files (agent `project`, [detect](#detect)), which every parser is
offered, are never listed in a group.

For the example collection the `note:` and `problem:` lines repeat those
of `detect`; the `dropped:` line counts the history prompts and other
second copies that a transcript also records; and the `sessions:` line
counts as synced the Claude Code sessions bound to Remote Control, spawned
by it or teleported, the Cursor cloud agents and a Codex CLI thread whose
feedback report was uploaded, as remote the Remote Control spawn, the
teleported session and the cloud agents, and as recovered the sessions
whose rows come in whole or in part from second copies:

```sh
doubleagent timeline /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz out
```

<!-- example output: timeline-stdout -->
```text
input:     /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz (archive)
host:      wsdev14
note:      1 manifest row did not parse
problem:   /home/bob/.gemini/tmp/6b9af143446a411aefa3edb76e4693799bd7513e7ed8d919962d6713d3d3b972/chats/session-2026-09-30T08-00-b2c3d4e5.json: missing from the collection
dropped:   27 duplicate rows from secondary sources (aider 2, claude-code 2, codex-cli 12, cursor 3, gemini-cli 8)
agents:    parsed: aider, claude-code, codex-cli, cursor, gemini-cli, ollama; detected but not parsed: amp
rows:      335 in out/timeline.jsonl
           aider          assistant    2
           aider          system       11
           aider          tool_result  5
           aider          user         5
           claude-code    assistant    6
           claude-code    system       97
           claude-code    tool_result  10
           claude-code    tool_use     10
           claude-code    user         17
           codex-cli      assistant    2
           codex-cli      system       17
           codex-cli      tool_result  4
           codex-cli      tool_use     4
           codex-cli      user         2
           cursor         assistant    4
           cursor         system       56
           cursor         tool_result  4
           cursor         tool_use     5
           cursor         user         6
           gemini-cli     assistant    4
           gemini-cli     system       39
           gemini-cli     tool_result  7
           gemini-cli     tool_use     7
           gemini-cli     user         7
           ollama         system       3
           ollama         user         1
sessions:  22 in out/sessions.jsonl (7 synced, 4 remote, 7 recovered)
inventory: out/inventory.json (homes, projects, scratch directories, counts per agent, problems)
```
<!-- end example output: timeline-stdout -->

## JSONL encoding

`timeline.jsonl` and `sessions.jsonl` are UTF-8 without a byte order mark,
one JSON object per line, each line ended by LF, with no header line.
Every object has every field, in the order the tables below list. A field
with no value holds `""`, never `null`; every field is a string except the
integers `source_line`, `user_turns`, `assistant_turns` and `tool_calls`
and the array `models`. A line holds no literal line break: a newline
inside `text` is written `\n`, and U+2028 and U+2029 as `\u2028` and
`\u2029`, because some line readers split on them. Other control
characters are written as JSON escapes, and a byte that is not valid UTF-8
as `�`, one per byte. Other non-ASCII text is written as UTF-8, and
`<`, `>` and `&` as themselves, so a search for text matches as typed.
There is no space after `:` or `,`, the layout `jq -c` prints, so a `grep`
pattern such as `"agent":"codex-cli"` matches the file and `jq` output
alike.

## timeline.jsonl

`timeline.jsonl` holds one record per event: a prompt the user typed, a
reply, a tool call, its result, and `system` rows for everything else an
agent records (permission and model state, sync markers, injected
context, files that could not be read). Rows are sorted by
`timestamp_utc`, then `source_file`, then `source_line`; rows without a
timestamp come last ([Row order and system rows](#row-order-and-system-rows)).
Thinking and reasoning blocks are left out unless `--include-thinking` is
given. Its fields, in order:

| Field | Type | Meaning |
| --- | --- | --- |
| `timestamp_utc` | string | ISO 8601 UTC with milliseconds, `2026-10-03T16:55:31.123Z`. Times recorded without a zone are taken as UTC. Epoch numbers above 10^11 are read as milliseconds, smaller ones as seconds. Empty when the record has none. |
| `host` | string | `--host` when given, else `collection.json` `hostname`. Empty for loose input without `--host`. |
| `user` | string | From the manifest, inferred from the path, or `--user`. |
| `agent` | string | Catalog agent name of the parser that produced the row. |
| `session_id` | string | The agent's own session or thread identifier. |
| `project_path` | string | Working directory recorded for the turn. A Windows path, one that starts with a drive letter and a separator or with `\\`, is written in one canonical form whichever store recorded it: upper-case drive letter, backslash separators, no repeated separators and no trailing separator except in a drive root (`C:\`), and the extended-length prefix `\\?\` removed (`\\?\UNC\server\share` becomes `\\server\share`), so `c:/Users/sean/demo/` is `C:\Users\sean\demo`. The case after the drive is kept as recorded. A path holding a URL credential that `--no-secrets` replaces keeps its text as recorded from the element that holds its first `://` or `:\/\/` on, so `C:/proj/https://u:pw@host/x` is `C:\proj\https://u:pw@host/x` and the credential is still found in its URL; no Windows folder name holds a colon. Such a path longer than 4,096 bytes is cut before that part, which it leaves out whole. Any other path, POSIX paths included, is written as recorded. A `file:` URI is turned into a path by the parser that reads it. |
| `git_branch` | string | Branch recorded for the turn, where the agent logs one. |
| `turn_type` | string | `user`, `assistant`, `tool_use`, `tool_result`, `system`, or `thinking` with `--include-thinking`. |
| `model` | string | Model that produced the turn, where recorded. |
| `tool_name` | string | For `tool_use` rows: the tool ([Codex CLI and Open Interpreter](#codex-cli-and-open-interpreter) says how a Codex command run is named). |
| `tool_use_id` | string | Links a `tool_use` row to its `tool_result`. |
| `text` | string | The event's full text, with leading and trailing whitespace removed and inner line breaks and indentation kept: the prompt, the response, the tool output, or for a tool call its most identifying argument (the Bash command, the edited file, the search pattern, the fetched URL), else the arguments as JSON. It is never truncated, so the timeline is a complete transcript, one event per line. |
| `source_file` | string | Path of the record on the source host, as in the manifest. In a loose input it is the path relative to the input root with a leading `/`, or relative to the home when the input root is the home or an agent directory. |
| `source_line` | integer | Where the record is in that file, so the full record can be read. For line-oriented files (JSONL, Markdown, text) the 1-based line number. For SQLite stores it is the record's `rowid` (Tabby events: the event id), and for JSON documents an array index or `1`. The Parser plan of the agent's research document says which. `0` when no position applies. |
| `recovered` | string | `yes` when the row is an event (any `turn_type` but `system`) from a secondary source of its agent (see [Secondary sources](#secondary-sources)) that survived deduplication, so the agent's primary store does not hold the event; also the `user` and `assistant` rows the `cursor` parser takes from the `agentKv` prompt blobs of a conversation deleted in the editor, which the editor's database still holds although the conversation's own records are gone; also the turns the `kiro` parser recovers from a conversation's checkpoint snapshots or tangent-mode main history, which the conversation's own history no longer holds; also the `user` rows the `cody` parser takes from the typed-prompt `input` list of a chat history, for the prompts that no chat of the same account (for the list kept outside any account, none of the history's own chats) holds in a message's `text` or `displayText`. `""` for every other row, including every `system` row of a secondary source (an index header, a thread record, a snapshot, a session-start or permission row, a `parser:` problem), which describes the source or the session rather than a turn the primary store lost. |

This example is a filtered run, which keeps the rows whose text matches
one of three patterns, with each matched call's result and each matched
result's call. It shows the history prompt of a session whose transcript
is gone (`recovered` `yes`); `tool_use` and `tool_result` rows sharing a
`tool_use_id`, with the `permission decision:` row that decided the call
(one approved for this call only, one rejected with the user's feedback);
and the `model: <old> -> <new>` rows of a Claude Code `/model` switch and
of a Codex CLI turn that changed model:

```sh
doubleagent timeline --agent claude-code --agent codex-cli --match 'calc\.py|^model: .* -> |older prompt' /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz out
```

<!-- example output: timeline-jsonl -->
```json
{"timestamp_utc":"2026-09-30T10:00:00.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"99999999-0000-4000-8000-000000000000","project_path":"/srv/old","git_branch":"","turn_type":"user","model":"","tool_name":"","tool_use_id":"","text":"an older prompt whose session file is gone","source_file":"/home/alice/.claude/history.jsonl","source_line":2,"recovered":"yes"}
{"timestamp_utc":"2026-10-01T12:00:02.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-5333-8444-000000000001","project_path":"/srv/proj","git_branch":"main","turn_type":"tool_use","model":"claude-fable-5-1","tool_name":"Bash","tool_use_id":"toolu_r1","text":"ls -la","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-5333-8444-000000000001.jsonl","source_line":4,"recovered":""}
{"timestamp_utc":"2026-10-01T12:00:03.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-5333-8444-000000000001","project_path":"/srv/proj","git_branch":"main","turn_type":"tool_result","model":"","tool_name":"","tool_use_id":"toolu_r1","text":"calc.py\nREADME.md","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-5333-8444-000000000001.jsonl","source_line":5,"recovered":""}
{"timestamp_utc":"2026-10-01T12:00:03.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-5333-8444-000000000001","project_path":"/srv/proj","git_branch":"main","turn_type":"system","model":"","tool_name":"","tool_use_id":"toolu_r1","text":"permission decision: accept source=config reason=subcommandResults","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-5333-8444-000000000001.jsonl","source_line":5,"recovered":""}
{"timestamp_utc":"2026-10-01T12:00:08.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-999999999999","project_path":"/srv/proj","git_branch":"main","turn_type":"system","model":"claude-opus-5-5","tool_name":"","tool_use_id":"","text":"model: claude-fable-5-1 -> claude-opus-5-5 requested=opus","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-999999999999.jsonl","source_line":8,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:01.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"user","model":"","tool_name":"","tool_use_id":"","text":"Run python calc.py 2 3","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":3,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:03.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"tool_use","model":"claude-sonnet-5-5","tool_name":"PowerShell","tool_use_id":"toolu_309a","text":"python calc.py 2 3","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":9,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:04.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"tool_result","model":"","tool_name":"","tool_use_id":"toolu_309a","text":"first line of the listing\nsecond line of the listing","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":10,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:04.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"system","model":"","tool_name":"","tool_use_id":"toolu_309a","text":"permission decision: accept source=user_temporary reason=- {\"decision\":\"accept\",\"source\":\"user_temporary\",\"grantScope\":\"once\",\"reasonCode\":\"other\"}","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":10,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:05.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"tool_use","model":"claude-sonnet-5-5","tool_name":"PowerShell","tool_use_id":"toolu_309b","text":"python calc.py 5 7","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":11,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:06.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"tool_result","model":"","tool_name":"","tool_use_id":"toolu_309b","text":"The user doesn't want to proceed with this tool use.","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":12,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:06.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"system","model":"","tool_name":"","tool_use_id":"toolu_309b","text":"permission decision: reject source=user_reject reason=- {\"decision\":\"reject\",\"source\":\"user_reject\",\"reasonCode\":\"other\"} toolDenialKind=user-rejected userFeedback=use the test runner instead","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":12,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:08.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"user","model":"","tool_name":"","tool_use_id":"","text":"Run python calc.py 3 4","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":15,"recovered":""}
{"timestamp_utc":"2026-10-01T13:00:10.000Z","host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","git_branch":"main","turn_type":"user","model":"","tool_name":"","tool_use_id":"","text":"Add a subtract function to calc.py","source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","source_line":19,"recovered":""}
{"timestamp_utc":"2026-10-02T09:00:08.000Z","host":"wsdev14","user":"alice","agent":"codex-cli","session_id":"aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee","project_path":"/srv/proj","git_branch":"feature/x","turn_type":"system","model":"gpt-5.5-codex","tool_name":"","tool_use_id":"","text":"model: gpt-5-codex -> gpt-5.5-codex","source_file":"/home/alice/.codex/sessions/2026/10/02/rollout-2026-10-02T09-00-00-aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee.jsonl","source_line":19,"recovered":""}
```
<!-- end example output: timeline-jsonl -->

## sessions.jsonl

`sessions.jsonl` has one record per distinct `host`, `user`, `agent` and
`session_id`, built from the records of `timeline.jsonl` that have a
non-empty `session_id`; records without one belong to no session. It is
built after the filters, so it summarises the rows written. It is sorted
by `first_timestamp_utc`, then `agent`, then `session_id`, so sessions with
no timestamp come first. Its fields, in order:

| Field | Type | Meaning |
| --- | --- | --- |
| `host` | string | The `host` of the session's timeline records. |
| `user` | string | The `user` of the session's timeline records. |
| `agent` | string | The `agent` of the session's timeline records. |
| `session_id` | string | The `session_id` of the session's timeline records, never empty. |
| `project_path` | string | The first non-empty `project_path` among the session's records in timeline order, so a Windows path is in the canonical form described under [`timeline.jsonl`](#timelinejsonl); `""` when none has one. A `scratch directory:` row, which names the agent's own directory rather than the session's project, counts only when no other record has a path. `inventory.json` counts the session under this path. |
| `first_timestamp_utc` | string | The earliest non-empty `timestamp_utc` among the session's records, `""` when none has one. |
| `last_timestamp_utc` | string | The latest non-empty `timestamp_utc` among the session's records, `""` when none has one. |
| `models` | array of strings | Each distinct non-empty `model` of the session's records, in order of first use in the timeline; `[]` when none was recorded. |
| `user_turns` | integer | The number of the session's records with `turn_type` `user`. |
| `assistant_turns` | integer | The number with `turn_type` `assistant`. |
| `tool_calls` | integer | The number with `turn_type` `tool_use`. |
| `source_file` | string | The `source_file` that contributed the most of the session's records, the first met on a tie, so a transcript wins over a one-line-per-prompt history file; `""` when no record names one. |
| `synced` | string | Whether the session is synced to a remote account, from the agent's own record of it: `yes` when one of the session's records is a `system` row whose `text` starts with `session synced:` (written by the `agent-zero`, `chatgpt-desktop`, `claude-code`, `cline`, `codex-cli`, `copilot-cli`, `cursor`, `kilo-code`, `letta`, `little-coder`, `open-interpreter`, `openclaw`, `opencode`, `pi` and `vscode` parsers); `no` when the agent's parser records sync state and no record carries that row; `""` when the agent's parser records no sync state, so nothing is known. A string rather than a boolean, because `false` would say the agent can sync and did not. |
| `relayed` | string | Whether the session was carried through a messaging platform (Telegram, WhatsApp, email, a GitHub thread), which keeps its own copy of the conversation, from the agent's own record of it: `yes` when one of the session's records is a `system` row whose `text` starts with `session relayed:` (written by the `agent-zero`, `crush`, `goose`, `hermes`, `letta`, `little-coder`, `nanobot`, `openclaw` and `qwen-code` parsers); `no` when the agent's parser records relay state and no record carries that row; `""` when the agent's parser records no relay state, so nothing is known. A relay is not a sync: the copy is on the platform, not in the agent vendor's account, so a session can read `yes` in both fields (an Agent Zero Telegram chat chained on a stored provider response). Every little-coder session reads `no` in both fields ([little-coder](#little-coder) says why). |
| `origin` | string | Where the session began, from the agent's own record of it: `remote` when one of the session's records is a `system` row whose `text` starts with `session origin: remote` (written by the `vscode` parser, for a Copilot cloud agent task that ran on GitHub's servers and is only listed in the editor, and by the `chatgpt-desktop` parser, for a ChatGPT conversation the app lists from the account; by the `cursor` parser, for a conversation whose header names an agent location other than `local` and for a Cursor cloud agent, `session origin: remote cursor cloud agent`; by the `cline` parser, for a Cline Cloud session, and by the `agent-zero` parser, for the chat the A0 CLI connector last used on an Agent Zero instance; and by the `claude-code` parser, for a session started from claude.ai through Remote Control or a cloud session brought local with `claude --teleport`); `local` when the agent's parser records origin and no record carries that row; `""` when the agent's parser records no origin, so nothing is known. A remote `vscode`, `chatgpt-desktop` or `cursor` session is also `synced` `yes`, since the vendor holds its copy; every other Cursor session's `synced` is `no`. |
| `recovered` | string | Whether the session was rebuilt from secondary sources ([Secondary sources](#secondary-sources)): `yes` when every one of its records in `timeline.jsonl` has `recovered` `yes`, so only secondary sources hold it; `partial` when some do, as when the primary was cut or rewound; `no` when none does and the agent's parser reads at least one secondary source; `""` when the agent's parser reads no secondary source, so nothing is known. Computed after the filters, over the session's event records only (`system` rows left out), so a session with no event record reads `no` or `""`. `partial` marks a session to compare against its secondary sources, not proof of a cut, and a Letta server-backend session reads `yes` or `partial` by design: [Secondary sources](#secondary-sources) says why. |

In the example, the Remote Control spawn, the teleported session and the
Cursor cloud agents read `synced` `yes` and `origin` `remote`; the session
bound to Remote Control and the one whose process the registry file names
read `synced` `yes` but `origin` `local`, since they began on this host;
the sessions whose every turn comes from a second copy, among them the one
known only from alice's prompt history, read `recovered` `yes`, and those
with only some turns from one read `partial`. The settings rows have no
`session_id`, so they belong to no session:

```sh
doubleagent timeline /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz out
```

<!-- example output: sessions-jsonl -->
```json
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"99999999-0000-4000-8000-000000000000","project_path":"/srv/old","first_timestamp_utc":"2026-09-30T10:00:00.000Z","last_timestamp_utc":"2026-09-30T10:00:00.000Z","models":[],"user_turns":1,"assistant_turns":0,"tool_calls":0,"source_file":"/home/alice/.claude/history.jsonl","synced":"no","relayed":"","origin":"local","recovered":"yes"}
{"host":"wsdev14","user":"alice","agent":"cursor","session_id":"c0000003-0000-4000-8000-000000000003","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T01:30:00.000Z","last_timestamp_utc":"2026-10-01T13:00:00.000Z","models":["grok-4.6"],"user_turns":2,"assistant_turns":1,"tool_calls":0,"source_file":"/home/alice/.cursor/projects/srv-proj/agent-transcripts/c0000003-0000-4000-8000-000000000003/c0000003-0000-4000-8000-000000000003.jsonl","synced":"no","relayed":"","origin":"local","recovered":"yes"}
{"host":"wsdev14","user":"alice","agent":"codex-cli","session_id":"aaaaaaaa-bbbb-4ccc-8ddd-000000000006","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T08:00:00.000Z","last_timestamp_utc":"2026-10-01T08:00:10.000Z","models":[],"user_turns":1,"assistant_turns":1,"tool_calls":1,"source_file":"/home/alice/.codex/thread_history_1.sqlite","synced":"no","relayed":"","origin":"","recovered":"yes"}
{"host":"wsdev14","user":"bob","agent":"gemini-cli","session_id":"a1b2c3d4-0000-4000-8000-000000000001","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T09:00:00.000Z","last_timestamp_utc":"2026-10-01T09:00:45.000Z","models":["gemini-2.5-pro","gemini-2.5-flash"],"user_turns":3,"assistant_turns":4,"tool_calls":4,"source_file":"/home/bob/.gemini/tmp/proj/chats/session-2026-10-01T09-00-a1b2c3d4.jsonl","synced":"","relayed":"","origin":"","recovered":"partial"}
{"host":"wsdev14","user":"bob","agent":"gemini-cli","session_id":"c3d4e5f6-0000-4000-8000-000000000003","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T09:00:30.000Z","last_timestamp_utc":"2026-10-01T09:00:30.800Z","models":["gemini-2.5-flash"],"user_turns":1,"assistant_turns":0,"tool_calls":1,"source_file":"/home/bob/.gemini/tmp/proj/chats/a1b2c3d4-0000-4000-8000-000000000001/c3d4e5f6-0000-4000-8000-000000000003.jsonl","synced":"","relayed":"","origin":"","recovered":"no"}
{"host":"wsdev14","user":"bob","agent":"gemini-cli","session_id":"a1b2c3d4-0000-4000-8000-0000000000ff","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T09:01:00.000Z","last_timestamp_utc":"2026-10-01T09:01:05.300Z","models":["gemini-2.5-flash"],"user_turns":1,"assistant_turns":0,"tool_calls":2,"source_file":"/home/bob/.gemini/tmp/proj/chats/session-2026-10-01T09-00-a1b2c3d4.jsonl","synced":"","relayed":"","origin":"","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"cursor","session_id":"c0000001-0000-4000-8000-000000000001","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T09:59:00.000Z","last_timestamp_utc":"2026-10-01T10:05:00.000Z","models":["grok-4.6","grok-4.7"],"user_turns":2,"assistant_turns":1,"tool_calls":5,"source_file":"/home/alice/.config/Cursor/User/globalStorage/state.vscdb","synced":"no","relayed":"","origin":"local","recovered":"partial"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-555555555555","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T10:00:00.000Z","last_timestamp_utc":"2026-10-01T10:00:20.000Z","models":["claude-fable-5-1"],"user_turns":4,"assistant_turns":2,"tool_calls":5,"source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-555555555555.jsonl","synced":"no","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-666666666666","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T10:00:30.000Z","last_timestamp_utc":"2026-10-01T10:00:31.000Z","models":["claude-fable-5-1"],"user_turns":1,"assistant_turns":1,"tool_calls":0,"source_file":"/home/alice/.claude-work/projects/-srv-proj/11111111-2222-4333-8444-666666666666.jsonl","synced":"no","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"cursor","session_id":"c0000002-0000-4000-8000-000000000002","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T10:20:00.000Z","last_timestamp_utc":"2026-10-01T12:00:00.000Z","models":["grok-4.7"],"user_turns":2,"assistant_turns":2,"tool_calls":0,"source_file":"/home/alice/.config/Cursor/User/globalStorage/state.vscdb","synced":"no","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-777777777777","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T11:00:00.000Z","last_timestamp_utc":"2026-10-01T11:00:04.000Z","models":["claude-fable-5-1"],"user_turns":1,"assistant_turns":0,"tool_calls":1,"source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-777777777777.jsonl","synced":"no","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-888888888888","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T12:00:00.000Z","last_timestamp_utc":"2026-10-15T15:56:10.000Z","models":[],"user_turns":0,"assistant_turns":0,"tool_calls":0,"source_file":"/home/alice/.claude/sessions/4343.json","synced":"yes","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-5333-8444-000000000001","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T12:00:00.000Z","last_timestamp_utc":"2026-10-15T15:56:10.000Z","models":["claude-fable-5-1"],"user_turns":1,"assistant_turns":0,"tool_calls":1,"source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-5333-8444-000000000001.jsonl","synced":"yes","relayed":"","origin":"remote","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-999999999999","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T12:00:01.000Z","last_timestamp_utc":"2026-10-01T12:00:10.000Z","models":["claude-fable-5-1","claude-opus-5-5"],"user_turns":3,"assistant_turns":3,"tool_calls":0,"source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-999999999999.jsonl","synced":"no","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"cursor","session_id":"d0000001-0000-4000-8000-000000000001","project_path":"","first_timestamp_utc":"2026-10-01T12:30:00.000Z","last_timestamp_utc":"2026-10-01T12:30:00.000Z","models":[],"user_turns":0,"assistant_turns":0,"tool_calls":0,"source_file":"/home/alice/.config/Cursor/User/globalStorage/state.vscdb","synced":"no","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"cursor","session_id":"bc-e0000001-0000-4000-8000-000000000001","project_path":"github.com/alice-gh/demo","first_timestamp_utc":"2026-10-01T12:46:40.000Z","last_timestamp_utc":"2026-10-01T14:00:00.000Z","models":["grok-4.7"],"user_turns":0,"assistant_turns":0,"tool_calls":0,"source_file":"/home/alice/.config/Cursor/User/globalStorage/state.vscdb","synced":"yes","relayed":"","origin":"remote","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-000000000002","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T13:00:00.000Z","last_timestamp_utc":"2026-10-01T13:00:11.000Z","models":["claude-opus-5-5"],"user_turns":2,"assistant_turns":0,"tool_calls":1,"source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-000000000002.jsonl","synced":"yes","relayed":"","origin":"remote","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"claude-code","session_id":"11111111-2222-4333-8444-aaaaaaaaaaaa","project_path":"/srv/proj","first_timestamp_utc":"2026-10-01T13:00:01.000Z","last_timestamp_utc":"2026-10-01T13:00:11.000Z","models":["claude-sonnet-5-5"],"user_turns":4,"assistant_turns":0,"tool_calls":2,"source_file":"/home/alice/.claude/projects/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa.jsonl","synced":"yes","relayed":"","origin":"local","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"cursor","session_id":"bc-e0000002-0000-4000-8000-000000000002","project_path":"github.com/alice-gh/web","first_timestamp_utc":"2026-10-01T13:03:20.000Z","last_timestamp_utc":"2026-10-01T13:05:20.000Z","models":["grok-4.7"],"user_turns":0,"assistant_turns":0,"tool_calls":0,"source_file":"/home/alice/.config/Cursor/User/globalStorage/state.vscdb","synced":"yes","relayed":"","origin":"remote","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"codex-cli","session_id":"aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee","project_path":"/srv/proj","first_timestamp_utc":"2026-10-02T09:00:00.000Z","last_timestamp_utc":"2026-10-14T15:25:52.000Z","models":["gpt-5-codex","gpt-5.5-codex"],"user_turns":1,"assistant_turns":1,"tool_calls":3,"source_file":"/home/alice/.codex/sessions/2026/10/02/rollout-2026-10-02T09-00-00-aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee.jsonl","synced":"yes","relayed":"","origin":"","recovered":"no"}
{"host":"wsdev14","user":"alice","agent":"aider","session_id":"/home/alice/.aider.chat.history.md#2026-10-02 12:00:00","project_path":"/home/alice","first_timestamp_utc":"2026-10-02T12:00:00.000Z","last_timestamp_utc":"2026-10-02T12:00:09.000Z","models":["anthropic/claude-sonnet-4-5","anthropic/claude-haiku-4-5"],"user_turns":1,"assistant_turns":2,"tool_calls":0,"source_file":"/home/alice/.aider.chat.history.md","synced":"","relayed":"","origin":"","recovered":"partial"}
{"host":"wsdev14","user":"alice","agent":"aider","session_id":"/home/alice/.aider.chat.history.md#2026-10-02 13:00:00","project_path":"/home/alice","first_timestamp_utc":"2026-10-02T13:00:00.000Z","last_timestamp_utc":"2026-10-02T13:05:00.000Z","models":["gpt-4o","claude-opus-4-5","claude-sonnet-4-5","claude-haiku-4-5"],"user_turns":4,"assistant_turns":0,"tool_calls":0,"source_file":"/home/alice/.aider.chat.history.md","synced":"","relayed":"","origin":"","recovered":"partial"}
```
<!-- end example output: sessions-jsonl -->

## inventory.json

`inventory.json` is one JSON object, UTF-8 without a byte order mark,
indented by two spaces. It holds what [`detect --json`](#detect---json)
prints for the same input (`kind`, `notes`, `homes` and the problems met
while the input was opened), so it can be read later instead of running
`detect` again, and the counts of the run: rows and sessions per project,
per scratch directory and outside any project, the agents in each group of
the `agents:` line, and the second copies dropped. The row and session
counts follow what `timeline.jsonl` and `sessions.jsonl` hold, so with
`--since`, `--until` or `--match` they count what the filters kept, and
with `--agent` only the agents selected. `homes`, `notes`, `problems` and
the file counts describe the whole input and do not follow the filters,
except that `--agent` changes the parser problems, which come from the
parsers that ran.

Its keys, in order:

| Key | Type | Meaning |
| --- | --- | --- |
| `doubleagent_version` | string | The version of DoubleAgent that wrote the file, as `doubleagent --version` prints it, so the parser set and row conventions behind the counts can be looked up in the changelog. |
| `input` | string | The input path, as on the `input:` line. |
| `kind` | string | As in [`detect --json`](#detect---json): `archive`, `collected` or `loose`. |
| `host` | string | The host name, `""` when unknown. |
| `notes` | array of strings | As in [`detect --json`](#detect---json): the `note:` lines without their prefix, in the order they were made; `[]` when there are none. |
| `problems` | array of strings | The `problem:` lines of `timeline` without their prefix, `<path>: <reason>`: first the problems met while the input was opened, as in `detect --json`, then each file a parser could not read, by its path on the source host. Not changed by `--since`, `--until` or `--match`; with `--agent`, only the parsers that ran add theirs. `[]` when there are none. |
| `rows` | integer | The number of records in `timeline.jsonl`, after the filters. |
| `sessions` | integer | The number of records in `sessions.jsonl`, after the filters. |
| `parsed` | array of strings | The `parsed` group of the `agents:` line: the agents that produced rows before filtering, sorted. |
| `detected_not_parsed` | array of strings | The `detected but not parsed` group: the agents in the input, outside or inside a project directory, that have no parser, sorted. |
| `no_rows` | array of strings | The `parser found no rows` group, sorted; `[]` when it is empty. |
| `homes` | array of objects | The `homes` array of [`detect --json`](#detect---json) for the same input, element for element, with `synced_sessions`, `relayed_sessions`, `remote_sessions` and `recovered_sessions` added as the last four keys of each agent object, which count the sessions of the home's `user`: one per user home and Docker volume, in the order its first collected row was met, never a project directory. Not filtered. |
| `homes[].user` | string | As `homes[].user` in `detect --json`: the home's owner, `""` when unknown. |
| `homes[].home` | string | As `homes[].home` in `detect --json`: the manifest `home`, or in a loose input the path relative to the input root with a leading `/`. |
| `homes[].inferred` | boolean | `true` in a loose input, where user and home come from the path; `false` when they come from a manifest. |
| `homes[].agents` | array of objects | One per agent with files in this home, sorted by `agent`; `[]` when every file of the home is missing from the collection. |
| `homes[].agents[].agent` | string | Catalog agent name; never `project`. |
| `homes[].agents[].files` | integer | Files of this agent in this home, counted as in `detect --json`; not filtered. |
| `homes[].agents[].bytes` | integer | Their total size, the manifest `size` or the size on disk in a loose input; not filtered. |
| `homes[].agents[].parser` | boolean | `true` when DoubleAgent has a parser for this agent, `false` when it is detected only. |
| `homes[].agents[].synced_sessions` | integer | This user's sessions of this agent whose `synced` in `sessions.jsonl` is `yes`, after the filters; 0 when there is none, and always 0 for an agent whose parser records no sync state. |
| `homes[].agents[].relayed_sessions` | integer | This user's sessions of this agent whose `relayed` in `sessions.jsonl` is `yes`, after the filters; 0 when there is none, and always 0 for an agent whose parser records no relay state. |
| `homes[].agents[].remote_sessions` | integer | This user's sessions of this agent whose `origin` in `sessions.jsonl` is `remote`, after the filters; 0 when there is none, and always 0 for an agent whose parser records no origin. |
| `homes[].agents[].recovered_sessions` | integer | This user's sessions of this agent whose `recovered` in `sessions.jsonl` is `yes` or `partial`, after the filters; 0 when there is none, and always 0 for an agent whose parser reads no secondary source. |
| `projects` | object | Keyed by project path, sorted: every distinct non-empty `project_path` of the rows, and every project directory the input holds, except the scratch directories, the agent's own working directories, which are under `scratch_directories` (see below), as the path the collection run recorded with the image root removed; Windows paths that differ only in case are one project (see below). `{}` when there is neither. |
| `projects.<path>.status` | string | `collected` when the path is a project directory the input holds, so its project files are in the collection; `referenced` when only rows name it, because the directory was deleted, was out of the collection run's reach, was skipped with `--no-projects`, or is recorded in another form (see below). |
| `projects.<path>.rows` | integer | Rows with this `project_path`, or for a Windows path any spelling of it that differs only in case, after the filters. |
| `projects.<path>.sessions` | integer | Sessions whose `project_path` in `sessions.jsonl` is this one, compared as for `rows`, after the filters. |
| `projects.<path>.agents` | object | Keyed by agent name, sorted: every agent with rows in the project or files in its directory, so the keys are the agents used on the project. Never has the key `project`; `{}` for a project with neither. |
| `projects.<path>.agents.<agent>.rows` | integer | This agent's rows with this `project_path`, compared as for `rows`, after the filters; 0 for an agent with files and no rows. |
| `projects.<path>.agents.<agent>.sessions` | integer | This agent's sessions counted under this project, after the filters. |
| `projects.<path>.agents.<agent>.turn_types` | object | Keyed by `turn_type`, sorted: this agent's rows of each type in the project, after the filters, listing only the types that occur; `{}` with no rows. |
| `projects.<path>.agents.<agent>.files` | integer | The files the collection holds for this agent in this directory, not filtered; 0 for an agent with rows and no files there, and for every agent of a `referenced` project. |
| `projects.<path>.agents.<agent>.bytes` | integer | Their total manifest `size`, not filtered. |
| `projects.<path>.shared_files` | integer | The shared files the collection holds in the directory, as `projects[].shared_files` in [`detect --json`](#detect---json). Not filtered; 0 for a `referenced` project. |
| `projects.<path>.synced` | string | `yes` when every session counted under the project has `synced` `yes`; `partial` when some do; `no` when none does and at least one agent of the project records sync state; `""` otherwise, and for a project with no session. |
| `projects.<path>.relayed` | string | The same four values from `relayed`, with `no` when at least one agent of the project records relay state. |
| `projects.<path>.origin` | string | `remote` when every session counted under the project has `origin` `remote`; `mixed` when some do; `local` when none does and at least one agent of the project records origin; `""` otherwise, and for a project with no session. |
| `projects.<path>.recovered` | string | `yes` when every session counted under the project has `recovered` `yes`, so the project's primary transcripts are gone and only secondary sources remain; `partial` when some of its sessions are `yes` or `partial`; `no` when none is and at least one agent of the project reads a secondary source; `""` otherwise, and for a project with no session. A `referenced` project whose `recovered` is `yes` is one whose directory and whose agents' primary stores are both gone: what is left of it is the secondary sources. Counts of these sessions are kept only at the top level and per home agent. |
| `projects.<path>.remotes` | array of objects | The remotes of the directory's `.git/config`, as `projects[].remotes` in [`detect --json`](#detect---json): `name`, `urls` and `pushurls` per remote, sorted by `name`. `[]` for a `referenced` project and for a collected one whose collection holds no `.git/config`. Not filtered. |
| `projects.<path>.head` | string | The branch or detached commit the directory's `.git/HEAD` names, as `projects[].head` in `detect --json`; `""` for a `referenced` project and when the collection holds no `.git/HEAD`. Not filtered. |
| `projects.<path>.recorded_remotes` | array of strings | The remote URLs the agents recorded for the project: the distinct URLs of the `git remote:` rows (see [Git remote rows](#git-remote-rows)) after the filters, sorted. A row of a session is counted under the session's project, as the session is, and a row without a session under its own `project_path`. It is filled for a `referenced` project too, so a project whose directory is gone still names the remote its agent saw; `[]` when no row names one. |
| `outside_projects` | object | The counts for the rows and sessions whose `project_path` is empty. It has no status, no file counts and no `remotes`, `head` or `recorded_remotes`: files outside projects are counted per home under `homes`. |
| `outside_projects.rows` | integer | Rows with an empty `project_path`, after the filters. |
| `outside_projects.sessions` | integer | Sessions with an empty `project_path`, after the filters. |
| `outside_projects.agents` | object | Keyed by agent name, sorted: the agents with such rows or sessions; `{}` when there is none. |
| `outside_projects.agents.<agent>.rows` | integer | This agent's rows with an empty `project_path`, after the filters. |
| `outside_projects.agents.<agent>.sessions` | integer | This agent's sessions with an empty `project_path`, after the filters. |
| `outside_projects.agents.<agent>.turn_types` | object | Keyed by `turn_type`, sorted: this agent's rows of each type, listing only the types that occur. |
| `outside_projects.synced`, `relayed`, `origin`, `recovered` | string | As for a project, by the same rules and in the same order, over the sessions with an empty `project_path` and the agents with such rows or sessions; a Copilot cloud agent task, which records no project, is counted here. |
| `deduplicated` | object | Keyed by agent name, sorted: the agents with rows of a secondary source dropped because a primary store or another secondary source records the same event (see [Secondary sources](#secondary-sources)), the counts of the `dropped:` line. With `--agent`, only the agents selected; not changed by `--since`, `--until` or `--match`, which apply to the rows kept. `{}` when no row was dropped. |
| `deduplicated.<agent>` | integer | The number of this agent's secondary-source rows dropped, never 0. |
| `collected_only` | array of strings | The `collected only` group of the `agents:` line: the agents in the input, outside or inside a project directory, that have no parser because their files hold nothing to parse (the `collected` rows of the [agents page](supported-agents.md)), sorted; `[]` when it is empty. |
| `synced_sessions` | integer | The number of records in `sessions.jsonl` whose `synced` is `yes`, after the filters, as for `sessions`; 0 when there is none. |
| `relayed_sessions` | integer | The number of records in `sessions.jsonl` whose `relayed` is `yes`, after the filters, as for `sessions`; 0 when there is none. |
| `remote_sessions` | integer | The number of records in `sessions.jsonl` whose `origin` is `remote`, after the filters, as for `sessions`; 0 when there is none. |
| `recovered_sessions` | integer | The number of records in `sessions.jsonl` whose `recovered` is `yes` or `partial`, after the filters, as for `sessions`; 0 when there is none. |
| `scratch_directories` | object | Keyed by path, sorted, and grouped as `projects` is: every `project_path` of the rows, and every project directory the input holds, that is a scratch directory (see below); `{}` when there is none. |
| `scratch_directories.<path>.status` | string | As `projects.<path>.status`: `collected` when the collection run gathered project files from the directory, `referenced` when only rows name it. |
| `scratch_directories.<path>.rows`, `sessions`, `agents`, `shared_files` | integer, object | As for a project, over the rows and sessions with this `project_path` and the files in the directory; each agent object has the keys of `projects.<path>.agents.<agent>`. |
| `scratch_directories.<path>.synced`, `relayed`, `origin`, `recovered` | string | As for a project, by the same rules and in the same order. |
| `scratch_directories.<path>.remotes`, `head`, `recorded_remotes` | array of objects, string, array of strings | As for a project, by the same rules and in the same order, as the last keys of the entry. |

The example is a run over alice's Claude Code and Codex CLI files alone.
`homes`, `notes` and the problems met while the input was opened still
describe the whole input, bob's agents included. `/srv/proj` is
`collected`, with the `remotes` and `head` of its `.git/` files and, in
`recorded_remotes`, the URL alice's Codex CLI thread recorded. The paths
that only rows name are `referenced`: `/srv/old`, from alice's prompt
history, with `recovered` `yes`, and `/srv/proj2` and `/srv/work`, which
a Claude Code transcript and settings file name. `outside_projects` holds
the rows with no project (alice's user-level Claude Code settings, the
Remote Control sidecar files, and Codex CLI's feedback upload and
automation), and `scratch_directories` the scratchpads alice's Claude
Code sessions name, counted there rather than as projects:

```sh
doubleagent timeline --agent claude-code --agent codex-cli /cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz out
```

<!-- example output: inventory-json -->
```json
{
  "doubleagent_version": "0.0.0-dev",
  "input": "/cases/wsdev14/wsdev14_20261015T165610Z_agent-artifacts.tar.gz",
  "kind": "archive",
  "host": "wsdev14",
  "notes": [
    "1 manifest row did not parse"
  ],
  "problems": [
    "/home/bob/.gemini/tmp/6b9af143446a411aefa3edb76e4693799bd7513e7ed8d919962d6713d3d3b972/chats/session-2026-09-30T08-00-b2c3d4e5.json: missing from the collection"
  ],
  "rows": 169,
  "sessions": 11,
  "parsed": [
    "claude-code",
    "codex-cli"
  ],
  "detected_not_parsed": [
    "amp"
  ],
  "no_rows": [],
  "homes": [
    {
      "user": "alice",
      "home": "/home/alice",
      "inferred": false,
      "agents": [
        {
          "agent": "aider",
          "files": 4,
          "bytes": 1379,
          "parser": true,
          "synced_sessions": 0,
          "relayed_sessions": 0,
          "remote_sessions": 0,
          "recovered_sessions": 0
        },
        {
          "agent": "amp",
          "files": 1,
          "bytes": 96,
          "parser": false,
          "synced_sessions": 0,
          "relayed_sessions": 0,
          "remote_sessions": 0,
          "recovered_sessions": 0
        },
        {
          "agent": "claude-code",
          "files": 23,
          "bytes": 40040,
          "parser": true,
          "synced_sessions": 4,
          "relayed_sessions": 0,
          "remote_sessions": 2,
          "recovered_sessions": 1
        },
        {
          "agent": "codex-cli",
          "files": 8,
          "bytes": 59166,
          "parser": true,
          "synced_sessions": 1,
          "relayed_sessions": 0,
          "remote_sessions": 0,
          "recovered_sessions": 1
        },
        {
          "agent": "cursor",
          "files": 11,
          "bytes": 100667,
          "parser": true,
          "synced_sessions": 0,
          "relayed_sessions": 0,
          "remote_sessions": 0,
          "recovered_sessions": 0
        }
      ]
    },
    {
      "user": "bob",
      "home": "/home/bob",
      "inferred": false,
      "agents": [
        {
          "agent": "gemini-cli",
          "files": 17,
          "bytes": 20363,
          "parser": true,
          "synced_sessions": 0,
          "relayed_sessions": 0,
          "remote_sessions": 0,
          "recovered_sessions": 0
        },
        {
          "agent": "ollama",
          "files": 6,
          "bytes": 300,
          "parser": true,
          "synced_sessions": 0,
          "relayed_sessions": 0,
          "remote_sessions": 0,
          "recovered_sessions": 0
        }
      ]
    }
  ],
  "projects": {
    "/srv/old": {
      "status": "referenced",
      "rows": 1,
      "sessions": 1,
      "agents": {
        "claude-code": {
          "rows": 1,
          "sessions": 1,
          "turn_types": {
            "user": 1
          },
          "files": 0,
          "bytes": 0
        }
      },
      "shared_files": 0,
      "synced": "no",
      "relayed": "",
      "origin": "local",
      "recovered": "yes",
      "remotes": [],
      "head": "",
      "recorded_remotes": []
    },
    "/srv/proj": {
      "status": "collected",
      "rows": 151,
      "sessions": 10,
      "agents": {
        "claude-code": {
          "rows": 124,
          "sessions": 8,
          "turn_types": {
            "assistant": 6,
            "system": 83,
            "tool_result": 10,
            "tool_use": 10,
            "user": 15
          },
          "files": 1,
          "bytes": 70
        },
        "codex-cli": {
          "rows": 27,
          "sessions": 2,
          "turn_types": {
            "assistant": 2,
            "system": 15,
            "tool_result": 4,
            "tool_use": 4,
            "user": 2
          },
          "files": 0,
          "bytes": 0
        }
      },
      "shared_files": 2,
      "synced": "partial",
      "relayed": "",
      "origin": "mixed",
      "recovered": "partial",
      "remotes": [
        {
          "name": "origin",
          "urls": [
            "git@github.com:alice/proj.git",
            "https://mirror.example.com/alice/proj.git"
          ],
          "pushurls": [
            "https://alice:FIXTURE-TOKEN@github.com/alice/proj.git"
          ]
        },
        {
          "name": "upstream",
          "urls": [
            "https://github.com/upstream/proj.git"
          ],
          "pushurls": []
        }
      ],
      "head": "main",
      "recorded_remotes": [
        "git@github.com:alice/proj.git"
      ]
    },
    "/srv/proj2": {
      "status": "referenced",
      "rows": 2,
      "sessions": 0,
      "agents": {
        "claude-code": {
          "rows": 2,
          "sessions": 0,
          "turn_types": {
            "system": 1,
            "user": 1
          },
          "files": 0,
          "bytes": 0
        }
      },
      "shared_files": 0,
      "synced": "",
      "relayed": "",
      "origin": "",
      "recovered": "",
      "remotes": [],
      "head": "",
      "recorded_remotes": []
    },
    "/srv/work": {
      "status": "referenced",
      "rows": 1,
      "sessions": 0,
      "agents": {
        "claude-code": {
          "rows": 1,
          "sessions": 0,
          "turn_types": {
            "system": 1
          },
          "files": 0,
          "bytes": 0
        }
      },
      "shared_files": 0,
      "synced": "",
      "relayed": "",
      "origin": "",
      "recovered": "",
      "remotes": [],
      "head": "",
      "recorded_remotes": []
    }
  },
  "outside_projects": {
    "rows": 12,
    "sessions": 0,
    "agents": {
      "claude-code": {
        "rows": 10,
        "sessions": 0,
        "turn_types": {
          "system": 10
        }
      },
      "codex-cli": {
        "rows": 2,
        "sessions": 0,
        "turn_types": {
          "system": 2
        }
      }
    },
    "synced": "",
    "relayed": "",
    "origin": "",
    "recovered": ""
  },
  "deduplicated": {
    "claude-code": 2,
    "codex-cli": 12
  },
  "collected_only": [],
  "synced_sessions": 5,
  "relayed_sessions": 0,
  "remote_sessions": 2,
  "recovered_sessions": 2,
  "scratch_directories": {
    "/private/tmp/claude-501/-srv-proj/11111111-2222-4333-8444-000000000002/scratchpad": {
      "status": "referenced",
      "rows": 1,
      "sessions": 0,
      "agents": {
        "claude-code": {
          "rows": 1,
          "sessions": 0,
          "turn_types": {
            "system": 1
          },
          "files": 0,
          "bytes": 0
        }
      },
      "shared_files": 0,
      "synced": "",
      "relayed": "",
      "origin": "",
      "recovered": "",
      "remotes": [],
      "head": "",
      "recorded_remotes": []
    },
    "/tmp/claude-1000/-srv-proj/11111111-2222-4333-8444-aaaaaaaaaaaa/scratchpad": {
      "status": "referenced",
      "rows": 1,
      "sessions": 0,
      "agents": {
        "claude-code": {
          "rows": 1,
          "sessions": 0,
          "turn_types": {
            "system": 1
          },
          "files": 0,
          "bytes": 0
        }
      },
      "shared_files": 0,
      "synced": "",
      "relayed": "",
      "origin": "",
      "recovered": "",
      "remotes": [],
      "head": "",
      "recorded_remotes": []
    }
  }
}
```
<!-- end example output: inventory-json -->

A row is counted under its own `project_path` and a session under the
session's, the first non-empty `project_path` among its rows, so a session
whose rows name two projects has rows under both and is counted once, under
the first. Rows with no `session_id` belong to no session. The `rows` of
`projects`, `scratch_directories` and `outside_projects` add up to the
top-level `rows`, and their `sessions` to the top-level `sessions`.
Nothing is counted twice: files per home are under `homes`, files per
project directory under `projects` or `scratch_directories`, and rows and
sessions under `projects`, `scratch_directories` and `outside_projects`.

A scratch directory is a working directory that belongs to the agent
rather than to the user: the directory an app creates for a chat that has
no project (the ChatGPT desktop app's `~/Documents/Codex/<date>/<slug>`,
with `work/` and `outputs/` inside), the agent's own state directory or a
clone or worktree it made inside it (Copilot Desktop's
`.copilot/chats/<id>`, `.copilot/repos/<name>` and
`.copilot/canvas-catalog-probe`), or the working directory of a session
the app pre-created and never prompted (Copilot Desktop's pool and probe
sessions, whose `cwd` on Windows is the app's install directory). A
project is a directory the user pointed the agent at. The two are kept
apart because a scratch directory says what the agent did on its own
account, which can still matter to the investigation. A path is a
scratch directory when any of these holds:

1. A parser says so: a `system` row whose `text` starts with
   `scratch directory:` names it in its own `project_path`, such as the
   ChatGPT desktop app's directory for a projectless thread, a worktree
   the agent made or a session scratchpad;
   [Row forms by agent](#row-forms-by-agent) gives each parser's row text.
2. The catalog says so: the path is in or under a directory that a home
   entry of the bundled catalog names, in one of the input's homes. The
   path relative to the home is matched segment by segment against each
   entry's glob, so `/home/alice/.copilot/chats/<id>` is under the entry
   `.copilot` and `/home/alice/.config/Cursor/x` under `.config/cursor`,
   while `/home/alice/.config/myproject` is under no entry. ASCII case is
   ignored, as a collection run ignores it. The rule needs the home's path
   on the source host, which a collection's manifest gives; in a loose
   input it applies only where DoubleAgent could infer the home's path
   from the tree, and not at all when the input is a home itself.
3. The project catalog says so: the path is under a directory that a
   project entry of one agent in the bundled catalog names, inside
   another directory, with at least one segment below the entry. This is
   the worktree an agent makes inside the user's project:
   `/srv/proj/.claude/worktrees/feat` is under the `claude-code` entry
   `.claude`, and `/srv/proj/.kilo/worktrees/k1`,
   `/srv/proj/.gemini/worktrees/g1`, `/srv/proj/.qwen/worktrees/q1` and
   `/srv/proj/.codex/worktrees/c1` under the `kilo-code`, `gemini-cli`,
   `qwen-code` and `codex-cli` entries, while `/srv/proj/.kilo` itself
   and `/srv/proj/src` are not scratch directories. The entries that
   belong to no single agent (`AGENTS.md`, `.agents`, the agent `project`
   in `doubleagent catalog`) do not count. ASCII case is ignored, as a
   collection run ignores it.
   The rule needs no home path, so it applies to a loose input as well.

No rule looks at the collection run's list of project directories, so a
scratch directory the run gathered project files from is listed under
`scratch_directories` with `status` `collected`. A scratch directory the
run gathers as the agent's own files (the Codex output directory
`Documents/Codex`, a `codex-cli` catalog entry) is not in
`collection.json` `projects`, so it is listed with `status` `referenced`:
its files are counted under `homes` for `codex-cli`, not as project files.
The rows keep their `project_path` in `timeline.jsonl` and
`sessions.jsonl`, and `detect` and `detect --json`, which read no rows,
apply neither rule to the project directories they list.

The project directories the input holds are the paths in `collection.json`
`projects` (the directories the collection run collected from, found or
given with `-p`) and the `home` of each collected file row with agent
`project`. A loose input holds none: DoubleAgent does not look for project
directories in a loose tree, so every key there is `referenced`. Each such
directory is listed even when no row names it, and even when the filters
left no rows at all.

Paths are compared and counted as recorded, with two exceptions. For a
collection of a mounted disk image (`collection.json` `mode` `image`),
the `root` given with `-r` is removed from the front of each project
directory, so `/mnt/image/srv/proj` in `collection.json` matches the
`/srv/proj` the transcripts on that host recorded; the file counts of
two directories that map to one path are added together. A Windows path
(one that starts with a drive letter, or with `\\` for a network share),
in the rows and in the project directories alike, is in the canonical
form of [`timeline.jsonl`](#timelinejsonl) `project_path` and is
compared ignoring case, because Windows file names are case-insensitive:
`c:/Users/sean/demo`, `C:\Users\sean\demo\` and `C:\USERS\sean\demo` are
one project. Its key is the spelling of the collected directory when the
project is one, so a collected project's rows, files and `status`
`collected` stay under the path `collection.json` names; otherwise it is
the first spelling seen in the rows in timeline order, then in the
sessions. The case after the drive is never changed. Nothing else is
normalised, so one repository recorded in two forms has two keys: a
trailing slash or a different case on a POSIX path, or a Windows image
collected on Linux or macOS, whose transcripts say `C:\Users\alice\proj`
while the collection run recorded `/Users/alice/proj` once the root is
removed. The collection run's form then has `status` `collected` and the
files, and the transcripts' form has the rows and `status` `referenced`.

A jq query that lists projects by row count:

```sh
jq -r '.projects | to_entries | sort_by(-.value.rows)[] | "\(.value.rows)\t\(.key)"' out/inventory.json
```

The same for scratch directories:

```sh
jq -r '.scratch_directories | to_entries | sort_by(-.value.rows)[] | "\(.value.rows)\t\(.key)"' out/inventory.json
```

One that lists each project with the agents used on it:

```sh
jq -r '.projects | to_entries[] | "\(.key)\t\(.value.agents | keys | join(", "))"' out/inventory.json
```

And one that lists the agents that left files in a project but no rows:

```sh
jq -r '.projects | to_entries[] | .key as $p | .value.agents | to_entries[] | select(.value.rows == 0 and .value.files > 0) | "\($p)\t\(.key)"' out/inventory.json
```

## catalog

`doubleagent catalog` prints the catalog DoubleAgent carries: the agent
paths a collection run gathers and the analysis commands match against.
It prints the tables in order, each under a comment line naming it, its
lines sorted byte by byte, field by field, as the table below gives. In
the home and volume tables a comment line (`#`) above a line says what
that agent's lines from there to its next comment hold and cites their
source; most agents there have one, some home agents have none, and the
other tables carry no such comments. The exclusion, credential, volume,
relocation and startup tables open with a note, closed by a blank line,
on how the table is read:

| Table | Header line | Line form | Sorted by |
| --- | --- | --- | --- |
| Home artifacts | `# home artifacts (agent\|glob relative to home)` | `agent\|glob` | agent, then glob |
| Project artifacts | `# project artifacts (relative to each discovered project)` | `agent\|glob`, agent `project` for a shared file | agent, then glob |
| Exclusions | `# excluded unless --full` | a glob, relative to a home, project or volume, or `volume\|glob` for one tried only in a volume | glob, the `volume\|` lines after the others |
| Credential files | `# credential files (flagged secret, skipped with --no-secrets)` | a glob, or `volume\|glob` as for exclusions | glob, the `volume\|` lines after the others |
| Docker and Podman volumes | `# docker volumes (agent\|volume name glob)` | `agent\|glob` | agent, then glob |
| Relocation variables | `# relocation variables (agent\|VARIABLE\|home-relative path it replaces)` | `agent\|VARIABLE\|path` | agent, variable, then replaced path |
| Startup files | `# startup files searched for them (scope\|glob; scope home, system or project)` | `scope\|glob` | scope, then glob |

With `--agents` it prints one line per agent that a home, project or volume
line names instead, except `project`, the label of a project's own files, in
byte order of agent name: the agent name padded to 20 characters,
a space, then `parser` or `detect only`. The exit code is 0.
[`docs/coverage.md`](coverage.md) explains the tables' meaning for a
collection run.

## Row conventions

These rules hold for the rows of every agent. What each agent's parser
writes in its `system` rows is under
[Row forms by agent](#row-forms-by-agent).

### Row order and system rows

Rows are sorted by timestamp, then by source file and line. Rows without a
timestamp sort last. Injected context is typed `system`, not `user`, so
the `user` rows are what the person typed. In Claude Code that is `isMeta`
records, task notifications, slash commands and their output, a subagent's
task, compaction summaries and messages from other agents. In Codex it is
`developer` messages and user-role blocks whose content kind names harness
context rather than `user.*` input, or, in older rollouts without content
kinds, a block that is wholly a harness wrapper such as
`<environment_context>`. In Gemini CLI it is a `user` text the CLI writes
itself with one of the openings the parser knows
([Gemini CLI](#gemini-cli) lists them). These `system` rows start with a
lowercase label naming the source, such as `subagent task:`,
`task notification:`, `slash command:`, `command output:` or
`context: <kind>:`, followed by the full text.

### Bad lines and unreadable files

A parser reports a line, record or file it cannot read as a `system` row:

| Row text | When |
| --- | --- |
| `parser: unparseable line (<reason>): <line>` | A line the parser cannot decode, such as a transcript's last line cut off mid-write. `<reason>` is the decoder's message and `<line>` is the whole line as read (decoded as UTF-8 with undecodable bytes replaced, less its line terminator), with nothing repaired, extracted or shortened; `source_line` is the line's number. The rest of the file is still read. |
| `parser: unparseable line (not a JSON object): <line>` | A line that is valid JSON but not an object, in a format whose lines are objects; reported as above. |
| `parser: unparseable record <N> (<reason>): <record>` | A database row or an array element that does not decode. `<N>` is the row's `rowid` (or the id the table keys it by), the element's position or its index; `<reason>` names the table and column when the parser knows them (`(<table>.<column>: <reason>)`, as in `goose`'s `messages.content_json` or `opencode`'s `part.data`) and otherwise is the decoder's message or `not a JSON object`; `<record>` is the stored value in full as text (a binary blob as hex, as `zed` writes a `zstd` thread blob). Readers of JSON arrays use the same form, with the record's text from its first character to the end of the file. |
| `parser: <file> could not be read (<reason>)` | A file that exists but cannot be opened (a permission denied), a SQLite database's `-wal` or `-journal` sidecar included (its `-shm` file is never read), or that the shared JSONL reader cannot read through (an I/O error): one whole-file row naming the file and the operating system's message, in this wording from the shared JSONL and SQLite readers (a parser's own reader words it as its research document states), with the file's known session id and project path and `source_line` 0 when the file could not be opened, else the last line read. The parser's other files are still read. |
| a text naming what failed, such as VS Code's `parser: mutation not applied (<reason>): <line>` | A line that decodes but cannot be applied. |
| `parser: <message>`, such as `parser: array cut off after record <N>`, `parser: not a SQLite database`, `parser: SQLite error: <error>` or `parser: no <table> table in the session database` | An error that concerns the whole file rather than one line: the file cannot be read, is not a JSON array, ends inside an array, is not a SQLite database, or lacks the table the format keeps its records in. One row, with the line number when the error has one and `0` otherwise. |

### Repeated JSON member names

A JSON object that gives one member name more than once is read as the
agents read their own files, the last value of the name taking the place
of the earlier ones, and since the earlier value then appears in no row,
the file is reported: one `system` row `parser: <n> member names repeat
within their JSON objects (<name> <k> times, ...); the last value of each
is used`, or `parser: 1 member name repeats within its JSON object
(<name>); the last value is used` for a single one. `<n>` counts every
member that repeated a name of its object; the first three names are
given, each as a JSON string (a name longer than 4,096 bytes as `a name of
<length> bytes`), with `...` when other names repeated too. The value a
repeat replaced is never shown. A file read line by line or as a JSON
array gives the row beside its other `parser:` rows, with the file's
session id and project path and the `source_line` of the first line or
array element that repeated a name; JSON read any other way (a whole
document, a database column, JSON inside a string) gives one row per file
parsed, with `source_line` 0, and the session id and project path only
when every row of the parse has the same. The rows are otherwise as they
would be without the repeat.

### A long text that many rows name

Some texts are named by more than one row: a Claude Code paste that
several history lines (or several placeholders of one line) name, a
persisted tool output that several tool results name, a Cursor `agentKv`
blob that several deleted conversations name, and a Cursor full-text body
that several conversations join. Each such text is written in full once,
in the first row of `timeline.jsonl` that names it, and every later row
that names it holds a short pointer in its place instead, naming the
`source_file` and `source_line` of the row above that holds it (a second
reference within one row says only that it is shown above). The holder is
chosen after deduplication, `--since`, `--until`, `--agent` and `--match`
have chosen the rows and after they are sorted by time, so a filtered
timeline holds every text its pointers name and the holder is always
earlier in the file. `--match` reads each row with every such text in
full, so whether a row is kept does not depend on whether it holds the
text or a pointer, and deduplication compares rows the same way.

### Rows of a repeated id

An id is its table's key, so only damage or an edit stores a second row
with an id an earlier row has. Each stored row of the id gives its own
rows, and the rows that belong to the id itself are shown once, with the
attributes of one of the id's stored rows: the first, in the order the
parser reads them, that `--since`, `--until` and `--match` keep, or the
first when they keep none or none is given. Evidence may have been
altered, and this keeps a planted earlier row with a real message's id
from moving that message's rows out of the window or giving them its
attributes. What the rows of the id are depends on the agent;
[Rows of a repeated id, by agent](#rows-of-a-repeated-id-by-agent) lists
them.

A row the filters keep is never hidden by this choice, and deduplication
compares exactly the rows the output shows; `sessions.jsonl` is
summarised from the rows kept, so it describes only the rows shown. How
the stored row is chosen when its rows carry other rows' text is under
[Rows, deduplication and output in `docs/internals.md`](internals.md#rows-deduplication-and-output).

### Carried values longer than 4,096 bytes

Every field but `text` and `source_line` is at most 4,096 bytes, the bound
the input also puts on a file's path (one byte more than the longest path
Linux takes): DoubleAgent cuts each longer one, whichever parser wrote it.
A row of a repeated id that takes a value from one of the id's stored rows
takes it cut as that stored row's own rows show it, with no problem row of
its own. A key, name or path a parser copies from one place in the
evidence into the `text` of more than one row (a settings key written
before each of its leaves, a group's name in each of its sessions' rows,
the columns of a joined row) is cut the same way, but only where the
parser passes it through the cut; a parser that copies such a value
without it writes it whole into each row. A longer one is cut: it keeps
its first bytes, whole characters only, and ends
` [cut from <length> bytes]`, `<length>` being the whole value's. No agent
writes such a value, so ordinary evidence is never cut; the bound keeps a
crafted file from multiplying one long value by many rows. A cut never
ends inside a URL's credentials, so the kept part holds exactly the URL
credentials the whole value holds there, and under `--no-secrets` the kept
part of any other secret the cut runs through is replaced like the rest of
that secret; where a cut moves back to is under
[Rows, deduplication and output in `docs/internals.md`](internals.md#rows-deduplication-and-output).
Each cut is counted in a `system` row,
`parser: <field or kind> longer than 4096 bytes, cut to 4096 bytes (<n> times)`,
or `(1 time)` for one: one row per field at the end of the parse, and one
per kind of copied value for each group of rows the parser counts
together, which is the whole parse or, for some parsers, one message or
event, so the number of these rows grows no faster than the input. Two
values longer than the bound that agree in length and in the bytes kept
become one value, so their rows group as one session or project. Values of
different lengths stay apart with one exception: a value of 4,096 bytes or
fewer is written as it is, so one that already ends like a cut (its first
bytes, then ` [cut from <length> bytes]`) is the same text as the cut of a
longer value it copies, and their rows group as one. The `text` of an
event itself is never cut. A file whose path is longer than 4,096 bytes,
which a manifest's text or a Windows extended-length path allows, is not
read at all, since its path would stand in the `source_file` and often the
`text` of each of its rows: the run's problems name it,
`<path>: a path longer than 4096 bytes, not read`. A project path longer
than the bound in `collection.json` is not cut, so it does not match the
cut path of its rows.

### Secondary sources

Many agents keep a second copy of some of their events beside their
transcript store: a per-prompt history file, a mirror or projection of
the transcript, a full-text index, a backup or snapshot of the store, a
copy kept by a reset, a compaction or a repair. The table below names
them for each agent. DoubleAgent reads every source on every run,
even when the matching transcript exists, because a copy can survive
the transcript's deletion, and keeps each event once: a row from a
secondary source is dropped when a row from the agent's primary store
has the same `host`, `user`, `agent`, `turn_type` and `text` (two tool
rows that both carry a `tool_use_id`: the same id instead), the same
`session_id` (when the secondary row has none, the same `project_path`;
when it has neither, any), and a `timestamp_utc` at most the source's
window apart. A secondary row with no timestamp matches on text and
scope alone; one with a timestamp never matches a primary row without
one. Each primary row takes at most one copy and always survives, with
its own `source_file` and `source_line`, and the copies that several
secondary sources keep of one event are shown once, even after the
primary store is gone. A row matches only a row from a different
`source_file`, so two identical prompts in one history file are both
kept, and a `parser:` row is never dropped. The order of the matching,
and the form in which Claude Code's history lines and transcript records
are compared, are under
[Rows, deduplication and output in `docs/internals.md`](internals.md#rows-deduplication-and-output).

The window is per source: 2 seconds unless the table below gives a wider
one. The 2 seconds cover Codex's `history.jsonl`, which records whole
seconds beside the rollouts' milliseconds, and Antigravity's history
line, under a second from the database step. A row with neither a
session nor a project, such as a Goose `history.txt` line, can match a
primary row of any session of the same user, so a prompt typed in two
sessions is dropped once, against the earliest database row. A known
miss: a prompt the agent queued and sent later (Claude Code queues input
typed while it works) can be minutes from its transcript record, and is
then shown twice, the history row at the time it was typed.

A secondary row with no match is kept, which recovers a prompt whose
transcript was deleted, excluded by size or truncated, and a prompt the
transcript no longer holds (a Gemini CLI rewind). The rule runs after
`--agent` and before `--since`, `--until` and `--match`, and the rows it
drops are counted per agent on the `dropped:` line of stdout and under
`deduplicated` in [inventory.json](#inventoryjson). Every secondary
event row kept is marked `recovered` `yes` in `timeline.jsonl`; a
`system` row of a secondary source is not, since it describes the
source or the session rather than a lost turn. A parser whose primary
and secondary copies live in one file pairs them itself and marks the
event rows it took from the secondary copy `recovered` `yes` in the same
way, as the `opencode`, `kiro` and `openclaw` parsers do
([OpenCode and Kilo Code](#opencode-and-kilo-code), [Kiro](#kiro),
[OpenClaw](#openclaw)).
[`sessions.jsonl`](#sessionsjsonl)
`recovered` says whether a session was rebuilt from such rows alone
(`yes`) or in part (`partial`):
`jq -c 'select(.recovered == "yes")' out/sessions.jsonl` lists the
sessions whose primary transcript is gone. A session can read `partial` or
`yes` with nothing lost. Deduplication matches on text, so a
secondary source that records an event in another form than the primary
store (an index that compresses a tool call into one line) keeps that
row, and its session reads `partial`: `partial` marks a session to
compare against its secondary sources, not proof that the transcript
was cut. And Letta's server backend keeps the store of record on the
server, so the local transcript is its mirror, a secondary source, and
a server-backend Letta session reads `yes` or `partial` by design,
beside its `session synced: server conversation` row.

| Agent | Secondary source | Primary store |
| --- | --- | --- |
| `agent-zero` | `usr/scheduler/tasks.json` of the install directory or volume (each task's prompt, with no timestamp, matches on text within the task's chat; its last result is stamped when the run ends: a 60-second window); the Telegram plugin's `usr/plugins/_telegram_integration/state.json` (only `system` rows, for a mapped chat that is gone) | `usr/chats/<ctxid>/chat.json` |
| `aider` | `.aider.input.history` and `.aider.llm.history`, in a home or a repository | `.aider.chat.history.md` beside them |
| `antigravity` | `.gemini/antigravity-cli/history.jsonl`; the brain mirror `.gemini/<dir>/brain/<uuid>/.system_generated/logs/transcript_full.jsonl`, else its chunks, else `transcript.jsonl`, else its chunks, `<dir>` each of `antigravity-cli`, `antigravity`, `antigravity-ide` and `antigravity-backup` (600 seconds: the mirror records a step's start, the database row its completion) | `.gemini/<dir>/conversations/<uuid>.db` |
| `claude-code` | `.claude/history.jsonl` (and `.claude-<name>/history.jsonl`; a `[Pasted text #<n> ...]` placeholder is expanded from the line's `pastedContents` or `paste-cache/<contentHash>.txt` when either holds the paste, matching in full but written once per output, a later placeholder of the same paste ending `, shown above]` or `, shown above in <source_file> line <n>]` ([A long text that many rows name](#a-long-text-that-many-rows-name)); `/exit` and other commands the transcript does not record never pair; a command line matches a transcript record up to 600 seconds after it) | `.claude/projects/<slug>/*.jsonl` and its subagent files |
| `claude-desktop` | each Cowork session's `local-agent-mode-sessions/<acct>/<org>/[agent/]<session dir>/audit.jsonl` under the app-data directory; the session records `local_<uuid>.json` beside the session dirs and under `claude-code-sessions/` (a Cowork record's first prompt has no timestamp: matches on text within the session). The audit log's permission requests, responses and auto-decisions, `result` lines and `init: cwd=... model=...` rows, which it alone records, never match (its `model: <id>` row does match the transcript's), nor do the session records' `system` rows (the session, its grants, its error) | the session dir's `.claude/projects/<slug>/*.jsonl` and its subagent files |
| `cline` | `.cline/data/db/session-search.db` (no timestamp per message: matches on text and session; a message of content blocks keeps their type names and tool ids, so only plain-string prompts match); `.cline/data/cache/user_input_history.jsonl` (only the last line timestamped, since every rewrite stamps every line with the time of that rewrite: the others match on text alone); `.cline/data/logs/hooks.jsonl` (it stamps a tool call when it starts or ends, the transcript the message when the turn is written: a one-hour window; tool rows match on the call id) | `.cline/data/sessions/<id>/<id>.messages.json` |
| `codex-cli` | `.codex/history.jsonl`; `.codex/state_5.sqlite` (first prompt with no timestamp, since the thread's creation time beside it can precede the prompt: matches on text alone); `.codex/thread_history_1.sqlite`; `.codex/.codex-global-state.json` (the desktop app's prompt history, no timestamp: matches on text within the thread); `.codex/db-backups/<folder>/state_5.sqlite` (a copy Codex set aside as corrupt, read as `state_5.sqlite`) | the rollouts under `.codex/sessions/` and `.codex/archived_sessions/` |
| `cody` | a JetBrains project's `.idea/cody_history.xml`, the pre-agent plugin's history (the migration's chat id `updatedAt` as session and time; complete pairs match the migrated chat, an unpaired message is recovered) | the `sourcegraph.cody-ai` row of the editor's `state.vscdb` and `Cody-nodejs/[Data/]JetBrains-globalState/cody-local-chatHistory-v2` |
| `continue` | `.continue/input_history.json` (the CLI's prompt history, no session or project: matches on text at any distance in time); `.continue/dev_data/<schema>/chatFeedback.jsonl` (a rated reply's prompt and completion, stamped at the click: matches within the session at any distance in time); the window of both is ten years, in effect none, since session rows carry the session's creation time rather than the prompt's and a `chatFeedback` line is stamped when the user rated the reply, any time after its `chatInteraction` line; a history entry still never matches a session row with no time, as a session the index lost has | `.continue/sessions/<id>.json` and the `dev_data` `chatInteraction.jsonl` lines |
| `copilot-cli` | `.copilot/session-store.db` (`turns`, the prompt and the final reply of each turn, stamped when the turn ends: a one-hour window, against an identical event of the same session only; its `sessions` name pairs with the `workspace.yaml` row; `session_files`, `session_refs`, `checkpoints` and `forge_trajectory_events` rows the log has no copy of are always kept); `.copilot/session-state/<id>/rewind-file-snapshots/index.json` (each turn's prompt, a one-hour window, likewise); `.copilot/command-history-state.json` (no timestamp, session or project: matches on text alone); each also under `.local/state/.copilot` and `.config/.copilot`, where builds from before the XDG move kept it | `.copilot/session-state/<id>/events.jsonl` and `workspace.yaml` |
| `cursor` | `.cursor/projects/<project>/agent-transcripts/<composerId>/<composerId>.jsonl`, the agent worker's copy of each conversation (a prompt is stamped to the minute in local time with its UTC offset: a 60-second window; replies and tool calls have no timestamp and match on text within the conversation; the tool calls name the tools differently from the database, so they never pair) | the editor's `User/globalStorage/state.vscdb` `cursorDiskKV` composer and bubble rows |
| `gemini-cli` | `.gemini/tmp/<slug>/logs.json`; `shell_history` (no timestamp or session: matches on text and project, and pairs with the `logs.json` copy of the command), `checkpoint-<tag>.json` from `/chat save` and `bug-report-history-<ms>.json` from `/bug` (no timestamp or session: match on text and project, tool rows on `tool_use_id`) in the same directory; each also under `.cache/.gemini` | `.gemini/tmp/<slug>/chats/*.jsonl` |
| `goose` | `.local/state/goose/history.txt` and `.config/goose/history.txt` (`AppData/Roaming/Block/goose/data/history.txt` on Windows; no timestamp, session or project: matches on text alone); `.local/state/goose/logs/llm_request.<N>.jsonl` (`AppData/Roaming/Block/goose/data/logs/` on Windows; the last 10 provider calls, with no session or project: a 600-second window, since a log row is stamped at its message's first streamed chunk and the database row at the later of that time and the session's newest stored message; streamed chunks of one message are assembled first; the `llm request` row has no twin and is always kept) | `.local/share/goose/sessions/sessions.db` |
| `hermes` | `.hermes/state-snapshots/<id>/state.db` (copies of `state.db`; several snapshots collapse to one copy) and `.hermes/sessions/<id>.jsonl` (no timestamp on some lines: those match on text within the session); `.hermes/.hermes_history` (no session or project: matches on text and time) and `.hermes/cron/output/<job>/<time>.md` (no session: matches on text and time), both within 14 hours and 2 seconds, since they record host local time, emitted as if UTC, against the true UTC of `state.db` (the TUI's history entries are true UTC and fall within it as well), `.hermes/response_store.db` (no timestamp per message: matches on text within the session) and the `trajectory_samples.jsonl` and `failed_trajectories.jsonl` files of a project (no timestamp per turn: matches on text within the project); all but the trajectory files also under `.hermes<suffix>`, `AppData/Local/hermes`, `AppData/Local/hermes<suffix>`, `profiles/<name>/` and the root of a Docker or Podman volume | `.hermes/state.db` |
| `kilo-code` | `.local/state/kilo/prompt-history.jsonl` (no timestamp, session or project: matches on text alone); `.local/state/kilo/session.json` (its `session pinned:` rows are `system` rows and never pair) | `.local/share/kilo/kilo.db` |
| `kiro` | `.aws/amazonq/.cli_bash_history`, the chat prompt history (no timestamp, session or project: matches on text alone); in each conversation, the checkpoint snapshots and the tangent-mode main history, read only for the turns the conversation no longer holds and paired by the parser itself | `data.sqlite3` `conversations` under `amazon-q/` or `kiro-cli/`, and `/save` exports |
| `letta` | `.letta/transcripts/<agent>/<conversation>/transcript.jsonl` (stamped at the end of the turn: a one-hour window; a turn longer than that leaves its earlier lines shown twice) | `.letta/lc-local-backend/conversations/<key>/messages.jsonl` |
| `little-coder` | the v0.0.x `.little-coder/sessions/history.json` and `sessions/mr_sessions/session_latest.json` (the same sessions under the same id and `saved_at`); `.little-coder/input_history.txt` (no timestamp, session or project: matches on text alone) | the v0.0.x `.little-coder/sessions/daily/<date>/session_*.json` and the `/save` files under `sessions/` |
| `muse-code` | `.local/share/muse/tui-history.jsonl` (no timestamp: matches on text alone) | `.local/share/muse/sessions/.../session.jsonl` |
| `nanobot` | `.nanobot*/webui/<key>.jsonl` and `<key>.segments/NNNNNN.jsonl` (tolerance 15 hours: true UTC against the session file's local time, emitted as if UTC, at most 14 hours apart, plus an hour of turn; a WebUI row kept because no session row matched carries true UTC, unlike every other nanobot row, and a WebUI prompt whose session copy has runtime context appended, a quoted reply or an automation template, never matches); `.nanobot*/history/cli_history` (no session or project: matches on text and time); when a `sessions.sqlite3` sits in the namespace directory, the namespace's `<key>.jsonl` files and their `jsonl-backup/` copies, which the database imported; a workspace's `cron/runs/*.json` and `triggers/runs/*.json` run records (tolerance 15 hours, as for the WebUI transcript: true UTC; their prompt row carries the text the session stores for the turn, rebuilt from the record, and a trigger's content or reply longer than the 4,000 characters nanobot keeps in its record is shown twice); `.nanobot*/sessions/<workspace-id>/.webui_session_index.json` (`system` rows only, which never pair) | `.nanobot*/sessions/<workspace-id>/sessions.sqlite3`, else `.nanobot*/sessions/<workspace-id>/<key>.jsonl` |
| `open-interpreter` | `.openinterpreter/history.jsonl`; `.openinterpreter/state_5.sqlite` (first prompt with no timestamp, as for `codex-cli`); `.openinterpreter/thread_history_1.sqlite`; `.openinterpreter/db-backups/<folder>/state_5.sqlite` | the rollouts under `.openinterpreter/sessions/` and `.openinterpreter/archived_sessions/` |
| `openclaw` | `.openclaw/agents/<id>/sessions/` copies of a transcript: the published `*.jsonl.reset.*` / `*.jsonl.deleted.*` archive files, `*.checkpoint.<uuid>.jsonl` and `*.jsonl.pre-doctor-*-repair-*.bak` (each copy's session-start row names it and is kept) | `.openclaw/agents/<id>/agent/openclaw-agent.sqlite` (`transcript_events` and the `session_transcript_archives` blobs) and the legacy `sessions/<id>.jsonl` |
| `opencode` | `.local/share/opencode/opencode-next.db`, the pre-release 2.0 database that 2.0 imports and leaves in place; in a database upgraded to 2.0, the 1.x `message` and `part` tables, read only for a session `session_message` does not hold and paired by the parser itself; `.local/state/opencode/prompt-history.jsonl` (no timestamp, session or project: matches on text alone); `.local/state/opencode/session.json` (its `session pinned:` rows are `system` rows and never pair) | `.local/share/opencode/opencode.db` (or `opencode-<channel>.db`): `session_v2` and `session_message` |
| `openhands` | `.openhands/projects/<sha256 of cwd>/prompt_history.json`, the CLI's last 100 prompts per working directory (no conversation id: matches on text and time; `project_path` is the working directory of a conversation whose SHA-256 is the directory name) | `.openhands/conversations/<hex>/events/event-*.json` |
| `pearai` | the `PearAI` output channel log `<editor>/logs/<session>/window<N>/exthost/output_logging_<time>/<n>-PearAI.log` (no timestamp, session or project: matches on text alone; a prompt sent with context items carries them and never pairs); `.pearai/dev_data/chat.jsonl` (the rated replies, no timestamp: matches on text within the session) | `.pearai/sessions/<sessionId>.json` |
| `pi` | `.pi/agent/pi-debug.log`, the last `/debug` snapshot of the open session's messages (no session or project; one hour: a message's own time is its start, the session entry's its end) | `.pi/agent/sessions/<cwd>/<time>_<id>.jsonl` |
| `qwen-code` | `.qwen/tmp/<hash>/logs.json` (no project path: matches by `sessionId` only); `.qwen/usage_record.jsonl` (per-session summaries, `system` rows that no transcript row repeats) | `.qwen/projects/<slug>/chats/*.jsonl` |
| `roo-code` | `.roo/cli-history.json` (no timestamp, task or project: matches on text alone) | the task files under `.vscode-mock/global-storage/tasks/` and the editor's `globalStorage/rooveterinaryinc.roo-cline/tasks/` |
| `shellgpt` | the response cache `AppData/Local/Temp/shell_gpt/cache/<md5>`, one answer per file (no timestamp, session or project: matches on text alone; the answer after a function call is cached without the chat file's `> @FunctionCall` marker, so it never pairs and is kept) | the chat files `chat_cache/<id>` |
| `tabby` | `.tabby/ee/db.backup-*.sqlite` and `dev-db.backup-*.sqlite` (copies of the live threads, pages, events and integrations); `.tabby/events/YYYY-MM-DD.json` (its `user` and `assistant` rows pair with `user_events`; its `system` rows name the owner by encoded id, not email, and never pair); the IntelliJ `intellij-tabby-command-history.xml` and the VS Code `state.vscdb` `edit.recentlyCommand` (no timestamp; the server keeps no copy of an inline-edit instruction, so they never pair) | `.tabby/ee/db.sqlite` or `dev-db.sqlite` |
| `twinny` | the editor's `User/workspaceStorage/<id>/rjmacarthy.twinny/agent-changes/<id>.json` (or under `globalStorage/rjmacarthy.twinny/`; `system` rows with the project root and no session, which never pair); the log channel `logs/.../rjmacarthy.twinny/Twinny.log` and `Twinny.log_<n>` (`system` rows with no session, which never pair) | the `rjmacarthy.twinny` row of the editor's `User/globalStorage/state.vscdb` |
| `vscode` | `User/workspaceStorage/<hash>/chatEditingSessions/<id>/state.json`, the chat editing state (only `edit state:` `system` rows, which never pair and are never marked `recovered`; it outlives a deleted chat) | `User/workspaceStorage/<hash>/chatSessions/<id>.jsonl` or `.json` |

Qwen Code's channel group history is matched against the prompt that
quotes it ([Qwen Code](#qwen-code)). Some sources that look like second
copies are not paired with the transcript: Ollama's `.ollama/history`,
little-coder's prompt history and Continue's `toolUsage.jsonl`, for the
reasons under [Ollama](#ollama), [little-coder](#little-coder) and
[Continue](#continue). Cline's `api_conversation_history.json` is a
fallback rather than a second copy ([Cline](#cline)).

## Secrets

By default every output shows secrets as the evidence holds them: the
token in an agent's settings file, the password in a repository's remote
URL, an API key pasted into a prompt. They help establish what an agent
could reach, and the rows are the same whether or not they are withheld.
`--no-secrets` replaces the secrets DoubleAgent identifies with one
placeholder, `REDACTED`, or the text given with
`--redaction-placeholder TEXT` (`""` leaves nothing in their place). The
replacement is made where the output is written, in every file and on
stdout, so filtering, grouping, deduplication, sorting and the counts see
the same values in both modes and every row stays.

What `doubleagent timeline --no-secrets` identifies and where it replaces
each:

| Secret | Identified by | Replaced |
| --- | --- | --- |
| A URL's credentials: the user information before `@` when it holds a colon (`user:password`), or without a colon when it is 8 bytes or longer, and the value of a query or fragment parameter named as a credential (`token`, `access_token`, `key`, `api_key`, `password`, `sig`, `X-Amz-Signature` and the like, compared without regard to case) | the output stage, in every string it writes, for any URL with a scheme and `://` (or JSON's `:\/\/`) | where the URL holds it; when 8 bytes or longer, also everywhere else the same text appears in the output |
| A value secret because of the field that holds it: a token, key, password or cookie in an agent's settings, credentials or transcript | the agent's parser | when 8 bytes or longer, everywhere it appears in the output, in each form a row can hold it (as written, without the white space around it, after a `Bearer` or `Basic` scheme, and as compact JSON writes those, with `/` written `\/` and `&`, `<` and `>` written `\u0026`, `\u003c` and `\u003e` in either letter case, as other JSON writers do); when shorter, only in the `text` field of the rows of the parse that read it |
| The detail of an error reading a file that holds secrets, which can quote the file | the agent's parser | only in the `text` field of the rows and in the problem lines of the parse that read it, whatever its length |

User information that is a colon alone, and user information without a
colon shorter than 8 bytes (`git@`, a user name more often than a token),
are not replaced. A short secret is not replaced in a timestamp, host,
user, agent, session id, project path or other field, nor in
`sessions.jsonl` or `inventory.json`, because the same few letters stand in
unrelated text. A value an agent keeps encrypted (a `secret://` row of an
editor's secret storage, ciphertext of the operating system's keychain)
is not decrypted, so it is neither shown in clear nor replaced.

`doubleagent detect --no-secrets` replaces only URL credentials, by the
same rules, in the remotes, paths and file names it prints. `detect` reads
no agent's own files, only a collection's `manifest.jsonl` and
`collection.json` and each project's `.git/config` and `.git/HEAD`, so a
token or key that `timeline --no-secrets` identifies through a parser is
not replaced by `detect`, even where it stands in a file name or a path.
`doubleagent catalog` prints no evidence and takes neither option.

`--no-secrets` cannot remove every credential. One written in free text
that no rule identifies, such as a token pasted into a prompt, typed on a
command line or printed in a tool's output, is shown either way. Review a
timeline before it is shared, whichever mode wrote it.

## Compatibility

`timeline.jsonl`, `sessions.jsonl` and `inventory.json` are a
compatibility contract with the analysts and tools that read them. New
fields or keys are added only at the end of a record or object, and
existing ones keep their names, order, types and meaning; a change to
that contract is named in the [changelog](../CHANGELOG.md). `inventory.json`
is one object read by key, and its first key, `doubleagent_version`,
names the version that wrote it.

## Row forms by agent

Each agent's parser turns the agent's own records into the rows above.
The `system` rows below are written in addition to the prompts, replies,
tool calls and results, and their texts are the row forms an analyst
searches for with `--match` or `grep`. The agent's research document,
linked from the [agents page](supported-agents.md), describes the files
and keys behind each row.

In the tables, a row timed at *file mtime* has the file's modification
time as its `timestamp_utc` (the manifest `mtime` when there is a
manifest): when the file was last written, not when the setting or entry
in it was made. A row with *no session* has an empty `session_id`, so it
is in `timeline.jsonl` but in no `sessions.jsonl` record.

### Git remote rows

A remote URL an agent recorded for the repository it worked in is a
`system` row too, `git remote: <url>`, with the URL exactly as the agent
recorded it after the prefix; inventory.json lists the URLs of these
rows under each project's `recorded_remotes`. A parser writes it once
per session and URL, at the time of the record that names it:

- `codex-cli` and `open-interpreter`: the rollout's `session_meta`
  `git.repository_url`, right after the `session start:` row, and the
  `state_5.sqlite` `threads.git_origin_url` at the thread's creation
  time, right after its `thread record:` row. The second is a secondary
  source, so the timeline keeps one of the two when both survive.
- `zed`: the `git_state.remote_url` of the thread's
  `initial_project_snapshot` worktree whose `worktree_path` is the
  thread's project (else of the first worktree, as for the branch), at
  the thread-start time, right after the `thread start:` row.
- `openclaw`: each `projects` row of `state/openclaw.sqlite` that has
  an `origin_url`, at its `created_at_ms`, with `project_path` its
  `repo_root` and no `session_id`, since the table names a repository
  the Gateway registered or cloned, not a session.

The URL can carry credentials in its user part, and the parser writes
the stored string as it is: Codex has removed every password and every
username but the ssh `git` user before storing `git.repository_url`
since late August 2026
([`session_meta` in `research/codex-cli.md`](../research/codex-cli.md#session_meta)),
but a rollout an earlier build wrote, or one written by a fork such as
Open Interpreter, may hold the URL as the remote had it. Redact them
before sharing the timeline ([Secrets](#secrets) says what
`--no-secrets` replaces).

### Agent Zero

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>`, with ` agent=<n>` for a subordinate agent | an agent's replies | before an agent's first reply and on a change, tracked per chat and agent number |
| `session synced: provider response <response_id> previous <previous_response_id> model <provider_model_key> (<n> response ids) agent=<n> (from chat.json agents[].data.responses_state, file mtime)` | each agent that chained a turn on a response the provider stored | after the chat start row, file mtime |
| `session relayed: telegram bot <bot> chat <chat id> user <user id> @<username>`, `session relayed: whatsapp chat <chat id> number <number>` or `session relayed: email thread <thread id> from <sender>`, each ending `(from chat.json data, file mtime)`. The Telegram row has ` token=<token>` and ` webhook_secret=<secret>` before that ending when the chat's `telegram_bot_cfg` holds them | a chat carried by a messaging plugin; `--no-secrets` replaces the token and the secret | after the chat start row, file mtime |
| `permission mode: <acp_mode> (acp, as of file mtime)`, `model: requested <acp_model_id> (acp, as of file mtime)` and `scratch directory: <workdir_path> (acp container transport, from chat.json data.workdir_path, as of file mtime)` | an editor (ACP) session | after those, file mtime, holding the latest value only; the scratch row's `project_path` is that directory, while the chat's other rows carry the editor's workspace `acp_cwd` as their `project_path` |
| `model: requested preset <name> (chat override, as of file mtime)`, or `model: requested chat=<provider>/<name> utility=<provider>/<name> (chat override, as of file mtime)` for a custom choice | a model chosen for the chat | file mtime; never its API key |
| `permission decision: blocked tool=<name> profile=<profile>` (with `tool_name`), `permission decision: denied automatically (provider MCP approval request)` or `permission decision: <clarify, passed or terminated> (infection check)` | a `warning` log item that records a permission decision | after it, at its time |
| `permission setting: tool_access.<key>=<value>`, `permission setting: orchestrator.<cli>.<key>=<value>` and `permission setting: <infection_check\|orchestrator>=<enabled\|disabled>`, each followed by ` profile=<profile>` and ` project=<name>` when the file is scoped and ending `(from <file>, file mtime)` | the standing settings | no session |
| `scheduled task: <name> type=<type> state=<state>`, and `scheduled task failed: <error>` for a failed run | the scheduler's `tasks.json` | at the task's `created_at`; a failure at `last_run` |
| `session deleted: telegram bot <bot> chat <chat id> user <user id> ctxid <ctxid> (from state.json, no chat.json in the input, file mtime)` | the Telegram chat map, for a mapped chat whose `chat.json` is not in the input | |
| `session origin: remote agent-zero instance <host> context <id> (from .agent-zero/.env, file mtime)` | the A0 CLI connector's `.agent-zero/.env`, for the last chat it used | so `agent-zero` sessions read `origin` `remote` or `local` |

### Aider

The `aider` parser reads the announcement lines Aider writes to
`.aider.chat.history.md` at startup and after each `/model`,
`/weak-model`, `/editor-model` or `/chat-mode` switch, and its
confirmation lines. Both kinds of row take the run's time, a session
header's or the last prompt's, and follow the `tool_result` row of the
blockquote run that holds the line:

| Row text | From | When |
| --- | --- | --- |
| `model: <name>`, then `model: <old> -> <new>`; the same text followed by ` (editor model)` or ` (weak model)` for those two roles | an announcement line | at a session's first announcement and on each later one that names another main model, with the new model in the `model` column |
| `permission decision: <decision> (<question>) answer=<letter> default=<default>` | a confirmation line | `<decision>` is `yes`, `no`, `all`, `skip all` or `no, don't ask again`; a `y` or `n` answer ends `; may be automatic (--yes-always)`, because Aider writes the same line when `--yes-always` answers for the user |

A `Model:` line, which means no separate weak model, sets the weak model
to the main one without a row unless it replaces a separate weak model.

### Antigravity

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>` | the model the `gen_metadata` table names for a step (`chat_model.response_model`, else `model_display_name`) | before the rows of a conversation's first step it names a model for, and of each later step whose model differs, at the step's `created_at`; the format has no switch record, so a change is seen only as a different model on a later step; the new model in the `model` column |
| `permission decision: user_rejected` | a `run_command` or `mcp_tool` call the user rejected | after its `tool_result` row (which keeps its `[rejected by user]` marker), with the call's `tool_name`, `tool_use_id` and result time |
| `permission grant: action=<action> target=<target> allow=<true\|false> scope=<scope>`, or `permission grant: path=<path> is_directory=<true\|false> allow=<true\|false> scope=<scope>` for a file access entry | a grant recorded on a step | after the step's own rows, with the step's `tool_name` and `tool_use_id`, so it joins to the call it governed |
| `permission setting: <key>=<value> (from <file>, file mtime)` | a standing grant from a settings file | file mtime, not the time of the grant, which no file records; no session |

A `run_command` result that ran in Antigravity's sandbox ends with
` sandbox=true`. The
[`antigravity` subsection of the agents page](supported-agents.md#antigravity)
lists the files.

### ChatGPT desktop app

The `chatgpt-desktop` parser reads the ChatGPT desktop app's list of the
account's ChatGPT conversations, the `chatgpt` rows of
`.codex/sqlite/codex-dev.db` `local_thread_catalog`, which the app
writes at sign-in; a conversation's text stays on OpenAI's servers and
is not on disk. Per conversation it writes these `system` rows, with the
conversation id as `session_id`, at the row's `source_updated_at`:
`account conversation: <title> origin=<conversation_origin> created=<UTC> updated=<UTC> host=<host_id> (from .codex/sqlite/codex-dev.db local_thread_catalog)`,
where `host_id` is `chatgpt:<workspace uuid>:<user id>` and `-` stands
for an absent value;
`session origin: remote chatgpt.com conversation <id> (listed at sign-in; its transcript is server-side)`;
and
`session synced: chatgpt.com holds conversation <id>, no local transcript`.
Such a session's `origin` is `remote`, its `synced` `yes`, and its turn
counts 0. The update time is the conversation's as of sign-in: a reply
from inside the app did not change it.

### Claude Code

The `claude-code` parser writes these `system` rows, and the
`claude-desktop` parser writes them for the transcripts it reads with
the same reader ([Claude Desktop](#claude-desktop)). Remote Control is
Claude Code's feature for driving a local session from claude.ai or a
phone.

From a session transcript:

| Row text | From | When |
| --- | --- | --- |
| `permission mode: <mode>`, then `permission mode: <old> -> <new>` | the session's permission mode | at a session's first permission mode and on each change; each subagent transcript tracks its own |
| `model: <id>`, then `model: <old> -> <new>`, with ` requested=<id>` when the model asked for differs from the one that answered | the assistant replies | at the first assistant reply and on each change, with the new model in the `model` column; each subagent transcript tracks its own |
| `session surface: <entrypoint>`, then `session surface: <old> -> <new>` | the `entrypoint` key of the file's records: `cli` (the terminal), `claude-vscode` (the VS Code extension), `claude-desktop` (the desktop app's Code tab) | at the first record of each transcript file that carries it, and at each change |
| `prompt trigger: promptSource=<promptSource> turnOrigin=<turnOrigin>` | a prompt's `promptSource` and `turnOrigin`, `-` for a missing key | after a `user` record's rows when `promptSource` is set and not `typed` or `turnOrigin` is set and not `human`: `queued` is a prompt sent from a Remote Control client such as the phone or one typed while a turn ran, `sdk` one from the VS Code extension, from claude.ai to a Remote Control spawn, or the cloud prompt of a teleported session, `system` a task notification, a background shell's completion notice or a `/loop` firing, `suggestion_accepted` a prompt Claude suggested, `turnOrigin=scheduled` a `/loop` firing, `task_notification` a background task's completion |
| `scratch directory: <path> (session scratchpad, from the environment attachment)` | `snapshot.scratchpadDirectory` of an `environment` attachment (`%LOCALAPPDATA%\Temp\claude\<slug>\<session>\scratchpad` on Windows) | once per session and path, with `project_path` the scratchpad, so inventory.json lists it under `scratch_directories` |
| `session continued in: <continuedInSessionId>` | a `continued-in` record | when the session daemon hands a console session to a worker session, whose own file holds the later turns |
| `remote control: bridge session <bridgeSessionId or none> lastSequenceNum=<n>` | a `bridge-session` record (Remote Control) | when the bridge id or sequence number changes; `none` is the detach |
| `session synced: remote control bridge <bridgeSessionId> url <url>` | the first `bridge-session` record of a session that names a bridge id, and the `url` of the `bridge_status` system record that belongs to that bridge (among the status records between the previous and the next `bridge-session` record of another id, the first at or after it, else the nearest before, else `-`); also a `.claude/sessions/<pid>.json` registry file that names a bridge id, as `... url - (from <path>, file mtime)` at the file's modification time | once per session and bridge id: the bridge puts the session on claude.ai, so `sessions.jsonl` `synced` is `yes` for it and `no` for a `claude-code` session without one |
| `session synced: remote event <eventId> at <updatedAt> (from <path>, file mtime)` | a `.claude/projects/<slug>/<session>/ccr-tip.json` file (Claude Code Remote), the last claude.ai event the local side of a Remote Control session processed | one row per file, at the file's modification time, with `session_id` the session directory's name: the session is `synced` `yes` |
| `session synced: cloud session (teleported: remoteSourced records replayed from the vendor's copy)` | the first `remoteSourced` record of a session, a turn of a cloud session replayed by `claude --teleport` | beside the session's `session origin: remote (teleport, remoteSourced)` row; the conversation is held on Anthropic's servers, so the session reads `synced` `yes`, like a Remote Control spawn |
| `remote control: environment <environmentId> session <sessionId> source=<source> (from <path>, file mtime)` | a `.claude/projects/<slug>/bridge-pointer.json` file, the Remote Control environment enabled for the project, which stays after the bridge stops | one row per file, at the file's modification time; `sessionId` is the bridge's, so `session_id` is empty |
| `session origin: remote (Remote Control, entrypoint sdk-cli)` | a transcript whose records have `entrypoint` `sdk-cli` and a prompt with `promptSource` `sdk`: a session started from claude.ai through `claude remote-control` | at the session's first `sdk-cli` record: `sessions.jsonl` `origin` is `remote` |
| `session origin: remote (teleport, remoteSourced)` | a record with `remoteSourced` true: a turn of a cloud session replayed by `claude --teleport` | at the session's first such record |
| `session origin: remote (teleport, cloud scratchpad <path>)` | an `environment` attachment on or before the file's last `remoteSourced` record, in the block a teleport replayed before the local process wrote its own records: the cloud machine's scratchpad, whatever its project directory name | once per session and path, in place of a `scratch directory:` row, since the path is not on this host |
| `session origin: local (VS Code extension)` | a record with `entrypoint` `claude-vscode` | once per session; a `claude-code` session without a `session origin: remote` row reads `origin` `local` |
| `scheduled task fired: <taskId> cron=<cron>` | a `scheduled_task_fire` system record (a `/loop` firing; `-` for a missing key) | in place of the `scheduled_task_fire: <content>` row; the prompt it fires follows as a `user` row with `prompt trigger: promptSource=system turnOrigin=scheduled` |

Each takes its record's timestamp, or the latest one seen in the file
for a record with none (`bridge-session`). The owner account and
organization UUIDs of a `bridge-session` record are not printed. A
`/clear` is not a deletion row: it starts a new transcript file whose
first records are the `/clear` command and its output (`slash command:`
and `command output:` rows, or a `local_command:` row), and leaves the
old file as it was, ending with its `cost-state` line.

A per-call decision is a `permission decision:` row. On Claude Code
2.1.309 the decision object also has `grantScope` (`once` on a one-time
approval) and `reasonCode` (`other`, `unknown`, `subcommandResults`, and
on 2.1.310 `bashMiss:no-rule-match` for a shell command that matched no
allow rule), which the row carries in the compact JSON after `reason=`,
as
`permission decision: accept source=user_temporary reason=- {"decision":"accept","grantScope":"once","reasonCode":"other","source":"user_temporary"}`.
The row also ends with ` toolDenialKind=<value> userFeedback=<text>`
when the same line records either key, each printed as recorded and
`userFeedback` last because it is free text. A line with
`toolDenialKind` and no `permissionDecision` is a denial that
interrupted the turn (`No` at the permission dialog, or a declined plan,
the reason being the next prompt) and yields
`permission decision: reject (interrupted) toolDenialKind=<value>`; a
line with only `userFeedback` yields
`permission decision: - source=- reason=- userFeedback=<text>`.

From the settings files, each row at file mtime with no session:

| Row text | From | When |
| --- | --- | --- |
| `permission setting: <key>=<value> (from <file>, file mtime)` | `permissions.allow`, `deny`, `ask`, `additionalDirectories`, `defaultMode` and `disableBypassPermissionsMode` from `.claude/settings.json` and `.claude/settings.local.json` (the user's, or a project's with `project_path` the project), and `allowedTools`, `hasTrustDialogAccepted` and `hasClaudeMdExternalIncludesApproved` per project from `.claude.json` (with `project_path` the project key) | one row per entry |
| `retention setting: cleanupPeriodDays=<n> (from <file>, file mtime)` | a settings file's `cleanupPeriodDays`: the number of days after which Claude Code's retention sweep deletes a transcript | after the file's permission rows |
| `model setting: model=<alias> (from <file>, file mtime)` | a settings file's string `model`: the model alias (`fable`, `opus`) `/model` saves as the default for new sessions, which the VS Code extension's start can also rewrite | after its retention row; it is the file's value when collected, not a session's model |
| `source host: github status=<status> account=<uuid> org=<uuid> (from .claude.json, file mtime)` | the `githubWebConnectionStatusCache` object of `.claude.json`, written once the GitHub app is connected (`connected` is the value seen) | empty `project_path`; `account=` and `org=` give its `accountUuid` and `orgUuid` and are left out when the object lacks one |
| `remote control: spawn mode <mode> for <path> (from .claude.json, file mtime)` | a project in `.claude.json` with a saved Remote Control spawn mode (`same-dir` or `worktree`) | `project_path` the project |
| `remote control: machine id <id> (from .claude.json, file mtime)` | `.claude.json`, when Remote Control has been enabled on the machine | after the spawn mode rows; empty `project_path` |
| `cloud: hasRemoteEnvironment=<value> (from .claude.json, file mtime)` | `.claude.json`, once a cloud session has been created from the CLI | empty `project_path` |

### Claude Desktop

The transcripts the `claude-desktop` parser reads with Claude Code's
reader give the rows of [Claude Code](#claude-code). Its own rows:

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>` | each audit log's `system` `init` line, then an `assistant` line whose model changes | from every audit log whether or not the session's transcript exists |
| `model_refusal_fallback: <compact JSON of its fields>` | a `model_refusal_fallback` line of an audit log, whose fields are not recorded | |
| `permission request:`, `permission response:`, `permission auto-approved:` and `permission auto-denied:` | the audit log's per-call decisions | |
| ` permission_mode=<mode> effort=<effort>` at the end of the session record's row, and one `permission grant: <key> <entry>` or `permission grant: <key>=<value>` row per session grant | a session record | at the record's `lastActivityAt` (else `createdAt`), which the text names as `(as of <field>)` |
| `permission grant: <key> <entry>`, `permission grant: <key>.<member>=<value>` or `permission grant: <key>=<value>`, one per entry | a Cowork session record's `approvedToolNames`, `webFetchAllowedUrls`, `egressAllowedDomains`, `userApprovedFileAccessPaths`, `enabledMcpTools` and `fileDeleteApprovedMounts` | with the same `(as of <field>)` time |
| ` permission_mode=<permissionMode> model=<model>` at the end of a scheduled task's row (`-` when absent) | a scheduled task | the task's model in the `model` column |
| `permission setting: entries.<sessionId>.folders=<folder> (from <file>, file mtime)` | each folder in `remote-session-spaces.json` | `project_path` the folder, no session, because the `<sessionId>` there is the server-side id of a remote Cowork session |

### Cline

The `model` column of a `model:` row is the new model.

| Row text | From | When |
| --- | --- | --- |
| `model: <id> provider=<provider>`, then `model: <old> -> <new> provider=<provider>` | an SDK session's manifest `model` and `provider`, then a message's `modelInfo.id` | after the session start (or `sessions.db` index) row, then before a message whose `modelInfo.id` differs |
| `model: <model_id> model_provider_id=<id> mode=<mode>`, then `model: <old> -> <new> ...` | the `model_usage` entries of a legacy task's `task_metadata.json` | at each entry's time |
| `permission mode: <mode>`, then `permission mode: <old> -> <new>` | the same entries' `mode` | at each entry's time |
| `session synced: enterprise prompt upload to <adapterType> bucket <bucket> object sessions/<userDistinctId or unknown>/<session_id>/messages.json endpoint=<endpoint> region=<region> account=<accountId> (from <session_id>.json metadata enterprise.blobUpload, started_at)`, or the same row ending `(from sessions.db sessions.metadata_json enterprise.blobUpload, started_at)` for a session known only from `sessions.db` | an SDK session whose metadata has the `enterprise.blobUpload` key | after its `model:` row, at the session's start; `-` for an absent value |
| `enterprise prompt upload <status> key <key> retries <retryCount> (from saoudrizwan.claude-dev/cache/sync-queue.json, item timestamp)`, prefixed `session synced: ` only when `<status>` is `synced` (a `pending` or `failed` item has not reached the bucket) | each item of the VS Code extension's upload queue `cache/sync-queue.json` | at the item's time, with its `taskId` as `session_id` |
| `permission decision: rejected reason=<reason>` | an SDK tool result for a call the runtime did not run, whose reason ends with the runtime's `-- NOT a tool or system failure. Clarify with user before proceeding.` (written without it) | with the result's `tool_use_id`, `tool_name` and time |
| `permission decision: blocked reason=<reason>` | an SDK tool result reading `Tool "<name>" is disabled by policy` or `Tool <name> was blocked by a runtime hook` | with the result's `tool_use_id`, `tool_name` and time |
| `permission setting: <key>=<value> (from <file>, file mtime)` | `autoApprovalSettings.enabled`, `.maxRequests`, `.favorites` (per entry) and `.actions.<name>` and `mode` from `.cline/data/globalState.json`; `toolAutoApprove`, `planActMode`, `disabledTools`, `disabledPlugins` and `disabledAgentPlugins` (per entry) and `tools.<name>.enabled` from `.cline/data/settings/global-settings.json`; and `mcpServers.<name>.autoApprove` (per entry) and `mcpServers.<name>.disabled` from `settings/cline_mcp_settings.json` | file mtime |
| `session origin: remote cline-cloud session <id> status <status> (from .cline/data/globalState.json cloudSessionStatuses, observedAt)` and `session synced: cline-cloud holds session <id>, no local transcript (from ...)` | each Cline Cloud session in `globalState.json` `cloudSessionStatuses` | at its `observedAt`, with the id as `session_id` |
| the same pair, the origin row reading `sandbox start pending account=<account> endpoint=<endpoint>` | each record of a `.cline/data/cloud-pending-starts/*.json` file | file mtime; such a session has `origin` `remote` and `synced` `yes`, and every other Cline session `origin` `local` |
| `cloud task target: target=<target> repository_id=<id> branch=<branch> (from .cline/data/globalState.json, file mtime)` | the `cloudTaskTarget` | |
| `imported_from=<tool> imported_session=<id> imported_path=<path> imported_at=<time> imported_provider=<provider> imported_model=<model>` at the end of the start row | a session imported from another agent | |
| `hook audit: <hookName> ...`, with `cline_version=`, `user=`, `agent=`, `parent_agent=`, `reason=`, `pid=`, `source=` and `error=<name>: <message>` when present | each `agent_start`, `agent_abort`, `agent_error` and `session_shutdown` line of the hook audit log `.cline/data/logs/hooks.jsonl` | |

Cline has a fallback rather than a second copy:
`api_conversation_history.json` is read only when the task's
`ui_messages.json` is absent, because the two record different texts for
the same turn (the API history wraps the first prompt in `<task>` tags,
and its tool calls are content blocks where the UI messages have one
JSON record per tool), so the rule could not pair them and the task's
turns would be shown twice; see
[Parser plan in `research/cline.md`](../research/cline.md#parser-plan).

### Codex CLI and Open Interpreter

The `codex-cli` and `open-interpreter` parsers (one shared reader) write
`model: <id>` at the first record of a rollout that names a model and
`model: <old> -> <new>` at each later one whose model differs, and one
composite
`permission mode: approval=<approval_policy> sandbox=<sandbox_policy> profile=<permission_profile> network=<network> reviewer=<approvals_reviewer> profile_id=<active_permission_profile.id>`
row at the first record with any of those fields and
`permission mode: <old> -> <new>` whenever the composite changes. The
records are each `turn_context` and each `thread_settings_applied`
event, which the ChatGPT desktop app writes the moment the user changes
the model, the reviewer or the access level, before any turn, so the row
is dated when the setting changed rather than at the next turn. A
settings event supplies only the thread-level fields, `approval`,
`reviewer` and `profile_id`; `sandbox` and `profile` are the turn's, so
a row dated at a settings event shows them as the last `turn_context`
had them, or as `-` when the access level (`profile_id`) changed, until
the next `turn_context` fills them in, and a settings event before the
thread's first `turn_context` is folded into that turn's row. A missing
field is `-` and an object field is compact JSON, so a value reads
`sandbox={"type":"workspace-write"}`. `reviewer` is `user` when the user
approves each escalated call, and `auto_review` in the desktop app's
"Approve for me" mode, where an automatic reviewer (a guardian review
thread) decides instead; `profile_id` is the desktop app's access level,
`:workspace` or `:danger-full-access` ("Full access", no sandbox and no
approvals). Both rows take the record's timestamp, and the `model`
column of both is the new model. Every
`permission mode:` row of these parsers ends `reviewer=- profile_id=-`
when the rollout records neither.

A command run's `tool_use` row has the tool name `shell` when the
rollout records it only as a `local_shell_call`, or as a
`CommandExecution` item with no call line of the same id, else the
call's own name, such as `exec_command`.

Each turn of a rollout whose `task_started` record carries
`turn_attribution.turn_trigger` gets a row
`turn trigger: <turn_trigger> turn=<turn_id>` after its
`task_started turn=<turn_id>` row. The values seen in Codex Desktop's
rollouts:

| `turn_trigger` | What started the turn |
| --- | --- |
| `composer` | A prompt typed in the desktop app. |
| `remote_ios` | A prompt sent from the ChatGPT iPhone app over remote control (Settings > Connections > Control this Mac or PC): the phone drives the desktop's thread, which stays local. |
| `remote_android` | The same from the ChatGPT Android app. |
| `guardian_review` | The automatic reviewer's turn, in a guardian review thread. |
| `scheduled_task_setup` | The first turn of a scheduled task's thread, when the task is created. |
| `automation_heartbeat_run_now` | A scheduled task run with Run now. |
| `automation_heartbeat_scheduled` | A scheduled task run at its scheduled time. |

Codex records no per-call approval in its rollouts. The desktop app's
are written to `logs_<N>.sqlite`: each user decision is one row
`permission decision: <decision> exec <item id> turn=<turn_id> (from logs_<N>.sqlite logs, ts)`
at the log row's time, with the thread as `session_id` and the governed
item's id as `tool_use_id`, which is the `tool_use_id` of the call's
`tool_use` row; `<decision>` is the log's own word, `denied` or
`approved` on this row. An app-server response to an approval request
(`Decline` or `Accept`) with no such row within two seconds of it is
`permission decision: <decision> request <request id> (from logs_<N>.sqlite logs, ts)`
with no session; the `logs` table is pruned, and a response row can be
gone while the decision row remains. In the "Approve for me" mode the
app spawns a guardian review thread (a rollout with `thread_source`
`guardian_review` and the user's thread as `parent_thread_id`) whose
final answer is the verdict: it is one row
`permission decision: <outcome> (auto_review risk_level=<risk_level> user_authorization=<user_authorization>) exec <item id> reviewer <review thread id>: <rationale>`
at the review's `task_complete` time, carrying the user's thread as
`session_id`, an empty `model` (the reviewer's model is not the
thread's), and the governed item's id as `tool_use_id` when the log
names exactly one call under review in that window (else `exec -` and an
empty `tool_use_id`); `allow` is the outcome seen. A log row of an
approval whose text the parser cannot read is a
`parser: unreadable approval log row (<target>): <text>` row.

These rows come from Codex's home, and from Open Interpreter's as well
where the fork keeps the code:

| Row text | From | When |
| --- | --- | --- |
| `permission decision: <decision> patch <item id> (from logs_<N>.sqlite logs, ts)` | an `apply_patch` approval in `logs_<N>.sqlite` | with the thread as `session_id` and the `FileChange` item's id as `tool_use_id` |
| `permission decision: <status> (auto_review feedback model=<model>) exec <item id> turn=<turn id> reviewer <review thread id>: <decision> action: <reviewed command>` | each record of the `guardian_review_feedback` table of `state_5.sqlite`, an automatic review that did not allow the action | at the record's capture time, with the reviewed thread as `session_id` and the governed item as `tool_use_id`; `<status>` is `denied`, `invalid_decision`, `missing_decision`, `failed`, `timed_out` or `aborted`. A `denied` record whose decision is the reviewer's JSON verdict reads exactly as the guardian review thread's row instead, so the timeline keeps one of the two |
| `permission setting: <key>=<value> (from .codex/config.toml, file mtime)` | `approval_policy`, `approvals_reviewer`, `sandbox_mode`, `default_permissions`, `projects.<path>.trust_level` (with `project_path` the path) and each MCP or app tool's `approval_mode` | file mtime, no session; no other key of `config.toml` is shown |
| `permission setting: <statement> (from .codex/rules/<file>, file mtime)` | each statement of a rules file (`prefix_rule(...)` for an "approve and remember" answer, `network_rule(...)` for a network answer) | file mtime, no session |
| `thread goal: status=<status> turn=<turn id> objective: <objective>` | a `thread_goal_updated` event | |
| `memory summary: thread <thread id> rollout=<path> (from <file>, updated_at): <summary>` | each `.codex/memories/rollout_summaries/<file>.md` | at the summary's `updated_at`, with the thread as `session_id`; it repeats no event, so it is never dropped as a copy |

A project's own `.codex/config.toml` and `.codex/rules/` give the same
rows with the project as `project_path`.

| Row text | From | When |
| --- | --- | --- |
| `session synced: feedback report uploaded to Sentry, attachments <uploaded_attachments> failed <attachments_failed> (from logs_<N>.sqlite logs, ts)` | each `/feedback` report recorded in `logs_<N>.sqlite` | at the log row's time, `-` for a field the log line lacks, `session_id` the reported thread, empty when no thread was open |
| `remote control: enabled=<0\|1> server=<server_id> environment=<environment_id> host=<server_name> client=<app_server_client_name> account=<account_id>` | each row of the `remote_control_enrollments` table of `state_5.sqlite`, the host's enrollment for remote control | at its `updated_at`, no session; turning remote control off keeps the row with `enabled=0` |

Remote control lets a paired phone or desktop drive this host's threads.
It is not a sync: the threads stay on the host.

The `codex-cli` parser also reads the desktop app's
`.codex/.codex-global-state.json`, a secondary source that keeps traces
of a thread the app deleted. Its prompt history gives `user` rows with
an empty `timestamp_utc` and the thread as `session_id`, which pair with
the rollout's prompts on text and are kept, and marked `recovered`, when
the rollout is gone. Its `system` rows are at file mtime and end
`(from .codex/.codex-global-state.json <key>, file mtime)` or
`(from .codex/.codex-global-state.json, file mtime)`; a value the file
lacks is `-`:

| Row text | From |
| --- | --- |
| `session deleted: <thread id>` | each thread the app deleted |
| `thread description: <description> last_activity=<time>` | each thread |
| `permission mode (standing): approval=<approvalPolicy> sandbox=<sandboxPolicy> reviewer=<approvalsReviewer> profile_id=<id>` | each thread |
| `permission setting: <key>.<host>=<value>` or `permission setting: <key>=<value>` | the app's agent mode (`agent-mode-by-host-id`, `preferred-non-full-access-agent-mode-by-host-id`, `permission-selection-by-host-id:<host>`; `guardian-approvals` is the "Approve for me" mode) |
| `remote control: mobile device connected=<true\|false> environment=<id>` | a phone ever paired |
| `scratch directory: <path> (projectless thread <thread id>) (from .codex/.codex-global-state.json thread-projectless-output-directories, file mtime)` | each entry of the top-level `thread-projectless-output-directories` map, the directory the app made for a thread with no project; its `project_path` is that directory (see [`inventory.json`](#inventoryjson)) |

### Cody

The `cody` parser writes `model: <id>` and `model: <old> -> <new>` from
the assistant message `model`, per chat, before the rows of the message
that names the model.

Cody's confirmation steps are
`permission decision: <decision> confirmation state=<state> error=<message> title=<title>`,
the parts the step lacks left out, with the step's description and
content on the next lines. `<decision>` is `rejected` for a step the
user refused (saved as state `error` with the message
`Command rejected`) and `approved or unanswered` for a `pending` step,
because Cody saves an approval and an unanswered request the same way;
any other step reads
`permission decision: confirmation state=<state> ...` with no separate
decision word.

| Row text | From | When |
| --- | --- | --- |
| `permission setting: <key>=<value> (from <file>, file mtime)` | the editor's `User/settings.json`: one row per leaf of `cody.agentic.context.experimentalOptions` (such as `cody.agentic.context.experimentalOptions.shell.allow=["git"]`), for `cody.agentic.context.experimentalShell` and `cody.chat.agenticContext`, and for `disabled` and `disabledTools` of each `cody.mcpServers.<server>` | file mtime, not the time the setting was made; no session |
| `model setting: <selected\|defaults>.<usage>=<id> endpoint=<endpoint> (from <file>, file mtime)` | the model preferences in `JetBrains-globalState/cody-model-preferences`, or, ending `(from <file> cody-model-preferences, file mtime)`, the `state.vscdb` row | file mtime, no session; the id in the `model` column |
| `chat: <internalId> \| account=<accountId> \| messages=<n> (legacy JetBrains history)`, `model: <id>` before the first assistant message, and the user and assistant rows | each chat of a JetBrains project's legacy `.idea/cody_history.xml` | with the chat's `updatedAt` as `session_id` and time and the project as `project_path` |

The list of prompts typed into Cody's chat box, which builds up to 1.8.3
kept in the chat history (one for the history and one per account) and
which a chat's delete leaves, gives
`typed prompts: account=<key> | entries=<n>` (no `account=` part for the
history's own list) after the chats it belongs with, then a `user` row
with `recovered` `yes`, no time and no `session_id` for each prompt that
no chat of the same account (for the history's own list, none of the
history's own chats) holds as a message's `text` or `displayText`, each
message matching one prompt; a prompt the extension saved in another
form than typed (for example `/ask`, a custom command such as `/explain`
run on the open file, or text with white space around it), and a prompt
edited in its chat afterwards, with the prompts after it that the edit
dropped, may give a row although their chat is still there. A chat
history that does not parse has its chats recovered one by one and its
lists not read, which one row says:
`parser: chat history did not parse; recovered <n> chat(s), typed prompts not read (<error>)`
for a JetBrains file or a history kept as JSON text, and
`parser: chat history did not parse; recovered <n> chat(s), typed prompts not read`
for a `sourcegraph.cody-ai` value that is not JSON, whose
`parser: ItemTable value for sourcegraph.cody-ai is not valid JSON (<reason>)`
row gives the reason.

### Continue

The `model` column of a `model:` row is the new model.

| Row text | From | When |
| --- | --- | --- |
| `model: <chatModelTitle>`, then `model: <old> -> <new>` | the session's `chatModelTitle`, then a history item's `promptLogs[].modelTitle` | after the session row, then before a history item whose model differs; at the session time, like every other row of a Continue session |
| `permission decision: accepted=<accepted>` | each `dev_data` `toolUsage.jsonl` record | after its `tool_result` row, at the record's time, with the call's `tool_use_id` and `tool_name` and no session (the record names none) |
| `permission decision: canceled reason=user` (the CLI's `Permission denied by user`), `permission decision: canceled reason=policy` (`Command blocked by security policy`) or `permission decision: canceled` | a session tool call whose `toolCallStates[]` status is `canceled` | after the call, at the session time, with its `tool_use_id` and `tool_name` |
| `permission decision: errored reason=policy` | an `errored` call whose output is the extension's `Security Policy Violation` | after the call, at the session time, with its `tool_use_id` and `tool_name` |
| `permission mode: <mode>` | a session with a `mode` | after its `model:` row, at the session time |
| `scratch directory: <workspaceDirectory> (cn review worktree)` | a session whose `workspaceDirectory` ends in `cn-review-<digits>-<digits>` | at the session time |
| `permission setting: <list>=<rule> (from .continue/permissions.yaml, file mtime)`, `<list>` being `allow`, `ask` or `exclude` | each rule of the CLI's `.continue/permissions.yaml` | file mtime; a file in any other YAML layout is one `parser: unsupported YAML at line <N> (only allow, ask and exclude lists of strings are read)` row |
| `permission decision: edit accepted=<accepted> file=<filepath> lines <previousCodeLines> -> <newCodeLines>` | each `dev_data` `editOutcome.jsonl` line | at the line's time, `-` for an absent value |
| `edit interaction: file=<filepath>` | each `editInteraction.jsonl` line | before its prompt (`user`) and edited file (`assistant`), at the line's time, `-` for an absent value |
| `chat feedback: feedback=<true\|false\|-> model=<modelTitle>` | each `chatFeedback.jsonl` line | after its prompt and reply, at the line's time, `-` for an absent value |
| `agent metadata posted: agent <agentId> keys <metadataKeys> <status> (from logs/cn.log, log line time, host-local)` | each metadata post of `cn serve --id` in `.continue/logs/cn.log` and the `cn<N>.log` files it is rotated to | `<status>` being `Success`, `Unexpected response`, `Auth required`, `Failed`, `Error` or `-` when no result line follows |
| `storage upload requested, skipped (from logs/cn.log, log line time, host-local)` | the same logs | |
| `permission decision: allow always rule=<rule> (from logs/cn.log, log line time, host-local)` | each rule a "don't ask again" answer added to `permissions.yaml`, in the same logs | |

The rows from the logs have no session and the log's host-local time
written as if it were UTC. Continue's `toolUsage.jsonl` is not a
secondary source: its event rows carry their own time but no session or
project, and the session rows they repeat carry only the session's
creation time, so a match within 2 seconds would be chance, and both are
kept.

### Copilot CLI

The `copilot-cli` parser reads a session's log,
`.copilot/session-state/<id>/events.jsonl`, with each row at its line's
`timestamp`, the session directory's id as `session_id`, and as
`project_path` and `git_branch` the working directory and branch as the
session's `session.start`, `session.resume` and
`session.context_changed` events last set them (else the `cwd` of its
`workspace.yaml` or of the sidebar files). The Copilot Desktop app's
sessions are written in this format and read by this parser
([Copilot Desktop](#copilot-desktop)). Besides the prompts, replies,
calls and results, the log gives these rows:

| Row text | From | When |
| --- | --- | --- |
| `session start: copilot <copilotVersion> producer=<producer> cwd=<cwd>` | `session.start` | `-` for a missing value |
| `session resumed` | `session.resume` | |
| `system prompt: <content>`, or `developer message: <content>` | `system.message` | `developer message:` when its `role` is `developer` |
| `auto-continuation: <content>`, `subagent task: <content>` or `<source>: <content>` | a `user.message` the user did not type | `auto-continuation` for `isAutopilotContinuation`, `subagent task` for a record with an `agentId`, else the message's `source` when it is not `user`; a typed prompt is a `user` row |
| `user requested: <arguments>`, a `tool_use` row | `tool.user_requested`, a tool the user started | |
| `[exit <code>] <result>`, a `tool_result` row | `tool.execution_complete` of a shell command | when `shellExecution.exitCode` is set and not 0; a result's text is the longer of `result.detailedContent` and `result.content`, with `error.message` on a new line when `success` is false |
| `permission request: <kind> <target> intention=<intention>` | `permission.requested` | `<target>` the `fullCommandText`, `url`, `fileName` or `path`, else `<serverName>/<toolName>` for an MCP tool, or `<toolName>` alone when no `serverName` is set; ` intention=` only when recorded; with the call's `tool_name` and `tool_use_id` |
| `permission mode: <permissionMode> agent=<agentMode>`, then `permission mode: <old> -> <new>` | the `permissionMode` and `agentMode` of a `permission.requested` event | after the request's row, the first time a mode is known and when it changes, with the call's `tool_use_id`; ` agent=` only when an agent mode is known |
| `permission decision: <kind> source=<decisionSource>`, then ` location=`, ` approval=`, ` directories=`, ` feedback=`, ` rules=`, ` reason=`, ` path=` and ` message=` for each the result sets | `permission.completed` | `<kind>` the result's `kind`, `-` for a missing kind or source; with the call's `tool_name` and `tool_use_id` |
| `permission decision: carried-forward source=<decisionSource>` | `permission.carriedForward` | with the call's `tool_name` and `tool_use_id` |
| `permission mode: <previousMode> -> <mode>` | `session.permissions_changed` | `-` for a missing mode |
| `permission mode: allow-all <previousAllowAllPermissionMode> -> <allowAllPermissionMode>` | `session.permissions_changed` in the form the Copilot Desktop app's bundled CLI writes, with the `allowAll` keys and no `mode` | `-` for a missing mode |
| `agent mode: <previousMode> -> <newMode>` | `session.mode_changed` | `-` for a missing mode |
| `model: <newModel>`, then `model: <old> -> <newModel>`, followed by ` cause=<cause>`, ` source=<source>` and ` effort=<reasoningEffort>` for each recorded | `session.model_change` | a change to the same model is kept, since the event is a decision; the `model` column is the new model |
| `model: <old> -> <chosenModel> (auto, <routingMethod>)` | `session.auto_mode_resolved`, the model auto mode chose | `model: <chosenModel> (auto, <routingMethod>)` when no earlier model is known |
| `utility model <model>: <content>` | `model.message` | with that model in the `model` column; the session's model stays as it was |
| `session.info <infoType>: <message>`, then ` url=<url>` and ` tip=<tip>` for each recorded | `session.info` | |
| `compaction summary: <summaryContent>` | `session.compaction_complete` | |
| `abort: <text>`, `session.error: <text>` or `session.warning: <text>` | those events | `<text>` the `reason`, else the `message`, else the event's data as compact JSON |
| `hook <hookType> start: <input>`, `hook <hookType> end: success=<success> output=<output>`, then ` error=<error>` when recorded | `hook.start`, `hook.end` | each payload compact JSON, `{}` when absent; `tool_use_id` the `parentToolCallId` |
| `<type>: <text>` | `session.task_complete`, `system.notification`, `session.schedule_created`, `skill.invoked`, `session.handoff` and each `subagent.*` event | `<text>` the first set field of `summary`, `content`, `prompt`, `message`, `reason`, `name` and `agentName`, else the event's data as compact JSON |
| `session end: <shutdownType> <errorReason> files modified: <files>` | `session.shutdown` | `<errorReason>` only when recorded; the files joined by `, `, `none` when there are none |

Its other files give these rows; `session-store.db`, the rewind snapshot
index and the command history are secondary sources
([Secondary sources](#secondary-sources)):

| Row text | From | When |
| --- | --- | --- |
| `session name: <name>` | a session's `workspace.yaml` | at its `created_at` |
| `session metadata: user_named=<user_named> forks=<fork_count> compactions=<summary_count> client=<client_name>` | a session's `workspace.yaml` | at its `created_at`; `-` for a missing count, and `client=` empty when the key is absent |
| `scratch directory: <cwd> (working directory of a session the app pre-created and never prompted: no events.jsonl)` | a `workspace.yaml` with a `cwd` and no `events.jsonl` beside it | `project_path` the `cwd`, so inventory.json lists it under `scratch_directories` |
| `session synced: remote session <mc_session_id> task <mc_task_id> last event <mc_last_event_id> remote_steerable=<remote_steerable> (from workspace.yaml, file mtime)` | a `workspace.yaml` whose `mc_session_id` is set: a session synced to the account through Mission Control | file mtime, `-` for a missing value; the session's `synced` is `yes` |
| a `user` row of the `userMessage` when set, then `rewind snapshot: <fileCount> files +<linesAdded> -<linesRemoved>: <path>, ...` | each snapshot of `session-state/<id>/rewind-file-snapshots/index.json`, its `userMessage` and the files it saved | at the snapshot's `timestamp`; `0` for a missing count, the paths only when the snapshot names files |
| `session name: <summary>` | each `session-store.db` `sessions` row | at its `created_at`, with its `cwd` and `branch`; it pairs with the `workspace.yaml` row |
| `user` and `assistant` rows | `session-store.db` `turns` | at the turn's `timestamp`, written when the turn ends |
| `file changed: <file_path> tool=<tool_name>` | `session-store.db` `session_files` | at `first_seen_at`; `-` for a missing tool |
| `reference: <ref_type> <ref_value>` | `session-store.db` `session_refs` | at `created_at` |
| `checkpoint <checkpoint_number>: <title>`, then `<column>: <value>` on its own line for each set column of `overview`, `history`, `work_done`, `technical_details`, `important_files` and `next_steps` | `session-store.db` `checkpoints` | at `created_at` |
| a `tool_use` row of the `command` and a `tool_result` row of the `output`, the latter starting `[exit <code>] ` when `exit_code` is set and not 0 | `session-store.db` `forge_trajectory_events` | at `created_at`, joined on `tool_call_id` |
| one `user` row per entry | `command-history-state.json`, the prompts typed, newest first | no time, session or project |
| `permission setting: locations.<path>.tool_approvals=<value> (from <file>, file mtime)` and `permission setting: locations.<path>.allowed_directories=<value> (from <file>, file mtime)` | each entry of `permissions-config.json` | `project_path` the location, file mtime, no session |
| `permission setting: allowedUrls=<url> (from <file>, file mtime)` and `permission setting: deniedUrls=<url> (from <file>, file mtime)` | each entry of `settings.json` | file mtime, no session |
| `signed in: <host> as <login>` | each `Signed in to <host> as <login>` line of a `logs/process-*.log` | at the line's time; `session_id` the session when the log names exactly one in a `Workspace initialized: <id>` line |

Each file is also read under `.local/state/.copilot` and
`.config/.copilot`, where builds from before the XDG move kept it.

### Copilot Desktop

The Copilot Desktop app runs its sessions through a bundled Copilot CLI
that writes them in the CLI's own format under
`.copilot/session-state/`, so their transcripts, model switches and
`permission mode: allow-all` rows are `copilot-cli` rows
([Copilot CLI](#copilot-cli)). The `copilot-desktop` parser reads the
app's own database, `.copilot/data.db`, and the checkpoint refs it
writes into its clones; every row is `system`, and none is a secondary
source:

| Row text | From | When |
| --- | --- | --- |
| `account: <login> host=<host> kind=<kind> default=<is_default> token=<access_token>` | `accounts` | at `created_at`; `token_present=false` in place of `token=` when no token is stored, and `--no-secrets` replaces a stored one |
| `desktop settings: storage_location=<storage_location> instructions=<instructions> github_token=<github_access_token> github_token_type=<github_token_type> (from <file>, file mtime)` | `settings` | file mtime; `github_token_present=false` in place of `github_token=` when none is stored, and `--no-secrets` replaces a stored one |
| `model provider: <name> type=<type>` | `model_providers` | at `created_at` |
| `project added: <name> kind=<container_kind> path=<main_repo_path> github=<github_owner>/<github_repo> default_branch=<default_branch>` | `projects` | at `created_at`, `project_path` the `main_repo_path`; ` github=` only when the owner or the repository is not NULL |
| `worktree: <path> branch=<branch> base=<base_branch>` | `worktrees` | at `created_at`, `project_path` its project's `main_repo_path` |
| `workspace: <name> type=<workspace_type> branch=<branch>`, then ` source_pr=<repo>#<number>` and ` created_pr=<repo>#<number>` for each set | `workspaces` | at `created_at`, `project_path` its project's `main_repo_path` |
| `desktop session: <title> type=<session_type> model=<model> auto_approve=<auto_approve> permission_mode=<permission_mode> remote_control=<remote_control_enabled> archived=<true\|false>` | `sessions` | at `created_at`, `session_id` the session's `id`, `model` its model, `project_path` the path of its project through `workspace_session_aliases` and `workspaces` (empty for a general chat); `archived=true` when `archived_at` is set |
| `forked from session <id>` | `sessions` `forked_from_session_id` | after the session's row, with the same columns |
| `activity <activity_type>: <preview>` | `activity_items` | at `created_at`, with its session |
| `checkpoint commit <commit_sha>` | `session_checkpoints` | at `created_at`, with its session |
| `scheduled task: <title> enabled=<enabled> mode=<execution_mode> agent=<background_agent_type> prompt: <prompt>` | `my_copilot_scheduled_tasks` | at `created_at` |
| `scheduled task trigger: task=<task_id> kind=<kind> enabled=<enabled> next_run_at=<next_run_at> config: <config_json>` | `my_copilot_scheduled_task_triggers` | at `created_at` |
| `scheduled task run: <task_title> status=<status> source=<source> scheduled_for=<scheduled_for> prompt: <prompt_snapshot>` | `my_copilot_scheduled_task_invocations` | at `claimed_at`, `session_id` the `parent_session_id` |
| `session automation: <name> interval=<interval> every_minutes=<every_minutes> next_run_at=<next_run_at> prompt: <prompt>` | `session_automations` | at `updated_at`, with its session |
| `session deletion requested` | `session_deletion_intents` | at `created_at`, with its session |
| `checkpoint ref <n>: commit <hash> event <event id> (file mtime)` | each `.copilot/repos/<repo>/.git/refs/copilot/checkpoints/<session>/<n>/<event>` file, the git ref the app writes into its clone of a project per checkpoint | file mtime, `session_id` the session its path names; `<n>` without leading zeros, `<hash>` the file's content as read, stripped |

A session title, model and permission mode, the settings' instructions
and token type, a worktree's base branch, an automation's name and
`every_minutes`, and the schedules' `next_run_at` and `scheduled_for`
read `-` when the column is NULL or empty; any other such column is left
empty in the text.

### Crush

| Row text | From | When |
| --- | --- | --- |
| `model: <model> provider=<provider>`, then `model: <old> -> <new> provider=<provider>`, with ` requested=<model>` when the requested `model` differs from the served one | each message's `model` and `provider`, where `<model>` is the model that served the turn: Crush's `prism_model_id` for a Hyper Prism turn, else `model` | before the first message of a session that names a model and before each later message whose model differs; the `model` column reads `<provider>/<served model>`, or the served model alone when no provider is recorded |
| `permission decision: denied by user` | a result that is Crush's `User denied permission` error | |
| `permission decision: <allow\|deny\|halt> by hook <names> reason=<reason>` | the result's hook metadata | ` reason=` only when the hook gave one |
| `permission decision: <deny\|halt> by hook` | a hook's block or halt message with no metadata | |
| `permission setting: <key>=<value> (from <file>, file mtime)` | each entry of `permissions.allowed_tools`, `options.disabled_tools`, `mcp.<name>.disabled_tools`, `mcp.<name>.enabled_tools` and `hooks.<event>` in each `crush.json`; the `permissions allow` (as `permissions.allowed_tools`) and `permissions deny` (as `options.disabled_tools`) lines in a `crushrc`, where the file reads `<file> line <n>`; and the `mcp_enabled_servers` and `mcp_disabled_servers` tables of `crush.db` | file mtime, no session |
| `session relayed: channel <server> (from crush.db sessions.channel, as of updated_at)` | a session bound to an MCP channel | |
| `session relayed: channel <source> sender <sender> group <group> (from crush.db message <id>)` | the first user message a channel pushed for each source, sender and group | `sender` and `group` only when present; the parser records relay state |
| `session deleted: <parent> (parent_session_id of sub-agent session <id> names no session in crush.db; time is the sub-agent's updated_at)` | a sub-agent session whose parent is gone | with `session_id` the parent |
| `file version: <path> version=<n> bytes=<length> (from crush.db files)` | each `files` snapshot | at its `created_at` |
| `file read: <path> (from crush.db read_files, read_at)` | each `read_files` entry | at its `read_at` |

Each `permission decision:` row follows the call's `tool_result` row and
carries its `tool_name` and `tool_use_id`.

### Cursor

For a Cursor cloud agent, which runs on Cursor's servers, the `cursor`
parser writes a session with the agent's `bc-<id>` as `session_id` and
its repository (`github.com/<owner>/<repo>`) as `project_path`, holding
these rows:

| Row text | From | When |
| --- | --- | --- |
| `session origin: remote cursor cloud agent` | the agent | at the cached conversation's `updated_at` when `conversation-search.db` holds one for the agent, else at the agent's `createdAt` from the `cloudAgentRepository.agents.<account>` list in `state.vscdb` |
| `session synced: cursor cloud agent <bcId> (vendor copy; from state.vscdb cloudAgentRepository.agents)` | the same list: Cursor holds the conversation | at the agent's `createdAt` |
| `model: <model>`, with ` requested=<id>` when the requested model id differs | the agent | |
| `source host: github.com <owner>/<repo> (cloud agent)` | the agent's repository | |
| `cloud agent: <name> repo=<repoUrl> status=<status> workflowStatus=<workflowStatus> archived=<isArchived> killed=<isKilled> vmStarted=<hasStartedVm> (from state.vscdb cloudAgentRepository.agents, rowUpdatedAtMs)` | the agent's entry | |
| `cached conversation text (conversation-search.db, source=cloud-cache): <text>` | the search index, when it holds the agent's text | one `system` row, because the index runs the prompt and the reply together |
| `permission decision: <userDecision> mcp auth for cloud agent <bcId> tool_call=<toolCallId> (from state.vscdb cloudAgentRepository.mcpAuthResolution, file mtime)` | the user's answer to the agent's request to authorise an MCP server | with the tool call id as `tool_use_id` |

Such a session's `origin` is `remote` and its `synced` `yes`; every
other Cursor session's `synced` is `no`, since the editor records no
sync of a local conversation.

### Gemini CLI

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>` | each gemini message's `model` | at a session's first record that names a model and on each change, tracked per session id |
| `[<status>]` at the start of the `tool_result` row, then `permission decision: cancelled` for a `cancelled` call | a tool call whose status is `error` or `cancelled` | the decision row carries the call's `tool_name` and `tool_use_id` |
| `permission setting: trustedFolders.<path>=<value> (from <file>, file mtime)`, `<value>` the recorded trust level (`TRUST_FOLDER`, `TRUST_PARENT` or `DO_NOT_TRUST`) | each folder in `.gemini/trustedFolders.json` | `project_path` the folder, file mtime, no session |
| `permission setting: <key>=<value> (from <file>, file mtime)` | each entry of `tools.sandboxAllowedPaths`, `tools.core`, `tools.allowed`, `tools.confirmationRequired`, `tools.exclude`, `mcp.allowed`, `mcp.excluded` and `security.allowedExtensions`, and each set value of `general.defaultApprovalMode`, `tools.sandbox`, `tools.sandboxNetworkAccess`, `security.toolSandboxing`, `security.disableYoloMode`, `security.disableAlwaysAllow`, `security.enablePermanentToolApproval`, `security.autoAddToPolicyByDefault`, `security.blockGitExtensions`, `security.folderTrust.enabled` and `security.enableConseca`, in `.gemini/settings.json` in the home or a project | file mtime, no session |
| `session retention: general.sessionRetention.<key>=<value> (from <file>, file mtime)` | each of `enabled`, `maxAge`, `maxCount` and `minRetention` that is set in the same file | file mtime, no session |
| `permission setting: policy <decision> <toolName> <key>=<value> ... (from <file>, file mtime)` | each rule of a `.gemini/policies/*.toml` (and `auto-saved.toml.bak`) in the home or a project, read as a TOML 1.1 document | its other keys in byte order; file mtime, no session |
| `permission setting: trustedHooks=<name>:<command> (from <file>, file mtime)` | `.gemini/trusted_hooks.json` | `project_path` the project each entry names; file mtime, no session |
| `permission setting: acknowledgedAgents.<agent>=<hash> (from <file>, file mtime)` | `.gemini/acknowledgments/agents.json` | `project_path` the project each entry names; file mtime, no session |
| `chat checkpoint: tag <tag> authType=<authType> (from <file>, file mtime)` | a `/chat save` checkpoint | file mtime |
| `bug report history: exported (from <file>, time in the file name)` | a `/bug` history export | at the time in its name |
| `scratch directory: <project> (gemini --worktree <name>)` | a session whose project directory is `.gemini/worktrees/<name>`, the checkout `gemini --worktree` makes | at the session's first start, with `project_path` that directory |

A project's settings or policy file carries the project as
`project_path`. No `session retention:` row means the defaults: Gemini
CLI deletes a project's sessions older than 30 days each time it starts
there, so a session missing from `chats/` may have expired rather than
been deleted, and its prompts remain in `logs.json`. Gemini CLI's
`shell_history` yields one `user` row per shell-mode command. After a
checkpoint's or export's row, each saved turn gives its text as one
`user` or `assistant` row and a `thinking` (when asked for), `tool_use`
or `tool_result` row per thought, call or response part, with no
timestamp; the shell history, checkpoints and exports are secondary
sources (see [Secondary sources](#secondary-sources)). The `gemini-cli`
parser reads a `trustedFolders.json` with a byte-order mark, comments or
trailing commas, as Qwen Code does.

Injected context is a `system` row, not a `user` row
([Row order and system rows](#row-order-and-system-rows)): in Gemini CLI
it is a `user` text the CLI writes itself with one of the openings the
parser knows: the environment and hook context (`<session_context>`,
`<hook_context>`), a compression's `<state_snapshot>`, the notice of
leaving plan mode, the directory and editor context, a shell-mode
command, a steering or background update, and a subagent's user hints
and loaded memory (`Please continue.`, which a person can also type,
stays a `user` row). In a session file the tool responses the CLI
records as `user` messages give no row of their own when the call's
`toolCalls[].result` holds them or the call failed, and a `tool_result`
row otherwise; in a history copy each response is a `tool_result` row.

### Goose

| Row text | From | When |
| --- | --- | --- |
| `model: <model_name> provider=<provider_name>`, then `model: <old> -> <new> provider=<provider>`, with ` requested=<requestedModel>` when the resolved model is another id | the session's model, then a message's recorded model | after each session's start row, then before a message whose recorded model differs |
| `permission mode: <goose_mode>` | the session | after each session's start row |
| `session relayed: gateway <platform> user <user_id> display <display name> (from sessions.db session_type gateway, created_at)` | a session the gateway relayed through its Telegram bot | |
| `permission request: <toolName> \| <prompt> \| <arguments>` (an empty prompt left out) and its answer `permission decision: <permission> (toolConfirmationResponse)`, `<permission>` one of `allow_once`, `always_allow`, `deny_once`, `always_deny` and `cancel` | a tool confirmation in `sessions.db` | both with the tool call's `tool_use_id` and `tool_name` |
| `permission decision: not executable (goose.executable=false)` | a tool call the permission check refused or held, marked `goose.executable` `false` and never answered | after the call |
| `permission setting: <category>.<level>=<tool> (from <file>, file mtime)` | each tool in `permission.yaml` (`user` or `smart_approve`, then `always_allow`, `ask_before` or `never_allow`) | file mtime, no session |
| `permission setting: roaming_trust.<allowed\|revoked_keys>=<key> (from <file>, file mtime)` | each peer key in `roaming_trust.json` | file mtime, no session |
| `scheduled task: <id> <cron> paused=<true\|false> running=<true\|false> source=<recipe file> last_run=<time> current_session=<session id> recipe_base_dir=<dir> (from <file>, file mtime)`, with ` parameters=<compact JSON>` before `(from` when the job has parameters | each job in `schedule.json` | `-` for an absent value; file mtime, no session |

### Hermes

| Row text | From | When |
| --- | --- | --- |
| `model: <id> provider=<billing_provider>`, `model: <old> -> <new> provider=<billing_provider>` | the `session_model_usage` table | at each model's first use |
| `model: <id>` | the session row | at the session's start, when the usage table holds no row for the session |
| `model: <old> -> <new> provider=<provider>`, `model: <new>` when neither model is known, or `model_switch: <text>` when the stored message does not parse | a switch made in the Hermes TUI or desktop app, stored as a message with `display_kind` `model_switch` | at the switch time, `<old>` being the previous switch's model, else the last model the `session_model_usage` table first saw before it; such a switch can therefore appear twice, once from the stored message and once from the usage table at the model's first use |
| `session relayed: <source> chat <chat_id> type <chat_type> thread <thread_id> user <user_id> name <user_name> display <display_name> (from state.db sessions, started_at)` | a session carried through a messaging platform | at the session's `started_at` after its model rows; its `relayed` is `yes`, and every other Hermes session's `no` |
| `permission setting: yolo_mode=<true\|false> (from state.db sessions.model_config, started_at)` | the session's `/yolo` bypass (every approval off), when recorded | at `started_at` after its model rows |
| `scratch directory: <cwd> (git worktree the agent created in <repo>, branch <git_branch>)` | a session whose working directory is `<repo>/.worktrees/<name>` and whose branch starts `hermes/` or `hermes-subagent/`, a worktree Hermes made | at `started_at` after its model rows |
| ` \| archived=1` and ` \| imported from <tool> <path> session <id>` at the end of the session-start row | an archived session, and a session Hermes copied from Claude Code or Codex CLI | |
| `permission decision: approved (<approval note>)`, `permission decision: blocked <error>` (with ` user_summary=<summary>` when a person was asked) or `permission decision: pending pattern=<pattern_key> smart_denied=<true\|false>` | a `terminal` tool result that records the approval outcome | after it, with the call's `tool_use_id` |
| `permission setting: command_allowlist=<pattern> (from config.yaml, file mtime)` | each pattern an "always" answer allowed | file mtime |
| `permission setting: pairing.<platform>.<user id> user_name=<name> (from pairing/<platform>-approved.json, approved_at)` (or `platforms/pairing/...`) | each messaging user the gateway's owner approved | at the approval time |
| `session deleted: <id> (from state.db state_meta gateway.retired_session.v1, retired_at)`, with ` sweep` after the id when the idle sweep rather than a delete removed the session | the deletion record Hermes keeps after the rows are gone | at the deletion time, with the deleted session's id |
| `debug report uploaded: <url> (from pastes/pending.json, expire_at minus 6 hours)` | each paste.rs link that `hermes debug share` uploaded and that is still due for deletion | at the upload time, no session: the uploaded logs hold recent messages but name no session |
| `relay peer: <source> <session_key> generation <n> (from state.db conversation_generations)` | a messaging chat that ever had a conversation | no time or session |
| `bot mode room <name> (<room_id>) seq <seq> <kind> actor <actor kind>:<actor id> (<display_name>): <text>` | one event of a desktop Bot Mode group chat | at its time |
| `remote backend: <kind> <label> <url or user@host:port> (from connections.json, file mtime)`, with ` org=`, ` name=` and ` profile=` when recorded | a remote, SSH or Hermes Cloud backend the desktop app was connected to | no session |

In the secondary sources, a prompt history entry that starts with `/` is
`slash command: <entry>`, each cron run file starts with
`cron run: job <job id> (from cron/output, file name time, host-local)`
and a run document with no prompt section is one row
`cron run output: <document>`, each `response_store.db` response is
`api server response <id> status=<status> model=<model> conversation=<name> (from response_store.db responses, created_at)`,
and each trajectory line is
`trajectory: model=<model> completed=<true|false> (from <file>, timestamp host-local)`
before its turns, whose system prompt is
`trajectory system prompt: <text>`. `-` stands for an absent value.

### Kiro

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>`, ending ` source=model_info` or ` source=model` when the entry had none and the conversation-level field stood in | a history entry's `request_metadata.model_id` | before the rows of the entry that names it; the entries recovered from a checkpoint snapshot or the tangent-mode main history track their own model sequence |
| `permission decision: denied by=n` | a `cancelled` `tool_result` of an Amazon Q Developer CLI conversation, the user having answered the approval prompt with a bare `n` | |
| `permission decision: denied by=deny-rule tool=<name>` | the same, a deny rule of the agent configuration having rejected the call | a deny-rule rejection stored as a plain prompt gives the same row with the tool name and no id |
| `permission decision: cancelled by=interrupt` | the same, for an interrupt during tool execution | |
| `permission decision: denied by=user-text` | the same, the user having typed something else instead of approving | |
| `permission decision: cancelled` | the same, when the message has no prompt | |
| `permission setting: allowedTools=<entry> (from <file>, file mtime)` and `permission setting: toolsSettings.<tool>.<key>=<value> (from <file>, file mtime)` | each entry and tool setting of an agent configuration, `.aws/amazonq/cli-agents/*.json` or a project's `.amazonq/cli-agents/*.json` (with `project_path` the project) | no session |
| `checkpoint snapshot: tag=<tag>[ tool=<tool_name>] recovered=<n> entries[: <description>]` | the turns recovered from a conversation's checkpoint snapshots | before them, after the conversation's own rows, at the checkpoint's time |
| `tangent mode: main conversation held aside, recovered=<n> entries` | the turns recovered from the main history held aside in tangent mode | before them, after the conversation's own rows |
| `delegate task launched: agent=<agent> pid=<pid>[ trust_all_tools=true]: <task>` | a project's `.amazonq/.subagents/<agent>.json` | at the launch, `trust_all_tools=true` marking the default agent, which the delegate tool runs with `--trust-all-tools`; `project_path` the task's working directory, no session |
| `delegate task <status>: agent=<agent> exit_code=<code>`, followed by `summary:` and `output:` lines | the same file, once the task ended | at its completion; `project_path` the task's working directory, no session |

Each `permission decision:` row follows its `cancelled` result and carries
its `tool_use_id` and `tool_name`. The snapshots and the held-aside
history are read only for the turns the
conversation's history no longer holds, matched on the user message and
its time and the assistant message; their rows are marked `recovered`
`yes` ([Secondary sources](#secondary-sources)).

### Letta

| Row text | From | When |
| --- | --- | --- |
| `model: <id> provider=<provider>`, then `model: <old> -> <new> provider=<provider>` | the local backend's `messages.jsonl`, read with the pi session reader ([pi](#pi)), and each `.letta/sessions.jsonl` line | from `messages.jsonl` as for pi; from `.letta/sessions.jsonl`, after the first line of each CLI session, and a change row when a later line of the session names another model |
| `session synced: server conversation <conversation id> agent <agent id> server <server> (from .letta/transcripts path, first captured_at)` | each transcript whose agent id does not start `agent-local-` | before its first row, at that line's time; `<server>` the agent's `baseUrl` in `.letta/settings.json`, `api.letta.com` when it has none and `-` when the file has no entry for the agent |
| `session synced: last session on <server> agent <agentId> conversation <conversationId> (from <file>, file mtime)` | each `sessionsByServer` entry of `.letta/settings.json` and of a project's `.letta/settings.local.json` that is not the local backend's | file mtime, with the conversation as `session_id` |
| `letta session end: agent=<agent id> exit_reason=<reason> messages=<n> tool_calls=<n> wall_ms=<ms>` | each `.letta/sessions.jsonl` line, which Letta writes when a session ends with `/exit` or `/logout` | at the time of exit |
| `permission setting: permissions.<key>=<value> (from <file>, file mtime)` | each entry of the `permissions` object (`mode`, `allow`, `deny`, `ask`, `alwaysAsk`, `additionalDirectories`) of `.letta/settings.json`, `.config/letta/settings.json` and a project's `.letta/settings.json` and `.letta/settings.local.json` | file mtime, no session |
| `session relayed: <channel> chat <chatId> type <chatType> thread <threadId> account <accountId> agent <agentId> enabled=<enabled> outbound=<outboundEnabled> detached=<detached> updated=<updatedAt> (from .letta/channels/<channel>/routing.json, createdAt)` | each route | at `createdAt`, with the conversation as `session_id` |
| `scheduled task: <id> name=<name> status=<status> cron=<cron> timezone=<timezone> recurring=<true\|false> scheduled_for=<time> agent=<agent id> conversation=<conversation id> fire_count=<n> last_fired=<time> last_run=<time> outcome=<outcome> reason=<reason> error=<error> cancel_reason=<reason> (from .letta/crons.json, created_at) description: <description> prompt: <prompt>` | each task of `.letta/crons.json` | at its creation time |
| `scheduled task run: <task id> action=<action> status=<status> outcome=<outcome> reason=<reason> agent=<agent id> conversation=<conversation id> run=<run id> scheduled_for=<time> fired=<time> missed=<n> summary=<summary> error=<error> (from .letta/runs/<task id>.jsonl, ts)` | each run log line | at its time |
| `interrupted turn: agent <agent id> conversation <conversation id> run <run id> tool_calls=<ids> unstarted=<ids> results=<n> working_directory=<dir> acting_user=<id> (from <file>, file mtime)`, followed by `permission decision: <approve\|deny> reason=<reason> (from <file>, interrupted turn, file mtime)` per recorded decision and a `tool_result` row per recorded tool result, each with the call's id as `tool_use_id` | `.letta/listener-state/<hash>/<agent>_<conversation>.json`, a turn the remote listener did not finish | file mtime, with the conversation as `session_id` and the working directory as `project_path` |

A record without a time of its own takes the file's modification time
and its text ends `file mtime)`; `-` stands for an absent value.

### little-coder

The `little-coder` parser reads the v0.0.x releases' `~/.little-coder`;
the little-coder sessions in pi's directory are pi sessions and stay
agent `pi` ([pi](#pi)).

| Row text | From | When |
| --- | --- | --- |
| `session saved: little-coder v0.0.x session <id> turn_count=<n> input_tokens=<n> output_tokens=<n> (saved_at <saved_at>, host local time)` | each saved session | first; every row of the session carries `saved_at`, host local time written as if it were UTC, and an empty `project_path` |
| `permission decision: denied (Denied: user rejected this operation)` | a refused call | after it |
| `little-coder v0.0.x checkpoint <id>: turn_count=<n> prompt=<prompt> files=<path> (backup <name>\|did not exist); ... (created_at host local time)` | each checkpoint snapshot | |
| `session synced: gist <id>`, `session relayed: telegram chat <id>` and `permission setting: permission_mode=<mode>`, each ending `(from .little-coder/config.json, file mtime)` | `.little-coder/config.json` | file mtime, no session |

The `session synced:` and `session relayed:` rows name no session, so
every little-coder session reads `no` in both `sessions.jsonl` fields.
little-coder's prompt history rows carry agent `little-coder`, while its
transcripts are pi sessions under agent `pi`; deduplication pairs rows
of one agent only, so it cannot pair them, and both stay.

### Muse Code

| Row text | From | When |
| --- | --- | --- |
| `permission mode: approval=<approval> reviewer=<reviewer> profile=<profile id>`, followed by ` cause=<cause>` and ` format=<format>`; `permission mode: security_mode=<value>`; and `permission mode: <old> -> <new>` on a change of either | a session log's permission frame | |
| `model: <id> provider=<provider>`, then `model: <old> -> <new>` | the first model a log names, then a change or a `/model` command | |
| `permission decision: <outcome> kind=automated_review_completed risk_level=<r> user_authorization=<u> status=<s> <rationale>` | the automated reviewer's verdict | |
| `permission decision: <decision> source=<source kind> policy_result=<p> amendment=<a>` | the decision applied | |
| `permission setting: projects.<path>.decision=<decision> (from .config/muse/trust.json, file mtime)` | each trusted project | `project_path` the project, file mtime, no session |

Both decision rows stand at the record's place in the log, before the
call's `tool_result`, and carry the call's `tool_name` and `tool_use_id`,
with `-` for a missing value.

### nanobot

| Row text | From | When |
| --- | --- | --- |
| `model: <preset> (preset)` | the session's model preset, a preset of nanobot's configuration, not a model id | after the session start row; not written in a switched session |
| `model: <old> -> <new> (preset) requested=<name> resolved=<model id>` | a `/model <name>` switch | after the reply that confirms it; the session records only its last preset, so in a switched session the first switch reads `model: <new> (preset) requested=<name> resolved=<model id>` |
| `session relayed: <channel> chat <chat id> (from session key)` | a session keyed to a messaging channel (Telegram, Discord, Slack, WhatsApp, email and the other chat services it answers through) | after the session start row, at its time |
| `session relayed: <channel> chat <chat id> (from metadata.last_channel)` | a session whose last delivery route is such a channel and differs from its key | after the session start row, at its time |
| `permission mode: access_mode=<restricted\|full> project=<path> (from session metadata workspace_scope)` | the last workspace scope a WebUI chat set | after the session start row, at its time |
| `permission setting: <key>=<value> (from <path>, file mtime)` | each standing setting of `config.json` (`tools.restrictToWorkspace`, `tools.ssrfWhitelist`, `tools.webuiAllowLocalServiceAccess`, `tools.webuiAllowRemotePackageInstall`, `tools.exec.enable`, `tools.exec.sandbox`, each `tools.exec.allowPatterns`, `denyPatterns`, `sandboxRoBinds`, `sandboxRwBinds` and `allowedEnvKeys` entry, and each `channels.<name>.allowFrom` entry) | `<path>` relative to the home and the key spelled as the file spells it; file mtime |
| `permission setting: pairing.approved.<channel>=<sender id> (from <path>, file mtime)` | each approved chat sender in `pairing.json` | file mtime |
| `permission setting: pairing.pending.<channel>=<sender id> expires_at=<time> delivery_status=<status> (from <path>, created_at)` | each pending request in `pairing.json` | at its `created_at` |
| `cron run: job <job name> (<job id>) run <run id> status=<status>` | a cron run record | beside the run's prompt and reply; ` error=<error>` when the run failed |
| `trigger run: trigger <trigger name> (<trigger id>) delivery <delivery id> status=<status> attempts=<n>` | a trigger run record | beside the run's prompt and reply; ` error=<error>` when the run failed |
| `webui sidebar entry: key=<key> title=<title> preview=<preview> model_preset=<preset> updated_at=<time> (from .webui_session_index.json version <n>)` | each chat the WebUI sidebar cache holds | absent fields left out |

### Ollama

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>` | an assistant message's `model_name` | before the assistant message that names the model |
| `permission setting: integrations.<name>.automode=<true\|false> (from .ollama/config.json, file mtime)` | each integration whose launcher configuration holds the key | file mtime, no session |
| `permission setting: autoModeEnabled=<true\|false> (set by Ollama's Claude Desktop launcher, from <file>, file mtime)` | the Claude Desktop profile `configLibrary/00000000-0000-4000-8000-000000000114.json` under a `Claude-3p` base, a file the catalog attributes to `claude-desktop` | file mtime, no session |

Ollama's `.ollama/history` is the `ollama run` REPL's readline history,
while its `db.sqlite` holds the desktop app's chats, another form of the
product, so both are parsed as primary records and neither is paired
with the other.

### OpenClaw

The `openclaw` parser writes the model rows of [pi](#pi), with the
`session_windows` `model` and `model_provider` starting the session at
its start time. Many of its rows' texts end by naming their source and
the time they carry, as the first two rows below show in full; the table
leaves that ending out of the other rows:

| Row text | From | When |
| --- | --- | --- |
| `session synced: public share <id> generation <sessionId> (from openclaw-agent.sqlite session_nodes.entry_json, publicShare.createdAt)` | a session published through the Gateway's public link | after the session's start row, at the time access was turned on |
| `backup uploaded: <kind> to <location or archive path> key <object key or commit> namespace <namespace> (from state/openclaw.sqlite backup_runs, created_at)` | each successful `openclaw backup` run that uploaded the state directory to a storage location or committed it to a Git backup repository whose push did not fail | no session |
| `model: <modelOverride> provider=<providerOverride> source=<modelOverrideSource>`, with ` fallback_from=<provider>/<model>` when a fallback replaced the user's choice | the session's `session_nodes.entry_json` | after the start row of the session's current generation, at `updated_at`; the entry keeps no previous model |
| `permission setting: <key>=<value>`, one per `elevatedLevel`, `execHost`, `execNode`, `execCwd`, `toolOverrides` and `sendPolicy` | the same entry | after the same start row, at `updated_at` |
| `session archived: <archiveReason> by <type>:<id>` | the same entry | at `archivedAt` |
| `session relayed: <channel> account <account> <kind> peer <peer> thread <thread> role <role>`, else `session relayed: <channel> account <account> <chat_type>`, else `session relayed: <channel> account <account> <chatType> from <from> to <to>` | a chat-platform conversation linked to a generation, else its window, else the session's external delivery route | the Control UI (`webchat`) and the internal wake channels give none, and `sessions.jsonl` `relayed` reads `no` for a session without the row |
| `session relayed: gmail hook` | a session a Gmail hook started | |
| `session deleted: <session_id> archive <archive_name>` | each deleted archive | after its rows |
| `session forgotten from memory: <session_id> agent <agent_id> reason=<reason>` | each memory tombstone | |
| a `user` row and `pending input: <state>, not consumed by the transcript (input <input_id> run <run_id>; ...)` | a prompt in `session_pending_inputs` that no transcript entry consumed | |
| a `user` row, marked `recovered` | a prompt in `session_pending_inputs` consumed by an entry the database no longer holds | |
| a `user`, `assistant` or `system` row, marked `recovered` | a full-text index (`session_transcript_fts_content`) entry the transcript no longer holds | |
| `channel delivery: <kind> <status> channel <channel> conversation <id> platform message <id>` and `channel delivery reply: <text> (reply message <id>; ...)` | the sends to a platform conversation and the platform's replies | |
| `permission decision: <decision> status=<status> kind=<kind> resolver=<resolver_kind> reason=<terminal_reason> approval <id>` | each approval in `state/openclaw.sqlite` | at its resolution (its request while pending), with the governed call's `session_id`, `tool_name` and `tool_use_id` |
| `permission setting: <scope>.<setting>` | each default and per-agent exec policy value, allowlist entry and MCP tool grant in `state/openclaw.sqlite` | |
| `permission setting: socket.token=<token>` | the exec approvals socket's token in the same configuration | `--no-secrets` replaces the token |
| `permission setting: standing grant <id> ...` | each `allow-always` standing grant | |
| `permission setting: channel <channel> account <account> allowFrom=<sender>` | each allowed channel sender | |
| `channel ingress: <channel> account <account> status <status>: <payload>` | each inbound channel message | the payload whole, no session |
| `source host: github account <login> id <id> identity <source>; publication <status> repository <repo> branch <branch> pull request <url>` | each push or pull request the Gateway made on GitHub | with the session's id |
| `parser: agent database is a PostgreSQL anchor (store <store_id>, schema <schema>): transcripts are on the database server` (`state database ... the Gateway state is on the database server`) | an agent or state database that is only a PostgreSQL engine anchor | one row |

The full-text index and the consumed pending inputs of an agent database
are read only for an entry whose session and entry id the database's
transcript does not hold ([Secondary sources](#secondary-sources)).

### OpenCode and Kilo Code

The `kilo-code` parser reads Kilo Code's OpenCode stores with the
`opencode` parser's reader, so both write:

| Row text | From | When |
| --- | --- | --- |
| `model: <modelID> provider=<providerID>`, then `model: <old> -> <new> provider=<providerID>` | a message's model, or a V2 `model-switched` record | before the first message of a session that names a model and before each later message or record whose model differs, with its timestamp and `source_line`; the `model` column of the row is the new `<providerID>/<modelID>` |
| `permission mode: agent=<name>`, then `permission mode: agent=<old> -> agent=<new>` | the message's `agent`, or a V2 `agent-switched` record: an OpenCode or Kilo Code agent (`build`, `plan`, a custom one) is a mode with its own permission ruleset | before the message's other rows, with its timestamp and `source_line` |
| `fork=<id>` at the end of the session-start row | a forked session of an OpenCode 2.0 database, whose session-start rows come from `session_v2` | |
| a `tool_use` row (tool `shell`) and a `tool_result` row starting `[timeout]`, `[killed]` or `[exit <code>]` when the command did not exit 0 | a 2.0 `session_message` `shell` record | |
| `location switched: <old directory> -> <new directory>`, with ` workspace=<id>` and ` subpath=<path>` when recorded | a 2.0 `session_message` record | the session's `project_path` stays its `directory` |
| `skill <name>: <text>`, `idle: <outcome>` with the error after it when there is one, and `compaction <reason> <status> <summary>` | 2.0 `session_message` records | |
| `(only in the 1.x session table)` at the end of the session-start row | a session that a 2.0 database holds only in the 1.x `session` table | its rows come from the 1.x `message` and `part` tables |
| `session synced: share <id> url <url> (from <database> session_share, time_created)` | each session published to the share service | after the database's session-start rows, at the share's creation time |
| `session synced: share url <url> (from <database> event session.updated.1, info.time.updated)` and `session unshared (from <database> event session.updated.1, info.time.updated)` | a session with no `session_share` row whose `session.updated.1` events record a share URL (one shared and then unshared) | at the first event that names it, and the unshare at the first later event without it |
| `permission decision: rejected`, `permission decision: rejected with feedback`, `permission decision: denied by rule` or `permission decision: rejected (permission.rejected)` | a tool call the user or a deny rule refused | after its `tool_result` row, with the call's `tool_name`, `tool_use_id` and result time; an approval leaves no record |
| `session archived (from <database> <table>, time_archived)` | an archived session | after the session-start and sync rows, at the time it was archived |
| `permission setting: session <permission> <pattern>=<effect> (from <database> <table>.permission, time_updated)` | each rule of a session's rule list | after the session-start and sync rows |
| `scratch directory: <directory> (git worktree of <project> strategy=<strategy>) (from <database> worktree, time_created)` (or `project_directory`) | each worktree the agent made, from the `worktree` or `project_directory` table | with that directory as `project_path` and no session |
| `permission setting: <action> <resource>=allow (from <database> permission, time_created)` | each saved "always" grant | with the project as `project_path` |
| `user` rows, or `tool_use` rows with tool `shell` for a shell command | the terminal UI's `prompt-history.jsonl`, a secondary source | no time |
| `prompt stashed (unsent): <text> (from <file>, timestamp)` | each prompt set aside in `prompt-stash.jsonl` | |
| `session pinned: <id> (from <file> pinned, file mtime)` | each session pinned in the terminal UI's `session.json`; a pin outlives the session it names | file mtime |

`<database>` is the database's file name (`opencode.db`, `kilo.db`). A
2.0 database's 1.x `message` and `part` tables
are read only for a session its `session_message` table does not hold,
matched exactly on the session id, and their event rows are marked
`recovered` `yes` ([Secondary sources](#secondary-sources)).

The `kilo-code` parser alone writes:

| Row text | From | When |
| --- | --- | --- |
| `session synced: kilo session <id> ingest <ingestPath> share <url> (from storage/session_share/<sessionID>.json, file mtime)` | each Kilo cloud session marker | file mtime, `-` for an absent value |
| `permission setting: permission.<permission>.<pattern>=<action> (from <file>, file mtime)` (or `permission.<permission>=<action>`) | each rule of the `permission` key of a global config file in `.config/kilo`, where an "always" approval writes it | file mtime |
| `permission setting: sandbox.<key>=<value> (from <file>, file mtime)`, and `permission setting: sandbox.enabled=<value>` for a sandbox preference | each key of a sandbox policy file | file mtime |
| `sessions deleted by retention: deleted=<n> scanned=<n> skippedActive=<n> failed=<n> durationMs=<n> (from retention/state.json, at)` | the last automatic deletion pass | no session |
| `remote control: connection enabled connected=<v>`, `remote control: connection disabled`, `remote control: session started model=<model> directory=<directory>` and `remote control: session ended reason=<reason> durationMs=<n> startedAt=<time>`, each ending `(from log/<file>, <time basis>)` | `log/<time>.log` | the session rows with the session's id |

Remote control lets Kilo Cloud drive this host's sessions; it is not a
sync, since the transcript stays in `kilo.db`.

### OpenHands

| Row text | From | When |
| --- | --- | --- |
| `model: <id>` | the model of the first response (`token_usages[]` in `base_state.json`, joined on `llm_response_id`), else `agent.llm.model` | after each conversation's header row, at the header's time |
| `model: <old> -> <new>` | a response whose model changed | before its first event |
| `model: <old> -> <new> profile=<profile>[ class=<chosen_class>]` | the agent's own switch (`SwitchLLMObservation`, `ClassifyAndSwitchLLMObservation`) | after it |
| `model: <old> -> <new> (from base_state.json agent.llm, file mtime)` | `base_state.json` naming a model the events do not reach (a switch over the Agent Server's REST endpoints) | at the file's modification time |
| `permission decision: rejected rejection_source=<source> <reason>` | a rejected call | after its `tool_result`, with the call's `tool_name` and `tool_use_id` |
| ` security_risk=<value>` at the end of an action's `tool_use` text | an event that has one | |
| `permission decision: analyzed risk=<risk> analyzer=<analyzer> policy=<policy>[ details=<JSON>]` | each entry of a security analyzer's verdict | with the analysed action's `tool_name` and `tool_use_id` (` action_id=<id>` when the action is not on disk) |
| `permission setting: confirmation_policy=<kind>[ threshold=<threshold>][ confirm_unknown=<true\|false>] (from base_state.json, file mtime)`, `permission setting: security_analyzer=<kind> (from base_state.json, file mtime)` (`none` when no analyzer is set) and `permission setting: blocked_actions.<action id>=<reason> (from base_state.json, file mtime)` per hook-blocked action | `base_state.json` | at its modification time |
| `scratch directory: <working_dir> (conversation worktree under the Agent Server's default conversation_worktree_root /tmp/conversation-worktrees)` | a conversation whose working directory is under the Agent Server's default worktree root | after its model row |

### PearAI

In PearAI's chat sessions, the `pearai` parser writes `model: <id>` and
`model: <old> -> <new>` from each item's
`promptLogs[].completionOptions.model`, with the new model in the `model`
column; these rows inherit the session's time like every other row of a
PearAI session. Its agent pane, which is
based on Roo Code and writes Roo Code 3.15.3's result texts, and the
chat's other files give these rows:

| Row text | From | When |
| --- | --- | --- |
| `permission decision: denied` | an agent task's tool result in `api_conversation_history.json` that starts `The user denied this operation.` | with the call's `tool_name` and `tool_use_id`, at the API message's time |
| `permission decision: denied with feedback` | one that starts `The user denied this operation and provided the following feedback:` | the same |
| `permission decision: approved with feedback` | one that starts `The user approved this operation and provided the following context:` | the same |
| `task: <task> \| tokensIn=<n> tokensOut=<n> totalCost=<n> number=<n>`, ending ` \| creator mode: newProjectType=<type> newProjectPath=<path>` for a task PearAI Creator started | each `taskHistory` entry of the `pearai.pearai-roo-cline` row of the editor's `state.vscdb` | at the entry's `ts`, with the task id as `session_id` |
| `permission setting: <key>=<value> (from state.vscdb pearai.pearai-roo-cline, file mtime)` | each standing auto-approval key of the same row (`autoApprovalEnabled`, `alwaysAllowReadOnly`, `alwaysAllowExecute`, `allowedCommands` and the other `alwaysAllow` keys) | file mtime |
| `model: <id>`, then `model: <old> -> <new>` | each request's `Settings:` block in the `PearAI` output channel log | tracked over the file |
| `model request: <prompt>` and its reply `model completion: <reply>` | a request in the same log whose prompt is not in the `<user>` and `<assistant>` block form (an autocomplete request) | |
| `user feedback: <true\|false> (from dev_data/chat.jsonl)` | each rated reply in `dev_data/chat.jsonl` | after it, with the line's `sessionId`; no time |
| `tokens generated: model=<model> provider=<provider> promptTokens=<n> generatedTokens=<n>` | each request in `dev_data/tokens_generated.jsonl` | no time |

Beside a `ui_messages.json` the API history yields the decision rows
only, with the `tool_use_id` of the last tool ask of `ui_messages.json`
before the message. An approval with no note leaves no mark. Neither
`dev_data` file records a time, so their rows have an empty
`timestamp_utc`.

### pi

The pi session reader (the `pi` parser, and the `letta` parser for
Letta's local-backend `messages.jsonl`) and the `openclaw` parser write
`model: <id> provider=<provider>` at the first entry of a session
that names a model and `model: <old> -> <new> provider=<provider>` on
each change, with ` requested=<model>` when an assistant message's
`responseModel` (the model the provider reported) differs from its
`model` (the one asked for); a `model_change` entry is one of those
entries, and one that names the model already in force, being the user's
own switch, still gets the plain `model: <id> provider=<provider>` row.
The little-coder sessions in pi's directory are read by the `pi` parser
and stay agent `pi`.

| Row text | From | When |
| --- | --- | --- |
| `permission setting: <path>=<true\|false> (from .pi/agent/trust.json, file mtime)` | each project in `.pi/agent/trust.json`, the project trust decisions pi and little-coder share | `project_path` the project, file mtime, no session |
| `permission setting: defaultProjectTrust=<ask\|always\|never> (from .pi/agent/settings.json, file mtime)` | `.pi/agent/settings.json`, when it sets that key | file mtime, no session |
| `session synced: bug report <id> uploaded to radius.pi.dev transcript=<true\|false> summary=<true\|false> (from session entry pi.bug-report, entry timestamp)` | a `/bug` report recorded in a session and uploaded | at the entry's time |
| `bug report exported: <id> path=<path> (from session entry pi.bug-report, entry timestamp)` | a `/bug` report written to a zip | at the entry's time |
| `permission decision: denied (<reason>)` | a call little-coder's permission gate refused (an error result reading `edit cancelled by user`, `command cancelled by user` or starting `shell whitelist:`) | after the `tool_result` row, with the call's `tool_name` and `tool_use_id` |
| `crash: <kind> <message> version=<version> sessionFile=<file> (from .pi/agent/crashes.json, record timestamp)`, the stack on the lines after it | each `.pi/agent/crashes.json` record | at the record's time, with the record's `cwd` as `project_path`, the id in its session file name as `session_id` and `-` for an absent value |
| `debug snapshot: /debug wrote <N> message(s) of the open session, which the log does not name (from .pi/agent/pi-debug.log, Debug output at line)` | `.pi/agent/pi-debug.log` | at the time the log was written, before the log's messages, which have no `session_id` or `project_path` |

### Qwen Code

| Row text | From | When |
| --- | --- | --- |
| `model: <id> auth=<authType>`, from the `session_model` record; `model: <id>` and `model: <old> -> <new>` from each assistant record's `model` | the session's records | at a session's first record that names a model and on each change, tracked per session id |
| `model: <id> auth=<authType>` or `model: <old> -> <new> auth=<authType>` (the `auth=` part left out when not recorded) | a record's `executionContext` (on user prompts), feeding the same model tracking | before the record's own rows |
| `permission mode: <mode>`, then `permission mode: <old> -> <new>` | a record's `executionContext`, an approval-mode tracking per session | before the record's own rows |
| `permission mode: <mode>` or `permission mode: <old> -> <mode>`, followed by ` prePlanMode=<mode>` and ` planExecutionMode=<mode>` when recorded | a `session_approval_mode` record | |
| `model: <from> -> <to> reason=<reason>` | a `logs.json` `model_switch` entry | |
| `[<status>]` at the start of the `tool_result` row, then `permission decision: <status>` | a tool result whose status is `cancelled` or `awaiting_approval` | the decision row carries the call's `tool_name` and `tool_use_id` |
| `ui_telemetry: <JSON>`, followed by `permission decision: <decision> (tool_call ui_telemetry)`, `<decision>` one of `accept`, `reject`, `modify` or `auto_accept` (an "allow always" answer) | a `ui_telemetry` record of a tool call the user was asked about | with the call's `tool_name` and `tool_use_id` |
| `<subtype> (provenance=<provenance> agent=<agentName> agentId=<agentId>): <text>`, the parts the record lacks left out | a `user` record the user did not type: a `cron` or `notification` record (`cron (provenance=system): ...`), an `agent_message` or `agent_mention` another workspace agent wrote (`provenance=external_agent`), and a record of `goal_runtime` provenance | the user's own `agent_mention` stays a `user` row |
| `permission setting: trustedFolders.<path>=<value> (from <file>, file mtime)`, as for [Gemini CLI](#gemini-cli) | each folder in `.qwen/trustedFolders.json` | `project_path` the folder, file mtime, no session |
| `permission setting: permissions.<list>=<rule> (from .qwen/settings.json, file mtime)` | each entry of `permissions.allow`, `permissions.ask` and `permissions.deny` in `.qwen/settings.json`, in the home or a project | file mtime, no session; `project_path` the project for a project's file |
| `permission setting: tools.approvalMode=<mode> (from .qwen/settings.json, file mtime)` | `tools.approvalMode` in the same files | file mtime, no session; `project_path` the project for a project's file |
| `session relayed: channel <channelName> chat <chatId> sender <senderId> thread <threadId> (from channels/sessions.json, startedAt)` | each entry of `.qwen/channels/sessions.json` or `.qwen/channels/daemon/<hash>/routes.json` | at `startedAt`, or at the file's modification time with the text ending `file mtime)`; `-` for an absent value, the entry's `sessionId` as `session_id` and its `cwd` as `project_path`; the daemon form names its `routes.json` |
| `session usage: project <project> duration <ms>ms models <id>,... tools <tool>=<count>,... (from usage_record.jsonl, startTime)` | each line of `.qwen/usage_record.jsonl` | at its `startTime`, with the record's `sessionId` and `project`, `-` for an absent part; the line is written when a session ends, at `/clear` and before a session is deleted, so it can be all that is left of one |
| `scratch directory: <worktreePath> (enter_worktree <name>)` | a session whose `<sessionId>.worktree.json` sidecar names a `worktreePath`, a worktree the `enter_worktree` tool made | at the session's first record, `<name>` the path's last part, with `project_path` that directory |

The `qwen-code` parser reads a `trustedFolders.json` with a byte-order
mark, comments or trailing commas, as Qwen Code does.

Qwen Code's channel group history records a message when it arrives and
a `clear` line when a prompt quotes the chat's waiting messages, so a
`group message:` row is matched at that `clear` line's time, within 2
seconds, against the quoted line of the prompt, each run of whitespace
collapsed to one space; a message no later `clear` of its own chat
follows was never quoted, and one whose `clear` recorded no time cannot
be placed, so no transcript row takes either. Copies of one history file
still show such a message once, matched at its own time. A message whose
text holds a `"`, `[` or `]`, which the channel blanks in the quote, is
shown twice.

### Roo Code

| Row text | From | When |
| --- | --- | --- |
| `permission decision: approved isAnswered=true (user or auto-approval)` | a tool approval ask marked `isAnswered` in a task's `ui_messages.json` | after the ask's `tool_use` row, with its `tool_use_id` and `tool_name`: the record does not say whether the user clicked or the auto-approval settings approved it |
| `permission decision: denied` or `permission decision: approved`, with ` feedback=<text>` when the user typed a note | a `tool_result` in the API history that opens with Roo Code's denial or approval JSON | joined on the call's `tool_use_id` and `tool_name`; it follows the `tool_result` row when the API history is the task's only transcript, and is the API history's only row beside a `ui_messages.json` |
| `permission mode: <mode>` | the task's mode slug (`code`, `architect`, `ask`, `debug` or a custom mode) | after each task row from `history_item.json` or `tasks/_index.json` |
| `permission setting: <key>=<value> (from <file>, file mtime)` | one row per scalar or list entry: the auto-approval switches, command allow and deny lists and the current `mode` from the extension's global state (the `RooVeterinaryInc.roo-cline` row of an editor's `state.vscdb`, named `<file> ItemTable RooVeterinaryInc.roo-cline`) and the CLI's `.vscode-mock/global-storage/global-state.json`; `requireApproval`, `dangerouslySkipPermissions` and `mode` from `.roo/cli-settings.json`; and `mcpServers.<name>.alwaysAllow=<tool>` from `settings/mcp_settings.json` and a project's `.roo/mcp.json`, with the project as `project_path` | file mtime, no session |
| `sync setting: user-settings.settings.taskSyncEnabled=<value>` (`unset (defaults to true)` when the key is absent) and `sync setting: organization-settings.cloudSettings.<key>=<value>` for `recordTaskMessages`, `enableTaskSharing`, `allowPublicTaskSharing`, `taskShareExpirationDays`, `allowMembersViewAllTasks` and `workspaceTaskVisibility`, each ending `(from <file>, Roo Code Cloud settings cache, file mtime)` | the settings cache that decided task sync | |
| `cloud upload queued: <event> task=<task id> type=<type> retries=<retryCount> url=<url> lastError=<error> (Roo Code Cloud retry queue, from <file> roo.retryQueue, request timestamp)` | each upload that failed and was queued for retry in the workspace state | at the time it was queued, with the task as `session_id`, ` lastError=<error>` only when one is recorded and `-` for an absent value; the queued request's headers and body are never written |

`roo-code` records no model and writes no `model:` row. Releases up to
3.53.0 also signed in to Roo Code Cloud, the vendor's hosted service,
and uploaded each task message while task sync was on; no file records
which tasks were uploaded, so the parser writes no `session synced:`
row, only the settings cache rows above.

### ShellGPT

The `shellgpt` chat files record no model, permission or time. From
`.config/shell_gpt/.sgptrc` the parser reads these keys and no other, in
file order; its rows, and the function store's, carry the file's
modification time and no session:

| Row text | From |
| --- | --- |
| `model: <value> (configured default, from .config/shell_gpt/.sgptrc, file mtime)`, with the value in the `model` column | `DEFAULT_MODEL` |
| `permission setting: <key>=<value> (from .config/shell_gpt/.sgptrc, file mtime)` | `OPENAI_USE_FUNCTIONS`, `DEFAULT_EXECUTE_SHELL_CMD` and `SHELL_INTERACTION` |
| `stored credentials: OPENAI_API_KEY=<value> (from .config/shell_gpt/.sgptrc, file mtime)`, the value replaced with the placeholder under `--no-secrets` | the API key |
| `permission setting: function <file name> (from .config/shell_gpt/functions, file mtime)` | each file in the function store; the function calls in the chat files ran with no confirmation |

A line of `.sgptrc` with no `=` is
`parser: unparseable line <n> (no "=" separator): <line>`, with no time
and the line as written; under `--no-secrets` the line is replaced with
the placeholder, since it can be a key pasted alone.

### Tabby

The `tabby` parser records no model per message and writes no `model:` row.

| Row text | From | When |
| --- | --- | --- |
| `model configured: <group> <model_name or model_id> via <http\|local>[ kind=<kind>][ endpoint=<api_endpoint>][ supported_models=<a,b>] (from config.toml [model.<group>.<http\|local>], file mtime)`, `<group>` being `completion`, `chat` or `embedding` | each configured model in the server's `.tabby/config.toml` | file mtime |
| `page start \| title <title> \| author <email (name)> \| code_source <id>`, followed by the page content and its sections as `assistant` rows | each AI-written page in the database | with `session_id` `page:<id>` |
| `source host: <host> integration <display_name> kind=<kind> api_base=<api_base> (account not recorded; from integrations table, created_at)`, `<host>` being `github.com`, `gitlab.com` or the host of a self-hosted `api_base` | each GitHub or GitLab integration | at its own time |
| `source host repository: <git_url> type=<kind> name=<name> active=<yes\|no> (integration <display_name>; from provided_repositories table, updated_at)` | each repository cached from one | at its own time |
| `inline edit command history: <N> commands, newest first (from <source>, no times)`, followed by one `user` row per command, newest first | the editor plugins' inline-edit command histories: the IntelliJ plugin's `intellij-tabby-command-history.xml` and the `edit.recentlyCommand` key of the `TabbyML.vscode-tabby` row of a VS Code or fork `state.vscdb` | an empty `timestamp_utc` |

### Twinny

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>` | a conversation's `meta.model` | per conversation, before the rows of the message that names the model |
| `permission decision: waiting` and `permission decision: skipped`, each with ` approval=<command\|change>` when the step records what was asked | tool steps saved while waiting for the user's Run or Skip, or skipped | after the step's `tool_result` row, with its `tool_use_id` |
| `permission mode: agentMode=<true\|false>`, `permission setting: autoRunCommands=<true\|false>`, one `permission setting: alwaysRunCommands=<command>` per command the user chose Always run for, one `permission setting: alwaysRunMcpTools=<server/tool>` per MCP tool, and one `permission setting: twinny.teamPolicy.<dotted key>=<value>` per leaf of the team gateway policy the user accepted (a list gives one row per entry), each ending ` (from state.vscdb rjmacarthy.twinny, file mtime)` | the standing grants | at the modification time of the editor's `globalStorage/state.vscdb`, no session |
| `file changed: <status> <path> +<added> -<removed> reply=<id>`, with ` undone=true` and ` noUndo=true` when set | each file a reply changed | in the conversation, after the reply's tool steps, and again from the reply's `agent-changes/` record with the record's `root` as `project_path`, its `createdAt` as the time and no session; `reply=<id>` joins the two, which deduplication cannot pair because the conversation records neither the project nor the reply's time |
| `log <level>: <message> (from <file name>, log line time, host-local)`, its continuation lines (a Debug block's prompt or reply) on the following lines | each entry of the Twinny log channel | no session, `source_line` the entry's first line, the log's host-local time written as if it were UTC |
| `source host repository: https://github.com/<owner>/<repo> type=review (from workspaceStorage state.vscdb rjmacarthy.twinny, file mtime)` | the `rjmacarthy.twinny` row of a workspace's `workspaceStorage/<id>/state.vscdb`: the repository the pull request review tab last listed | at that file's modification time |

### VS Code

| Row text | From | When |
| --- | --- | --- |
| `model: <id>`, then `model: <old> -> <new>`; when the request records the model's options, they follow the model id as sorted `key=value` pairs (`model: <id> <key>=<value>`), and a change of options alone is a model change | the request `modelId` | before the rows of the request that names the model |
| `permission mode: <mode>`, then `permission mode: <old> -> <new>` | the request's chat mode (`ask`, `agent`, `edit`, `custom`) | |
| `permission level: <level>`, then `permission level: <old> -> <new>` | the request's permission level (`default`, `assisted`, `autoApprove`, `autopilot`) | after the mode row |
| `permission decision: confirmed=true` or `confirmed=false` (before VS Code 1.104), else `confirmed=<kind>(<number>)`, one of `Denied(0)`, `ConfirmationNotNeeded(1)`, `Setting(2)`, `LmServicePerTool(3)`, `UserAction(4)` and `Skipped(5)`, followed by that record's `source`, `id`, `scope`, `selectedButton` or `selectedButtonKind`, the tool's origin as `tool_source=<type>` and any `reason` last | a tool call's confirmation | after its `tool_result` row, with the call's `tool_use_id` |
| `permission decision: confirmation isUsed=<true\|false> buttons=<list> title=<title>`, its message on the next line | a question put to the user in the chat | |
| `permission decision: confirmation=<button label>` | the request that answering the question sent | after that request |
| `workspace=<path>` at the end of the session-start row | a chat whose workspace is a `.code-workspace` file | the `project_path` is the session's `workingDirectory`, else the workspace's folder, never that file |
| `session synced: remote session <cloudSessionId> task <cloudTaskId> (from User/globalStorage/github.copilot-chat/cloudSessions.json, file mtime)` | each chat session Copilot Chat's session sync uploaded to the user's GitHub account | with the chat session id as `session_id`, file mtime |
| `session synced: cloud agent task <taskId> application=<application> (from state.vscdb GitHub.copilot-chat github.copilot.cloudAgent.ownedTasks, recordedAt)` and, at the same time and session, `session origin: remote GitHub cloud agent (from state.vscdb GitHub.copilot-chat github.copilot.cloudAgent.ownedTasks, recordedAt)` | each cloud agent task started from the editor | with `session_id` `copilot-cloud-agent:/task/<taskId>`, at the time it was recorded; `-` for an absent value. The task ran on GitHub's servers from the start, but GitHub holds its copy as it does an uploaded session's, so its session's `synced` is `yes`, and the origin row makes its `origin` `remote` |
| `permission setting: <key>.<id>=<value> (from User/<path>/state.vscdb, file mtime)` | each entry of the keys `chat/autoconfirm`, `chat/autoconfirm-post`, `chat/servers/autoconfirm`, `chat/servers/autoconfirm-post` and `chat/autoconfirm-combination` of a profile's or a workspace's `state.vscdb`, `<value>` being `true`, the tool's label or `{"arguments":...,"label":...}` | file mtime, no session |
| `permission setting: chat.tools.global.autoApprove.optIn=<value>` and one `permission setting: chat.externalPath.workspaceAllowlist=<path>` per allowed folder, ending the same way | the same `state.vscdb` | file mtime, no session |
| `permission setting: <key>=<value>`, or one `permission setting: <key>.<entry>=<value>` per entry of an object; and `model setting: chat.defaultModel=<value>`; each ending `(from User/<path>/settings.json, file mtime)` | each auto-approve setting of a profile's `settings.json` (the keys matching `chat.tools.*autoApprov*`) and `chat.permissions.default`; `chat.defaultModel` | file mtime, no session |
| `source host: <host> account <login> extension=<id> scopes=<scopes> (from state.vscdb github-<login>-usages, lastUsed)`, or `mcp_server=<id>` from `github-<login>-mcpserver-usages` | the GitHub account VS Code signed in with: one per extension or MCP server that used the account | at its last use, no session |
| `source host repository: <owner/repo> type=cloud agent selection (from state.vscdb GitHub.copilot-chat userSelectedRepositories, timestamp)` | each repository picked for a cloud agent task in the last week | no session |
| `edit state: <Modified\|Accepted\|Rejected> <path> request=<requestId> model=<modelId> (from chatEditingSessions state.json, file mtime)`, with ` deleted=true` before the parenthesis for a file the edit deleted | each file of the chat editing session's most recent snapshot | with the chat session id and the workspace's folder, file mtime |

A workspace's settings rows carry the workspace's folder as `project_path`.

### Zed

| Row text | From | When |
| --- | --- | --- |
| `model: <model> provider=<provider>` | a thread blob, which keeps one model | once per thread, after the thread-start row |
| `permission setting: <key>=<value> (thread blob, as of updated_at)` | each grant the user gave for the rest of a thread (`profile`, each `sandbox_grants.write_paths` and `network_hosts` entry, and each `sandbox_grants` escape flag that is `true`) | unlike the settings-file rows these live in the thread blob, so their `session_id` is the thread id and their `timestamp_utc` is the thread's `updated_at`, the blob's last write rather than the time of the grant |
| `permission decision: denied` (the user denied the call) or `permission decision: auto_denied reason=<text>` (a rule denied it) | a failed tool result whose text is Zed's denial | after it, with the call's `tool_name` and `tool_use_id`; an approval leaves no record |
| `permission setting: <key>=<value> (from <file>, file mtime)` | each entry of `agent.tool_permissions` and `agent.sandbox_permissions`, each `agent_servers.<id>.default_mode` and each `session.trust_all_worktrees` of the user settings files (`settings.json`, `global_settings.json`), the key prefixed with the override block or profile it sits in (`stable.agent.tool_permissions.default`) | file mtime, no session |
| `permission setting: trusted_worktrees.<path>=true[ host=<user>@<host>] (from <file> trusted_worktrees, file mtime)` | each trusted project in `db.sqlite` | with the path as `project_path` |
| `sidebar thread: title=<title> archived=<true\|false> interacted_at=<time\|-> main_worktree=<path\|->` | each native thread in `db.sqlite` | at the sidebar row's `updated_at` |
| `unsent draft: <text>`, or ending ` (from <file> agent_draft_prompts, file mtime)` when the draft's sidebar row is gone | each draft prompt in `db.sqlite` | at the draft's `updated_at`, or file mtime for the second form |
| `unsent draft: <text> (thread blob, as of updated_at)` | a thread blob's own draft | |
| `archived worktree: <worktree> of <main repository> branch=<branch> staged=<hash> unstaged=<hash> original=<hash> ref=refs/archived-worktrees/<id> (from <file> archived_git_worktrees, file mtime)` | each archived worktree and linked thread in `db.sqlite` | |
| `sidebar terminal: <title> cwd=<directory>` | each sidebar terminal in `db.sqlite` | at its `created_at` |
| `scratch directory: <path> (sandboxed terminal temp directory of thread <id>) (thread blob, as of updated_at)` | a macOS thread's sandbox temp directory | no session |
| `scratch directory: <worktree> (Zed-created git worktree of <main repository>) (from <file> created_git_worktrees, created_at)`, with `host=<host>` after the main repository for a remote one | each linked worktree Zed made | at its creation time, no session |

### Rows of a repeated id, by agent

Which rows go with the stored row chosen for a repeated id
([Rows of a repeated id](#rows-of-a-repeated-id)), and, where an item
gives it, the order in which its stored rows are read: without a filter,
the rows go with the first of them.

- **Agent Zero**, whose log items share an id in ordinary use, each
  naming the history message of its turn: the message's text (the user's
  prompt, the reply or the tool result) is shown in one item of the id
  that would show it, and `--match` finds each such item by that text as
  well as by its own; the other items show only their own `content`, and
  an `agent` item with no headline or `content` of its own gives a row
  only when it shows the reply. A message file that the tool messages of
  several ids name is one text for the tool items of all of them, shown
  in one of those items the same way; the first item of each other id
  shows its message's tool result instead, and `--match` finds that item
  by the file's text or that result, not by its own `content`, which no
  output shows. A history message repeating the id of an earlier one,
  which only damage or an edit writes, gives its own rows at the time of
  the item the id's rows go with, its `model:` row naming its own model
  alone. When no log item names the id, every message of it gives its
  rows with no time, as a trimmed log's history does. A `parser:` row
  counts such messages.
- **Cline and Roo Code**, whose task files one reader reads, a task
  index entry repeating a task id (Cline's `state/taskHistory.json`, Roo
  Code's `tasks/_index.json` for a task with no `history_item.json`;
  each agent writes one entry per id, so only damage or an edit repeats
  one): the rows of the task's files and, for Cline, its upload queue
  rows, with the entry's `project_path`, and its time and `model` where
  the task's start and model come from the entry. Each entry gives its
  own `task:` row (and Roo Code's `permission mode:` row) with its own
  attributes; the entries are read in file order.
- **Codex CLI and Open Interpreter**, whose stores one reader reads, a
  `state_5.sqlite` `threads` row repeating a thread id: the thread's
  `guardian_review_feedback` rows and its rows in the log databases and
  `thread_history_1.sqlite` beside it, with the stored row's
  `project_path` and `git_branch`. Each stored row gives its own
  `thread record:`, `git remote:` and first-prompt rows. Whether a
  `thread_history_1.sqlite` user message of the thread reads as its
  `subagent task:` is decided by the first stored row. The stored rows
  are read in `created_at` order.
- **Continue and PearAI's chat**, whose `sessions/sessions.json` index
  one reader reads, an entry repeating a `sessionId` (the extension
  updates a session's entry in place, so only damage or an edit repeats
  one): the session file's rows, with the entry's time and, where the
  file names no workspace, its `project_path`, and its `dev_data` rows,
  with that `project_path`; the session's start row shows the entry's
  title. Each entry gives a `parser:` row at its `dateCreated` with its
  own `project_path`; the entries are read in file order.
- **Copilot CLI**, a `session-store.db` `sessions` row repeating a
  session id: the session's turns, changed files, references,
  checkpoints and tool events in that database, with the stored row's
  `project_path` and `git_branch`. Each stored row gives its own
  `session name:` row, when it has a `summary`, and a `parser:` row at
  its `created_at`, with its own `project_path` and `git_branch`; the
  stored rows are read in `created_at` order.
- **Copilot Desktop**, a `projects` or `workspaces` row repeating an
  id, or a `workspace_session_aliases` row repeating a session id: the
  rows whose `project_path` is joined through it (a project's worktree,
  workspace and session rows, a workspace's or an alias's session rows),
  with the stored row's `project_path`. Each stored row gives a
  `parser:` row, and a project or workspace row its own row, with its
  own `project_path`; the stored rows are read by `created_at`. A
  session row follows the first of its alias, workspace and project
  whose key repeats; the others give their first stored row's path.
- **Cursor**, a `state.vscdb` `cursorDiskKV` row repeating a
  `composerData:<composerId>` key, or a `composerHeaders` row repeating
  a `composerId`: the conversation's bubbles, unsent draft, blobs and
  problems, and its rows in the transcripts, `conversation-search.db`
  and `ai-code-tracking.db` of the home, with the stored row's
  `project_path` and `git_branch`, and its time for the draft. Each
  stored row gives its own `session name:`, origin, archive or deletion
  rows and a `parser:` row, with its own `project_path` and
  `git_branch`; the stored rows are read in rowid order. A
  `cursorDiskKV` row repeating a `bubbleId:` key lends nothing: each
  stored row gives its own rows and a `parser:` row, reading the model
  in force before them, and when one names another model the rows after
  them carry none until a later bubble names one. A row repeating a
  `composerDraft:` key lends nothing either: each stored draft gives its
  own row and a `parser:` row, at the conversation's time. An
  `ItemTable` row repeating the settings blob's, the repository list's
  or the MCP authorisations' key gives its own rows and a `parser:` row;
  one repeating the sandbox switch's key gives a `parser:` row, and the
  run-mode `permission setting:` rows, which name the switch, are shown
  once, with the first stored switch `--match` keeps, the first when it
  keeps none. A row repeating a `github-<login>-usages` or
  `remoteAgentHost.displayName.` key gives a `parser:` row at the
  account's or host's row's time, and that row, which takes the scopes
  and last use or the display name, is shown once, with the first stored
  row `--since`, `--until` and `--match` keep, the first when they keep
  none; a row repeating the account's or the enrolment's own key gives a
  `parser:` row, the row being shown once, with its first stored row
  that is a list or true. An `mcpOAuth.global.` field stored in more
  than one row gives a `parser:` row per stored row: each stored
  `mcp_server_url` gives its own `mcp server:` row, and those rows take
  the time of the first stored `mcp_oauth_updated_at_ms` the filters
  keep, the first when they keep none; a stored time that is not a
  number is not taken. A `conversation-search.db`
  `conversation_fts_content` row repeating an `id` lends nothing: each
  stored body gives its own cached text row, with no session or time,
  and each conversation naming the id gives a `parser:` row in place of
  its cached text. An `allowlistOptions` entry repeating an `id` lends
  nothing either: the `allowlisted=` list names the id by each distinct
  name of its entries, joined with `|`; an id the applied list repeats
  is written as the id after its first time. A
  `cloudAgentRepository.agents.` entry repeating a `bcId`: the agent's
  MCP `permission decision:` rows and its rows in
  `conversation-search.db` and `ai-code-tracking.db`, with the entry's
  repository as `project_path`, and its `model` but for a tracking row,
  which names its own. Each entry gives its own rows and a `parser:`
  row.
- **Goose**, a `sessions` row repeating a session id: the session's
  messages and their problem rows, with the stored row's `project_path`,
  and its `model` for a message that names none. Each stored row gives
  its own start, model, permission mode and relay rows and a `parser:`
  row, with its own `project_path` and `model`; the stored rows are read
  by `created_at`. The session's first message that names a model gives
  `model: <model>`, not a change from a stored row's model.
- **Hermes**, a `sessions` row repeating a session id: the usage
  `model:` rows, messages and deletion fences of the session, with the
  stored row's `project_path`, `git_branch` and `model`, and its time
  for a usage row with no `first_seen`. A stored row with no
  `started_at` is read first, so when `--keep-undated` keeps it beside a
  window, the session's rows go with it.
- **Kilo Code**, a pre-fork task's `tasks/_index.json` entry repeating
  its task id, for a task with no `history_item.json`, read as Roo
  Code's: the task's rows, with the entry's `project_path`, its `model`,
  and its time for a record with no `ts`. Each entry gives its own
  `task:` and `permission mode:` rows with its own attributes; the
  entries are read in file order.
- **nanobot**, a `sessions` row repeating a key: the messages of the
  key, with the stored row's preset `model` until a `/model` switch, and
  its time until a message carries one.
- **Ollama**, a `messages` row repeating a message id: the id's tool
  calls, with the chat, time and `model` of one assistant message of the
  id, and its attachments, in the text of one user message of it. An
  assistant message of the id with no content or thinking gives a
  `model:` row for its model only when the calls are shown with it, and
  the chat's next `model:` row then reads from that model. When the id
  has two or more such messages and the calls go with one before the
  last, the next `model:` row reads from the model shown before them,
  not from the one shown with the calls.
- **OpenClaw**, an agent database `session_windows` row repeating a
  session id: the rows of the session's transcripts whose model is the
  window's (each `session start:` row, and an assistant message's rows
  until an entry names a model), with the stored row's `model`; the
  stored rows are read in table order. Each stored row gives a `parser:`
  row of its own at its `started_at`, naming its key, its columns and
  its model, and its own `session relayed:` rows. A row's text cannot
  follow the stored row the rows go with, so the session's
  `session start:` rows name no window's key or columns and the session
  has no `model:` row of a window; the first message that names a model
  gives `model: <model>`. A `session_nodes` row repeating a session key:
  the key's `channel delivery:` and `channel delivery reply:` rows, with
  the stored row's generation as `session_id` and that generation's
  `project_path`. Each stored row gives a `parser:` row of its own at
  its `updated_at` and its own entry rows (permission settings, model
  override, relay, public share, archive marker), with its own
  generation; the stored rows are read in table order.
- **OpenCode and Kilo Code**, whose databases one reader reads, a
  `message` or `session_message` row repeating a message id that has
  parts: the rows of the id's parts, with the stored row's `session_id`,
  `project_path` and `model`, and its time for a part with none of its
  own. Each stored row of the id gives a `parser:` row of its own at its
  time, and a `session_message` row's own content is shown only when the
  parts are shown with another row of the id. A `session_v2` or
  `session` row repeating a session id in its own table (an id both
  tables hold is the migration's copy, read from `session_v2` alone):
  the session's messages, shares and problems, with the stored row's
  `project_path`. Each stored row gives its own `session start:` row, a
  `parser:` row, and its archive and permission rows, with its own
  `project_path`. The rows of a message id that is repeated too keep the
  first stored row's `project_path`, and the rows of a 1.x message with
  its own `path.cwd` keep that path when the first stored row names no
  project, and otherwise take the chosen row's `project_path` even when
  it names none. A `project` row repeating a project id: the rows of its
  sessions that name no directory of their own and its saved grants,
  with the stored row's `worktree` as `project_path`. Each stored row
  gives a `parser:` row with its own `worktree`; a worktree's row names
  the project by id. The rows of a session or message id that is
  repeated too keep the project's first stored row's `worktree`. The
  first stored row of a project or session id is its oldest by
  `time_created`, ties by id and then in the order the table holds them;
  that of a message id is its first in the first session, by session id,
  that holds it, and within a session the earliest (by `time_created`
  for a 1.x `message`, by `seq` for a `session_message`).
- **PearAI**, an agent task's `taskHistory` entry in the editor's
  `state.vscdb` repeating its task id, read as Cline's and Roo Code's
  index is: the rows of the task's files, with the entry's
  `project_path`, and its time and `model` where the task's start and
  model come from the entry. Each entry gives its own `task:` row with
  its own attributes.
- **Tabby**, a `pages` row repeating a page id: the id's sections, of
  which one with no `created_at` takes the stored row's time. Every
  stored row of a repeated thread or page id shows the id's
  `project_path`, which comes from the id's messages or sections. A
  `users` row repeating a user id: no row takes the stored row's label,
  which is text inside the start rows of the threads and pages and the
  rows of the events that name the user; those name the user by id, and
  each stored row gives a `parser:` row naming its own label, so a
  planted row cannot put its label on the user's threads. An
  `integrations` row repeating an integration id is shown the same way:
  the cached repositories name the integration by id, and each stored
  row gives a `parser:` row with its own name and kind.
- **Zed**, an `archived_git_worktrees` row repeating an id: the
  `archived worktree:` row of each thread linked to the id, with its own
  `session_id` and the stored row's text, `project_path` and rowid as
  `source_line`; each other stored row of the id gives its own row with
  no session. A `sidebar_threads` row repeating a thread id: the
  thread's unsent drafts, with the stored row's `updated_at` and
  `project_path`, and the `archived worktree:` row of each worktree
  linked to the thread, with the stored row's `session_id` (the first
  stored row's when the worktree's id is repeated too). Each stored row
  of the thread id gives a `parser:` row of its own at its `updated_at`,
  with its `session_id` and `project_path`; the stored rows are read in
  `updated_at` order.
