# Windows

A collection on Windows, live or over a Windows disk image, meets things a
Linux or macOS host does not have: reparse points (the mechanism behind
symbolic links, junctions and some special files), files held open by a
running program, paths longer than 260 characters, directories marked
case-sensitive, short 8.3 names, file owners that are accounts rather than
numbers, and environment variables kept in the registry. Read it to know
what each leaves in the manifest and the log of a Windows collection. The
archive is the same `.tar.gz` on every platform.

## Symlinks and reparse points

A reparse point is an NTFS entry whose contents a file system filter
interprets, named by its reparse tag; symbolic links and junctions (an
older kind of directory link) are the common ones. The run reads each
entry's own reparse tag, never following it:

- A symbolic link or a junction gets a `symlink` row with its target as
  stored, and is never followed. It is recreated in the staging directory
  and stored in the archive as a link with that target; a junction is
  recreated as a directory symlink to the same target. A relative target
  stays relative, and a target that does not exist is kept.
- Any other reparse point is a special file: an AF_UNIX (Unix domain)
  socket, such as the ones Codex CLI keeps under
  `.codex\app-server-daemon` while its daemon runs, a cloud-file placeholder
  (a file in a folder that a sync client such as OneDrive manages), a
  deduplicated file, a WSL symlink or an app execution alias. It gets a
  `skipped_special` row of `type` `other` and is never opened, followed or
  copied. A directory that is a reparse point of any kind is not walked.
  Collect a cloud-synced folder by hand if it matters.

The `attributes` field of such a row includes `ReparsePoint`
([Manifest fields on Windows](#manifest-fields-on-windows)), and the
`owner` field of a link is the link's own owner, not its target's.

Creating a symbolic link needs the `SeCreateSymbolicLinkPrivilege`, which
Administrators hold, or Developer Mode, which lets any account create one.
Without either, a link cannot be recreated in the staging directory: its
row keeps the target but has no `archive_path`, its `error` starts
`not recreated in the archive:` with Windows's reason, and the log has
`symlink not recreated: PATH: REASON`.

### Hard links and unreadable directories

An NTFS hard link is not a reparse point, so each of its paths is an
ordinary file: every path gets its own `collected` row and is copied and
archived once per path. Antigravity's `cli.log`, a hard link to the newest
file under its `log\` directory, is collected twice this way
([Per-user storage in `research/antigravity.md`](../research/antigravity.md#per-user-storage)).

A directory that the walk cannot list or enter gets an `error_read` row
([Privileges](privileges.md)). A directory that a wildcard in a catalog
line has to list (`.local/share/*/flow_states.db*` lists every directory
under `.local\share`) and cannot gets no row.

## Locked files and long paths

Every file is opened with shared access for reading, writing and deletion,
so a file held open by a running editor or agent (Cursor's `state.vscdb`,
Electron LevelDB stores) still copies. A file that a running program opened
without sharing, or with a byte range locked, cannot be read and gets an
`error_copy` row with Windows's reason. On live hosts this has been the
case, in the profiles of Electron agent apps such as Claude Desktop,
Antigravity and the ChatGPT desktop app, for the Chromium cookie store
`Network\Cookies` and `Cookies-journal`, and for the `LOCK` files of the
`Local Storage\leveldb` and `Session Storage` LevelDB stores (LevelDB is
the key-value store Chromium keeps them in). The ChatGPT app also held its
package's settings hive `Settings\settings.dat` with its `.LOG1` and
`.LOG2` logs, and its bundled Codex the
`.codex\.sqlite-maintenance.lock` and
`.codex\thread-writer-locks\<uuid>.lock` files. The lock files are empty,
so what is lost is the cookie store (the agent's session cookies, flagged
secret) and the settings hive; close the app, or collect from an image, to
get them.

A file's size, times, attributes and identity come from the file itself,
not from its directory's listing, which NTFS updates later and can show
older values for a file a running program keeps writing, a file written
through another hard link or a directory that just gained a child. A file
that cannot be opened at all, such as `pagefile.sys`, is described by its
directory entry, with no identity. A `collected` row's `size` is the number
of bytes copied, so it matches the `sha256` and the archive member.

Paths longer than 260 characters, on a drive or a network share, are
listed, copied and hashed without `LongPathsEnabled` set on the host, and
so are the staging directory's, which are longer than the source's by the
output directory, the `.stage-<name>` directory and `fs\<drive>`. The
manifest, the log, `collection.json` and stdout hold the plain path, never
the extended-length `\\?\` form the run uses to reach such paths, and an
error quoted in a row has that prefix removed.

## Case-sensitive directories and short names

Windows can mark a single directory case-sensitive, and WSL (the Windows
Subsystem for Linux) marks the directories it creates. Inside one, `Alice`
and `alice` are two entries, and a catalog line or a path given on the
command line matches only its exact spelling. The run treats two spellings
of a path as one entry only when the file system gives both the same
identity, or neither exists, so it keeps two such homes, files or projects
apart, and it marks its own staging directory case-sensitive so both are
archived. Elsewhere letters' case is ignored, as Windows does: in catalog
matches, Docker volume names, `-u` names and registry value names.

A volume that makes 8.3 short names (the `CLAUDE~1` form older programs
use) takes a name shaped like one for the directory it names, marked
case-sensitive or not. When the evidence holds a file whose name the
output directory takes for another's, by letter case or by short name, the
second is not staged
([Case and Unicode form in the output directory](collect-options.md#case-and-unicode-form-in-the-output-directory)).

## Manifest fields on Windows

A row written on Windows has two more fields, `owner` (the account owning
the path, `DOMAIN\name`) and `attributes` (`Directory, ReparsePoint`), after
`mode`; `uid`, `gid` and `mode` are `0`, `0` and `""`, and `ctime` is `0`.
Paths are in Windows form, with backslashes, and a live host's
`archive_path` starts `fs/<drive letter>/`.
[Manifest](collection-output.md#manifest) describes every field.

## Access times

Whether reading a file updates its last-access time is a system-wide
setting on Windows. By default a run asks Windows to leave each file's
access time as it was for the run's own read, and logs any file where that
did not hold; `--no-preserve-atime` turns this off.
[Access times](deployment.md#access-times) has the details.

## The registry step

On a live Windows host the relocation step also reads the registry, where
Windows keeps user and machine environment variables: the system
`Environment` key and, for each collected user whose hive is loaded, that
user's `Environment` and `Volatile Environment` keys, with the latter's
session subkeys. It never loads a hive, since loading one writes to the
user's `NTUSER.DAT`, and on a default system only Administrators can open
another user's loaded hive. `collection.json`
`relocation.registry` lists the users read, not loaded and denied.
[The registry](relocation.md#the-registry) says which values give hints and
how their `%NAME%` references are replaced. Image mode, and runs on Linux
and macOS, read no registry; `relocation.registry.reason` says which.

## Image mode on Windows

Every `-r` is image mode on Windows, a drive root such as `-r C:\`
included ([Options](collect-options.md#option-reference)): the run reads no
registry, not even its profile list, and finds homes as on Linux and macOS
([Home directory discovery](coverage.md#home-directory-discovery)). Every
file and directory the run opens is also checked, after it is opened, to
lie under the image root; one that Windows opened outside it (through a
link the path check could not see) is not copied or listed, and is logged
once as
`<path>: the root check allowed it but Windows opened it outside the image root; nothing from it was used`
([The image root in `internals.md`](internals.md#the-image-root) has the
detail).
