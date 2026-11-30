# Collection options

`doubleagent collect [options]` takes every option on this page, the same
on Linux, macOS and Windows. A run with no options collects every user of
the live host into the current directory. `doubleagent collect --help`
prints the short form of the table below.

## Option reference

| Option | Default | Meaning |
| --- | --- | --- |
| `-o`, `--output DIR` | the current directory | Where the archive, its `.sha256` file, the manifest, `collection.json` and the log are written. Created, with any missing parents, when it does not exist. Ignored under `--inventory`, which writes nothing. Inside a directory the run collects, the run's own files and staging directory get no row and are not archived; the files of earlier runs there are collected like any other file. On an output directory that treats two different names as one, one of two such files is not staged and its row says why ([Case and Unicode form in the output directory](#case-and-unicode-form-in-the-output-directory)). |
| `-r`, `--root DIR` | none: live mode | The root of a mounted disk image or offline volume, which switches the run to image mode: homes, projects, Docker volumes and startup files are looked for under `DIR`, and every path in the output keeps `DIR` in front. A relative `DIR` is resolved against the current directory, and it must be a directory (a link to one is followed). In image mode nothing behind a link whose target leads out of `DIR` is listed, read or recorded, in any step; the log names each such link once. On Linux and macOS `-r /`, and any spelling that comes to `/` (`-r /tmp/..`), is live mode, and so is `-r ""`. On Windows every `-r` is image mode, a drive root such as `-r C:\` included. |
| `-u`, `--users LIST` | every home found | Comma-separated user names; only their homes are collected. A name is compared with the user name from the password database, or with the directory name for a home found under a home parent such as `/home` or `C:\Users`. A live run on Linux or macOS compares names exactly; a live run on Windows, and image mode on every system, ignore letter case. The list also limits the per-user Docker and Podman volume directories and the projects found through the users' own agent state. A name that matches no home is logged as `WARNING: -u NAME matches no user home; homes found for: A, B` (or `none`), and a list naming nobody (`-u ,`) as `WARNING: -u lists no names`. |
| `-p`, `--project DIR` | none | An extra project directory whose project-level files are collected, as for a project found in an agent's state. Repeat the option for each directory. `DIR` is a path on the machine running the command and is never put under the root, so in image mode give it with the mount point (`-p /mnt/evidence/srv/app`). A relative path is joined to the current directory with `.` and `..` taken away by name, whether or not it exists, and a directory given twice is collected once. In image mode a path outside the root is logged `Project DIR: is outside the image root; not walked` and gets no row. A value that is not a directory is logged `WARNING: project given with -p is not a directory: DIR: <reason>` and gets one `error_read` row. Ignored with `--no-projects`. |
| `--full` | off | Collect what the default exclusions leave out: model weights, caches, extension and daemon binaries, marketplace clones and the other subtrees under `# excluded unless --full` in `--list`. |
| `--no-secrets` | off | Leave credential files out. Each gets a `skipped_secret` row with its size, instead of being collected and flagged `secret: true`. Startup files collected for a relocation hint are credential files too. |
| `--no-projects` | off | Skip project discovery and the `-p` directories. |
| `--no-docker` | off | Skip the Docker and Podman named volumes and the Docker Desktop check ([Docker volumes](docker.md)). |
| `--max-file-size MB` | `256` | Skip a file larger than this many MiB (1 MiB is 1,048,576 bytes) with a `skipped_size` row. A whole number of MiB, digits only; `0` means no limit. A symlink is never skipped for its size. |
| `--env-scan-home` | off | After the startup files, also search every other regular file of each home and project for the names of the relocation variables ([Search the whole home](relocation.md#search-the-whole-home)). Slow on a large home. It only reads; a file that names a variable is collected like a startup file. |
| `--env-scan-max-size MB` | `1` | With `--env-scan-home`, leave a file larger than this many MiB unsearched and count it in `collection.json` `relocation.files_skipped_size`. A whole number of MiB; `0` means no limit. Recorded even without `--env-scan-home`. |
| `--no-preserve-atime` | off | Open every file the run reads for reading alone. By default a run on Windows also opens each file with the right to change its attributes, so it can ask Windows to keep the file's last-access time through the run's own read; some security software watches for that right ([Access times](deployment.md#access-times)). With this option a read may change a file's access time on disk; the manifest still records each collected file's access time from before the read. No effect on Linux and macOS, where files are always opened for reading alone. |
| `-k`, `--keep-staging` | off | Keep the staging directory, `.stage-<host>_<time>_agent-artifacts` in the output directory, which holds the archive's contents unpacked. On Windows its `fs` directory is marked case-sensitive, so it can hold two names that differ only in case; open it with tools that respect that setting. |
| `--inventory` | off | Write nothing: walk the catalog, count what a collection would take and print one JSON line for the host and one per user and agent to standard output ([Inventory mode](collect-inventory.md)). |
| `--list` | | Print the catalog tables and exit. |
| `-q`, `--quiet` | off | Print only the final summary. The progress lines still go to the log file. |
| `-V`, `--version` | | Print `doubleagent <version>` and exit. |
| `-h`, `--help` | | Print the usage text and exit. |

Sizes are given and recorded in whole MiB on the command line and in the
log (`max_file_size=256MB`), and in bytes in `collection.json`
(`max_file_size_bytes: 268435456`).

## How the command line is read

Options may be written with one dash or two (`-output DIR`, `--output DIR`),
with the value as the next argument or after `=` (`--output=DIR`, `-o=DIR`).
A switch takes no separate value, but accepts `=true` or `=false`
(`--quiet=false`). `--` ends the options. An option given twice takes its
last value, except `-p`, which adds a directory each time. `collect` takes
no argument that is not an option.

A mistake anywhere on the line stops the run before it reads anything, even
when the line also holds `--help`, `--version` or `--list`. Each mistake is
printed on standard error as one line starting `doubleagent collect: `,
followed by the usage text, and exits `1`:

```text
doubleagent collect: flag provided but not defined: -bogus
doubleagent collect: flag needs an argument: -o
doubleagent collect: unexpected argument: stray
```

A size that is not a whole number of MiB is one line without the usage
text: `Invalid --max-file-size: 1.5` or `Invalid --env-scan-max-size: x`.
On a line without a mistake, `--help` wins over `--version`, and
`--version` over `--list`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | An archive was written, even if some files could not be copied (`error_copy` rows) or some directories could not be read (`error_read` rows). Also when a collection run's terminal or the reader of its output goes away during the run (a pipe whose reader ended, a remote console that detached, a terminal that hung up): the run drops what it cannot print and finishes, and the log file and `collection.json` hold everything ([Log](collection-output.md#log)). With `--inventory`, the walk ran, even if homes or Docker data were unreadable. Also `--list`, `--version` and `--help`; on Linux and macOS a pipe whose reader ended stops those three by the `SIGPIPE` signal instead, which is harmless, since they write no files. |
| `1` | A command-line mistake, or a size value that is not a whole number. |
| `2` | The run could not start or could not finish: the root is not a directory (`Root is not a directory: DIR`); the output directory cannot be created (`Cannot create output dir: DIR`); the current directory cannot be read to make a relative `-o` absolute (`Cannot read the current directory to resolve output dir DIR: REASON`); the staging directory, the manifest or the log cannot be created (`Cannot create staging dir: REASON`, `Cannot create manifest: REASON`, `open log PATH: REASON`), for example because the run may not enter or write the output directory (`Cannot create staging dir: mkdir DIR/.stage-NAME: permission denied`, on Windows `mkdir DIR\.stage-NAME: Access is denied.`) or because something already holds the name, which is never written through; the staging directory just made is not one the run can take as its own (`Cannot create staging dir: open DIR: is not an empty directory this run can take as its own; the directory made there is left as it is`); `collection.json` cannot be written (`FATAL: collection.json not written: REASON`); or the archive could not be written (`FATAL: archive not written: REASON`, the reason naming the file) or moved to its name (`FATAL: archive not moved to its name: REASON; it is complete as PARTIAL, with its .sha256 file beside it`). A failure before the log is open is a message on standard error; one after it, a `FATAL:` line in the log. [Output files](collection-output.md#output-files) says what each case leaves and what to do with a `.partial` archive. Under `--inventory` only the root is checked, and a standard output that is a pipe whose reader ended or a terminal that hung up is fatal too, since the inventory is the run's only output (a `FATAL:` line on standard error unless `-q` is given). A standard output closed before the run starts (`>&-` in a shell) is not: the program is given the null device in its place, the inventory is lost and the run exits `0`. |
| `130` | Interrupted: `INT` or `TERM` on Linux and macOS, or on Windows Ctrl+C, Ctrl+Break or closing the console window, after which Windows ends the process within seconds whatever it is doing, so the steps below may not finish. A hangup (`HUP`) is not an interrupt: the run continues. Nor is `INT` for a run started with it ignored, as a shell that is not interactive starts a background job with `&` (`nohup ... &` from a script among them); `TERM` still stops such a run. The log gets `interrupted`, the staging directory is removed unless `-k` was given, and the partial archive, its `.sha256` file and `collection.json` are removed, leaving the log and the manifest of what was done until then, and no archive; an `--inventory` run, which writes no files, exits `130` also while a reader that stopped reading holds its output, and its standard output may then not hold the whole inventory ([Log](collection-output.md#log)). A program the run had started (`getent`, `dscl` or `plutil`) is stopped, and none is started after it. A request that arrives once the archive's move to its name has begun, just before the `done:` line, changes nothing: the run finishes as if it had not come. A second request ends the run at once with `130`, whatever it is doing, without the steps above: the staging directory is left, as a run ended without cleaning up leaves it ([Output files](collection-output.md#output-files)); once the move has begun, it waits for the move and the `done:` or `FATAL` line, then ends the run with `0` or `2`. For a logoff or shutdown on Windows, see [Long or watched collections](deployment.md#long-or-watched-collections). |

## Case and Unicode form in the output directory

Some file systems take two different names for one: names that differ in
letter case on the default macOS volume, on exFAT and FAT drives and on a
Windows volume whose staging directory cannot be marked case-sensitive;
names that differ only in Unicode form (the same accented letter stored as
one character, or as a letter and a combining mark) on every macOS volume;
and, on a Windows volume that makes 8.3 short names, a name shaped like one
(`CLAUDE~1`). When the evidence holds two such names (from a Linux image,
or a case-sensitive directory), the output directory can hold only one of
them. The run never writes one over the other: the second file gets an
`error_copy` row with no archive path and the error
`the output directory takes its name for another file's, link's or directory's; not staged`,
and a second link keeps its `symlink` row with that reason after
`not recreated in the archive:`. When the run finds that its output
directory merges names, the log's start lines include
`NOTE: output directory DIR ignores letter case or Unicode form in names; ...`.

To keep both, write the output to a file system that compares names byte
for byte, such as Linux ext4 or XFS; for names differing only in case, a
case-sensitive volume is enough. On Windows the run marks its staging
directory case-sensitive where the file system allows it.

## `--list`

`--list` prints the catalog bundled into the program, the same text as
`doubleagent catalog`, as tables, each under a heading line:

| Heading | Lines |
| --- | --- |
| `# home artifacts (agent\|glob relative to home)` | Where each agent keeps its state under a home. |
| `# project artifacts (relative to each discovered project)` | The project-level files collected from each project. |
| `# excluded unless --full` | The subtrees left out by default, as patterns relative to the home, project or volume; a pattern starting with `volume\|` applies only in a volume. |
| `# credential files (flagged secret, skipped with --no-secrets)` | The patterns that mark a file `secret: true`, relative to the home, project or volume; a pattern starting with `volume\|` applies only in a volume. |
| `# docker volumes (agent\|volume name glob)` | The Docker and Podman volume names that belong to an agent. |
| `# relocation variables (agent\|VARIABLE\|home-relative path it replaces)` | The environment variables that move an agent's files. |
| `# startup files searched for them (scope\|glob; scope home, system or project)` | The files searched for those variable names. |

Lines starting with `#` inside a table are comments naming the agent or the
source of a line.

## Environment

`doubleagent collect` reads no settings from the environment. To list the
users of a live Linux or macOS host it runs `getent passwd` (reading
`/etc/passwd` when `getent` fails) and, on macOS, `dscl`; in image mode it
reads the image's `etc/passwd` instead. On macOS only, live or in image
mode, it reads a launchd property list's values through `plutil`; a
property list read on Linux or Windows, over a macOS image too, gets no
value (`no plutil`), whatever program of that name is on `PATH`. It looks
for these programs in `/usr/bin`, `/bin`, `/usr/sbin`, `/sbin` and
`/usr/local/bin` first, then along `PATH` (skipping a relative entry), and
runs them with `LC_ALL=C`. Copying, hashing, archiving and searching are
done by the program itself.

On Windows it reads `PROCESSOR_ARCHITECTURE` for `collection.json` `platform`,
and, in a live run, `SystemDrive` for the drive whose `Users` directory
holds the profiles (default `C:`) and `ProgramData` for the Docker and
Docker Desktop data.
