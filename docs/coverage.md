# What gets collected

This page answers what a run of `doubleagent collect` takes from a host or
a mounted disk image, what it leaves behind, and what a responder has to
copy by hand. Use it before a collection, to know what the archive will
hold, and while reading one, to know why a file is or is not in it.

What is taken comes from the catalog, a table of agents and the places
each keeps its state (paths under a home directory or in a project, or
Docker or Podman volume names), with the subtrees to skip and the files to
flag as credentials. `doubleagent collect --list` (or `doubleagent catalog`)
prints it in full, so you can see before a run which files will be taken,
excluded or flagged. Home paths are tried below every home directory, so
one run covers the macOS, Linux and Windows paths, and a Windows image
mounted on a Linux workstation is collected correctly; project paths are
tried in each project, and volume names are matched against the Docker and
Podman volumes found
([Matching and collection](docker.md#matching-and-collection)). The
evidence for each entry is one document per agent, listed in the
[research index](../research/README.md); the
[agents page](supported-agents.md) lists every agent with what is done
with its files. The locations this page tells you to copy by hand are
listed in, or linked from, [What to copy by hand](#what-to-copy-by-hand).

## Editors, extensions and shared directories

Editors are collected through their `User` directories; extension state
inside them goes to the extension's agent.

- **VS Code, VSCodium and their forks:** the `User` directories, which hold
  Copilot Chat sessions and extension state.
- **Cline, Roo Code, Kilo Code, Continue, Sourcegraph Cody and Twinny:**
  their globalStorage is claimed by nested catalog entries, so those files
  are attributed to the extension's agent rather than to the editor,
  whichever editor they sit in. Twinny's per-workspace extension storage,
  `workspaceStorage/<id>/rjmacarthy.twinny` (the `agent-changes/` record of
  each agent-mode reply that changed files), is claimed the same way; the
  `workspace.json` and `state.vscdb` beside it stay the editor's.
- **Sourcegraph Cody's JetBrains plugin** keeps its application settings
  in each JetBrains IDE's `options/` directory: `cody.xml`,
  `cody_application_settings.xml`, `cody_accounts_settings.xml` and
  `cody_accounts.xml` are collected as `cody`; `cody_accounts.xml` is
  flagged secret because a server entry's `customRequestHeaders` can
  carry proxy credentials, and `cody.xml` because its `cody.mcpServers`
  entries carry MCP server `headers` and `env`. Its `cody_settings.json`
  under `~/.sourcegraph` and under a discovered project's
  `.idea/.sourcegraph`, flagged secret for the same reason, and the
  plugin's pre-agent chat history in the project's
  `.idea/cody_history.xml`, are collected as `cody` too.
- **Kilo Code's JetBrains plugin** keeps a `kilo/` folder in each
  JetBrains IDE's system directory (`Library/Caches/JetBrains/<IDE>`,
  `AppData/Local/JetBrains/<IDE>` or `.cache/JetBrains/<IDE>`): it is
  collected as `kilo-code`, its `machine-id` among
  it, and the plugin's downloaded CLI binaries in `kilo/cli` and
  `kilo/repo-cli` are excluded. Its settings, `kiloLogSettings.xml` and
  `kiloAutocompleteSettings.xml` in the IDE's `options/` directory, are
  collected as `kilo-code` too
  ([JetBrains plugin in `research/kilo-code.md`](../research/kilo-code.md#jetbrains-plugin)).
- **GitHub Copilot Desktop** shares `~/.copilot` with Copilot CLI: its
  sessions, written there by a bundled Copilot CLI, are collected as
  `copilot-cli`, and nested catalog entries attribute the app's own store,
  chat, repository and run files and its log to `copilot-desktop`. A chat
  directory is collected less any `node_modules` under it
  (`.copilot/chats/*/node_modules`), the dependency tree of a project the
  agent built there. On Windows the app's web view is WebView2 (Microsoft
  Edge's embeddable Chromium), whose user data folder
  `AppData/Local/com.github.githubapp` holds the app's Local Storage (the
  composer draft and tab lists) and is collected as `copilot-desktop`,
  less its Chromium caches and downloaded components (`--list` names
  them). The Copilot CLI's plugin marketplace clone, `marketplaces/` in its
  cache directory (`.cache/copilot`, `Library/Caches/copilot`,
  `AppData/Local/copilot`), is excluded.
- **Claude Code's VS Code extension** has no `globalStorage`. Its sessions
  are ordinary Claude Code sessions in `~/.claude` (`claude-code`), and its
  log,
  `Code/logs/<start>/window1/exthost/Anthropic.claude-code/Claude VSCode.log`,
  is collected with the editor's logs (`vscode`). The extension directory,
  `.vscode/extensions/anthropic.claude-code-<version>-<platform>`, which
  holds a full copy of the CLI binary that the extension runs, is not
  collected: the `vscode` entry takes only `extensions.json` from the
  extensions directory.
- **VS Code 1.143's bundled Copilot agent** writes
  `~/.copilot/logs/.copilot-log.lock` and
  `~/.copilot/logs/process-<epoch>-<pid>.log` at the editor's first start,
  with no Copilot CLI installed. Both are collected as `copilot-cli`, and
  the Copilot CLI writes the same two paths itself
  ([Process logs in `research/copilot-cli.md`](../research/copilot-cli.md#process-logs)),
  so a `copilot-cli` detection whose only files are under `.copilot/logs/`
  may be VS Code's; the log decides (the sign-in line names the account,
  and a session leaves `session-state/` beside `logs/`).
- **Skills and configuration files** that several agents read are
  collected too, with agent `shared` in the manifest.
- **`.env` files:** an agent's own `.env` inside its state directory, such
  as `~/.codex/.env` or `~/.hermes/.env`, is collected and flagged
  `secret: true`. General-purpose `.env` files in the home or a project are
  not collected.
- **Shell histories** are not collected: like process lists and logons,
  they are the EDR's job.

## Nested entries

A nested catalog entry wins over the entry that encloses it. When one tool
keeps its state inside another tool's directory, as Antigravity CLI does
under `~/.gemini/antigravity-cli`, those files are collected once,
attributed to the nested agent, and left out of the enclosing agent's walk.

## Case variants

Every pattern in every table ignores ASCII letter case (letters outside
ASCII must match exactly), so `.config/goose` matches `.config/Goose` on a
Mac, and a Windows image mounted case-sensitively on Linux still matches
the lines written for it. The manifest `path` and the archive member keep
the spelling the directory lists. Two names in one directory that differ
only in case (`Goose` and `goose` on Linux) are both collected, each under
its own spelling and under the same `SECRET_GLOBS` and `EXCLUDES` lines.
When two lines reach one path, it is collected once, under the line that
comes first by agent and then pattern. Below a directory that can be
entered but not listed (a home of mode 711), a line finds a name only as
it spells it, or in any ASCII case on a disk that ignores case, and the
name is spelled as the first line to reach it spells it.

The analysis commands' parsers pick their files the same way: `.Claude`
is parsed as `.claude` is, a pattern's lower-case hex digits also match
`A` to `F`, and a session id, project name or `source_file` in a row keeps
the disk's spelling. A file a parser opens by a name it builds, such as a
`sessions.json` beside a transcript or a SQLite `-wal` file, is found in
another case too, on a disk that ignores case or keeps it; when two such
files differ only in case and neither is spelled as the parser spells it,
neither is read.

Some parsers join a file or directory name with an id the evidence holds.
These joins ignore ASCII case, and the rows take the evidence's spelling
of the id; when the evidence holds two ids that differ only in case, a
name in a third spelling joins neither:

- Cursor: an agent transcript's name, against the conversation ids of the
  state database.
- Cline, Roo Code, Kilo Code and PearAI: a task directory, against the
  task index.
- Continue and PearAI: a session file without a `sessionId`, against
  `sessions.json`.
- Gemini CLI: a project directory under `tmp/`, against `projects.json`.
- Copilot CLI: a session directory, against the `sessionIds` of the
  sidebar files.
- OpenCode and Kilo Code: the names under a legacy `storage` directory,
  against the ids the session and message files hold; a session file
  spelled as the message's session id is taken before one in another case.
- OpenClaw: a transcript, with its archives and copies, against the
  `sessionId` values of the `sessions.json` beside it.
- OpenHands: a project directory, named by the SHA-256 digest of a working
  directory, against the working directories the conversations hold.
- Claude Code: the saved output of a tool result in its session directory.
- Claude Desktop: the Claude Code transcript of a Code tab session, and
  the record of a Cowork session directory with a short name, where names
  spelled as the directory is are tried first.

Other joins compare the name as written: a Copilot CLI session directory
that no sidebar file names (against the session ids of
`session-store.db`), Antigravity's brain directories, Hermes's session
files, Letta's transcript and conversation directories and nanobot's
session files. One of these renamed to another case gets its rows without
the values joined from the evidence, or with the events a second copy
repeats written twice.

Windows can mark a single directory case-sensitive, and WSL marks the
directories it creates. Inside one, `Alice` and `alice` are two entries,
and a catalog line or a typed path matches only its exact spelling.
`doubleagent collect` keeps them apart everywhere it compares paths (two
homes, two claims of nested entries, two projects, two rows) and archives
both, marking its staging directory case-sensitive on Windows. Two
spellings are one entry only when the file system gives both the same file
identity, as in an ordinary directory, or when neither exists.

Where the output directory takes two names for one, by letter case (a
Windows file system without the setting, the default macOS volume, an
exFAT or FAT drive) or by Unicode form (every macOS volume: the same
accented letter stored as one character, or as a letter and a combining
mark), the run logs a line that starts
`NOTE: output directory <dir> ignores letter case or Unicode form in names`.
A Windows volume that makes 8.3 short names (the short `CLAUDE~1` form of a
long name) also takes a name of that shape for the directory it names,
without a note. Either way a file or link whose name the output directory
takes for another entry's is not staged: its row says so (`error_copy` for
a file, a `symlink` row with that error for a link), with no archive path.
One entry reached through two spellings is staged once, and both rows name
its member
([Staging and the archive in `internals.md`](internals.md#staging-and-the-archive)).

With `--inventory` such a directory is listed once, and the agent's
`evidence` names the first pattern, by agent and then pattern, that spells
it as on disk, letter case included, on every platform, or the first
pattern in that order when none does. A wildcard stands for either case in
the part it covers, while a pattern's written letters must match as
written: `goo*` spells `goose` and not `Goose`.

## Paths through a symlinked directory

A catalog path can run through a symbolic link (on Windows also a junction,
the Windows directory link) to a directory: a home whose `.config` is a
link to a dotfiles checkout matches `.config/<tool>` through it.
`doubleagent collect` never descends a link, but matching a path through
one does follow it, so the run checks every directory between the home (or
the project directory being collected) and the matched path.

- When the link's target, with every link in its chain resolved, lies
  outside that directory, or cannot be resolved, nothing under the link is
  walked. The link (the first of a chain) gets one `symlink` row with the
  target it stores, unless it is itself a match or lies inside one, whose
  walk records it
  ([Glob matching in `internals.md`](internals.md#glob-matching)). The log
  names each match left unwalked:
  `[crush] /home/bob/.cache/crush: under the symlinked directory /home/bob/.cache, which leads out of the base; not walked`.
  The row and the line appear only when a catalog path matches through the
  link. With `--inventory` the match is not counted and its glob is left
  out of the agent's `evidence`.
- The row's `agent` is the agent whose catalog paths matched through the
  link, or `shared` when more than one agent's did (a `shared` catalog line
  counts as one more agent). A `~/.config` link to a directory holding
  `amp/` and `goose/` gives a `shared` row; with `goose/` gone it gives an
  `amp` row. Each link is judged by the paths through it alone, so a link
  nested under a `shared` one can still be one agent's.
- A link whose target stays inside the home is walked. Its files are
  recorded under the linked path and archived at their physical path:
  `.camel -> dotfiles/camel` gives `archive_path`
  `fs/home/bob/dotfiles/camel/skills/s1/SKILL.md`, and the recreated link
  `fs/home/bob/.camel`, relative, leads to it (an absolute target points at
  the source host's path). The match's log line ends
  `(through the symlinked directory <link>, archived under <physical path>)`.
  Each such link a catalog path or startup file runs through gets one
  `symlink` row with its target, under the agent described above; one that
  only a startup file runs through is `shared`. On a live macOS host
  `/etc` is a link to `private/etc`, so a system startup file under it that
  names a relocation variable is archived at `fs/private/etc/<file>` beside
  a `shared` `symlink` row for `/etc`.
- A project directory whose own path runs through such a link (a project
  under `~/.pi -> dotfiles/pi`) is archived at its real place, with a
  relative or an absolute target: `-p ~/.pi/proj` gives `archive_path`
  `fs/home/bob/dotfiles/pi/proj/AGENTS.md`, beside a `symlink` row for
  `.pi`, and the project's log line ends
  `(through the symlinked directory <link>, archived under <physical path>)`.
  In image mode an absolute target leads out of the image root, so the
  project is not walked
  ([Links in a disk image](#links-in-a-disk-image)).
- Two rows can share one `archive_path`, as when `foo|.a/sub` runs through
  `.a -> b` and `bar|b/sub` names the same files. The archive holds one
  copy of each file, named in both rows, and the link the first row
  recreated, which the second leaves as it is.
- A link that cannot be recreated in the staging tree (its target cannot
  be read, or its staged directory cannot be written or resolves outside
  the staging directory) keeps its `symlink` row with the error
  `not recreated in the archive: <why>` and no `archive_path`, and the log
  says `symlink not recreated: <path>: <why>`.

### Links in a disk image

In image mode (`-r`, a mounted disk image) an absolute link inside the
image would resolve against the analyst's own workstation, so a link whose
target leads out of the image root is never followed, and nothing behind
it is looked at. The catalog walk logs the link once, as
`[shared] /img/home/bob/.config: the symlinked directory leads out of the image root; nothing under it was listed, not walked`
(for a Windows reparse point other than a symlink or junction, such as a
cloud-file placeholder,
`[shared] /img/home/bob/.config is a reparse point other than a symlink or junction; nothing behind it was looked at, not walked`),
and records it as one `shared` `symlink` row, unless a match claims it.
The line and the row appear whether or not anything behind the link would
have matched, and name `shared` even when only one agent's catalog paths
lead through it, so they do not depend on what the analyst's host holds.
Home discovery takes nothing behind such a link as a home (see
[Home directory discovery](#home-directory-discovery)), and project
discovery reads no source behind one and logs one line per link
([Project discovery in `internals.md`](internals.md#project-discovery)). A
link that leaves the home but stays inside the image root is followed by
the glob and refused by the walk as described above.

- On Windows a file or directory that Windows opens outside the image root
  although the root check let it through is not used, and is logged once
  ([Image mode on Windows in `windows.md`](windows.md#image-mode-on-windows)).
- An excluded path that is itself a link (on Windows a symlink or a
  junction) gets a `symlink` `skipped_excluded` row: the link's own lstat
  metadata and size and its target as stored, with no archive path. It is
  never followed or sized, whatever it points at, inside the image root or
  out of it.

A live run has no image root, and the other checks above do not apply.

## Claude Code config homes

A second Claude Code config home named `~/.claude-<name>` is collected by
its Claude-specific names only, listed in
[relocation.md](relocation.md#claude-code-config-homes).

## Claude Code CLI cache directory

The Claude Code CLI keeps per-project MCP server logs outside its config
home, in a cache directory that `CLAUDE_CONFIG_DIR` does not move:
`<project slug>/mcp-logs-<server>/<timestamp>.jsonl`, one file per server
per start of the CLI, one JSON object per line with `cwd`, `sessionId`,
`timestamp` and either `debug` or `error`. It is collected as
`claude-code` from these locations, none flagged `secret: true`:

| Location | Platform |
| --- | --- |
| `Library/Caches/claude-cli-nodejs` | macOS |
| `.cache/claude-cli-nodejs` | Linux, when `XDG_CACHE_HOME` is unset |
| `AppData/Local/claude-cli-nodejs/Cache/*` | Windows |

On Windows the catalog names each project-slug directory under `Cache/`,
not `Cache/` itself, since the Claude Desktop exclusion `*/Claude*/Cache`,
which ignores letter case, would prune it whole. A relocated
`XDG_CACHE_HOME` on Linux is not found.

Two more directories outside the config home are collected as
`claude-code`, at the same paths on Linux, macOS and Windows:

| Location | What it holds |
| --- | --- |
| `.local/state/claude` | `locks/<version>.lock`, a JSON object with `acquiredAt`, `execPath`, `pid` and `version`, written when a session of that version starts and removed when it exits, so a lock in a collection names the process and binary of a session that had not exited. |
| `.cache/claude` | `staging/`, which the native installer creates on every platform; it was empty whenever it was listed. |

On macOS the CLI writes `~/Applications/Claude Code URL Handler.app` the
first time a session exits. The bundle registers the `claude-cli:` link
scheme with Launch Services (the macOS registry of which application opens
which kind of link), and its `Contents/MacOS/claude` is a link to
`~/.local/bin/claude`, recorded as a `symlink` row. It is collected as
`claude-code`, and it shows the CLI was installed and run even after
`~/.local` and `~/.claude` were removed.

## Claude Code temp root and git excludes

The Claude Code CLI gives each session a directory under its temp root,
`<project slug>/<session id>/`, holding `scratchpad/`, the model's
scratch space, and `tasks/`, the `<id>.output` files of background
commands and subagents:

| Platform | Temp root | Collected |
| --- | --- | --- |
| Windows | `AppData/Local/Temp/claude` under the home | Yes, as `claude-code`, none flagged `secret: true` |
| Linux, macOS | `/tmp/claude-<uid>` on Linux; `/private/tmp/claude-<uid>` on macOS, also reached as `/tmp/claude-<uid>`, not the per-user temporary directory in `$TMPDIR` | No: outside every home; copy it by hand ([issue 163](https://github.com/seanthegeek/doubleagent/issues/163)) |

On Linux and macOS the temp root holds one directory per CLI process,
resumes, the `claude agents` console and `claude mcp` commands included,
so the directories outnumber the sessions. `scratchpad/` holds files the model
wrote for later use, which exist nowhere else. In `tasks/` a background
command's output is `<9 base-36 characters>.output`, and a subagent's is
`<agent id>.output`, on Linux and macOS a link to the subagent's
transcript (on Windows an empty file). On Linux and macOS,
`bash-edit-diff/` at the top of the root holds short-lived git snapshots
of the project's working tree, taken at a shell command to see what it
changed, each naming the project's `.git/objects` in
`objects/info/alternates` and removed when the session exits. Claude
Code's retention sweep (`cleanupPeriodDays`, 30 days unless set) removes a
session's `scratchpad/` with its transcript, so the root reaches back
about as far as the transcripts. On Windows Claude Code's own cleanup at a
later session start removed the directories of earlier sessions, open
ones included, and the root outlived a reboot; on macOS, and on Ubuntu
26.04 where `/tmp` is held in memory, a reboot empties it. On macOS each
CLI process also creates a socket, `/tmp/cc-socks/<pid>.sock`, removed at
`/exit` and left behind when the process ends another way; it holds no
data, is outside every home and is not collected. The detail is in
[Scratch directories in `research/claude-code.md`](../research/claude-code.md#scratch-directories).

With `claude --debug` the CLI also writes `~/.claude/debug/<session id>.txt`
and a `debug/latest` symbolic link to it, both kept after the session
exits. They are under the config home and are collected as `claude-code`:
the log as a file, the link as a `symlink` row with its target (see
[Statuses in `collection-output.md`](collection-output.md#statuses)).

When a user grants a standing permission in a project, Claude Code writes
it to the project's `.claude/settings.local.json` and adds
`**/.claude/settings.local.json` to the user's global git exclude file,
`~/.config/git/ignore`, creating the file when needed. That file is git's
and is not collected, since a catalog line for it would mark every home
that has one as a Claude Code home; check it by hand when it matters which
patterns Claude Code added. Claude Code also adds patterns naming `claude`
to a project's `.git/info/exclude`, which is collected with the project's
[git metadata](#git-metadata).

## Claude Desktop data directories

Claude Desktop is collected as `claude-desktop` from these locations under
each home; the `*/Claude*/` exclusions (caches, the bundled `claude-code`
binary, `claude-code-vm` (the Linux CLI build that runs inside the Cowork
VM), `vm_bundles` (see [Cowork VM disks](#cowork-vm-disks)), `sentry`) and secret globs
(`config.json`, `Cookies*`, `Local State`, `claude_desktop_config.json`,
`host-creds-*.json`, `ccd-session-secrets/*`, `.audit-key`, the space-link
signing key `spaces-present/*/link-key`) apply in each data directory.

| Location | What it holds |
| --- | --- |
| `Library/Application Support/Claude`, `.config/Claude`, `AppData/Roaming/Claude` | The data directory on macOS, Linux, and an unpackaged Windows install. On Linux the logs are inside it, in `.config/Claude/logs/`. |
| `AppData/Local/Packages/Claude_*/LocalCache/Roaming/Claude`, `AppData/Local/Packages/AnthropicPBC.Claude_*/LocalCache/Roaming/Claude` | The data directory of the MSIX build (MSIX, the Windows packaged-app format). The app reports it as `AppData\Roaming\Claude`, but MSIX filesystem virtualisation stores it here, and `AppData\Roaming\Claude` does not exist on disk. |
| `AppData/Local/Claude` | The MSIX build's logs (`logs/main.log`, `mcp.log` and the others). |
| `AppData/Local/Claude-Data` | An alternative Windows data directory the app can choose, collected whole including its `<package family>` child. |
| `Library/Logs/Claude` | macOS logs. |
| `Claude-3p` under `Library/Application Support`, `Library/Logs`, `.config`, `AppData/Roaming` and `AppData/Local` | The third-party-inference build. |
| `Claude`, `Documents/Claude` | The user output folders. |

The Code tab's shadow git state (private git index copies, `shadow-of`
and `*-gitdir` directories) lives in the Claude Code CLI's temp root,
`/tmp/claude-<uid>` on Linux, which the app records in
`git-shadow/cli-temp-roots.json` under the data directory. That root is
outside every home and is not collected; the JSON list is (see
[Claude Code temp root and git excludes](#claude-code-temp-root-and-git-excludes)). The CLI
binary the app downloads into `claude-code/<version>/<hash>/` (on macOS a
`claude.app` bundle per version) is excluded by `*/Claude*/claude-code` on
every platform and gets one `skipped_excluded` row with its size.

On macOS the data directory also holds `Partitions/launch-preview-static/`
and `Partitions/cowork-file-preview/`, the Chromium profiles of two
Electron session partitions. They are collected; the `Cookies*` secret
glob crosses `/` and flags the launch-preview partition's `Cookies` and
`Cookies-journal`, and the `*/Claude*/Cache` and `*/Claude*/Code Cache`
exclusions take each partition's `Cache/` and `Code Cache/`.

`CLAUDE_USER_DATA_DIR`, when set, moves the data directory and the logs
anywhere. That location is not a catalog line and is not collected; when
the variable was set on the host, copy the directory it names by hand.

## Cowork VM disks

Cowork runs its sessions in a virtual machine whose disks live in
`vm_bundles/` under the data directory. The `*/Claude*/vm_bundles`
exclusion gives the whole directory one `skipped_excluded` row with its
on-disk size and no rows for the files inside. On a macOS install it held
the files below; the MSIX build and the Linux `.deb` install had no
`vm_bundles` directory (on Linux the Cowork VM was unsupported in a
nested-virtualisation guest):

| File | Size | What it is |
| --- | --- | --- |
| `claudevm.bundle/rootfs.img` | 10 GiB (10,737,418,240 bytes) | The guest root filesystem. No user data. |
| `claudevm.bundle/sessiondata.img` | 29 MiB (30,408,704 bytes) | The session disk: every Cowork session's `/sessions/<name>/` working tree outside the mounted host folders. A file the agent wrote only inside the VM and never into a mounted folder is only here. |
| `claudevm.bundle/vmlinuz`, `initrd`, `initrd-micro` | 56 MiB, 27 MiB, 4.3 MiB | The guest kernel and initrds. |
| `claudevm.bundle/efivars.fd` | 128 KiB | Firmware variables. |
| `claudevm.bundle/vmIP`, `machineIdentifier`, `gvisorMacAddress`, `.cowork-adopted`, `.*.origin` | bytes | VM identity and provenance markers. |
| `warm/<sha1>/` | empty | Pre-warmed VM slots. |

Transcripts are never on these disks: the guest's `.claude` directory is
a mount of the host session directory under `local-agent-mode-sessions/`,
which is collected. When the files a Cowork session wrote inside the VM
matter, copy `claudevm.bundle/sessiondata.img` by hand (`cp -p`, then
hash it) rather than collecting the bundle with `--full`, which also
takes the 10 GiB root filesystem and needs `--max-file-size 0` or at
least `10240` to keep it; with the default 256 MiB limit `--full` takes
the session disk and records `rootfs.img` as `skipped_size`.

## Antigravity data directories

Antigravity ships as a CLI, `agy`, and a desktop app. The desktop app
(version 2.x) is an Electron app whose bundle calls the product "AGY Hub";
the VS Code-fork editor that carried the Antigravity name before 2.0 is
now a separate download, Antigravity IDE. Both the CLI and the app run
the same Go backend, which the app calls its language server, and keep
their state under `~/.gemini`. Everything is collected as `antigravity`:

| Location | What it holds |
| --- | --- |
| `.gemini/antigravity` | The desktop app's data directory: `conversations/<uuid>.db` (one SQLite database per conversation), `conversation_summaries.db`, `brain/<uuid>/` (per-conversation transcript logs and tool output), `annotations/`, `scratch/` (documents the agent wrote), `plugin_data/<plugin>/`, `sidecar_data/<name>/logs/sidecar.log` (the scheduler log of each automation) and `antigravity_state.pbtxt`. Before 2.0 the IDE used this directory. |
| `.gemini/antigravity-cli` | The CLI's data directory, with the same conversation, summaries and `brain/` layout plus `history.jsonl`, `settings.json` and its logs under `log/`. |
| `.gemini/antigravity-ide` | The data directory of the separately installed Antigravity IDE. |
| `.gemini/antigravity-backup` | The backup the desktop app takes when it migrates pre-2.0 IDE data into `antigravity-ide`. |
| `.gemini/config` | Configuration the CLI and the app share: `config.json`, `mcp_config.json`, installed plugins under `plugins/`, project files under `projects/`, and `sidecars/<name>/sidecar.json`, one per automation (a sidecar is the app's name for a helper process its language server runs; the `schedule` kind runs an agent task on a schedule). |
| `Library/Application Support/Antigravity`, `.config/Antigravity`, `AppData/Roaming/Antigravity` | The desktop app's Electron user-data directory, the per-user directory where Electron and its Chromium engine keep the app's own state: `app_storage.json` (UI state, including the last project and the signed-in account name), `Cookies`, `Local Storage/`, `Session Storage/` and the Chromium caches. On Linux and Windows the logs are inside it, in `logs/`. |
| `Library/Logs/Antigravity` | The desktop app's logs on macOS: `main.log` and `language_server.log`. |
| `.cache/antigravity`, `AppData/Local/antigravity` | The plugin marketplace staging directory under Go's per-user cache directory (Linux and Windows); empty on every install observed. |
| `.config/antigravity/plugin-secrets.json`, `Library/Application Support/antigravity/plugin-secrets.json`, `AppData/Roaming/antigravity/plugin-secrets.json` | The CLI's file store for plugin credentials, used when no OS keychain is available. CLI 1.3.4 names the Linux path in its log; the macOS and Windows paths are inferred from Go's per-OS configuration directory and were not observed. On macOS and Windows the directory is the desktop app's user-data directory when the app is installed, and the file is collected once. |

The exclusions, each with one `skipped_excluded` row, take out the
binaries (`bin/` in each `.gemini` data directory and each plugin's
`plugin_data/<plugin>/bin/`), `cache/marketplaces/` (a copy of the plugin
marketplace and of each plugin downloaded from it), agent worktrees under
`brain/<uuid>/.system_generated/worktrees`, the sidecar SDK (the
JavaScript library the app installs for automation code) in
`.gemini/antigravity*/lib/node_modules` and `.gemini/config/node_modules`,
and the user-data directory's Electron caches and spell-check
`Dictionaries`; `--list` names each. The rest of
`.gemini/antigravity/cache/` is collected, since the `Cache` exclusion
names the user-data directory's three locations
(`Library/Application Support/Antigravity/Cache`,
`.config/Antigravity/Cache`, `AppData/Roaming/Antigravity/Cache`).

The CLI's file token `antigravity-oauth-token`, each plugin's OAuth
credential, `plugin_data/<plugin>/token.json` in any `.gemini/antigravity*`
directory, and the CLI's `plugin-secrets.json` are flagged
`secret: true`; the `plugin-secrets.json` patterns accept the directory
spelled `antigravity` or `Antigravity`. The Electron `Cookies` and
`Trust Tokens` databases and `Local Storage/` are collected unflagged;
`Cookies` held no rows on the macOS install. On the macOS and Linux
installs checked, a scheduled automation created no launchd job, systemd
unit, autostart entry or cron entry: it runs inside the app's language
server while the app runs, and its record is the `sidecar.json` and
scheduler log above.

## ChatGPT desktop data directories

On Windows the ChatGPT desktop app installs from the Microsoft Store as
an MSIX package (the Windows app package format, whose per-user data
directory is `AppData/Local/Packages/<package family name>`). The
package is named `OpenAI.Codex`: the app is a Chromium build with OpenAI's
Codex agent bundled, and the bundled Codex keeps its state in `~/.codex`,
collected as `codex-cli`. The older `OpenAI.ChatGPT-Desktop` package is
still collected where it exists. Collected as
`chatgpt-desktop`, with `<pkg>` for `AppData/Local/Packages/OpenAI.Codex_*`:

| Location | What it holds |
| --- | --- |
| `<pkg>/LocalCache/Roaming/Codex/web/Codex/Default` | The Chromium profile: `Preferences`, `History`, `Local Storage/`, `IndexedDB/` (one `app://` origin, the app's own UI), `Network/Cookies`, `Login Data`, and two storage partitions (Chromium's isolated storage for an embedded web view) under `Partitions/`, `codex-browser-app` (the in-app browser the agent drives) and `codex-mcp-app-sandbox%3Ashared`. |
| `<pkg>/LocalCache/Roaming/Codex/web/Codex/Local State`, `Last Version`, `statsig-state.json`, `.codex-tpp-local-executor-installation-id` | The files beside the profile; `Local State` holds the key that decrypts the cookie and login databases. |
| `<pkg>/LocalCache/Local/Codex` | The app's own log, `Logs/<yyyy>/<mm>/<dd>/codex-desktop-*.log`. |
| `<pkg>/Settings` | The package's settings hive, `settings.dat`. |

The rest of the `web/Codex` directory, Chromium's component data, crash
reporting and metrics (about 160 MB on one install), is not named by a
catalog line and gets no manifest row. The profile's caches (`Cache`,
`Code Cache`, `GPUCache`, `DawnGraphiteCache`, `DawnWebGPUCache`,
`blob_storage`, `Service Worker/CacheStorage` and `ScriptCache`) and its
bundled `Extensions` are excluded in `Default` and in each partition.
`Local State`, `Network/Cookies*` and `Login Data*` are flagged
`secret: true`; while the app runs the cookie stores, the LevelDB `LOCK`
files and the settings hive cannot be copied (see
[Locked files and long paths](windows.md#locked-files-and-long-paths)).
In `~/.codex` the app adds `.codex-global-state.json`, which holds
ChatGPT conversation resume tokens and the user's prompts and is
flagged `secret: true`, and copies of the Codex binaries in
`plugins/.plugin-appserver`, which are excluded.

On the install checked, a plain chat and an image generation left no
local transcript: the chat's only local traces are a title and a resume
token, so ChatGPT conversations are server-side. Not collected: the
binary copies and Node.js runtime under `AppData/Local/OpenAI/Codex`, the
runtime under `.cache/codex-runtimes`, and the sandbox's scratch
directories in `AppData/Local/Temp`, which have no stable name. The
evidence is in
[`research/chatgpt-desktop.md`](../research/chatgpt-desktop.md).

On macOS the app is the same build, a Chromium shell hosting an
Electron-style web app, with the bundle identifier `com.openai.codex`; the
paths of the former native app (`com.openai.chat`) no longer appear, but
they are still collected on hosts that have them. Collected as
`chatgpt-desktop`:

| Location | What it holds |
| --- | --- |
| `Library/Application Support/Codex/Default`, and `Local State`, `Last Version`, `statsig-state.json`, `.codex-tpp-local-executor-installation-id` and `browser-sidebar-page-states.json` beside it | The Chromium profile and the files beside it, as on Windows, except that the cookie store is `Default/Cookies` and `Local State` holds no cookie key. |
| `Library/Application Support/Codex/executor-plugins`, `artifact-sessions` | A bundled MCP server for the app's own tools (its `server.mjs` is excluded), and an empty working directory. |
| `Library/Application Support/com.openai.codex`, `Library/Application Support/com.openai.codex.installer` | The update switch of Sparkle (the macOS app update framework) and the installer's install identifiers. |
| `Library/Logs/com.openai.codex` | The app's own log. |
| `Library/Preferences/com.openai.codex.plist`, `com.openai.codex.installer.plist`, `com.openai.sky.CUAService.plist` | Preferences of the app, its installer and the computer-use service (`com.openai.sky.CUAService`). |
| `Library/HTTPStorages/com.openai.codex`, `com.openai.sky.CUAService` and the `.binarycookies` beside each | URL-session stores and cookies; the cookies are flagged `secret: true`. |
| `Library/Group Containers/2DC432GLL2.com.openai.sky.CUAService` | The computer-use service's group container. |

The same profile caches are excluded, in `Default` and in each partition.
`Library/Caches/Codex`, `Library/Caches/com.openai.codex` and
`Library/Caches/com.openai.sky.CUAService` are caches and are not
collected. In `~/.codex` the app places the computer-use app bundle,
`computer-use/Codex Computer Use.app`, which is excluded with
`.codex/computer-use/*.app`. The bundled Codex also writes
`.codex/shell_snapshots/<thread uuid>.<unix ns>.sh`, the user's exported
shell environment for each open thread, which can hold any API key the
login shell exports; the snapshots are flagged `secret: true`. On the macOS
install checked, a reply to a ChatGPT conversation from inside the app
left nothing on disk, and the app's paired-phone remote control left no
file of its own: its local record is a row in `.codex/state_5.sqlite`, two
keys in `.codex/.codex-global-state.json` and rows in the app server's log
database `.codex/logs_2.sqlite`, all collected as `codex-cli`.

A thread with no project runs in the app's projectless output directory,
`Documents/Codex/<date>/<slug>` with `work/` and `outputs/` inside (seen
on macOS and Windows). That directory is collected whole as `codex-cli`,
so the files the agent wrote for the user are in the archive, and project
discovery does not take a thread's working directory there for a
project.

## Cursor data directories

The Cursor IDE, an editor forked from VS Code with an agent pane, keeps
its editor state in a user-data directory, `<data>`:
`Library/Application Support/Cursor` on macOS, `.config/Cursor` on Linux
and `AppData/Roaming/Cursor` on Windows. Its agent also writes to
`~/.cursor`, which is collected whole less the exclusions below. Collected
as `cursor`:

| Location | What it holds |
| --- | --- |
| `<data>/User` | The editor's settings, `globalStorage/state.vscdb`, which holds the agent conversations and the sign-in tokens (see [Credentials](#credentials)), the per-workspace `workspaceStorage`, and the `globalStorage` of Cursor's built-in extensions. |
| `<data>/User/globalStorage/mcp-oauth-attempts/<uuid>.json` | A plaintext record of the OAuth client registration made for a plugin's MCP server (Model Context Protocol, through which the agent calls the plugin's tools): the client id, the redirect URIs and the server URLs, and no token. Cursor keeps one per server and replaces it at each sign-in or reconnection; the tokens are encrypted keys inside `state.vscdb`. |
| `<data>/logs` | One directory of logs per launch. |
| `<data>/AgentStores` on macOS, `.local/state/cursor/agent-stores` on Linux, `AppData/Local/Cursor/AgentStores` on Windows | The sync stores of the agent's files, one per account and one per conversation (`cursor_agent_stores/<id>/.sync/index.sqlite` with `root-id`, `mount.json` and `sync.lock`), and the pins of the open conversations (`.control/<id>/pins/`). The directory names carry the numeric account id. |
| `<data>/update-supervisor` | One directory per in-app update: on macOS `events.jsonl`, `result.json` and `app-ready.json`, which record which build ran from when; on Windows `win32/<installationId>/` with `app-ready.json` and `state.json` beside the excluded `inno_updater.exe`. The Linux deb is updated through apt and was not seen to write one. |
| `.cursor/projects/<project>/agent-tools/<uuid>.txt` | The tool manifest of an MCP server that the agent fetched during a turn. |
| `.cursor/projects/C-Users-<user>-AppData-Local-Temp-<uuid>` | On Windows, one scaffold project per launch of the Agents window, named after a temporary folder it opened and removed, with `canvases/` and `mcps/` and about 60 small files; its `mcps/` tool manifests are collected. |

Excluded, each recorded as `skipped_excluded` with its size:

| Pattern | What it is |
| --- | --- |
| `*/User/globalStorage/anysphere.cursor-agent-worker/agent-cli` | A copy of the Cursor Agent CLI that the IDE's agent worker runs; the IDE downloads it only when a cloud or remote-host feature is first used. The worker's own files beside it (`cursor-agent-worker-<id>.log` and its `.install`, `.owner.json`, `.restart.json` and `.spec` siblings, and `worker-data/`) are collected; where the worker crashes, each spawn attempt adds to its `.log`. |
| `*/Cursor/update-supervisor/*/cursor-update-supervisor` | The update supervisor binary, in each update directory. |
| `*/Cursor/update-supervisor/*/inno_updater.exe` | The Windows updater binary, in each update directory. |
| `.cursor/projects/*/canvases/node_modules` | TypeScript type declarations for Cursor's canvas feature. The project's `agent-transcripts/` and `mcps/` beside it are collected. |
| `.cursor/statsig-cache.json` | A feature-flag cache downloaded from Cursor's servers, 932 KB. |
| `.cursor/plugins/cache` | The marketplace copy of each installed plugin, `<marketplace>/<plugin>/<sha>/` with `.cursor-plugin/plugin.json`, `mcp.json`, a README, a licence and assets. Which plugins were installed stays collected, in `state.vscdb` and in the per-project `mcps/plugin-<name>-<server>/` manifests; `.cursor/plugins/local` is collected. |

`<data>/process-monitor`, Cursor's logs of the processes it runs, one
file every four hours, is not collected: process activity is the EDR's to
record (see [Host state is not collected](#host-state-is-not-collected)).
Neither are `<data>/sentry` (crash-reporting state), `<data>/CachedData`,
`<data>/CachedProfilesData` and the Chromium caches; none of them is named
by a catalog line, so they get no manifest row. Cursor's files in the temp
directory are in [What to copy by hand](#what-to-copy-by-hand). The
evidence is in [`research/cursor.md`](../research/cursor.md).

## Home directory discovery

`doubleagent collect` discovers home directories rather than copy them:
each home found is a base against which every home path in the catalog is
tried, and only the files the catalog names under it are collected.
Discovery draws on several sources, merges them, and de-duplicates by path.
Service accounts with real homes are included, because agents run as them
too, for example the `ollama` system user.

A live run (no `-r`) looks where the system it runs on keeps its users:

| | Linux and macOS | Windows |
| --- | --- | --- |
| Sources, in order | `getent passwd`, or `/etc/passwd` where `getent` does not run; `dscl -plist . -readall /Users NFSHomeDirectory RecordName` on macOS (its directory service, read as the property list that command prints, so a home with a space in its path is whole, and each home of a record with two is a candidate under the record's first name); then the globs. A home from `getent`, `/etc/passwd` or `dscl` is taken with doubled and trailing slashes removed, so `/home/bob/` is the glob's `/home/bob`. | The registry's `ProfileList` (the list of user profiles Windows keeps), then the globs. |
| Globs | `home/*`, `Users/*`, `root`, `var/root`, `usr/home/*` and `export/home/*` under `/`, in that order, taking the directory name as the user. | `Users\*` and `home\*` on the system drive. |
| Dropped | Homes that do not exist or are not directories; the system paths `/`, `/bin`, `/sbin`, `/usr`, `/usr/bin`, `/usr/sbin`, `/dev`, `/dev/null`, `/proc`, `/sys`, `/nonexistent` and `/var/empty`; `Shared`, `Public`, `Default`, `Default User` and `All Users` under `/Users`. | Profiles whose directory is named `Public`, `Default`, `Default User`, `All Users`, `Shared` or `defaultuser0`, or `UMFD-<n>`, `DWM-<n>` or `TEMP`, each also with a `.<suffix>` (`TEMP.HOST`), ignoring ASCII case; a candidate whose own entry is a file; a candidate that resolves to a drive root. |
| `-u` names | Compared with the user name byte for byte. | Compared with the user name ignoring case. |

In image mode (`-r`) the homes come from the image alone, by one rule on
Linux, macOS and Windows:

- **Sources, in order:** `<root>/etc/passwd`, read when it is a regular
  file or a link to one: each line with at least six fields and a
  non-empty sixth, the home directory, which is taken under the root with
  doubled and trailing slashes removed. Then
  the globs `home/*`, `Users/*`, `root`, `var/root`, `usr/home/*` and
  `export/home/*` under the root, in that order, taking the directory name
  as the user. No program is run and no registry is read.
- **Dropped:** homes that do not exist or are not directories; the system
  paths of the table above, below the root; a home directly under the
  root's `Users` (in any ASCII case) whose name is on the Windows list of
  the table above, ignoring ASCII case; and a candidate that resolves to
  the image root.
  The path decides, not the user or the source: `home/temp`, `home/shared`
  and a passwd user `temp` whose home is `/home/temp` are kept, and a
  passwd user whose home is `/Users/Public` is dropped.
- **`-u` names:** compared with the user name ignoring case.

In image mode the workstation's file system still decides two things. A
candidate that is a link is judged by what it leads to on Linux and macOS,
and by its own entry on Windows (below). Whether two spellings that differ
only in case are one home is the file system's answer: Windows respells a
passwd home as the disk does, so it and the glob's match are one home,
while on a macOS volume that ignores case a passwd home spelled otherwise
than its directory and the glob's match of that directory are two, and the
directory is collected again under its own name. On Windows a passwd home
holding `\` is not read, since Windows would take the `\` as a separator.
A passwd home, discovered project or `-p` whose path holds `.` or `..` is
collected under the path the system reaches for it (on Linux and macOS the
physical path: `/srv/dotlink/../frank` with `srv/dotlink` a link to `b/c`
is `/srv/b/frank`).

Two candidates that turn out to be one directory are walked once, as the
first user's, and the log says
`user homes: <path> is the home of <first> and of <second>; walked once, as <first>'s`.
A passwd file (the image's `etc/passwd`, or the host's `/etc/passwd` where
`getent` does not run) is read whole, a line at a time, so every account
in a file of any size is found. A line longer than 64 KiB (65,536 bytes
before its line end) is no account and is skipped, and the log says
`user homes: <path>: <n> lines longer than 64 KiB were skipped`
(`1 line longer than 64 KiB was skipped` for one).
When no home is found the log says `WARNING: no user home directories found`,
and each `-u` name that matches no home gets
`WARNING: -u <name> matches no user home; homes found for: <users>`.

A candidate home that cannot be looked at is logged as
`profile not accessible (skipped): <path>`: on Linux and macOS one whose
check fails for a reason other than not existing, such as a home below a
directory the account cannot enter; on Windows one whose check fails for
any reason, except that in image mode a home that does not exist is
dropped there too. When its parent directory still lists it (access denied
rather than a deleted profile), it also gets an `error_read` row, but it
is not added to `users` and `homes`; its user counts as found for `-u`.
On Windows a candidate's own entry decides whether it is a directory: a
junction or directory symlink is a home even when its target is gone (its
listing then fails, giving an `error_read` row), and a symlink made
without the directory flag is dropped as a file.

In image mode nothing behind a link whose target leads out of the image
root is taken as a home: a home parent such as `home` that is such a link
is not listed, a `<root>/etc/passwd` reached through one is not read, and
a candidate home that is or lies behind one is dropped without being
tested as a directory, so the outcome is the same whatever the link points
at, or whether it points at anything. The log names each link once, as
`user homes: /img/home leads out of the image root; nothing behind it was listed or taken as a home`
(for a reparse point other than a symlink or junction,
`user homes: /img/home is a reparse point other than a symlink or junction; nothing behind it was looked at`);
the link gets no row of its own (it is not a home), and no user name from
behind it appears in the outputs.

## Project discovery

Project-level artifacts (`CLAUDE.md`, `.claude/`, `.mcp.json`, `AGENTS.md`,
`.cursorrules`, `.aider.chat.history.md`, Crush's per-project
`.crush/crush.db`, the repository's [git metadata](#git-metadata), ...)
are collected from every directory that the agent files under
[Sources read](#sources-read) name, and from every `-p` directory.

### Sources read

| Agent | Where the project path is read from |
| --- | --- |
| Agent Zero | Editor (ACP) chats: `acp_cwd` and `acp_additional_directories` in `usr/chats/<chat id>/chat.json` under `agent-zero`, `agent-zero/<instance>` or `Desktop/agent-zero`; not read in a Docker volume. The path names a directory on the host that ran the editor. |
| Amp | History. |
| Antigravity | History, trusted workspaces, project cache, and the project files the CLI and the desktop app write in `~/.gemini/config/projects/` (their `file://` folder URLs). |
| Claude Code | History and project list, in `~/.claude` and `~/.claude-<name>` config homes. |
| Cline | Sessions and task history. |
| Codex | Session rollouts in `~/.codex/sessions` and `~/.codex/archived_sessions`; a `cwd` under the home's `Documents/Codex` (projectless output directories) or `.codex/worktrees` (the agent's own git worktrees, excluded) is skipped. |
| Continue | Sessions. |
| Copilot CLI | Session workspaces (`workspace.yaml` `cwd`) of sessions that have an `events.jsonl`. |
| Copilot Desktop | None of its own: its sessions are Copilot CLI session workspaces, and a `cwd` under the home's `.copilot/` (the app's chat directories and worktrees) is skipped there, as is the `cwd` of a session directory with no `events.jsonl` (a pool or probe session the app pre-created and never prompted, whose `cwd` on Windows is the app's install directory); the repositories it manages are in `data.db`, read only at analysis time. |
| Crush | Project list, `.local/share/crush/projects.json` and the Windows `AppData/Local/crush/projects.json`, whose `C:\` paths are used only by a run on Windows (see [Which paths are used](#which-paths-are-used)). |
| Cursor CLI | Chat and ACP session metadata. |
| Factory Droid | Sessions. |
| Gemini CLI | Project registry, trusted folders and project root markers. |
| Goose | Legacy session files, scheduled jobs' recipe directories, project files' working directories and the desktop app's recent directories. |
| Hermes | Checkpoint project records. |
| Kilo Code | Task indexes, the legacy JSON project store (`storage/project/*.json` `worktree`) and the project memory manifests (`memory/*/manifest.json` `canonical`) under `.local/share/kilo`. |
| Kiro CLI | Sessions and workspace roots. |
| Letta | Session index and local-backend transcripts. |
| Muse Code | Trusted projects (`.config/muse/trust.json`) and session logs (`workspace_root`). |
| nanobot | Workspace markers and config. |
| Open Interpreter | Rollouts in `sessions` and `archived_sessions`; a `cwd` under the home's `.openinterpreter/worktrees` is skipped. |
| OpenClaw | Workspace, working and agent directories (`workspace`, `cwd`, `agentDir`) from its JSON5 config and the legacy Clawdbot and Moltbot configs; `cwd` also names an MCP server's working directory. |
| OpenCode | The 1.x JSON project store (`.local/share/opencode/storage/project/*.json`, key `worktree`). |
| OpenHands | Workspaces and conversation metadata. |
| PearAI | Sessions. |
| pi | Session headers, trusted folders, crash log and experimental session metadata (which also cover little-coder). |
| Qwen Code | Chats. |
| Roo Code | Task indexes. |
| Tabby | `file://` repositories. |
| Twinny | The common directory of the files in each embeddings manifest. |
| VS Code family | Workspace storage, including the remote server data directories. |

### Which paths are used

- A referenced path is used only if it is absolute and names an existing
  directory that is not itself a home.
- In image mode it is looked up under the root.
- A `file://` URL has its percent escapes decoded, and a path read from a
  JSON or JSON5 string or key its `\uXXXX` escapes, before any other rule
  here ([Project discovery in `internals.md`](internals.md#project-discovery)
  has the exact rules).
- A drive-letter reference (`C:\proj`, `c:/proj`, `file:///c:/proj` or
  `file:///c%3A/proj`, also a JSON key or string such as `"C:\\proj"`)
  is used in image mode on every platform, whatever system the image is
  of: it becomes the same path under `-r`, the drive letter dropped, and
  each part of the path, up to the first link, is spelled as the disk
  holds it. So in a Linux or macOS image a `file:///C:/proj` URL names
  `proj` under the root, not a directory named `C:`. Run on Linux or
  macOS, on a disk that keeps case, a part that matches two entries
  differing only in case, neither with its own bytes, makes the reference
  unused.
- Run on Linux or macOS, every other reference must start with `/` and is
  used as written, an escaped slash (`\/`) undone, under the root in image
  mode; `/C:/proj` is a directory `C:` there, not a drive. A live run
  takes no reference as a drive, which names no place there: it skips
  drive paths and drive URLs, except a drive URL in a VS Code workspace or
  Tabby config, read as the path `/c:/...`, and one in the files searched
  for any quoted path or `file://` URL (the Antigravity, Kiro, Goose and
  Twinny sources), read as the path after the drive letter.
- Run on Windows, a live run uses a drive-letter reference on its own
  drive and ignores POSIX paths, which name no place there; in image mode
  it uses POSIX paths under the root, spelled as the disk holds them.

### What is taken from each project

From each project only the entries of the catalog's project table are
collected. Their
rows have as agent the catalog agent that owns the file (`claude-code` for
`.claude/` and `CLAUDE.md`, `aider` for `.aider.chat.history.md`, `little-coder`
for `.pi/approved-plan.md` inside pi's `.pi/`), or `project` for a file
several agents read (`AGENTS.md`, `AGENTS.override.md`, `AGENT.md`, `.agents/`,
`.mcp.json`, `.github/copilot-instructions.md`,
`.github/git-commit-instructions.md`, `.github/instructions/`, `SOUL.md`,
`USER.md`, and the [git metadata](#git-metadata) under `.git/`); `--list`
prints the table. Each row has `home` set to the project directory,
and the user whose state referenced it (the first one, when several did). `-p`
directories join the same list. Each gets as its user the owner of the home
it sits under, or none.

From a nanobot workspace outside `.nanobot*` the scheduled jobs
(`cron/jobs.json`), local triggers (`triggers/triggers.json`) and run
records (`cron/runs/`, `triggers/runs/`, each with the session key, the
prompt and the reply, outliving the session it ran in) are collected; the
trigger delivery queue (`triggers/inbox/`, `processing/`, `failed/`) is
not. The default workspace under `.nanobot/` is collected whole by the
home catalog.

Aider's transcript (`.aider.chat.history.md`, with its input and LLM
histories beside it) and Crush's session database (`.crush/crush.db`) live
only inside the project, so a project deleted before collection leaves
nothing under the home to recover those sessions from. The other agents in
[Secondary sources](timeline-output.md#secondary-sources) keep
their transcript store and its second copy under the home, or together in
the agent's Docker or Podman volume (Hermes, Letta, nanobot and Tabby have
Docker volume lines in the catalog), where both survive the project.

### Git metadata

The git metadata of each project, discovered or given with `-p`, is
collected under agent `project`. It says where the
project's code came from, where it may have been pushed, and when the
branches moved:

| Path under the project | What it holds |
| --- | --- |
| `.git/config` | The remotes, each with its fetch URL (`url`) and push URL (`pushurl`, when one is set), the branch tracking settings, and any repository-local `user.email` and credential helper. |
| `.git/HEAD` | The branch checked out at collection time (`ref: refs/heads/<name>`), or a commit hash when no branch is checked out. |
| `.git/FETCH_HEAD` | The branches the last fetch or pull brought in and the URL they came from. |
| `.git/refs/`, `.git/packed-refs` | The local branches, the remote-tracking branches (`refs/remotes/<remote>/`) and the tags, each with the commit it names. |
| `.git/logs/` | The reflog: one line per checkout, commit, merge, pull, reset and remote-tracking update, with the time, the name and email git recorded, and the old and new commit. |
| `.git/info/exclude` | The repository's own ignore patterns, kept outside the tree. Claude Code adds patterns for its project files here, so lines naming `claude` show it ran in the project; the user's global exclude file, where it adds a pattern too, is not collected ([Claude Code temp root and git excludes](#claude-code-temp-root-and-git-excludes)). |
| `.git/worktrees/` | One directory per linked worktree (a second checkout of the same repository): its `HEAD`, its `gitdir` file naming where that checkout is, and its own reflog under `logs/`. Each worktree's staging area (`index`, the `sharedindex.<hash>` files of split-index mode, and an `index.lock` left by an interrupted update) and its `modules/`, the submodule repositories checked out in that worktree, are excluded (`.git/worktrees/*/index`, `.git/worktrees/*/index.lock`, `.git/worktrees/*/sharedindex.*`, `.git/worktrees/*/modules`) and get a `skipped_excluded` row each. |

Nothing else under `.git/` is collected: the object store (`objects/`),
the index, `hooks/`, LFS objects (`lfs/`, Git Large File Storage) and
submodule repositories (`modules/`) match no line and have no manifest
row, like any other project file no line names. The object store and LFS
objects hold the repository's content, which can be large and which the
remote holds as well.

A checkout whose `.git` is a file rather than a directory, a linked
worktree or a submodule, gets none of these files: the file points at a
git directory elsewhere, which is not followed
([issue 234](https://github.com/seanthegeek/doubleagent/issues/234)).

A remote URL can carry credentials in its user part
(`https://<user>:<token>@<host>/<owner>/<repo>.git`). `.git/config` is
collected unflagged all the same, so `doubleagent collect --no-secrets`
keeps the remotes; check its `url` and `pushurl` values and redact that
part before sharing the collection. `doubleagent timeline --no-secrets`
replaces a URL's credentials in what it writes, and `doubleagent detect`
prints the remotes it finds, credentials included unless it is given
`--no-secrets` too.

### Project paths read only at analysis time

Project paths recorded only inside SQLite databases, or in rollouts
compressed with zstd, are not discovered during a collection run, so the
project files they name are collected only when another source or `-p`
names the project. The analysis commands read them from the collected
databases:

- Zed
- Goose
- OpenCode
- Kilo Code
- Kiro CLI
- Hermes `state.db` and `projects.db`
- OpenClaw `openclaw.sqlite`
- Tabby `ee/db.sqlite`
- Copilot Desktop `data.db` (`projects.main_repo_path`, `worktrees.path`
  and `workspace_checkout_bindings`: the repositories the app cloned under
  `.copilot/repos`, which are excluded)
- the PearAI Roo fork in `state.vscdb`
- Codex and Open Interpreter rollouts compressed with zstd
- CLAI 2.0 `sessions.db` (`conversations.metadata` key `workspace`), whose
  projects' `.clai` directories are collected only when another source or
  `-p` names the project

## Agents outside dot directories

Most agents keep their state in a dot directory. These keep some of it
elsewhere in the home; each entry says what the catalog collects there:

- **Agent Zero** lives in its install directory, and the catalog collects
  `~/agent-zero` and `~/Desktop/agent-zero`; it is also commonly deployed
  in containers (see [docker.md](docker.md)). On Windows the catalog also
  collects the A0 CLI connector's screen captures in
  `AppData/Local/Temp/_a0_connector`.
- **Local Deep Research** keeps its downloaded-document library in
  `~/Documents/LocalDeepResearch/Library`
  ([Document library in `research/local-deep-research.md`](../research/local-deep-research.md#document-library)).
  The catalog collects
  `~/Documents/LocalDeepResearch` but excludes the library, which gets one
  `skipped_excluded` row with its size. The reports are in the per-user
  database (`encrypted_databases/`) of its data directory, which is
  collected, and plaintext copies of them in `research_outputs/` there,
  written only when the `report.enable_file_backup` setting is on
  ([Per-user storage in `research/local-deep-research.md`](../research/local-deep-research.md#per-user-storage)).
  It is also commonly deployed in containers; see [docker.md](docker.md).
- **The OpenCode desktop app** keeps its data in `ai.opencode.desktop` (or
  `.beta`, `.dev`) under `Library/Application Support`, `AppData/Roaming`
  or `.config`; it is collected, and its V8 `compile-cache` and its `cli`
  copies of the OpenCode executable are excluded
  ([OpenCode desktop app in `research/opencode.md`](../research/opencode.md#opencode-desktop-app)).
- **Muse Code** keeps its launcher state beside the launcher; the table
  below says what is collected there.
- **Zed** creates the linked git worktrees of a thread beside the project
  (`<project parent>/worktrees/<name>/<project>`) and records them only in
  SQLite, so their project files are collected only when another source or
  `-p` names them.

What Agent Zero, Qwen Live and the other agents keep in the system temp
directory, or in a place the user or an environment variable chooses, is
in [What to copy by hand](#what-to-copy-by-hand).

### Muse Code

| Location | Collected |
| --- | --- |
| Linux and macOS, `~/.local/bin` | Only Muse's own dot files (`.local/bin/.muse-*`: `.muse-version`, `.muse-release-info.json`, `.muse-update-checked-at` and the like), since other tools share the directory. The launcher's transient update directory `.muse-update.XXXXXX/`, which holds a candidate binary during an update, is excluded and gets one `skipped_excluded` row with its size. The `muse-bin-<version>` binary next to them is not collected and leaves no manifest row. |
| Windows, `AppData/Local/Programs/muse` | The install directory whole. Its `muse-bin-<version>.exe` and staged `.muse-update.<pid>.exe` binaries are excluded, so their `skipped_excluded` rows record the installed version and size. |
| Anywhere else (`MUSE_INSTALL_DIR`) | Not collected. |

## What to copy by hand

No catalog line reaches these: they are outside every home, have no
fixed name, or are left out on purpose. Copy each by hand when it exists.
The system temp directory is `/tmp` or `$TMPDIR` on Linux, `$TMPDIR`
(under `/private/var/folders/.../T/`) on macOS, and `%TEMP%`, by default
`AppData/Local/Temp` in the profile, on Windows; where a row names a path,
that path is the one to look in.

| Agent | Location | What it holds | Detail |
| --- | --- | --- | --- |
| Claude Code | `/tmp/claude-<uid>` on Linux, `/private/tmp/claude-<uid>` on macOS (on Windows `AppData/Local/Temp/claude` is collected) | Session scratchpads, background task output and short-lived git snapshots of the project, and the Claude Desktop Code tab's shadow git state. | [Claude Code temp root](#claude-code-temp-root-and-git-excludes), [issue 163](https://github.com/seanthegeek/doubleagent/issues/163) |
| Claude Code | `/tmp/cc-socks/` on macOS | One socket per running CLI process, or one that did not end through `/exit`, named by its process ID; no data, so its listing is the evidence. | [Claude Code temp root](#claude-code-temp-root-and-git-excludes) |
| Claude Code | `~/.config/git/ignore` | The user's global git exclude file, where Claude Code adds `**/.claude/settings.local.json`. | [Claude Code temp root](#claude-code-temp-root-and-git-excludes) |
| Claude Code | `$XDG_CACHE_HOME/claude-cli-nodejs` on Linux, when `XDG_CACHE_HOME` was set | The CLI's per-project MCP server logs. | [Claude Code CLI cache directory](#claude-code-cli-cache-directory) |
| Claude Desktop | The directory `CLAUDE_USER_DATA_DIR` names, when it was set | The data directory and the logs. | [Claude Desktop data directories](#claude-desktop-data-directories) |
| Claude Desktop | `vm_bundles/claudevm.bundle/sessiondata.img` in the macOS data directory | Files a Cowork session wrote only inside its VM; excluded by default. Copy it (`cp -p`, then hash it) rather than collecting the bundle with `--full`. | [Cowork VM disks](#cowork-vm-disks) |
| ChatGPT desktop | The `.tmp<6 characters>` directories in `AppData/Local/Temp` on Windows | The scratch of the app's sandbox and plugins; they have no stable name. | [ChatGPT desktop data directories](#chatgpt-desktop-data-directories) |
| Cursor | `cursor-agent-logs-<uid>/` in `$TMPDIR` | The agent worker's session logs, `session-<time>-<pid>-1.log`, and a `latest.log` symlink. The worker rotates or removes them: on the macOS install they were gone within an hour. | [`research/cursor.md`](../research/cursor.md) |
| Cursor | `<user>-cursor-zsh/` in `$TMPDIR` | Copies of the user's `.zshrc`, `.zshenv`, `.zprofile` and `.zlogin` that the IDE's terminal uses for shell integration; like Codex's shell snapshots, they can hold any API key the login shell exports. | [`research/cursor.md`](../research/cursor.md) |
| Cursor | `AppData/Local/Temp/cursor-inno-updater-<epoch s>.log` on Windows | The updater's own log (4.9 MB on one install). | [`research/cursor.md`](../research/cursor.md) |
| Agent Zero | `_a0_connector/computer_use/<chat id>/` in the system temp directory on Linux and macOS (collected on Windows), or where `A0_COMPUTER_USE_HOST_ARTIFACT_ROOT` points | The A0 CLI connector's computer-use screen captures; older captures are deleted as new ones arrive. | [Host-side companions in `research/agent-zero.md`](../research/agent-zero.md#host-side-companions) |
| Agent Zero | `AppData/Local/agent-zero/wsl/Ubuntu` on Windows | The virtual disk of the WSL distribution the A0 Launcher (Agent Zero's instance manager) imports on a host without Docker Desktop, holding the Docker engine and the instances' named volumes; it stays after the launcher is uninstalled. `doubleagent collect` does not open it: collect the volumes from inside the distribution as for [Docker Desktop](docker.md#docker-desktop). | [Host-side companions in `research/agent-zero.md`](../research/agent-zero.md#host-side-companions) |
| ShellGPT | `/tmp/chat_cache` on Linux, `chat_cache` under `/var/folders/.../T` on macOS, `shell_gpt/chat_cache` in either temp directory for an install made before 0.9.0, or the `CHAT_CACHE_PATH` that `.sgptrc` names (on Windows `AppData/Local/Temp/chat_cache` and the pre-0.9.0 `AppData/Local/Temp/shell_gpt` are collected) | The chat history. | [Chat history and response cache in `research/shellgpt.md`](../research/shellgpt.md#chat-history-and-response-cache) |
| ShellGPT | The `CACHE_PATH` that `.sgptrc` names (on Windows by default `AppData/Local/Temp/cache`, a name too common to collect) | The response cache. | [Chat history and response cache in `research/shellgpt.md`](../research/shellgpt.md#chat-history-and-response-cache) |
| OpenCode | `/tmp/opencode` on Linux, `opencode` under `/var/folders` on macOS (on Windows `AppData/Local/Temp/opencode` is collected) | The temp root OpenCode 2.0 tells the model to write its temporary files to. | [Scratch directories in `research/opencode.md`](../research/opencode.md#scratch-directories) |
| Kilo Code | `kilo/` in the system temp directory, every platform | The temporary directory of every command its sandbox confines, and `remote-attachments/<session>/`, files Kilo Cloud sends over remote control, removed when the session's remote handling ends: copy it while a remote session is live. | [Scratch directories in `research/kilo-code.md`](../research/kilo-code.md#scratch-directories) |
| Atlarix | `atlarix-scratch/<slug>/` and `atlarix-headless-ud-<random>` in the system temp directory, every platform | A temporary directory per project for the shell commands its agent runs, and the data directory of an unattended `atlarix run` started without `ATLARIX_USER_DATA_DIR`. | [Scratch directories in `research/atlarix.md`](../research/atlarix.md#scratch-directories) |
| Gemini CLI | `gemini-client-error-<type>-<timestamp>.json` in the system temp directory, every platform | The error and the conversation history sent with a model request that failed. | [Per-user storage in `research/gemini-cli.md`](../research/gemini-cli.md#per-user-storage) |
| Gemini CLI | `gemini/ide/gemini-ide-server-<parent pid>-<port>.json` in the system temp directory, every platform | Written by the VS Code companion extension: the port, the workspace path and a per-run auth token. | [Per-user storage in `research/gemini-cli.md`](../research/gemini-cli.md#per-user-storage) |
| Gemini CLI | The session's working directory (`/chat share`) or the path given (`/export-session <path>`) | `gemini-conversation-<epoch ms>.json` or `.md` from `/chat share`, and the JSON file `/export-session` writes. | [Parser plan in `research/gemini-cli.md`](../research/gemini-cli.md#parser-plan) |
| Qwen Code | The directory `qwen serve --managed-data-dir` named, when it is outside `~/.qwen` (by default `~/.qwen/managed-local/`, collected) | The managed local mode's data: `state.json` with the service's tokens and signing keys, its logs, the embedded database and the workers' own `.qwen` layout. | [Managed local mode in `research/qwen-code.md`](../research/qwen-code.md#managed-local-mode) |
| Qwen Live | `qwen-live-monitor-debug/` in `$TMPDIR` (macOS, the only platform its Live Host app runs on) | With `--debug`, each request its visual monitors send to the model: the request and response JSON, the screen or camera frames and the microphone audio. | [Per-user storage in `research/qwen-live.md`](../research/qwen-live.md#per-user-storage) |
| Qwen Live | Where `QWEN_LIVE_DATA_DIR` (the whole data directory), a `memory.dir` setting in `~/.qwen-live/config.json` (the memory libraries), `QWEN_LIVE_DISCOVERY_DIR` or a `discoveryDir` setting (the discovery record otherwise in `~/.qwen/live`), or `QWEN_RUNTIME_DIR` or `advanced.runtimeOutputDir` (the runtime base under whose `live/` `qwen serve` writes a second discovery record) points | The moved state. Each discovery record holds the daemon's bearer token, and no secret glob reaches a moved one. | [Per-user storage in `research/qwen-live.md`](../research/qwen-live.md#per-user-storage) |
| Roo Code | `roo-cli-<epoch ms>-<random>` in the system temp directory, every platform | The whole storage, tasks included, of a `roo --ephemeral` CLI, removed when the CLI exits, so it survives only a CLI killed before its cleanup ran. | [CLI ephemeral storage in `research/roo-code.md`](../research/roo-code.md#cli-ephemeral-storage) |
| Zed | `$TMPDIR/zed-agent-terminal-<random>` on macOS | The temp directory of an agent thread whose terminal runs in the OS sandbox, kept until the thread is deleted; the thread's record in the collected `threads.db` names it. | [Scratch directories in `research/zed.md`](../research/zed.md#scratch-directories) |
| Ollama | `ollama-codex-models-*` in the system temp directory | A copy of `~/.codex/auth.json`, the Codex sign-in, that `ollama launch chatgpt` makes while it lists Codex's models and that a crash or a kill leaves behind. | [Credentials in `research/codex-cli.md`](../research/codex-cli.md#credentials) |
| Ollama | `models/manifests` in a Docker Ollama volume's `_data` | Which models were pulled and when; the volume's `models` exclusion takes it with the weights. | [Default exclusions](#default-exclusions) |
| Muse Code | The directory `MUSE_INSTALL_DIR` names on Windows, when it was set | The launcher's install directory, otherwise collected from `AppData/Local/Programs/muse`. | [Muse Code](#muse-code) |
| Muse Code | The registry key `HKLM\SOFTWARE\Policies\Muse` on Windows; `.enterprise-defaults.json` and `enterprise-policy.json`, read as `/Library/Application Support/muse/` on macOS; the Linux location is not known | The enterprise policy, which is system-wide. | [System-wide locations in `research/muse-code.md`](../research/muse-code.md#system-wide-locations) |
| Muse Code | The elevated shell-sandbox setup root under `%ProgramData%` on Windows | System-wide sandbox setup. | [System-wide locations in `research/muse-code.md`](../research/muse-code.md#system-wide-locations) |
| OpenClaw | The `archive_path` column of the `backup_runs` table in the collected `state/openclaw.sqlite`, one row per backup attempt. An archive made without `--output` goes to the working directory it was run from (the home when that directory is inside the state tree); a repository is wherever `--repository` pointed | `openclaw backup create` archives (`.tar.gz` archives of OpenClaw's state and configuration and, unless `--no-include-workspace` was passed, the workspace), `openclaw backup sqlite create` snapshot repositories and `openclaw backup git` repositories, local copies of what may also have been uploaded offsite or pushed to a Git remote. | [Other stores in `research/openclaw.md`](../research/openclaw.md#other-stores) |
| Codex CLI | The directory `codex cloud` was started from; nothing under `~/.codex` records it | `error.log`, appended to by `codex cloud` (which starts a task on OpenAI's servers), with one `new_task: created id=<task id>` line per task it created. | [Parser plan in `research/codex-cli.md`](../research/codex-cli.md#parser-plan) |
| Continue | `~/.continue` (collected) unless the user picked a folder or set `outputDir` | `<YYYYMMDDTHHMMSS>_session.md`, a Markdown copy of a chat written by `/share` or the history page's share button. | [Other stores in `research/continue.md`](../research/continue.md#other-stores) |

The state some agent frameworks and self-hosted platforms keep in a
project or a database is in
[Agent frameworks and self-hosted platforms](#agent-frameworks-and-self-hosted-platforms),
a store an environment variable moved in
[Collect the moved store](relocation.md#collect-the-moved-store), and the
volumes inside Docker Desktop's virtual machine disk in
[Docker Desktop](docker.md#docker-desktop).

## Agent frameworks and self-hosted platforms

Agent frameworks are libraries inside someone else's application, so most
write nothing to a fixed place in the home; the catalog covers the ones
that do (AutoGen Studio, CrewAI, CAMEL, MetaGPT, the Pydantic AI CLIs, the
legacy Open Interpreter Python tool) and the self-hosted platforms Dify,
Flowise, Langflow and n8n, in the home and in their Docker volumes (see
[docker.md](docker.md)). Why each framework is or is not in the
catalog: [`research/frameworks.md`](../research/frameworks.md).

Some of their state has no fixed home-relative name and is not collected.
Copy it by hand when the framework was in use:

| Framework | State not collected | Where to look |
| --- | --- | --- |
| TaskWeaver | Session transcripts and prompt logs (`workspace/sessions/<id>/`), logs, and `taskweaver_config.json`, which holds the LLM API key. | The project directory: the directory holding `taskweaver_config.json`, which TaskWeaver finds by walking up from where it was started. Nothing under the home records it. |
| LangGraph | `langgraph dev` runs, threads and checkpoints, as Python pickles in `.langgraph_api/`; `langgraph up` keeps them in PostgreSQL. | `.langgraph_api/` in the project directory; the Docker volume `<project dir name>_langgraph-data`, a PostgreSQL data directory, which is recorded as `skipped_unmatched_volume`. Never unpickle the files to read them. |
| Dify | The PostgreSQL database with conversations, messages and agent tool calls, uploaded files, tenant RSA keys and `docker/.env` (`SECRET_KEY`). | The bind mounts under `docker/volumes/` beside Dify's compose file, in wherever Dify was cloned. Only its two agent sandbox named volumes and the `difyctl` config are collected. |
| Langflow (pip or uv install) | `langflow.db` (`langflow-pre.db` for a pre-release), with messages, run history and encrypted credentials. | The installed package directory, `site-packages/langflow/`, inside the virtual environment Langflow runs from, unless the `database_url` or `save_db_in_config_dir` setting moved it (the second puts it in the collected config directory). Langflow Desktop's database is under `.langflow/data` or `AppData/Roaming/com.LangflowDesktop` and is collected. |
| CrewAI (Linux and macOS) | Opt-in agent memory (`memory/`) and knowledge stores (Chroma, `qdrant/`). | The directory that holds a collected `latest_kickoff_task_outputs.db`, which is named after the project folder (`~/.local/share/<project>`, `~/Library/Application Support/<project>`). Only CrewAI's own files in it are collected, because the directory name is not fixed. On Windows the whole `AppData/Local/CrewAI` directory is collected. |
| CrewAI (project files) | A project's `.crewai/` (`last_run.json`, the mark that a run's trace reached AMP, CrewAI's hosted service; `last_eval.json`; `eval_project_state.json`) when no other source names the project, and its opt-in `.checkpoints/` always. | The directory a crew was run from. CrewAI records no project path, so `.crewai/` is collected only from a project that another agent's state or `-p` names; `.checkpoints/` is too generic a name for the project catalog. |
| IntentKit | Agent state in PostgreSQL, Redis and RustFS. It is not in the catalog, because it runs no tools on the host. | Its Compose named volumes, such as `intentkit_postgres_data`, recorded as `skipped_unmatched_volume`, and `.env` in its checkout. |
| CyberStrikeAI | The AI penetration-testing platform's records: `data/conversations.db` (with `-wal` and `-shm`), holding conversations, messages, tool runs with their output, and the sessions and tasks of its built-in command-and-control (C2) server; the agent's session files under `data/pi-sessions/`; `config.yaml` and `config.yaml.backup`, which hold the model API keys; the diagnostic logs under `log/`; and the built implants, uploads and downloads under `tmp/c2/`. `collect` cannot reach any of it. | The install folder, where the repository was cloned and the server started, unless the `-config` flag or settings in `config.yaml` (such as `database.path`) moved them. Nothing under the home records it; `~/.cyberstrike/venvs/` holds only Python packages. See [`research/offensive-frameworks/cyberstrikeai.md`](../research/offensive-frameworks/cyberstrikeai.md) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| ARTEMIS | The AI penetration-testing supervisor's run folder, `./logs/supervisor_session_<UTC epoch seconds>/`: `supervisor.log`, `session_metadata.json` with the task's targets and scope, one `supervisor_iteration_NNN.json` per iteration of the supervisor, `vulnerabilities_found.log`, each sub-agent's `workspaces/<instance id>/` and the triage agents' `triage_instances/`. `collect` cannot reach it. The sub-agents are Codex builds whose session transcripts go to `~/.codex/sessions/`, which the `codex-cli` catalog lines already collect, or to `sessions/` under `$CODEX_HOME` when that variable is set and not empty; the catalog's relocation table holds `CODEX_HOME` for `codex-cli`, so `collect` looks for that variable in startup files. Under `run_docker.sh` they go to `/root/.codex/sessions/` inside the container's writable layer, which stays on disk until the stopped container is removed (inference: `CODEX_HOME` is set nowhere in the repository). | `logs/` under the folder the supervisor was started in, or the folder `--resume-dir` named; `run_docker.sh` bind-mounts the same `./logs` and, in OpenRouter mode, `~/.codex/config.toml` read-only, and no other folder. Nothing under the home records the folder. See [`research/offensive-frameworks/artemis.md`](../research/offensive-frameworks/artemis.md) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| Villager | The task planner's records of its structured model calls, `dataset_output/<uuid>.sharegpt.json` (and `dataset_output/backup/failed_<uuid>.json` for a failed write), and the task graph `<task id>.mermaid`. `collect` cannot reach them. | The folder `villager serve` was started in. Nothing under the home records it. See [`research/offensive-frameworks/villager.md`](../research/offensive-frameworks/villager.md) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| ARTEX | A consistent copy of its PostgreSQL database: the collected cluster volumes ([Docker volumes](docker.md)) are the cluster's files, copied from a running database, which the analysis commands cannot read; an install folder that is not a folder directly in a home whose name starts `ARTEX` or `scopeweaver`; in the install folder, `docker-compose.yml`, whose `image:` line names the server image, the self-update files beside the server binary, `<binary>.new`, `<binary>.new.sha256`, `<binary>.old` (on Windows `.new.exe`, `.new.exe.sha256` and `.old.exe`) and `<binary>.upgrade.json` ([`selfupdate.go:66-77`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/selfupdate/selfupdate.go#L66-L77)); the BaaRai fork's egress proxy logs in `egress-guard/logs/` beside its `docker-compose.egress.yml` ([`docker-compose.egress.yml:33`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.egress.yml#L33)), its Ghidra projects in the Compose volume `ghidra-data` ([`docker-compose.ghidra.yml:30`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.ghidra.yml#L30), [`docker-compose.ghidra.yml:60`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.ghidra.yml#L60)), and the data volume claim of its Kubernetes deployment ([`kube.go:613`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/sandbox/kube.go#L613), [`kube.go:673`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/sandbox/kube.go#L673)); the containers' writable layers, which hold ARTEX 0.3.15's `jwt.key` under its Compose file; and the volumes of a Docker Desktop install, inside its virtual machine ([Docker Desktop](docker.md#docker-desktop)). | A logical export of the database (a `pg_dump` of the database `artex`, or of the one `POSTGRES_DB` names, run in the database's container), or on a disk image the collected cluster opened with PostgreSQL of the major version in its `PG_VERSION`; the install folder; `docker cp` or `docker export` of each container, running or stopped. See [Install folder in `research/artex.md`](../research/artex.md#install-folder), [Docker volumes in `research/artex.md`](../research/artex.md#docker-volumes) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| CAI | The session transcripts `logs/cai_*.jsonl` and the `logs/last` link that releases up to 0.5.10 write; the `.env` that `/api` and `/settings` write, which holds `ALIAS_API_KEY`, with its `.env.backup` copies; the host workspace of 0.5.10; the scratch folders under the system temporary directory, such as a parallel run's `cai_parallel_*/` with its MCP settings; and a `/virtualization` container's own files. Its `~/.cai` and the continuous-ops unit are collected. | The folder `cai` was started from, and the system temporary directory. Nothing under the home records the start folder. See [Project-local files in `research/cai.md`](../research/cai.md#project-local-files) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| Cairn | The database of a Compose install, `<clone>/datas/cairn/cairn.db`, and `dispatch.yaml`, which holds the model keys; each `cairn-dispatch-*` worker container's layer, with the coding agents' own transcripts, `/tmp/cairn-pi/` and `/tmp/cairn-prompts/`; and in local mode, the project folders under `workspace_root` and `/tmp/cairn-pi/` and `/tmp/cairn-prompts/` on the host. `~/.local/share/cairn` of a server run by hand is collected. | The folder Cairn was cloned into; `docker cp` or `docker export` of each worker container, running or stopped; the folder the dispatcher was started in. See [Install folder and Compose bind mount in `research/cairn.md`](../research/cairn.md#install-folder-and-compose-bind-mount) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| Decepticon | Every volume of a stack whose Compose project is not named `decepticon*`, recorded as `skipped_unmatched_volume` (such a stack's transcript volume holds `.langgraph_ops.pckl`); the Neo4j servers' log volumes `decepticon_neo4j_logs` and `decepticon_bhce_neo4j_logs`; the containers' own writable layers: the sandbox's `/tmp`, `/root` and `/conversation_history`, the `langgraph` container's `/root/.decepticon` (its `mcp-servers.json`, `references/` and `cache/`) and every container's `json-file` log; the launcher `~/.local/bin/decepticon`; the ATT&CK bundle under `~/.cache/skillogy/`; `.langgraph_api/` in the folder `langgraph dev` was run from in a source checkout; the volume `decepticon_sliver_data`, a Sliver C2 server's state, and `<project>_havoc-data` (`decepticon_havoc-data` under the launcher's project name), a Havoc C2 server's state that no shipped command starts, both described on the pages of those frameworks; the subscription token files `~/.config/gemini/tokens.json`, `~/.config/copilot/tokens.json`, `~/.config/grok/tokens.json` and `~/.config/perplexity/tokens.json`, and the legacy `~/.config/anthropic/q/tokens.json`; and, under Docker, the default engine, the OpenShell gateway's data folder `/var/lib/openshell` on the host, which holds its private signing key `tls/jwt/signing.pem` and its database `gateway.db`, outside every home. `~/.decepticon`, `~/decepticon-workspace-backup`, the operations daemon's systemd unit or launch agent, and the `decepticon*_langgraph_data`, `decepticon*_postgres_data` and `decepticon*_neo4j_data` volumes are collected. | The host's Docker volumes; `docker cp` or `docker export` of each container, running or stopped; a source checkout's working folder; `/var/lib/openshell`. See [Docker volumes in `research/decepticon.md`](../research/decepticon.md#docker-volumes) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| PentAGI | A consistent copy of its PostgreSQL database: the collected `*pentagi-postgres-data` volume is the cluster's files, copied from a running database, which the analysis commands cannot read; the install folder's `.env`, which holds every key the server reads, its earlier copies `.bak/.env.<YYYYMMDDHHMMSS>`, the installer's staged settings `.state/.env.state` and its log `log.json`; the volumes `<project>_pentagi-ssl` and `<project>_scraper-ssl`, and those of the optional Langfuse stack (a second copy of every conversation when Langfuse is on), observability stack and Graphiti; the data folder and the workers' `/work` folders when `PENTAGI_DATA_DIR` or `DOCKER_WORK_DIR` makes them host folders; the containers' writable layers and `json-file` logs; and every volume inside Docker Desktop's virtual machine on macOS and Windows. | A logical export of the database (a `pg_dump` of `pentagidb`, or of the database `PENTAGI_POSTGRES_DB` names, through the `pgvector` container), or on a disk image the collected cluster opened with PostgreSQL of the major version in its `PG_VERSION`; the folder PentAGI was installed in; `docker cp` or `docker export` of each container, running or stopped. See [Docker volumes in `research/pentagi.md`](../research/pentagi.md#docker-volumes), [Install folder in `research/pentagi.md`](../research/pentagi.md#install-folder) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| Pentest Swarm AI | Each scan's audit trail `audit.jsonl` and its reports (`.md`, `.json`, `.html`, `.sarif`, proof-of-concept scripts) in the `--output` folder, `./reports` by default; a `config.yaml` with the API key that `config init` writes in the folder it was run from; and `/etc/pentestswarm/config.yaml`. The keys in the operating system's secret store, service `pentestswarm`, are not files. `~/.pentestswarm` and the `pentestswarm` configuration folder are collected. | The folder `pentestswarm` was run from. Nothing under the home records it. See [Project-local files in `research/pentest-swarm-ai.md`](../research/pentest-swarm-ai.md#project-local-files) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| Strix | A run's `strix_runs/<run name>/` (with the SQLite `.state/agents.db` holding every agent's conversation) when it was started outside the home in a folder no other source names; the sandbox container, removed at the end of a normal run; and the cloned repositories and staged API specs under the system temporary directory. `~/.strix` is collected. | `strix_runs/` under the folder `strix` was started from. Nothing under the home records it. See [Run folders in `research/strix.md`](../research/strix.md#run-folders) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |
| Xalgorix | `/etc/xalgorix.env`, the first settings file read, which can hold every key, unless it sets `XALGORIX_DATA_DIR` or `XALGORIX_WORKSPACE` (it is then collected as a startup file); the systemd unit `/etc/systemd/system/xalgorix.service`; the logs `/tmp/xalgorix.log` and `/tmp/xalgorix-crash.log`; the large responses kept as `/tmp/send_request_*.txt`; a Helm install's persistent volume claim; and in a container, `/root/.xalgorix.env` in the container's own layer, which holds the settings saved since the container started. `~/.xalgorix`, `~/.xalgorix.env`, `~/xalgorix-data` and the `xalgorix-data` volume are collected. | Those fixed paths on the host; the cluster's storage for Helm. See [Outside the home in `research/xalgorix.md`](../research/xalgorix.md#outside-the-home) and [issue 785](https://github.com/seanthegeek/doubleagent/issues/785). |

## Remote development servers

Remote development state is collected: `~/.vscode-server`,
`~/.cursor-server`, `~/.windsurf-server`, `~/.devin-server` and
`~/.kiro-server` keep the same `User` layout as the desktop editor, on the
WSL or SSH host rather than the workstation.

## Host state is not collected

`doubleagent collect` takes files from disk only. Running processes,
process environments, logged-in users, network connections, services and
scheduled tasks are not captured: DoubleAgent supplements an EDR (the
endpoint detection and response agent a responder already has on the
host), which records that host state. The host name is in the `hostname`
field of `collection.json`.

## Default exclusions

Large, low-value subtrees are skipped by default but still recorded in the
manifest with status `skipped_excluded` and their on-disk size, so the
manifest shows what was there. Pass `--full` to collect them. Skipped
by default:

- model weights
- Electron and editor caches
- extension and daemon binaries
- embedding indexes
- shadow git checkpoints
- agent worktrees, in a home and inside a project: `.claude/worktrees`,
  `.codex/worktrees`, `.gemini/worktrees` (Gemini CLI's `--worktree`),
  `.qwen/worktrees` (Qwen Code's `enter_worktree`), `.kilo/worktrees` and
  the others `--list` prints
- git clones of plugin marketplaces
- Claude Desktop's Cowork VM disk bundle (see [Cowork VM disks](#cowork-vm-disks))

Ollama's model weights are excluded as `.ollama/models/blobs` only, so the
rest of `.ollama/models` is collected: the small JSON manifests under
`models/manifests/<registry>/<namespace>/<model>/<tag>`, whose names and
pre-copy times record which models were pulled and when, and the per-blob
metadata files under `models/metadata`. In a Docker volume the exclusion
is `models` relative to the volume's root, which also covers Tabby, Hermes and
Local Deep Research volumes, where `models` holds model weights. It stays
whole, so a Docker Ollama volume's `models/manifests` is not collected;
when the pulled models matter, copy `models/manifests` from the volume's
`_data` by hand, or pass `--full`, which also takes the weights.

Hermes' quick snapshots under `state-snapshots/<id>/` are collected:
each holds an older complete copy of `state.db`, which may be the only
record of a session Hermes later pruned or deleted, and Hermes keeps at
most 20 of them (one after a `hermes update`), so their size is bounded by
the database's. The `.env`, `auth.json` and pairing files inside a
snapshot are flagged as secrets, as their originals are, also in a Hermes
Docker or Podman volume. Hermes' zip backups under `backups/` stay
excluded. The facts are in
[Transcript stores in `research/hermes.md`](../research/hermes.md#transcript-stores).

Claude Code's `.claude/paste-cache/` is collected. It holds the text of each
long pasted prompt as `<hash>.txt`, which `history.jsonl` names only by
that hash, so once the transcript is gone it is the only copy of the
text. `.claude/plugins/plugin-directory-cache*`, a downloaded copy of the
plugin directory, is excluded.

OpenClaw's exclusions name top-level directories of `~/.openclaw` and
the legacy `~/.clawdbot` and `~/.moltbot`: `dev`, `git`, `npm`,
`npm-runtime`, `tmp` and `tools` (managed checkouts, packages, temporary
files and downloaded runtimes, which `openclaw backup` also skips),
`worktrees`, `plugin-skills`, `sandbox/skills-workspaces` and
`cache/control-ui-assets`. They match only at the top, so a `tmp` or
`tools` directory inside an agent workspace (`workspace/`,
`workspace-<agentId>/`) or a skill is collected. A profile's
`~/.openclaw-<profile>` has no `dev`, `git`, `npm`, `npm-runtime`, `tmp`,
`tools` or `worktrees` exclusion, since the `*` of `.openclaw-*` crosses
`/` and would prune those names inside the profile's workspace too: they
are collected, however large. Its other exclusions (`--list` names them)
match at any depth below the profile directory. The Gateway's clones of
repositories added from a remote URL, `projects/<16 hex>/<name>`, are
excluded by the clone directory's name alone, so anything else under
`projects/` is collected; which repository each clone is stays in the
`projects` table of the collected `state/openclaw.sqlite`.

## Credentials

Credential files are collected by default and flagged `secret: true`, since
they show which account an agent acted as. Use `--no-secrets` to leave them
out; they are then recorded with status `skipped_secret`. Run `--list` for
the full pattern list.

- **OAuth tokens and keys:** `~/.claude/.credentials.json`,
  `~/.codex/auth.json`, `~/.gemini/gemini-credentials.json`,
  `~/.cursor/auth.json`, `~/.copilot/config.json`,
  `~/.cline/data/settings/providers.json`,
  `~/.local/share/opencode/auth.json`, OpenCode's `service.json` (the
  background server's password) in `~/.config/opencode` and
  `~/.local/state/opencode`, also their temporary
  `service.json.<pid>.tmp` and `service.json.<id>.tmp` copies, the terminal
  handoff `service.json.pty-handoff` and its temporary copy, the terminal daemon's
  `~/.local/state/opencode/pty/<instance id>/service.json` (a socket token),
  `~/.config/goose/secrets.yaml`,
  `~/.factory/auth.v2.*`, ...
- **Config files that commonly embed API keys or MCP server environments:**
  Continue's `config.yaml`, Zed's `settings.json`, Crush's `crush.json`,
  Claude Code's `.claude.json`, Claude Desktop's
  `claude_desktop_config.json`, Kiro powers' `mcp.json`; also Claude
  Code's and Gemini CLI's `settings.json` in the home and
  in a project, a project's `.mcp.json`, `.vscode/mcp.json` and root
  `opencode.json`, Hermes' `config.yaml` in a home, profile or volume, the
  MCP settings files of Antigravity, Cline and little-coder in the home and
  Langflow's in the home and in a volume, those of Amp, Roo Code, Factory
  Droid, Kiro, Copilot CLI and CLAI in the home and in a project, a
  project's Crush `crushrc`, `.crushrc`, `crush.json` and `.crush.json`, and
  Ollama's copies of other agents' settings files (`backup/` and the Muse
  `settings.json` copy) in the home and in a volume; OpenCode's
  `~/.config/opencode/cli.json`, whose terminal UI plugin options can hold
  a key; and Goose's `config.yaml`, its `config.tmp` save copy, the
  `mcp-config-*.json` files of its Claude Code provider and the
  `diagnostics_<YYYYMMDD>_<n>.json` export in a project, which holds
  `config.yaml` up to 256 KiB.
- **Desktop backend secrets:** the Goose desktop app's `settings.json`,
  which holds the shared secret of an external backend server.
- **Electron `Local State` files** that hold the key for encrypted token
  caches.
- **Desktop connection files:** the Hermes desktop app's `connection.json`
  and `connections.json`, which hold a remote gateway's token, encrypted
  with the operating system's key store or in plain text when that
  encryption is turned off.
- **Qwen Code's daemon and managed local mode:** the Agent Host registration
  `~/.qwen/agent-hosts/<sha256>.json` (a host id and secret), the managed
  local mode's `~/.qwen/managed-local/state.json` (its service tokens and
  signing keys) and the settings, token and session registry files its
  worker processes write under `~/.qwen/managed-local/worker-home/`, and
  the `settings.json.corrupted` and `settings.json.write-<random>/settings.json.orig`
  copies Qwen Code leaves beside a settings file. A managed data directory
  moved with `qwen serve --managed-data-dir` outside `~/.qwen` is not
  collected.
- **Qwen Live:** `~/.qwen-live/config.json`
  and the `config.json.tmp` and `config.json.<uuid>.tmp` copies written
  while saving it (the DashScope key, backend tokens and environments), and
  the discovery record `~/.qwen/live/daemon.json` with its
  `.daemon.<pid>.<uuid>.tmp` copy, which hold the running voice daemon's
  bearer token and are attributed to `qwen-code`.
- **Running-session registries:** Qwen Code's `~/.qwen/sessions/<pid>.json`
  (or `<pid>-<8 hex>.json`), one per running session, whose `ipcToken`
  admits a connection to that session's socket; the file is deleted when
  the session exits, so only a collection taken while one runs, or after a
  crash, holds it.
- **Claude Code's session daemon and `.claude.json` backups:**
  `.claude/daemon/control.key` and `pipe.key`, raw keys
  for the local connection to the daemon that keeps sessions running in
  the background, and `.claude/daemon/roster.json`, which holds each
  worker's terminal and attach auth values; and
  `.claude/backups/.claude.json.backup.<epoch ms>`, the dated copies of
  `.claude.json` Claude Code writes at start and exit, and the
  `.claude.json.corrupted.<timestamp>` copy it keeps of a config it could
  not parse (the glob is `.claude/backups/.claude.json.*`), each with the same
  account and MCP server settings as the flagged `.claude.json`, as do the
  older `.claude.json.backup*` files beside `.claude.json` in the home or
  a `~/.claude-<name>` config home.
- **Claude Code's connection files for a running process**, in the home
  and in a `~/.claude-<name>` config home:
  `.claude/ide/<port>.lock`, which an editor extension's session writes
  with the `authToken` an editor needs to connect to it, and
  `.claude/bridge-spawn/<id>/mcp.json`, which a Remote Control bridge
  (`claude remote-control`, which lets the user start and drive sessions
  on the host from claude.ai or the Claude mobile app) writes with the
  address and session-bound
  headers of its remote MCP server. Each is removed when its process
  exits, so only a collection taken while one runs, or after a crash,
  holds it.
- **Databases flagged whole:** Kilo Code's `kilo.db` and OpenCode's
  `opencode.db`, which embed tokens in their `account` and `credential`
  tables.

On macOS a Claude Code CLI started from a terminal in the logged-in
desktop session keeps its sign-in in the login keychain (a generic
password with service `Claude Code-credentials` and the macOS user name as
account) and writes no `.credentials.json`. `doubleagent collect` does not
read the keychain, so such a user's collection holds no Claude Code token,
only the account details in `.claude.json` and its backups. A CLI started
over ssh cannot reach the login keychain and writes
`~/.claude/.credentials.json` instead.

The GitHub CLI's `hosts.yml` (`~/.config/gh/` on macOS and Linux,
`AppData/Roaming/GitHub CLI/` on Windows) is collected as `shared` and
flagged `secret: true`, since several agents, Claude Code and Copilot
among them, act on GitHub through `gh`. It names the GitHub login used,
which matters when work was pushed to a personal account, and holds the
token itself only when `gh` could not reach the OS credential store, as
from an SSH session on macOS; otherwise the token is a keychain item of
service `gh:github.com`. `config.yml` beside it holds only preferences and
is not collected.

Some files mix credentials with evidence, so they are collected unflagged,
and `--no-secrets` keeps them. Redact these keys before sharing the
collection:

| File | Keys to redact |
| --- | --- |
| Cursor's and Windsurf's `state.vscdb`, which also holds the chat history | `cursorAuth/*` and `windsurfAuthStatus`; in Cursor's `ItemTable` also the `secret://` entries, the editor's secret storage, which holds the agent worker's API key, and the `mcpOAuth.secret.*` entries, which hold an MCP server's OAuth tokens, PKCE code verifier (the one-time proof of a sign-in in progress) and client secret, encrypted with the operating system's key store. |
| Agent Zero's `chat.json` of each Telegram chat, which holds a copy of the Telegram bot's configuration | `data.telegram_bot_cfg.token` and `data.telegram_bot_cfg.webhook_secret`, and `api_key` inside `data.chat_model_override`, which a model chosen for one chat from the A0 CLI connector can carry. |
| Roo Code up to 3.53.0: the `RooVeterinaryInc.roo-cline` row of an editor's `User/workspaceStorage/<hash>/state.vscdb`, and the CLI's `.vscode-mock/workspace-storage/<hash>/workspace-state.json`, which hold a retry queue of failed Roo Code Cloud uploads | `roo.retryQueue[].options.headers.Authorization`, a bearer token. |
| The VS Code family's `User/settings.json`, which holds every editor setting | `twinny.githubToken`, the `env` values of `twinny.chatToolsMcpServers` entries, and the `headers` and `env` values of `cody.mcpServers` entries. |
| A project's `.git/config` | A token inside a remote URL; see [Git metadata](#git-metadata). |

Agent Zero's WhatsApp bridge login state, `tmp/whatsapp/session/` of the
install directory, is flagged `secret: true`: whoever holds it can act as
the account's linked device. The same Roo Code releases' CLI saved its
cloud token in `~/.roo/cli-credentials.json`, which is flagged. The copy of
the Codex sign-in that `ollama launch chatgpt` can leave in the system
temp directory, `ollama-codex-models-*`, is outside every home; copy it by
hand ([What to copy by hand](#what-to-copy-by-hand)).

## Pattern matching

Exclusion and credential patterns are matched relative to the directory
being collected, and `*` in them crosses `/`. An exclusion wins over a
credential pattern. The patterns are matched as patterns wherever the
run starts from: they are never expanded against its working directory.

- **Base:** a home, a discovered project or a Docker volume's `_data`. The
  same `.claude/worktrees` pattern therefore prunes both
  `~/.claude/worktrees` and a project's `.claude/worktrees`.
- **Matched paths:** a path a catalog entry matches is tested as well as
  every path under it, a file as well as a directory. A matched file that
  an exclusion covers (a file `.local/bin/.muse-update.<suffix>`, which
  the catalog line `.local/bin/.muse-*` and the exclusion
  `.local/bin/.muse-update.*` both match) gets one `skipped_excluded` row
  with its size, and the inventory does not count it.
- **Case:** every pattern ignores ASCII case on every platform
  ([Case variants](#case-variants)), so an exclusion written with a capital
  (`*/Goose/Cache`) also prunes a lower-case directory of that name. A
  `volume|` exclusion such as `library` applies only in a Docker volume, so
  it never prunes a Mac home's `~/Library`.
- **Classes:** `[...]` classes and `[!...]` negated classes work in every
  table, in catalog globs too.

An excluded directory is pruned from the walk before any file in it is
looked at, so a credential file inside it is never collected or flagged; it
is covered only by the directory's `skipped_excluded` row. Exclusions are
therefore written so that they do not cover credential files: Hermes'
installer checkout is excluded entry by entry (`.hermes*/hermes-agent/[!.]*`
and `.hermes*/hermes-agent/.[!e]*`) so that `hermes-agent/.env` is still
collected.
