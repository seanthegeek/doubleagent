# Internals

DoubleAgent is one Go program, `doubleagent`, built from `cmd/doubleagent` and the
packages under `internal/`. This page is the map a contributor reads before changing
it: which package owns each step of a collection run and of an analysis run, and the
design decisions the code depends on that a reader cannot see from one file. The rules
every Go file follows are in [Go standards in `internal/AGENTS.md`](../internal/AGENTS.md#go-standards)
and are linked here, not repeated. What the program writes is described on the reader
pages: [`collection-output.md`](collection-output.md) for a collection,
[`timeline-output.md`](timeline-output.md) for the analysis outputs,
[`coverage.md`](coverage.md) for what is collected and the matching rules a responder
sees.

`go doc ./internal/<package>` prints each package's own description, which is the
authority for its details; `go list ./...` lists the packages.

## Orientation

### A collection run

`doubleagent collect` reads the seven catalog tables, finds the homes of the host or of
a mounted image (`-r`), walks every `CATALOG` line in every home, then the Docker and
Podman volumes and the projects the agents' own state names, searches the startup
files for variables that move an agent's files, and writes the staging directory, with
its manifest, log and `collection.json`, into one gzipped tar archive and its SHA-256.
The steps run in this order, each stopping the run on a cancelled context:

1. Options and setup: `cmd/doubleagent` dispatches to `internal/collect`
   (`ParseOptions`, `Run`), which resolves the paths, loads `internal/catalog`, opens
   the log (`internal/runlog`) and the manifest (`internal/manifest`) and creates the
   staging directory.
2. Confinement: on an image run on Windows, `internal/follow` sets up the check that
   every opened handle lies under the image root ([The image root](#the-image-root)).
3. Homes: `internal/users`.
4. Catalog walk in each home: `internal/walk`, through `internal/glob`,
   `internal/fsmeta` and `internal/stage`.
5. Volumes: `internal/volumes`, which hands each matched volume to the walk.
6. Projects: `internal/projects` finds them; the walk collects the project catalog in
   each.
7. Relocation hints: `internal/relocation`.
8. Output: `internal/summary` writes `collection.json` and the stdout summary,
   `internal/archive` the archive and its `.sha256` file; under `--inventory`,
   `internal/inventory` prints JSON lines instead and nothing is staged.

### An analysis run

`doubleagent detect`, `timeline`, `fleet` and `catalog` live in `internal/analyze`.
`timeline`, the one that parses, opens its input, gives each file to the parsers that
want it, settles the rows of repeated ids, drops the rows of
[secondary sources](timeline-output.md#secondary-sources) (files that repeat events a
primary store also records) that a primary store holds, filters, and writes
`timeline.jsonl`, `sessions.jsonl` and `inventory.json`:

1. Input: `internal/input` opens an archive, an extracted collection or a loose tree
   and attributes every file to a host, user, home and agent.
2. Parser selection: the registry, `internal/parsers`, offers each artifact to its agent's
   parsers and to those that read that agent's files; each parser's `Wants` decides.
3. Parsing: each parser under `internal/parsers/<package>` reads its files through the
   kit, `internal/parserkit`, and emits `timeline.Row` values.
4. Repeated ids: `internal/timeline` attaches each group of rows of a repeated id to
   one parent (`Attach`, `Choose`).
5. Deduplication: `internal/dedup`.
6. Sorting and filters: `timeline.SortRows`, then `internal/rowfilter` for `--since`,
   `--until` and `--match`.
7. Shared texts: `timeline.Resolve` writes each long text several rows name in full
   once, in the first row of the output that names it.
8. Secrets and writers: `internal/secrets` replaces what a run withholds where output
   is written; `internal/timeline` writes the JSONL files and `internal/analyze` the
   inventory and the summary.

`detect` runs no parser: it reports the homes, users and agents the input holds.
`fleet` merges saved `collect --inventory` outputs into one CSV, and `catalog` prints
the bundled tables.

## Commands and run state

| Package | What it owns |
| --- | --- |
| `cmd/doubleagent` | Dispatch to a command, the top-level usage, `--version`, and the exit code of each command. |
| `internal/collect` | The `collect` command line, the run's state (`runState`) and the order of its steps, the writers of its log lines, `collection.json` and stdout. |
| `internal/analyze` | The analysis commands: one flag set each, their outputs and summaries, exit codes 0 (found), 1 (nothing found), 2 (an error) and 130 (interrupted). |
| `internal/runlog` | The run log: each line stamped with the injected clock, to the file and to standard error unless `-q`; and the console writer (`Console`), the one goroutine that writes what a run prints but the inventory, so a reader that stops reading never stalls the run. |
| `internal/hostcmd` | The one place another program runs: `getent`, `dscl` and `plutil`. |
| `internal/version` | The version string, set from the tag at build time. |

A run's state lives in a struct passed down, and the clock, the host programs, the
current directory and the user enumeration are injected (`collect.environment`,
`analyze.Environment`), so a test pins each; [Go standards](../internal/AGENTS.md#errors-state-and-concurrency)
states the rule. `collect` exits 0, 1 (usage), 2 (fatal) or 130 (interrupted, after
logging `interrupted` and removing the staging directory and what it wrote of the
archive; [Signals](#signals)).

`hostcmd` looks for a program in fixed system directories before `PATH`, so a program
of the same name earlier on the operator's `PATH` is not the one run, and runs it in
the C locale. Copying, hashing, archiving, searching and listing are Go; nothing else
is run.

### Signals

A collection or inventory run ends before its archive is written only when it is
told to stop (an interrupt or a termination request) or meets a fatal error, and
both remove the staging directory unless `-k` is given. Losing its terminal or the
reader of its output is neither for a collection, which continues because the log
file is its record; under `--inventory`, whose standard output is its output, a failed
write there is a fatal error. Writing the archive has one point of no return: the
archive is created new as `<name>.tar.gz.partial` (whatever held that name or the final
name is removed first, never followed, unless it is a directory holding entries: at the
partial name that ends the run, and at the final name it stays and the move fails) and
hashed as its bytes are written, its `.sha256` file is created, the run checks that the
partial name still names the file it wrote (`archive.StillNames`), the context is looked
at once more, and the archive is moved to its name. A stop request before the move ends
the run with the partial archive, the `.sha256` file and `collection.json` removed; once
the move has begun nothing looks at the context, so the run logs `done:` and exits `0`,
or, when the move still fails after it is tried again for about a second, exits `2` with
the complete archive left under its partial name beside its `.sha256` file
(`collect.runState.buildArchive`, whose comment states what holds of the partial
archive). The archive writer looks at the context before each member and each read of a
file, so a stop during a long archive takes effect at once. An inventory run writes its
inventory in one write from a goroutine of its own (`collect.writeStopping`), so a stop
request that comes before the run has that write's result ends the run with exit `130`,
also while a reader that stopped reading holds the write; the write is left behind, the
process's exit ending it if it is still blocked, and standard output holds none, part or
all of the inventory, its last line perhaps cut short. `collect.catchSignals` sets
the handlers from that rule when the run starts and removes them when it returns;
`--list`, `--version` and `--help` return before it, since they stage nothing, so on
Linux and macOS a standard output whose reader ended ends them by `SIGPIPE` (one closed
before the start, `>&-`, leaves them exit `0`). A signal the run reacts to is caught,
never ignored: an ignored signal would be inherited by `getent`, `dscl` and `plutil`,
while a caught one is reset to its default action when they start. The exception is a
signal that was already ignored when the program started, which `collect.CatchSignals`
leaves ignored: `nohup` ignores `SIGHUP`, and a shell that is not interactive starts a
background job (`&`) with `SIGINT` ignored, so such a run is not stopped by an interrupt
and passes the ignored state on to the programs it starts, as its parent asked. Go keeps
an inherited ignored state, and `signal.Ignored` reports it, for `SIGHUP` and `SIGINT`
only; a `SIGTERM` ignored at start cannot be seen and is caught as usual, so it still
stops the run.

A stop request reaches the source at the run's one opener (`fsmeta.Opener`): from
then on every open, listing and read of a source path returns the request's error
before its system call (`Opener.Stopped`). A file already open is read through the
opener's `fsmeta.SourceFile`, whose `Read` and `ReadDir` ask too and which has no
method that copies around `Read`, so a staging copy stops within one 32 KiB read and a
file discovery or the relocation search is reading stops at its next read. The walks
that go on to their next entry with no open of their own (the catalog walk, which
under `--inventory` records a file from its lstat, the sizing of an excluded
directory, the `--env-scan-home` sweep and discovery's search for files by name) ask
the opener before each entry, the glob expander before each pattern and project
discovery before each home, since a home's scan drops the refusals of its opens; a step
asks once before it uses a result that refused calls may have cut short (a table's
matches, the discovered projects). After the request the log takes only the run's
closing lines (`interrupted`, the `FATAL:` lines, `staging directory not removed:`,
`access time not held:` and its count), through `runlog.Log.Final`, and the manifest
no `error_copy` or `error_read` row, so a refused open is never recorded as the
file's failure; the rows it still takes are of files copied whole and of entries
described by their own lstat, so under `-k` every staged copy of a source file has its
row and none is partly copied. What still runs after the request is lstats and work on
what was already read: in image mode the root check of each discovery source left
before its open is refused (about 12 µs a path: a request early in the discovery of
50,000 small files ended the run 0.43 s later), discovery's handling of the values it
had read from a home's files (0.48 s after two seconds of reading a 512 MB history
file) and a listing already in flight (0.12 s at 300,000 entries); then, without `-k`,
the staging directory's removal (0.4 s for 16,000 staged files).

A second stop request ends the process at once with exit `130`, whatever the run is
doing (cleaning up, waiting for the console, blocked in a write), and skips the cleanup,
so it leaves what a run ended by `SIGKILL` leaves: the staging directory, a log that may
lack a closing line and a manifest whose last row may be cut short, and, when the run
was archiving, `collection.json` and perhaps the partial archive and its `.sha256` file.
The relay that `collect.CatchSignals` starts cancels the run's context on the first
`SIGINT` or `SIGTERM` and calls the end it is given on the second. Once the archive's
move has begun, a second request waits for the move and its `done:` or `FATAL` line,
then ends the process with exit `0` or `2`, so the archive is never left half moved and
no run exits `130` with an archive in place (`collect.secondStop`). The process ends
through the exit function `cmd/doubleagent` passes to `collect.Run` and
`collect.CatchSignals`, so library code never calls `os.Exit`.

The analysis commands (`detect`, `timeline`, `fleet`, `catalog`) set their handlers
through the same function: `SIGINT` and `SIGTERM` cancel them, under the same
exception, and on Linux and macOS `SIGPIPE` is caught and dropped, so a write to a
pipe whose reader ended (`detect ... | head`) fails instead of ending the program.
The command then reports `error: the output could not be written: ...`, exits `2`
and still removes the archive it extracted, which an end by `SIGPIPE` left behind. A
second `SIGINT` or `SIGTERM` ends an analysis command at once with exit `130`, perhaps
before it prints `interrupted`. It leaves what it has not yet removed of the archive it
extracted and, when the request comes while the command writes its outputs, the output
file it was writing cut short, perhaps mid-line, as `timeline.jsonl` is when a second
request comes while `timeline` writes it.

These are the signals whose default action ends a process on Linux or macOS and that
a program can catch, with what a run does on each:

| Signals | What the run does | Why |
| --- | --- | --- |
| `SIGINT`, `SIGTERM` | Caught (a `SIGINT` ignored when the program started stays ignored, and the run continues): before the archive's move to its name begins, the run logs `interrupted`, removes the staging directory unless `-k` is given, and the partial archive, its `.sha256` file and `collection.json`, and exits `130`; once the move has begun, the run finishes as if no request had come. A second request ends the process at once with exit `130`, without the cleanup, or, once the move has begun, as soon as the move and its log line are over, with exit `0` or `2`. An inventory run ends with exit `130` when the request comes before the run has the result of the inventory's write, its standard output then holding none, part or all of the inventory. | A request to stop. |
| `SIGHUP`, `SIGPIPE` | Caught and dropped (a `SIGHUP` ignored when the program started stays ignored): the run continues, and a write to the lost terminal or pipe fails and is dropped (or, under `--inventory`, is fatal when it is standard output that was lost). | The terminal or the reader of the output went away. |
| `SIGQUIT`, `SIGABRT`, `SIGILL`, `SIGTRAP`, `SIGSYS`, `SIGEMT` (macOS), `SIGSTKFLT` (Linux), and `SIGBUS`, `SIGFPE` or `SIGSEGV` sent by another program | Go's default: a stack dump on standard error and exit `2`, leaving the staging directory and a log with no closing line. | Each is a request for a stack dump or a sign that the program itself is broken; the dump is how a hung run is diagnosed, and a run that is hung could not clean up anyway. The staging directory left behind can be opened by its owner only, as every directory the run creates can (a staged copy inside keeps its source's permission bits), and is removed by hand. |
| `SIGBUS`, `SIGFPE`, `SIGSEGV` raised by the program's own fault | Go's default: a run-time panic, exit `2`, as above. | A bug in the program. |
| `SIGUSR1`, `SIGUSR2`, `SIGALRM`, `SIGVTALRM`, `SIGXCPU`, `SIGXFSZ`, `SIGIO` and `SIGPWR` (Linux), the real-time signals from 35 (Linux) | Go's default: caught and dropped, so the run continues. | None asks the run to stop. A write past a file size limit then fails, a fatal error; on Linux a run past its hard CPU-time limit is killed by `SIGKILL`. |
| signals 32, 33 and 34 (Linux) | The system's default: the process ends, leaving the staging directory as `SIGKILL` does. | Go leaves them to the C library's threads and sets no handler for them. |
| `SIGPROF` | Go's default: used by the profiler, otherwise no action. | The run never profiles itself. |
| `SIGTSTP`, `SIGTTIN`, `SIGTTOU` | The system's default: the process stops until `SIGCONT`, and does not end. | Job control belongs to the operator's shell. When the shell that stopped the run exits, the system sends it `SIGHUP` and `SIGCONT`, and the run continues. |
| `SIGKILL`, `SIGSTOP` | Cannot be caught. `SIGKILL` leaves the staging directory as `SIGQUIT` does. | |

On Windows, Go turns Ctrl+C and Ctrl+Break into `os.Interrupt`, and the console being
closed (or a logoff or shutdown event, which only services receive) into `SIGTERM`;
both are requests to stop, and a second one ends the process as on Linux and macOS.
Windows ends the process once the handler for a close has had its time
([HandlerRoutine callback function](https://learn.microsoft.com/en-us/windows/console/handlerroutine)
gives the timeouts), so the cleanup may not finish. A write to a closed pipe or console
fails without a signal, so no signal needs dropping there.

The console writer (`runlog.Console`) queues up to 4,096 texts for a reader that is slow
or has stopped reading, each progress line one text and the stdout summary one more;
beyond that a text is dropped from the console, never from the log file. At its end a
run waits up to five seconds (`collect.consoleWait`) for the queue to be written, and
under `--inventory` it waits as long for the progress lines before it writes the
inventory, which does not go through the queue. After a stop request neither wait runs
its five seconds: the wait before the inventory ends at once, and the end wait lasts
only while the console keeps writing, ending once a second passes with no line
written (`runlog.Console.Finish`), and never past the five seconds. A console that
takes at least a line a second still shows `interrupted` last when it takes what is
waiting within those five seconds, as a finished run's would; one that has stopped
reading holds the run about a second. The log's `console:` line counts the lines of the dropped texts and of those
not yet written when the end wait is over
(`Console.Finish`); a text whose write fails, as when the reader has gone away, counts
as shown and is not counted there.

## Paths and the file system

| Package | What it owns |
| --- | --- |
| `internal/syspath` | The one path form used inside (forward slashes, drive letter as spelled, no trailing slash), the conversions to the native and extended-length forms, the ASCII-only fold, and `Entries`, the set of paths keyed by file identity. |
| `internal/osfile` | Every `os` function that takes a path, wrapped so that on Windows it gets the extended-length form. |
| `internal/fsmeta` | The metadata a manifest row records, opening without following a link, the directory listing and size, the access-time hold on Windows, and the image-root opener (`Opener`). |
| `internal/evidencepath` | Reading a path as the machine that recorded it wrote it: a Windows path analysed on a Mac, a POSIX path analysed on Windows. |
| `internal/shortname` | For Windows tests only: a directory typed through its 8.3 short name. |

**Paths are bytes.** A path is a `string` holding the bytes the file system gave, and
nothing decodes it as UTF-8 or folds it by Unicode rules
([Go standards](../internal/AGENTS.md#files-programs-and-paths)). A file name that is not valid UTF-8 is
evidence: the archive member keeps the real bytes, and only the manifest's JSON shows
U+FFFD in place of each bad byte. Case folding is ASCII-only, because NTFS keeps apart
names that a Unicode fold would merge, and merging two names loses one of them.

**Windows reaches the file system through `internal/osfile`.** Windows normalises an
ordinary path before using it: a dot or a space that ends a component is dropped. NTFS
stores such names, so through an ordinary path a directory named `x.` is not found, or,
when a neighbour named `x` exists, the neighbour is opened in its place without an
error, and a row would pair one entry's name with another's contents. A path with the
`\\?\` prefix reaches the entry it names and is not limited to 260 characters; `os` adds
the prefix only to long paths, so `osfile` adds it to every absolute path. A test in
`internal/osfile` fails on a direct `os` call in any file of the Windows build. Errors
come back with their paths in native form; an error from a returned `*os.File`'s
methods goes through `syspath.NativeErrors` before it is shown.

**A Windows path from outside a listing is respelled first.** `-r`, `-o`, the
registry's profile paths and project paths named in evidence are respelled as the disk
holds them (`fsmeta.OnDiskPath`, stopping at the first link) before they are compared,
so two spellings of one directory become the same bytes. On Linux and macOS a drive-letter
project path read from an image is respelled below the root from directory listings
instead, kept for one discovery call in a `glob.Expander`: each part is the entry with
its bytes, else the one entry equal ignoring the case of any letter, up to the first link.
Each listing is indexed once, by exact name and by a key that is equal for two names
exactly when `strings.EqualFold` says they are (`nameIndex`, `foldKey`). Scanning the
listing for each reference made the cost grow with references times entries:
`collect --inventory -r` over an image whose history names 32,000 missing children of a
directory of 32,000 entries took 10.8 s, and takes 0.6 s with the index, on macOS.

**Access times on Windows.** Reading a file can update its last-access time. Where the
system updates it (the `NtfsDisableLastAccessUpdate` setting), the opener asks the file
system to hold the time for the open handle and verifies it; a file read without the
hold is logged once per file and reason (`access time not held:`) and counted at the
end. `--no-preserve-atime` turns the hold off; [`windows.md`](windows.md) has what the
responder sees.

## Catalog

| Package | What it owns |
| --- | --- |
| `internal/catalog` | The seven tables (`CATALOG`, `PROJECT_CATALOG`, `EXCLUDES`, `SECRET_GLOBS`, `DOCKER_VOLUMES`, `RELOCATION_VARS`, `STARTUP_FILES`) as one embedded text file, `catalog.txt`, in the format `collect --list` prints; its tests check the glob rules. |

No path or glob that belongs in a table lives in code. A new agent is new table lines;
[Adding an agent to the catalog in `internal/catalog/AGENTS.md`](../internal/catalog/AGENTS.md#adding-an-agent-to-the-catalog)
lists the lines, tests and documents that go with them.

**Table order.** `catalog.Parse` puts each table in a fixed order after reading it,
comparing bytes one field at a time: the home, project and Docker tables by agent, then
glob; `RELOCATION_VARS` by agent, variable, then replaced path; `EXCLUDES` and
`SECRET_GLOBS` by glob, their `volume|` lines after the others; `STARTUP_FILES` by scope,
then glob. Where this page says "table
order", or that the first of several lines decides, it means that order, so where a line
sits in `catalog.txt` changes nothing the program does. The file is kept in the same
order (`TestEveryTableIsSorted`) only because `collect --list` and `catalog` print it as
written. Sorting the tables, about 2,250 lines, costs well under a millisecond at
startup.

## Glob matching

`internal/glob` matches the tables' patterns: `*`, `?` and bracket lists of bytes and
ranges, `[!...]` for negation, compared byte by byte with ASCII case ignored on every
platform. Any other form (a character class name, a backslash, an unclosed bracket)
matches nothing, and the
[catalog rules in `internal/catalog/AGENTS.md`](../internal/catalog/AGENTS.md#catalog-rules)
refuse it. Each table is served by one entry point:

| Table | Function | Matched against |
| --- | --- | --- |
| `CATALOG`, `PROJECT_CATALOG` | `Expand` | Inside the base (a home, a project, a volume's `_data`), one path segment at a time: `*` and `?` do not cross `/`, and a name starting with `.` matches only a segment that starts with a dot. |
| `STARTUP_FILES` | `Expand` | Inside each base of the line's scope; a system glob's leading `/` is dropped so it is taken under the root. Only regular files are kept. |
| `EXCLUDES` | `MatchPath`, through `walk.Collector.Excluded` | The path relative to the base: `*` crosses `/`. |
| `SECRET_GLOBS` | `MatchPath`, through `walk.Collector.IsSecret` | The path relative to the base: `*` crosses `/`. |
| `DOCKER_VOLUMES` | `MatchPath` | The volume directory's name; of the matching lines, the one with the fewest `*` wins, then the one with the most literal characters, then the one whose agent, then glob, sorts first ([Table order](#catalog)). |

`MatchSegment` is one step of `Expand`: one directory entry against one segment. The
analysis commands match the `CATALOG` and `PROJECT_CATALOG` lines through it too
(`catalog.Matcher`), when they read a loose tree, name the agent of a project file in a
manifest from before 1.12.0, and tell an agent's scratch directory among project paths.

`Expand` compares every segment, literal or not, with the names its directory lists, so
a match is spelled as the disk holds it: `.config/goose` matches `.config/Goose` on a
Mac, and both `Goose` and `goose` in a Linux directory that holds the two. A directory
listed only in part (its listing failed after some names) may lack the name, so there a
literal segment matches the names read, in any ASCII case, and is also answered by
`lstat` under the line's own spelling, kept when the names read do not hold those bytes
and it is another entry than each name matched (`fsmeta.SameEntry`). A directory that
can be entered but not listed (a home of mode 711) gives no name to copy, so there a
literal segment is answered by that `lstat` alone. A name found by `lstat` is
spelled as the first line to find the entry spells it:
a later line spelling it in another ASCII case takes that spelling when the file system says the two names are one entry (`follow.SameEntry`), and
keeps its own otherwise. So where the disk ignores case every line reaches one entry by
the same bytes; where it keeps case, a line in a directory that cannot be listed finds
only the name it spells. Each
pattern's matches are sorted bytewise.
Every match is a value in a list, never a line of text read back, so a name holding a
newline or any other byte is one match under its whole name. `Expand` asks the image
root's check before it lists a directory and returns each link the check refused
([The image root](#the-image-root)). `walk.ExpandCatalog` expands a base's whole table
through one `glob.Expander`, which keeps each directory's check answer and listing for
that table: listing a home once per line tripled the time of a collection over homes of
thousands of entries.

**A symlinked directory in a catalog glob.** `Expand` follows a symlinked directory in
the middle of a pattern, as a shell's pathname expansion does, though the walk from a
match never descends a link. So before a match is logged, inventoried or walked,
`walk.LinkedParent` tests the directories between the base and the match, once per
match, before the first match is walked. When one is a link whose target leads out of
the base, or cannot be resolved, the match is logged and skipped, and the link itself
is recorded once as a `symlink` row, unless a claimed path's walk records it ([Claimed paths and case variants](#claimed-paths-and-case-variants)).
A link whose target stays inside the base is followed: each such link is recorded once,
and the match's files are staged at their physical path in the base, through the
deepest such link. Since every match's links are known before the first row is
written, a link's row names the one agent whose matches cross it, or `shared` when
matches of more than one agent do; the row is still written when the first match that
crosses the link is walked. A link that a claimed path's walk records has that path's
agent instead. On an image run a link that leads out of the image root is
never listed behind ([The image root](#the-image-root)), and its log line names
`shared`, as does its row unless a match claims the link, since no agent is known to
have files there.
[Paths through a symlinked directory in `coverage.md`](coverage.md#paths-through-a-symlinked-directory)
has the rule as a responder sees it.

A walk records a link only through real directories: a link inside a matched directory
that is itself a symlink is recorded by the catalog line inside that directory that
reaches it, since the matched link's own row holds no walk. A link that a startup file
runs through, and that a catalog path already gave a row, keeps that row.

## Users

| Package | What it owns |
| --- | --- |
| `internal/users` | The homes to collect. In image mode, one rule on every platform (in `users.go`): the image's `etc/passwd`, then the home parents, system and shared homes dropped by their path below the root, `-u` ignoring case. In a live run, on Linux and macOS, `getent passwd` (else `/etc/passwd`), `dscl` on macOS, then the home parents; on Windows the registry's `ProfileList`, then `Users` and `home` on the system drive. It applies `-u` and keeps each home once; how a candidate is tested as a directory, and when two are one, stays per platform. |

Each candidate home holding a `.` or `..` component is first replaced by the path the
system reaches for it (`walk.RootCheck.Reached`), so the system-home test, the duplicate
check and `-u` all see the reached path. Two homes that reach one directory are one,
the first kept, and the log names both users:
`user homes: /img/srv/b/frank is the home of frank and of frank2; walked once, as frank's`.

## Catalog walk

| Package | What it owns |
| --- | --- |
| `internal/walk` | `Collector`, which every walk of a run shares; `ExpandCatalog`, the expansion of a table under a base; `CollectCatalog`, `CollectPath` and `CollectTree`; `Excluded` and `IsSecret`; the claims of nested matches, `LinkedParent`, and `RootCheck`, the image root's check. |

The walk lists each directory in the order the system gives it
(`(*os.File).ReadDir(-1)` through `fsmeta`), never `filepath.WalkDir` or `os.ReadDir`,
which sort by name and know nothing of the image root. Each match is walked depth
first, each directory before its entries. `EXCLUDES` prunes a path with one
`skipped_excluded` row, sized for a real directory by the sum of the sizes of the files below it and, for a link, typed `symlink` with its target and not followed; a directory that cannot
be listed or entered gets one `error_read` row and is not walked, and one whose listing
fails part way gets the row and its entries read before the failure are walked; every file is
`lstat`ed before it is copied, and a symlink is recorded and recreated, never followed.

**Row order is part of the output.** The manifest is written in run order: homes in
enumeration order (the `error_read` rows of homes a parent lists but the run cannot see
first, then each home's own `error_read` row when it cannot be walked, then its catalog
matches in table order, by agent and then glob), then the volumes, then
the projects (first a row for each `-p` value that is not a directory, then each project
in discovery order). Within one walk each row is written as the walk reaches its
path, on every platform.

**Inventory.** Under `--inventory` the same walk stages nothing: each match of an agent
other than `shared` and each regular file's size and time go to `walk.Records`, which
`internal/inventory` aggregates per user. The homes are walked after project discovery,
so each user's line can count the projects they own.
[`collect-inventory.md`](collect-inventory.md) has the output.

## Claimed paths and case variants

A catalog line inside another line's match (`.gemini/antigravity-cli` inside
`.gemini`) is a [nested entry](coverage.md#nested-entries): it claims its subtree, so
each file is attributed once, to the most specific agent. `CollectCatalog` expands the
whole table under a base before it walks anything, puts every match into a claim set,
and the walk of each match prunes the claimed paths inside it.

Since `Expand` gives one entry one spelling ([Glob matching](#glob-matching)), two lines
that reach one path, whatever ASCII case they spell it in, give the same bytes: `ExpandCatalog`
keeps the path once, for the first of those lines in table order (by agent, then glob),
whose agent and pattern the log line, the rows and `--inventory` carry
([Case variants in `coverage.md`](coverage.md#case-variants)).

The claims, the links already recorded, the paths the manifest has a row for, the homes
and projects kept once, and the paths the relocation sweep leaves out are each a
`syspath.Entries`: a set keyed by the path with ASCII capitals lowered, whose keys keep
the exact spellings. Two paths with equal bytes are one entry. Two that differ only in
ASCII case are one entry when both can be examined and `lstat` gives them one non-zero
identity (volume serial number and file index, or device and inode), or when neither
exists, since two missing paths hold no evidence (`fsmeta.SameEntry`, behind the root
check in `follow.SameEntry`). They are two entries otherwise: one missing and one
present, two identities, an identity of 0, or an error other than not found. So in a
Windows directory marked case-sensitive (`fsutil file setCaseSensitiveInfo`, or one WSL
made) `Alice` and `alice` are two homes, two claims and two rows, while in an ordinary
directory two spellings of one name are one. On Linux and macOS the key is the bytes,
and the set never asks the file system. A test of whether a path lies under a home or
base (`syspath.CutUnder`) trusts a prefix spelled byte for byte, and one differing only
in ASCII case only when the file system says it is the same directory; where several
homes could own a project, the one spelled as the project's path wins.

## The image root

| Package | What it owns |
| --- | --- |
| `internal/follow` | The one place a link in the last component of a path is followed (a stat, a directory or regular-file test, an access check, a listing test, a resolution to the physical directory), each after asking the root check; `Confinement`, the Windows second check; and the guard tests that hold every other package to it. |
| `internal/walk` (`RootCheck`) | The root check itself: whether a path, resolved as the operating system will resolve it, stays under the image root. |

In image mode nothing behind a symbolic link (on Windows also a junction) that leads out
of the image root is listed, stat'ed or read: following it would read the analyst's own
workstation. A live run has no root to leave and passes a nil check, and the `follow`
functions then follow as the operating system does. `os.Root` is not used because it
refuses every absolute link and words its refusal plainly, naming the path asked for,
not the link; here an absolute link naming a path under the root is followed (a root
that is a volume's own mount point, such as `-r C:\`, has links and junctions that name
paths on that volume), and a refusal names the link and why (`*follow.OutOfRootError`),
which the log prints. `os.Root` also resolves a `..` that follows a directory the account
may not search, which the operating system refuses, and it gives no reached path, which
`RootCheck.Reached` returns.

The check judges the path the operating system will open, resolved the way that system
resolves it, so the two can never name different files:

- **Linux and macOS.** The path as given. The kernel resolves each component in turn, a
  link's target included, from where it has physically got to, so a `..` goes up from
  the directory a link really leads to, and so does the check. A component that cannot
  be stat'ed ends the check as the image's own answer, since the kernel fails the whole
  path at the same component.
- **Windows**, as a test measures on the CI runner. Win32 removes `.` and `..` from a
  path by name before the file system sees it, so the check first does the same
  (`syspath.Opened`, the code `Extended` uses): `Users/alice/nope/../j` is judged as
  `Users/alice/j`. A symbolic link's relative target is joined to the path as named up
  to the link, a junction's name included, and its `..` removed by name; the open then
  starts again with that name, and so does the check. A junction is looked through
  without its target taking its name's place; Windows refuses a junction whose target
  holds `.` or `..`, and so does the check. A link's target is read from its reparse
  data, not from the text `os.Readlink` rewrites it into, and only a closed set of forms
  is followed: a symbolic link marked relative whose name is a plain relative path or
  `\x` (rooted on the link's own drive or share); a symbolic link not marked relative
  whose name is `\??\X:\...` or `\??\UNC\server\share\...`; and a junction whose name is
  `\??\X:\...`. Every other target (a volume GUID name, `GLOBALROOT`, a `\Device\` or
  `\GLOBAL??\` name, a `\\.\` path, a drive-relative `X:x`, an empty name, data that
  cannot be parsed) cannot be verified and is refused. A missing component, or one
  whose name no file can have, ends the check as the image's own answer; any other
  component that cannot be stat'ed (access refused) is refused when names follow it,
  since traverse rights may let an open pass through it.

A link whose target cannot be read, and a chain of more than 40 links, count as leaving
the root, since the analyst's host may resolve what the check could not (Windows follows
up to 63 reparse points in a path). A reparse point other than a symlink or junction (a
cloud-file placeholder, a deduplicated file, an AF_UNIX socket, a WSL symlink, an app
execution alias) is refused the same way, since a filter driver on the analyst's machine
may act on it.

Each refusal carries its kind (`follow.Refusal`), and every log line that reports one
words it by that kind after the refused path, through `follow.Reason`; a new caller
uses it rather than wording a refusal of its own. A project or `-p` value that is
refused gets that line only, no `error_read` row and no warning that it is not a
directory, since testing it as a directory would follow the link on the analyst's host.

**Paths with `.` or `..`.** The paths that can carry `..` come from outside a listing:
a discovered project value, a `-p` value, a passwd home, a link's target. Each is
replaced once, before anything else uses it, by the path the system reaches for it
(`walk.RootCheck.Reached`): on Linux and macOS the physical path the root check's own
walk reached, spelled under the root as given; on Windows the path with `.` and `..`
removed by name. Its row, archive path, log line and `collection.json` entry then all
name that one path. A path the check refuses, or one the kernel cannot resolve, is kept
as written, and staging refuses any path that still holds a `.` or `..` component: its
row is `error_copy` with no archive path and the error
`holds a . or .. component, so where it is staged is not known`.

**The second check on Windows.** In image mode on Windows a second check stands behind
the root check and does not depend on its walk being right. Every evidence file the run
opens (a collected file's copy, project discovery's reads, the relocation search and
sweep, and the image's `etc/passwd`) and every directory it opens to list (the tree walk, the glob expander,
discovery's name search, the relocation sweep, the listing test of `follow.DirReadError`
and `CanRead`, and the sizing of an excluded directory or an unmatched volume by
`fsmeta.DiskUsageBytes`) goes through the run's opener (`fsmeta.Opener.Open` and
`fsmeta.OpenDir`), which asks the open handle where it is (`GetFinalPathNameByHandle`)
and requires that to be the image root's own place or below it. The place is asked in
the NT device form (`\Device\HarddiskVolume3\...`, `\Device\Mup\server\share\...` for a
network share), which every volume has: the drive-letter form fails for a volume without
a letter and the volume GUID form for a network share. The two places are compared byte
for byte, since both come from the same call; folding case would let in a sibling a
case-sensitive directory keeps apart from the root. A handle that lies elsewhere, or
whose place cannot be asked, is closed and nothing from it is used, and the path is
logged once:
`C:\img\Users\alice\j\notes: the root check allowed it but Windows opened it outside the image root; nothing from it was used`.
When the root's own place cannot be asked, refusing every open would lose the whole
image, so the run goes on with the root check alone and logs
`image root: where C:\img lies cannot be read (<reason>); what is opened under it is checked by the root check alone`.
The check costs one system call per open; a live run has none. The root
check alone covers what opens no handle the run keeps, or reads only a
handle's own name: the stats behind `follow.Stat`, `IsDirectory` and
`IsRegularFile`; the lstats of `fsmeta.SameEntry`, which the glob expander
asks of two names in a directory the check let through; the name lookups of
`fsmeta.OnDiskPath`; `CanEnter`, which opens nothing on Windows;
and `follow.PhysicalDir` and `stage.PhysicalDir`, which read a directory
handle's own final path, compared with the root by their callers. A test in
`internal/follow` (`TestEveryImageSiteIsAdmittedOrDocumented`) fails when a
counted call on an image path is neither admitted by the opener nor named in
this paragraph.

Linux and macOS have no second check: their walk is the kernel's own physical
resolution, compared with the kernel on every shape by a test, while asking an open file
for its path there is not exact (Linux's `/proc/self/fd` names a deleted file with a
suffix and depends on the mount namespace; macOS's `F_GETPATH` gives one of a file's
hard links).

**The guard test.** A test in `internal/follow` denies by default: outside
`internal/follow`, `internal/osfile`, `internal/fsmeta` and `internal/stage`, every
non-test file may import only a reviewed package, and may use an exported name of a
package that can act on a path (`os`, `os/exec`, `path/filepath`, `syscall`,
`x/sys/unix`, `x/sys/windows`, `osfile`, `fsmeta`, `stage` and a few more) only when a
list says it takes no path, or never follows its last component and changes nothing,
or a counted list gives the call's reason per file. A new call of the last kind is
added to the counted list with its reason and, when it touches an image path,
classified in `confine_sites_test.go`. The test sees package-level names only, not a
method or a call through an interface; the package comment of `internal/follow` names
the methods in use and why each is safe.

## Staging and the archive

| Package | What it owns |
| --- | --- |
| `internal/stage` | The staging directory, the tree that becomes the archive: each file's staged path, the copy and its hash, recreated symlinks, the record of what was staged where (`Places`), and the removal of a failed partial copy. |
| `internal/manifest` | `manifest.jsonl`, one JSON object per row through `encoding/json` in the documented field order, and the counts the summary reports. |
| `internal/summary` | `collection.json` and the stdout summary. |
| `internal/archive` | The gzipped tar of the staging directory (`archive/tar`, `compress/gzip`), its SHA-256 and the `.sha256` file. |
| `internal/inventory` | The `--inventory` host and agent lines. |

The fields, statuses and archive layout are an interface,
[documented in `collection-output.md`](collection-output.md).

**Every output is created new.** The names a run writes under `-o` are predictable (the
host and the start time), and a root run may write into a directory another account can
also write. So the staging directory is made with `osfile.Mkdir` (on Windows
`CreateDirectory` with its own access list) and then held open as a `stage.Tree`, its `fs`
directory made through the tree, and the log, the manifest, `collection.json`, the copies staged beside them, the partial
archive and its `.sha256` file are opened with `O_CREAT|O_EXCL` (`osfile.CreateNew`,
`runlog.Open`, `archive.WriteTarGz`, `archive.WriteSidecar`): anything already at the
name, a dangling link included, fails the create and is neither followed nor changed. On
Windows `O_EXCL` becomes `CREATE_NEW` with `FILE_FLAG_OPEN_REPARSE_POINT`
(`syscall/syscall_windows.go`), and `CreateDirectory` refuses a reparse point at the
name. A name taken before the log is open ends the run with its message on standard
error; one taken later with a `FATAL:` line, exit `2` either way. The run removes only
what it made: the staging directory, `collection.json` on an interrupt, the partial
archive and the `.sha256` file on a failure. Only the partial and final archive names
are cleared first, and only of what can be removed: a directory holding entries stays,
and at the partial name it fails the create, at the final name the move. The archive's hash is taken of the bytes as they are written, and the
file's identity from its open handle, so an entry put at the partial name during the run
is neither hashed nor moved.

**The staging directory is reached through its open handle.** `stage.Tree` is the staging
directory opened once, right after it is made, and every staged write, listing, link and
removal (`stage.Stager`, `archive.WriteTarGz`, the run's cleanup) takes a path relative
to it. On Linux and macOS the tree is an `os.Root`, which walks each name from the
directory's own descriptor, so a rename of the directory changes nothing, and refuses a
`..` or a link that leads out of it, which the stager reports as its own refusal. On
Windows `os.Root` cleans every name with `GetFullPathName`, which drops a dot or a space
ending a name, so the tree instead holds a handle on the directory that shares reading
and writing but not deletion: Windows then refuses any rename or removal of the
directory while the run works, and the staged paths go through `osfile` under that
fixed name. There the held handle's own path, never the name, decides whether a
resolved directory lies inside.

**The held chain of directories.** On Linux and macOS the tree also keeps open the chain
of directories from it down to the parent of the last name it used, each opened as one
real directory from the one above, never through a link, so a run's names do not each
walk from the top. A name in another directory keeps the part of the chain the two
share and opens, or makes, the rest one component at a time; a name whose path holds a
link is walked from the top.

**What the staging tree's fast paths cost without them.** Each was measured against the
plainer code it replaces, on an APFS volume on macOS and an ext4 volume on Linux.
Spelling every member by a walk of the tree, without the path macOS gives for the new
file, took 20,000 files in a deep tree from 1.6 s to 31 s, and 20,000 files in one
directory from 1.6 s to 4 minutes. Staging without the held chain, walking each name
from the tree's top, took 572 microseconds a file in place of 81 on macOS, and 46 in
place of 17 on Linux. Two choices rest on platform facts instead. That `os.Root` on
Windows drops a dot or a space ending a name (`x.` opened `x`, and creating `made.` made
`made`) was retested on the toolchain `go.mod` pins, and is retested whenever that
toolchain moves. No one call sets nanosecond times on an open file on both Linux and
macOS (Linux needs `AT_EMPTY_PATH`, macOS a path through `/dev/fd/N`), so
`Tree.SetTimes` sets them by name from the held parent.

**The staging directory must be the one the run made.** `stage.CreateTree` refuses a
directory swapped in between the make and the open: one that is not empty, is not what
the name holds, or has another owner than the one the volume gives an entry the run
creates in it then (a probe file's owner, read from its handle). On Windows the output
directory's volume is asked first whether it keeps access lists
(`GetVolumeInformationByHandle`, `FILE_PERSISTENT_ACLS`): where it does, the staging
directory is made with its own access list and the running account as owner, and the
owners are compared; where it keeps none or does not answer (a share), the directory is
made plainly and no owner is compared. On a volume that keeps no owners or access lists
every entry has the same owner, so that check cannot refuse anything there, and nothing
can be protected from another account that reaches the volume; the run still stages
through the handle on Linux and macOS and still holds the name on Windows.

**The output directory must be the running account's alone.** `Tree.Discard` empties the
tree, closes it and removes the name only when it still holds the tree. One moment stays
open to an account that may rename or delete entries in the output directory: the one
between the archive's last check and its rename, stated on
`collect.runState.placeArchive`. The output directory must be one only the running
account can write.

**A log line is one line.** `runlog.Printable` writes each byte below 0x20, 0x7F and each
byte that is not valid UTF-8 as `\xNN`, and the C1 controls, U+2028, U+2029 and the
bidirectional controls (U+202A to U+202E, U+2066 to U+2069, U+200E, U+200F and U+061C)
as `\uNNNN`, in the log file and in its copy on standard error, so a file name holding a
newline, a carriage return, a terminal escape or a right-to-left override cannot end a
line, forge one, show in another order than it holds or drive the operator's terminal.
The analysis commands print every text from the evidence through the same function, so
the log and the terminal output escape the same characters. The UTF-8 decoding there
only chooses how a byte is shown. The
manifest and `collection.json` hold every name exactly, through `encoding/json`.

**Safety does not depend on knowing which names a volume merges.** A volume can take two
names for one: by letter case (the default macOS volume, an exFAT or FAT drive, a Linux
file system that folds case, a Windows file system without the case-sensitive setting),
by Unicode form (every APFS volume, case-sensitive ones included), or on Windows by an
8.3 short name such as `CLAUDE~1`. On Windows the run marks the staging `fs` directory
case-sensitive while it is still empty (`stage.MarkCaseSensitive`), and the directories
made in it inherit the mark, so `fs/.../Alice/x` and `fs/.../alice/x` stay two files;
short names can still merge there. So every staged copy is created exclusively
(`O_CREAT|O_EXCL|O_NOFOLLOW`, `CREATE_NEW` on Windows): when the volume takes a name for
an existing entry's, by whatever rule, the create fails and nothing is opened for write.
`stage.Places` records, keyed by each staged entry's own identity, the source identity
it was made from and what was returned for it. On a refused create the staged path is
looked up:

- the same non-zero source (the same path again, or one source reached through two
  spellings) returns the first copy's member and hash, so both rows name one member;
- an entry made for another staged path, or one the volume reached through another
  spelling (a walk of the staged path, `walkStaged`, finds a component respelled), is a
  collision: a file's row is `error_copy` with
  `the output directory takes its name for another file's, link's or directory's; not staged`,
  and a link keeps its `symlink` row with no archive path and that reason after
  `not recreated in the archive:`;
- a source staged again at the same path after its file was replaced is refused with
  `changed since this run staged it; the earlier row holds its copy`;
- anything else is refused with `not a regular file` for a link or other reparse
  point, or `already exists in the staging directory and is not known to be this source's copy`.

A copy that fails removes the file it created and leaves no record. `walkStaged` lists
only directories it found typed as real directories, so it never lists anything behind
a recreated link, and every write, open or link creation first checks that its directory
resolves inside the staging tree (`stage.Stager.findInside`), since a recreated link may lead to
the source or to the analyst's own files.

Each row's archive path is spelled as the member is named, which never depends on where
the tree is or was: it is the name the stager created the file by, unless the volume
respelled a component. On Windows and macOS the path the system reports for the new file
(`GetFinalPathNameByHandle`, `F_GETPATH`) is used for as many trailing components as the
name has, and a spelling that differs from the name is taken only when a lookup through
the tree, following no link, finds that very file (`stage.Stager.member`). On Linux and
for links the spelling comes from the walk, where the run's probe (`stage.Tree.FoldsCase`:
a random lower-case name looked up in upper case, and a precomposed `é` looked up
decomposed) finds that the volume folds names. The probe also decides the run's log line
`NOTE: output directory <dir> ignores letter case or Unicode form in names; ...`.

On Linux and macOS a collection sets its file creation mask to `077` before it creates
anything (`restrictUmask`, called by `collect.runCollection`), so the output files are
mode `600` and every directory the run creates is `700`. A staged copy keeps its
source's permission bits (`stage.preserve`, as `cp -p` does), and so does its archive
member, but it sits inside a staging directory only its owner can open.

## Docker and Podman volumes

| Package | What it owns |
| --- | --- |
| `internal/volumes` | The volume directories found on disk under the root (`var/lib/docker/volumes`, `var/lib/containers/storage/volumes`, `ProgramData/Docker/volumes`) and each user's rootless Docker and Podman directories, matched against `DOCKER_VOLUMES`; the `skipped_unmatched_volume` rows; the notes for Docker Desktop data. |

Volumes are found on disk, never through the `docker` program, so a live host and a disk
image are handled alike. A matched volume's `_data` is walked as one match with user
`docker` and `_data` as the base (`walk.Collector.CollectVolume`), so `EXCLUDES` and
`SECRET_GLOBS` match relative to it, their `volume|` lines included; under a home or a
project those lines are never tried.
A failure (an unreadable volumes directory, a volume that cannot be walked) is counted
and noted and never stops the run. [`docker.md`](docker.md) has the rules.

A `_data` that is a link is judged from its own lstat, before anything is read through
it (`volumes.collection.collectVolume`), so whether the volume is skipped never depends
on what the link points to.

## Project discovery

`internal/projects` reads the project paths each home's agent state names. Its readers
match a pattern in each line of a file rather than parse JSON, YAML or TOML, so a
damaged or unusual file still gives the paths it names. Paths that live only in a SQLite
database are left to the analysis commands. Six source groups run per home, in this
order, and the sources inside each in the order `groups.go` writes them, because the
project list, and with it the manifest's row order, follows the order in which paths are
first seen:

| # | Function | Sources |
| --- | --- | --- |
| 1 | `claudeCodeSources` | Claude Code: prompt history and `.claude.json` project keys, also in `CLAUDE_CONFIG_DIR` homes (`.claude-*`). |
| 2 | `cliSessionSources` | Codex (a rollout `cwd` in `sessions` or `archived_sessions`, outside `Documents/Codex` and `.codex/worktrees`), Qwen Code, Cline CLI, Cursor chats, Continue, Goose sessions, OpenCode, Kilo, Crush, Agent Zero chats and their extra directories. |
| 3 | `geminiSources` | Gemini CLI projects, trusted folders and project roots; Antigravity CLI history, settings and project cache; Gemini config projects. |
| 4 | `agentSessionSources`, `moreAgentSessionSources` | Amp, Factory, Kiro, Cursor ACP sessions, Goose recent directories, scheduled jobs and project files (`gooseSources`), Copilot CLI (sessions with an `events.jsonl`, a `cwd` outside `.copilot/`), Hermes, Letta, pi, muse, Open Interpreter (a rollout `cwd` outside `.openinterpreter/worktrees`), OpenHands, PearAI. |
| 5 | `configFileSources` | OpenClaw (with its Clawdbot and Moltbot configs), nanobot, Tabby, Twinny (the deepest directory its indexed files share). |
| 6 | `editorSources` | VS Code-family `User` directories: `workspaceStorage` folders and the Cline, Roo Code and Kilo Code task indexes. |

A new source goes into the group of its kind, at the end unless its place matters, and
moves no existing source. After the groups, `Discover` adds the absolute `-p` values,
puts each path through `walk.RootCheck.Reached`, keeps each path once with its first
non-empty owner, and drops what is not a directory or is a home. A value becomes a path
by the host's rules (`localProjectPath`): on Linux and macOS a value must start with
`/`, and the image root goes before it, except that in image mode every drive value (a
drive path as written, a drive `file://` URI, a drive JSON key or string) is read too,
put under the root and respelled from directory listings; on
Windows drive paths and `file://` URIs are read too, and the result is respelled as the
disk holds it. Under `--inventory` no file
`SECRET_GLOBS` matches is read.

In image mode discovery looks at nothing behind a link that leads out of the image root.
Before it opens a source, tests one, searches below a starting directory or lets the glob
expander list a directory, it asks the root check, and a refused link is logged once per
home:
`Discovery [alice] /img/home/alice/.copilot: the symlink leads out of the image root; nothing behind it was listed or read`.
The line says only that the link exists and leads out; no name from behind it reaches the
log. [Project discovery in `coverage.md`](coverage.md#project-discovery) lists the sources
for a responder.

Before a value becomes a path, its escapes are read. A `file://` URL has every percent
escape decoded (`%20` to a space, `%C3%A9` to `é`) on every platform; a malformed escape
(`%zz`) stays as written, and so does a URL whose decoded path would hold a newline. A
path read from a quoted string or key of a JSON or JSON5 file has each `\uXXXX` escape
read as the character it names (`caf\u00e9` is `café`) and a surrogate pair
(`\ud83d\ude00`) as one character, before any other rule; a lone half of a pair and an
escape naming a backslash (`\u005c`) stay as written, and so does a whole value whose
escape would give a newline or a NUL. Run on Linux or macOS in image mode, a drive value's
spelling is found by listing each directory: a part takes the entry with the same bytes,
else the one entry equal to it whatever the case of its letters (`JOSÉ` finds `josé`); a
name that is not valid UTF-8 matches only an entry with the same bytes. Run on Windows,
the file system finds the spelling.

## Relocation hints

`internal/relocation` searches the startup files (`STARTUP_FILES`) of each home, of the
system and of each project for the variable names of `RELOCATION_VARS`, which move an
agent's files, logs each hint, records it for `collection.json` and hands each file that
names one back to the walk to collect as agent `shared`, flagged as a credential file.
[`relocation.md`](relocation.md) describes what a responder sees.

| Package | What it owns |
| --- | --- |
| `internal/relocation` | `Search`: the startup files of every home, then the system's, then the registry, then every project's, then under `--env-scan-home` the sweep of every other file of each home and project; the readers of the values; the registry pass. |
| `internal/regtext` | The text of a `REG_SZ` or `REG_EXPAND_SZ` value with its embedded NULs, so a value such as `C:\a<NUL>junk` is refused rather than read as `C:\a`. |

The step evaluates nothing. A name matches as a whole word, in its own case (a shell
names variables case-sensitively), and in any ASCII case in a `.ps1` file, where a name
before a colon is a drive or scope qualifier (`$env:`) and no hit (`boundedNames`).
In `/etc/environment` the lines are also joined as pam_env joins them (`joinedNames`):
the text before a `#`, a line ending in a backslash and blanks continued by the next
without its leading blanks, and a blank or comment line inside a join both passed over
and taken as the join's end, so that both pam_env rules are covered. A name only the
joined text holds whole is a hit on the join's first line, and the value reader refuses
it as `continued`. That search reads the bytes as pam_env does, a UTF-16 file undecoded. The
matched text never reaches the log, stdout or a file; the only value that does is one
that passes `acceptValue`. A value is read only where the file's syntax needs no shell
(`Kind`): `/etc/environment` as pam_env reads it, an `environment.d` `.conf` file as
systemd reads it, and a launchd plist under `LaunchAgents` or `LaunchDaemons` through
`plutil` only, so the value is the one launchd reads. On a live Windows run the registry
pass reads the system environment key and the `Environment` and `Volatile Environment`
keys, with the session subkeys of the latter, of each collected profile whose hive is
loaded, never loading one, since loading changes the user's `NTUSER.DAT`. Each key's hints
are recorded as soon as it is read, and a session subkey's values are dropped before the
next is read: a user can make any number of session subkeys, each holding up to 1 MiB of
replaced text, and keeping every session until all were read held 66 MB of heap for 64
sessions of 1 MiB each, against 3 MB for 4
(`TestRegistryPassHoldsNoSessionsValuesWhileReadingTheNext`). A startup file is a regular file only: a symlink is never read, nor a file
under a symlinked directory whose target leads out of its base. A path holding a newline
is listed like any other. The sweep never reads the catalog matches, the active
exclusions or the run's own output, and skips a project that is or holds a home.

**Finding each hint's value.** A value reader returns the assignments of the file, and
each hint's value is then found through an index of them by line and name, built once,
in which a later assignment of the same line and name replaces an earlier one
(`fileValues.index`). Looking through every assignment for each hint made the cost grow
with the square of the assignments: `collect -r` over an image whose `etc/environment`
repeats `CODEX_HOME=/x` took 0.5 s, 0.9 s and 3.3 s for 20,000, 40,000 and 80,000 lines,
and takes 0.14 s, 0.26 s and 0.5 s with the index, on macOS.

**The registry's order.** The registry pass (`userVariables` in `registry.go`) reads
the values in the order Windows reads them to build the environment of a new logon, so
each hint holds the value a new logon gives the variable:

1. `SystemRoot`, the running system's Windows directory, and `SystemDrive`,
   its drive; the `SystemRoot` value of
   `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion` is not read, since
   Windows ignores it for a logon. `ProgramData` and `ALLUSERSPROFILE`, both
   from the `ProgramData` value of
   `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList`,
   and `PUBLIC`, from its `Public` value. A `REG_SZ` (plain text) value is
   taken as written; a `REG_EXPAND_SZ` (expandable text) value has its
   `%NAME%` references to `SystemRoot` and `SystemDrive` replaced; a missing
   or empty value sets nothing.
2. The system key. Its `REG_SZ` values are taken as written, all of them
   first. Then each `REG_EXPAND_SZ` value, in the order the key lists them,
   has its `%NAME%` references replaced once from the names set so far. A
   system value named `ProgramData`, `ALLUSERSPROFILE`, `PUBLIC` or
   `SystemDrive` replaces that name's value from step 1, and only that
   one: the profile path and the other names of step 1 keep the drive of
   `SystemRoot`.
3. For a user, the program folders: `ProgramFiles`, `CommonProgramFiles`,
   `ProgramFiles(x86)`, `CommonProgramFiles(x86)`, `ProgramW6432`,
   `CommonProgramW6432`, `ProgramFiles(Arm)` and `CommonProgramFiles(Arm)`,
   from `ProgramFilesDir`, `CommonFilesDir` and the like under
   `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion`, read as in step 1;
   `COMPUTERNAME`; and the profile's `USERPROFILE`, `APPDATA` and
   `LOCALAPPDATA`, taken from the user's profile path and the hive's
   `User Shell Folders` key. These replace a system value of the same name,
   so a system value sees a program folder or `COMPUTERNAME` only when the
   system key itself holds one. `COMPUTERNAME` comes from no registry value
   the program reads, and a program folder whose value is missing, empty or
   still holds a `%` is not known either: a user value referring to one is
   not resolved.
4. The user key, as the system key in step 2. A user value replaces a
   system value of the same name, an empty value removes it, and a user
   `Path`, `LibPath` or `Os2LibPath` is added after the system value with a
   `;` between them (none when the system value ends with one).
5. The `Volatile Environment` key, as the user key in step 4, over
   everything before it. A user value referring to one of its values is not
   resolved.
6. Each session subkey of `Volatile Environment` (`0`, `1` and so on), as
   step 5, over the `Volatile Environment` values but not over another
   session's. A process sees only the subkey of the session it runs in,
   which a collection cannot tell, so every session subkey gives its hints.
7. `USERNAME` and `USERDOMAIN`, which Windows sets after every key, so no
   value sees them: a reference to `USERNAME` gets the system key's value
   (`SYSTEM` on a usual host) or a user value's.

A name a key lists more than once, in any ASCII case, or lists without a
value that can be read, gets no value: Windows sets the variable from a
value the program cannot pick out or cannot read, so the hint has no value
and the reason `listed more than once` or `unreadable`.
From the start of that key the name's value is unknown. A value referring
to it, in the same key or, after the system key, in a user key, keeps the
reference and is not resolved (`references %NAME%`); it is never built from
what the name held before the key was read, such as a system value or the
profile's `USERPROFILE`. A user `Path`, `LibPath` or `Os2LibPath` added
after an unknown system value is unknown too. `ProfileImagePath`, the
`User Shell Folders` values and the `ProfileList` values of step 1 count as
missing when listed more than once or unreadable; a program folder of step 3
is then not known.

So an expandable value sees the names of step 1, its own key's plain values
and the expandable values listed before it, and, in a later key, every
value of the keys before it and the names of step 3 too. A replacement is
not searched for references again. A reference to an expandable value
listed later, to a value of a later key, or to a name the program does not
know (such as `COMPUTERNAME`, `HOMEDRIVE`, `HOMEPATH` or `USERDOMAIN`)
stays in the text, and the value is not resolved (`references %NAME%`).
Limits keep a key built to exhaust memory from doing so. A replacement that
would make one value longer than 32,767 bytes is not made, and that value
is kept as written. Reading one key copies at
most 1 MiB of replacement text in all, counting text copied into a value
the 32,767-byte limit then refuses: the replacement that would pass it is
not made, that value and every later expandable value of the key are kept
as written, and the log says
`registry: KEY: more than 1 MiB of replaced text; the values after that are kept as written`,
with `KEY` the key path as a hint's `source` starts
(`HKU\S-1-5-21-...\Environment`), before that key's hints. A value kept as
written that still holds a reference is not resolved, and neither is a user
value built on a system value the system key kept as written; when the
1 MiB limit kept it, the log line names the system key, not the user's. A
user `Path`, `LibPath` or `Os2LibPath` that the join would make longer than
32,767 bytes is not added, and the variable keeps the system value. That
limit is the program's own: Windows joins the two whatever their length, so
a later reference to `%Path%` sees only the system value here where Windows
would see both. Names are compared ignoring the case of ASCII letters only;
Windows also ignores the case of other letters, so a reference differing
from a name by a non-ASCII letter's case stays unresolved here.

## Analysis input

| Package | What it owns |
| --- | --- |
| `internal/input` | `Open`: an archive (tar, plain, gzip or bzip2, or zip), extracted first into a new temporary directory named `doubleagent-...`; an extracted collection (`manifest.jsonl`, `fs/` and usually `collection.json`); or a loose tree. The attribution of every file (`Artifact`, `Home`, `Collection`) and the paths parsers may build from it. |

With a manifest, host, user, home and agent come from its rows; without one, homes are
found by matching the catalog against the tree and the user is inferred from the path. A
loose tree is read in name order, so one tree gives one result on every file system.

Evidence names never become paths unchecked. A path built from the evidence's text (a
manifest field, a name a parser asks `Home.PathOf` for) must be plain components, and
each directory on the way down is looked at with `lstat` and a link (on Windows any
reparse point) refused. `os.Root` is not used: it follows a link that stays inside and
bypasses `internal/osfile`'s Windows path form. Extraction makes no link or device,
checks each member name's components, lstats each directory it makes and creates every
file new; a member that cannot be placed is skipped with a problem naming archive and
member. [`inputs.md`](inputs.md) has what an analyst sees.

Archive members whose names hold no backslash are extracted first, then those whose
names hold one, each group in archive order (`extractZip`, `extractTar`); on Windows a
tar holding such a name is read twice. That is how a member named with slashes wins over
one that reaches the same place only through a backslash, whatever order the archive
lists them in.

## Parsers and the parser kit

| Package | What it owns |
| --- | --- |
| `internal/parserkit` | The kit: the `Parser` interface and the optional ones (`AgentReader`, `SecondaryReader`, `ToleranceSetter`, `Marker`, `HooksDeclarer`), `Base` and its rows, the readers of files, lines, JSON lines, JSON arrays, JSONC and SQLite databases, the path builders, `Problems`, carried values and the secret identifiers. |
| `internal/parsers` | The registry: the parsers in the order that decides ties in the output (`constructors`), the routing of an artifact to the parsers offered it (`For`), and the run of every parser over a collection (`Collect`). |
| `internal/parsers/<package>` | One agent's parser, named for it. |
| `internal/growthtests` | Tests only: the growth test, which holds the output and work of every registered parser to growing in step with its input, and the tests of repeated member names and of carried values that share its helpers. |
| `internal/parserkit/parsertest` | For tests: a parse run as an analysis run does it, returning rows as `timeline.jsonl` writes them. |

A parser owns one catalog agent, lists the kinds of file it reads (`Kinds`, from which
its `Wants` is built) and emits rows from each artifact (`Parse`). A new parser is
registered by one line in `constructors` at its place; no existing line moves, since the
order is part of the output. [Adding a parser in `internal/parsers/AGENTS.md`](../internal/parsers/AGENTS.md#adding-a-parser)
is the checklist; [`development.md`](development.md) the workflow.

**Parsers match paths ignoring ASCII case.** A kind that selects files by a pattern
takes a `parserkit.RelPattern` (`MustRelPattern`), the expression written as the agent
spells the path. It is not Go's `(?i)`, which also folds letters outside ASCII (KELVIN
SIGN would match `k`). It matches the expression with its ASCII capitals lowered
against the path lowered, so the positions of its captures are those of the path as
given and a value cut from it keeps the disk's spelling.

**A parser's paths stay inside the collection.** A parser package builds no disk path
itself: outside its tests it calls none of `filepath.Join`, `Dir`, `Clean`, `Abs`,
`Rel`, `EvalSymlinks`, `Glob`, `Walk` and `WalkDir`. It takes every path it opens from
the artifact, from the kit's `Beside`, `Above`, `Under` or `Sidecar`, from `Home.PathOf`, or from
the `Child` of a `parserkit.Directory`, which `DirectoryAt` gives only for a plain
directory. Those refuse a name that is not one plain component and a link on the way
down, so a name read from the evidence cannot lead a parser out of the collection.
Every kit reader opens a regular file only, without following a link at the last element
and without waiting on a named pipe, and checks that the handle is the file it looked
at. `TestNoParserPackageBuildsAPath` in `internal/follow` fails on a path-building call
in a parser package; the kit is where those calls are made.

**A file looked for beside another is found in any ASCII case.** The kit's path
builders (`Beside`, `Above`, `Under`, `Sidecar`, `Home.PathOf`, a `Directory`'s `Child`)
and the SQLite reader's sidecars (`-wal` and `-journal`) ask first for the name as
built. When the disk has no entry of those bytes, they take the one entry of the
directory's listing that is equal to the name under ASCII folding, spelled as the listing
gives it, and none when two are; letters outside ASCII are never folded. This finds an
index, a directory named by a session id or a sidecar that the disk spells in another
case, on a disk that keeps case (Linux). Every lookup of a run shares one kept listing
per directory (`Home.Listing`), so a directory is listed once however many names are
asked of it. A path taken from a manifest row is never respelled. The cost was measured
over a collection of 126,200 files (336,133 rows): a `timeline` run made 1,834,888
`lstat` calls, 131 of which found no entry, in 25 directories of at most 12 entries,
and took about 20.7 seconds with the lookup and without it.

**Evidence JSON goes through the kit**, so an object that repeats a member name gives a
`parser:` row, and a repeat is reported once, by the parse of the file that holds it.
The tests that hold parsers to this are named in
[What the tests hold every parser to in `internal/parsers/AGENTS.md`](../internal/parsers/AGENTS.md#what-the-tests-hold-every-parser-to).

## Readers of evidence formats

| Package | What it owns |
| --- | --- |
| `internal/jsonvalue` | A JSON document as an ordered value: keys in document order, numbers as their source text, at most 10,000 levels deep without recursion; the member names an object repeats; `IsEmpty` and `Equal`. |
| `internal/tomldoc` | A TOML 1.1 document as typed values, its tables' keys in byte order and its arrays in document order, over `github.com/BurntSushi/toml`, with size and depth bounds checked before the module reads it. |
| `internal/sqlitefile` | SQLite files read without SQL and without writing, with their `-wal` and `-journal` sidecars. |
| `internal/vscodestate` | Extension global state in a VS Code family `state.vscdb`, never its `secret://` rows. |
| `internal/protowire` | Protocol buffer messages from hand-written schemas of the fields a parser reads. |
| `internal/zstdframe` | zstd data, over the vendored `github.com/klauspost/compress/zstd`, with the concurrency and window limits set once and a cut-off input told apart from a corrupt one, and the budget that bounds the bytes the zstd blobs of one database or file decompress to in all (the Zed and OpenClaw parsers); a caller that limits the decoded size of one input does so in the function it passes for the decoded bytes. |
| `internal/gitmeta` | A collected repository's remotes and branch, from the text of `.git/config` and `.git/HEAD`; git is never run, since a repository found in evidence could run its hooks or configured programs. |
| `internal/textlines` | Lines ended at LF or CRLF only, a file read a line at a time with each line over a bound skipped unkept, and the ASCII sets the formats trim. |
| `internal/timeutil` | Timestamps in the one form the timeline writes, `YYYY-MM-DDTHH:MM:SS.mmmZ`, milliseconds cut, never rounded. |
| `internal/reason` | The short, platform-independent text of a read error for a `parser:` row or a `problem:` line. |

**The SQLite reader is read-only and reads the sidecars.** A database in a collection is
hostile input, and the evidence copy must not change. `internal/sqlitefile` reads pages
and records with bounds-checked Go, executes no SQL (`CREATE TABLE` text is read only for
the columns and their defaults) and never writes, so a database is read in place.
`database/sql` would need a driver: the cgo-free one most used is SQLite's C source
translated to Go and reads memory through `unsafe` throughout, a cgo driver would end the
static cross-compiled build, and either runs the database's own schema text through a SQL
engine. The reader sees what SQLite would see in a copy: a valid rollback journal
(`-journal`) is played back, and a valid write-ahead log (`-wal`) applied up to its last
commit, by the rules the package comment of `internal/sqlitefile` gives. The `-shm`
file, an index SQLite rebuilds, is never read, so it never stands in the way. A parser opens a database only through
`parserkit.OpenDatabase`, which gives the `parser:` row's wording for each failure
(`parserkit.DatabaseError`). Damage gives an error wrapping `sqlitefile.ErrMalformed`, never
a panic.

**The TOML reader sorts each table's keys.** `github.com/BurntSushi/toml` returns tables
as unordered maps; every value and every array is the module's own, an array's elements
(arrays of tables included) in document order. `internal/tomldoc` gives every table its keys
in byte order, so one document gives the same rows, and the same keys in a value written as
JSON, on every run. `Parse` refuses a document over one mebibyte, or whose keys, tables and
arrays nest more than 32 levels deep, before the module reads it, since the module has no
bound of its own: a document of inline tables nested 30 deep, one per line, read through
the module alone took 0.3 seconds, 0.8 GB allocated and 0.35 GB resident at one mebibyte,
and 5.4 seconds, 13 GB allocated and 5.3 GB resident at 16 MiB (Apple M-series, Go 1.27).
The bound keeps one file's cost under a second, far above the few kilobytes of the TOML
files agents write.

**The repository config reader follows git.** `internal/gitmeta` reads a `.git/config`
whole, as git writes it: lines ending at a line feed or a carriage return and line feed,
an initial byte-order mark ignored, section and key names in any case, quoted values, `#`
and `;` comments, a pair on the same line as its section header, a value continued by a
backslash at the end of its line (a backslash that ends a comment continues nothing); a
line that is neither a section header nor a `key = value` pair is skipped, as are the keys
after an unterminated section header. A value git rejects, a quoted one the file ends
inside or one holding an escape git does not define (only `\\`, `\"`, `\n`, `\t` and `\b`
are escapes), is left out and listed under `problems` as
`<path>: line <n>: unterminated quoted value` or
`<path>: line <n>: unsupported escape \q`, so a config cut mid-URL or edited by hand never
yields a destination git would not read. The deprecated `[remote.name]` header form
lower-cases its name, as git does, so it names the same remote as `[remote "name"]`.

## Rows, deduplication and output

| Package | What it owns |
| --- | --- |
| `internal/timeline` | `Row`, the session summary, the marker texts of system rows, the groups of a repeated id (`Group`, `Attach`, `Choose`), shared texts (`SharedText`, `Resolve`), the stable sorts and the JSONL writers. |
| `internal/dedup` | Dropping secondary rows a primary row also records, one to one, within each source's time window, then the copies secondary sources share; the hooks an agent declares for a different match form or window. |
| `internal/rowfilter` | `--since`, `--until` and `--match` (Go regular expressions); a row is kept by string comparison of its timestamp. |
| `internal/secrets` | The recorder of what parsers identify as secret, and the replacement, where output is written, under `--no-secrets`. |
| `internal/secrets/urlcredentials` | The credentials of URLs inside longer text, by rules from RFC 3986. |
| `internal/textset` | Finding a fixed list of texts in one pass (an Aho-Corasick automaton), for the secret replacement. |

**Rows are the same in both secrets modes.** A parser returns text as written and only
identifies a secret through the kit (`parserkit.SecretText`, `SecretJSONText`,
`ReaderErrorText`); replacement happens once, in the writers, so grouping, joining,
deduplication, sorting and counting see the same values whatever the setting. The rule
and its limits are in [Analysis standards in `internal/parsers/AGENTS.md`](../internal/parsers/AGENTS.md#analysis-standards).

**Order of the analysis steps matters.** Deduplication runs on the rows as their groups
attach them (`timeline.Attach`), so a row its group leaves out neither takes a secondary
copy nor is taken. The parent each group goes with is chosen before deduplication, as the
first that the filter keeps (`timeline.Choose`), so a planted earlier row carrying a real
record's id cannot move the record's rows out of the window or give them its attributes.
`timeline.Resolve` runs only after filtering, so each shared text is written in full in
the first row of the output that names it.

**How secondary rows are matched.**
[Secondary sources in `timeline-output.md`](timeline-output.md#secondary-sources) gives
what a reader sees and each source's window. A row from a secondary source is dropped when
a row from the agent's primary store has

- the same `host`, `user`, `agent`, `turn_type` and `text`; two `tool_use` or two
  `tool_result` rows that both carry a `tool_use_id` match on the same `tool_use_id`
  instead, and never on text when the ids differ, because a mirror can record a call in
  another form than the transcript does (Codex CLI's `thread_history_1.sqlite` holds the
  parsed command, the rollout the model's arguments) and a call id is unique within a
  session; a tool row without an id matches on text. Claude Code's rows compare a slash
  command and a prompt in one form on both sides: its `history.jsonl` keeps a command as
  typed (`/rename lab-round`) where the transcript has the command in tags (a
  `slash command:` or `local_command:` row), and a paste as the expanded text the parser
  builds from the placeholder, which the transcript's prompt wraps in
  `<pasted_content id="...">` ... `</pasted_content>`; so the command matches as the
  `user` text `/<name>`, plus ` <args>` when its `<command-args>` is not empty, and a
  prompt with the wrapper removed and each run of whitespace collapsed to one space (the
  whitespace itself stays, so prompts that differ by a space stay distinct). A command
  line's window is 600 seconds, because a command that opens a picker or an overlay
  (`/model`, `/help`) is recorded in the transcript when it completes; the window extends
  forward only (a record never precedes its line by more than the source's own window), it
  applies against transcript records only (two history files keep their own window with
  each other), and within it a command line may not take a record written at or after the
  next line of the same command that could take that record (a line of the record's
  session, a session-less line of its project, or a line with neither), so a line whose
  own record is missing stays, under its own time, rather than taking a later line's
  record. A `/clear` (its history line carries the ended session, its record the new one),
  a `/logout` and an `/exit` typed while a turn ran have no record to pair with and stay;
- the same `session_id`, when the secondary row has one; when it has none, the same
  `project_path` (whatever the primary row's `session_id`), when it has one; when it has
  neither, as a text-only prompt history does, any primary row of that host, user and
  agent;
- when the secondary row has a `timestamp_utc`, a `timestamp_utc` on the primary row too,
  at most the source's tolerance apart, the bound included; when the secondary row has
  none, no time constraint, so it matches on text and scope alone. A secondary row with a
  timestamp never matches a primary row without one.

Matching is one-to-one. The secondary rows with a timestamp go first, in timestamp order,
each matched to the nearest primary row within its tolerance that no earlier secondary row
took, so a transcript cut after three of five identical prompts keeps two of the five
history lines. Then the secondary rows with no timestamp go, those with a `session_id`
first, then those with only a `project_path`, then those with neither, each group in input
order, each matched to the earliest-timestamped primary row still untaken (primary rows
with no timestamp last, in input order); taking them second keeps an undated row from
claiming the primary row a timestamped one pairs with, and taking the most specific first
lets a session's copy, not a text-only history line, take the primary row. The primary row
always survives, with its own `source_file` and `source_line`.

Last, the secondary rows that no primary row took are matched against the other secondary
rows, one-to-one, under the same rule (the tolerance of the row being tested), and a row
that matches is dropped and counted with the others. Its candidates are every secondary
row a primary row took, so a third copy of a primary event collapses onto the copy that
took it and only the primary row is left, and every secondary row tested before it: the
rows with a timestamp in timestamp order, then those with none in input order. The copy
kept of several is therefore the earliest one with a timestamp, and a copy with no
timestamp matches one with a timestamp, with no time constraint, rather than the reverse.
In this pass only, a row that finds no candidate under its own scope tries the broader
ones, its `project_path` when it has one and then any scope, so Antigravity's history line
(a project, no session) and its brain mirror line (a session, no project) of the same
prompt meet; under a broader scope a candidate whose `session_id` or `project_path`
differs from one the row records is never taken, so the same prompt typed in two sessions
stays two events. The copies of one event that several backups, snapshots, archives or
mirrors keep are thus shown once, even after the primary store is gone. A row matches only
a row from a different `source_file`, so two identical prompts in one history file, with a
timestamp or without, are both kept as the two events the file records. A `system` row
whose text starts with `parser:` is never dropped and never takes a copy, since it
describes its own `source_file` (unreadable, cut off, or holding an unparseable line), so
a history file and a transcript that fail with the same message are two problems, not one
event.

**Where a value over 4,096 bytes is cut.** A cut never ends inside a URL's credentials:
when the bound falls inside one the output replaces (user information, a password or a
credential parameter's value, or right after one) or inside a URL's scheme and its `://`
or JSON's `:\/\/`, the cut moves back to where that starts. When the word holding the
bound (a word ends at white space, a double quote, an angle bracket or a backtick) runs
past it by more than the bound itself, 4,096 bytes less the length of the mark (4,073
bytes for a value of 10,000 bytes), the word's URLs are not read, and a cut after the
word's first `://` or `:\/\/` moves back to just after it. So the kept part holds exactly
the URL credentials the whole value holds there, and under `--no-secrets` the kept part of
any other secret the cut runs through is replaced like the rest of that secret. A cut also
keeps whole or leaves out text that may be an earlier cut: each text shaped like the mark
(` [cut from <digits> bytes]`) with the 4,096 bytes up to its end.

**Which stored row the rows of a repeated id go with.**
[Rows of a repeated id in `timeline-output.md`](timeline-output.md#rows-of-a-repeated-id)
gives the rule a reader sees. A row a stored row gives only while the rows of the id go
with another stored row (a `session_message` row's own content, the `model:` row of a
later Ollama message) counts for that stored row only when a row the filters keep shows
its text in its place: a row of the id that takes the stored row's text, and under
`--since` and `--until` its time, so it is shown at that row's time; or a row the stored
row gives only while the rows of the id go with it, with the same text, shown at its own
time. A Zed link takes the stored row's text and time; the `model:` row of the Ollama
message that takes the calls names the same change at that message's time, in place of the
later message's row; an OpenCode part is shown with other text, so a match on a later
record's own content, or a window that keeps it, leaves the parts where they were and the
content shown. A stored row other than the first with a row the filters keep that nothing
carries is passed over, so the filters never hide a row they kept.

The choice is made by the filters reading the rows as the parsers gave them, before
deduplication, with every row attributed to the first stored row. The rows are then given
the chosen stored row's attributes and the rows of a form not shown are left out, so
deduplication compares exactly the rows the output shows: a row left out neither stands
for a copy in a secondary source nor is dropped as one. The filters then keep or drop the
rows as attributed, so a row kept in that first reading only beside a partner with the
same `tool_use_id` can be dropped once its session changes. `sessions.jsonl` is summarised
from the rows kept, so it describes only the rows shown.

**`--match` reads each row in full.** A pattern is matched against the row's text with
every shared text it names in full (`Row.Pieces`), not against the pointer the output
writes, so a pattern can match across the boundary between a row's own words and the
shared text, and whether a row is kept does not depend on which row holds the text. The
cost is that text once per row that names it; Go's regular expressions run in time linear
in the text they search.

## Stand-ins for the standard library

Where a package does something the standard library or a well-known module also offers,
its package comment says what it does differently; the reasons in short:

| Package | Stands in for | Why |
| --- | --- | --- |
| `internal/glob` | `path.Match`, `filepath.Match`, `filepath.Glob` | `*` crosses `/` in `MatchPath` where `path.Match` stops it, and case is ignored (ASCII) on every platform with matches spelled as the directory lists them, where `filepath.Glob` compares case exactly from the first wildcard segment on and returns the literal segments before it as the pattern spells them. The dot rule and `[!...]` are the sh glob language, compared with dash by `make test-dash`. The root check is asked before listing, and the disk is read only through `osfile` and `fsmeta`. |
| `internal/osfile` | `os` path functions | The `\\?\` form for every absolute path on Windows, so a name ending in a dot or space is the entry it names; `os` adds it only to a path of 248 bytes or more, and not when the system allows long paths. |
| `internal/syspath` | `path/filepath` | A second, canonical path form kept beside the native one, `.` and `..` resolved by name, ASCII-only comparison keys and identity-aware sets. |
| `internal/fsmeta` | `os.Lstat`, `fs.FileInfo`, `os.Open` | Every field the manifest records on every platform, opening without following a link, and the access-time hold. |
| `internal/follow` | `os.Stat`, `filepath.EvalSymlinks`, `os.Root` | Following only after the root check, with a refusal that names the link; `os.Root` refuses every absolute link, which a volume's own mount point as root needs followed. |
| `internal/walk` | `filepath.WalkDir`, `os.ReadDir` | Each listing opened through `fsmeta.OpenDir` and kept in directory order (the project's choice, documented with the manifest), where `filepath.WalkDir` opens each directory itself and sorts by name. |
| `internal/evidencepath` | `path/filepath` | The rules of the machine that wrote the evidence, not of the host. |
| `internal/jsonvalue` | `encoding/json` into `any` | Key order and number text kept. |
| `internal/tomldoc` | `toml.Decode` into a map | Size and depth bounds checked before the module reads the document, and a typed value whose tables' keys are in byte order. |
| `internal/sqlitefile` | `database/sql` and a driver | No SQL, no write, no cgo or `unsafe`. |
| `internal/protowire` | `google.golang.org/protobuf` | A damaged field costs only itself, and invalid UTF-8 in a string becomes U+FFFD, where the module refuses the whole message; the module would also be one more dependency for one parser. |
| `internal/zstdframe` | the vendored `zstd` package used directly | Concurrency and window limits set once (the module's defaults decode on up to four goroutines and accept a 512 MiB window), and a cut-off input told from a corrupt one, which the module's errors do not. |
| `internal/textlines` | `bufio.Scanner`, `strings.Split`, Unicode trims | A line over the caller's bound is flagged and skipped and reading goes on, where `bufio.Scanner` stops; trims and case folding are ASCII only, where `strings.TrimSpace`, `strings.Fields` and `strings.EqualFold` are Unicode-aware; invalid UTF-8 becomes one U+FFFD per bad byte, where `strings.ToValidUTF8` gives one per run. |
| `internal/textset` | `strings.Contains`, `strings.Replacer` | `strings.Replacer` takes the first listed text that matches, not the longest, so part of an overlapping secret would stay, and it cannot say which texts occur; the cost here does not grow with the number of texts, which whoever controls the evidence decides. |
| `internal/timeutil` | `time.Parse` with `time.RFC3339` | The date forms agents write, and epochs read exactly from their digits. |
| `internal/rowfilter` | `time.ParseDuration`, `time.Parse` | Days, weeks, months and years with calendar arithmetic, and named periods. |
| `internal/reason` | `err.Error()` | One wording of each common condition on every platform; Windows words these errors as the system's own messages, and an error's own text carries the operation and the path. |
| `internal/regtext` | the Win32 string helpers | Embedded NULs kept, so a value is refused rather than shortened. |
| `internal/runlog` | `log` | The project's time layout from an injected clock. |
| `internal/hostcmd` | `os/exec` | A runner the tests can replace, the lookup in the system directories before `PATH`, a relative `PATH` entry skipped where `exec.LookPath` stops at one that holds the program with an error, and the C locale; the bounded wait after a cancel is `Cmd.WaitDelay`, which the package sets. |
| `internal/secrets/urlcredentials` | `net/url` | Credentials found inside longer text, where `net/url` parses one URL. |

`internal/timeutil` tries the layouts of the ISO forms by how often a form occurs, the
zoned seconds forms first: a `2026-10-01T09:30:00.123Z` timestamp took 386 ns and 16
allocations with the three layouts that have no zone tried first and 115 ns and 1 allocation
with the zoned seconds layouts first (Apple M-series, Go 1.27).

When the reason stops holding, the package goes
([Go standards](../internal/AGENTS.md#standard-library-and-readers)).

## Function pairs

A function whose work differs by platform is written once per platform file, under one
name and with one comment shape, rather than as a `runtime.GOOS` switch: the files end
`_unix.go`, `_linux.go`, `_darwin.go` or `_windows.go`, or carry a build constraint, and
code that is the same everywhere stays in the plain file. A function is split only
where a platform fact makes the platforms differ, and its comment names that fact.
`RootCheck.Reached` in `walk/rootrules_unix.go` and `walk/rootrules_windows.go`, or the
methods of `stage.Tree` in `stage/tree_unix.go` and `stage/tree_windows.go`, are such
pairs. A change to one
side is checked against the other in the same commit, and every platform runs its own
side in CI.

## Tests that freeze the output

**The fake disk image.** `internal/collect/imagetest` builds, for tests only, the image
`collect` runs over, by replaying a committed manifest:
`internal/collect/imagetest/testdata/image_unix.txt` on Linux and macOS and
`image_windows.txt` on Windows. A committed tree or archive could not hold it: it has
names holding `"` and `\`, links, sockets, named pipes, shut directories, junctions and
deny rules. Each home holds only one operating system's paths and no two entries differ
only in letter case ([The fixture image](testing.md#the-fixture-image)); a home holding
both spellings of a directory is built on purpose by a fixture method. Each line is a quoted path, a kind, its
argument and attributes; the file is edited by hand, kept sorted, and its tests fail on a
line out of order or not as `Format` writes it. When a catalog line gains a fixture, add
its file line in sorted place.

**Expected collection output.** `TestCollectWritesItsGoldenOutput` in `internal/collect`
builds the program, runs each case over the image (always with `-r` on a root built for
the test) and compares every output with
`internal/collect/testdata/golden/<directory>/<case>/`: `manifest.jsonl`,
`collection.json`, `log.txt`, `stdout.txt`, the archive's member list and the exit code.
`unix/` is read on Linux and macOS, with `linux/<case>/` or `darwin/<case>/` holding only
how that platform differs; `windows/` on Windows. A file of a case may be a delta from
the default case's file (`name.delta`). Paths, times and other values that differ per
run are normalised before the comparison. `internal/walk` has the same kind of test over
an edge image (`TestEdgeImageRowsLogAndStagingTree`, `internal/walk/testdata/`).

**Expected analysis output.** `TestGoldenOutputOfTheAnalysisCommands` in
`internal/analyze` runs `detect`, `timeline` and `fleet` over the inputs under
`internal/analyze/testdata/golden-inputs/` and the committed example collection, and
compares stdout and each output file with `internal/analyze/testdata/golden/<case>/`;
only the working directory is normalised, to `{ROOT}`, and a file over 32 KiB is kept
gzip-compressed (read one with `gunzip -c`).

**Updating them.** `DOUBLEAGENT_UPDATE_GOLDEN=1` rewrites the expected files of every test
the `go test` run includes that compares them, the example blocks of
[`docs/timeline-output.md`](timeline-output.md) among them when `internal/analyze` runs
(`-run` narrows the set), and nothing else does:

```sh
export GOFLAGS=-tags=noasm,nounsafe
DOUBLEAGENT_UPDATE_GOLDEN=1 go test ./internal/collect -run TestCollectWritesItsGoldenOutput
git diff internal/collect/testdata
```

Read every changed line before committing: the diff is the change's effect on the
output. On Linux and macOS this rewrites only the current platform's view; the other
platform's files come from a run there (CI on the other runner, or a lab VM).

**The coverage list.** `TestEveryCatalogLineLeavesItsEvidence` runs the default,
`--no-secrets` and `--full` runs over the images and needs evidence of every table line
in the output, unless `internal/collect/testdata/coverage-uncovered.txt` gives the reason
the test derives for it: `none` (no image holds a path the line matches),
`unix-only` or `windows-only`, or `linux-unreached`, `darwin-unreached` or
`windows-unreached` (the image holds a matching path that no run on that platform
reaches). `DOUBLEAGENT_UPDATE_GOLDEN=1` rewrites this platform's reasons. A new line that
lands under `none` or an `-unreached` reason is a missing fixture, not an answer.

**Growth cases.** Every parser, for every kind of file it lists, ships growth cases in
`internal/growthtests/growth_<package>_test.go`: a function returning a `growthSet` (the
parser's name, its cases, and the kinds that need none, each with a reason), added to
`growthSets()` in registry order. A case names its kind and one of the shapes in
`growth_test.go` (many records naming one large value, a repeated id, one long carried
value, deep nesting and damaged siblings, many files that look at each other, equal join
keys, directories that cannot be listed), and builds the home's files at a size `n`.
`TestEveryParserGrowsInStepWithItsInput` parses each case at `n` and `2n` and fails when
the rows, their bytes, the allocations or the bytes allocated grow by more than the
limits [the parser rules](../internal/parsers/AGENTS.md#what-the-tests-hold-every-parser-to) give;
`TestEveryFileKindHasGrowthCases` fails for a kind with no case and no exemption, and
`TestWantsIsTheUnionOfTheKinds` for a `Wants` that disagrees with the kinds. The measures
are counts, never times, so the result does not depend on the machine.

[`testing.md`](testing.md) has how to run the suites and the checks CI runs.
