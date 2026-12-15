# artex

ARTEX (catalog agent `artex`) is a self-hosted AI penetration-testing platform: a Go server that
embeds a Next.js web console, keeps its records in PostgreSQL, and runs model-driven agents (a
planner, a main agent, workers that each pursue one "intent", meaning one line of attack, and chat
assistants) that execute shell commands against targets. It has one surface, the server and its
web console, started either under Docker Compose or as a single binary beside its own folders. Its
agent loop is Norma, a separate Go library by the same author, which writes the transcripts as
JSONL files (one JSON object per line). The original repository, `Autumn-27/ARTEX`, has been
deleted; this page covers seven pinned versions, a mirror of the original 0.3.15 and six forks,
one of them renamed ScopeWeaver, which is collected under this agent. It has no lineage with
another catalog agent. No parser exists; the parser state is `backlog`, and the transcripts can be
parsed from the data folder ([Parser plan](#parser-plan)).

## Source and evidence

The seven versions below are named by their short letter in the tables of this page. A claim
about a version rests on that version's source at the commit given, read with `git show`,
`git grep` and `git diff` in clones made without a working tree; nothing was built, installed,
pulled or run, and nothing the sources name was contacted. A fact shared by several versions is
cited at U in prose and per version in the tables.

| Short | Repository | Pinned at | Commit | Norma copy |
| --- | --- | --- | --- | --- |
| U | the mirror [Hinln/ARTEX](https://github.com/Hinln/ARTEX) of the deleted original, 0.3.15 | the commit of 2026-10-07 | [`e6ec569`](https://github.com/Hinln/ARTEX/commit/e6ec56999175509551a1e43a3ee3b053d0941bd9) | [Autumn-27/Norma](https://github.com/Autumn-27/Norma) `v0.4.3`, [`320ae32`](https://github.com/Autumn-27/Norma/commit/320ae32989da97dd91469bb89164cbfe87d83d5d) |
| R | [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) | tag `v0.3.41`, committed 2026-12-15 | [`c8a694f`](https://github.com/RuoJi6/ARTEX/commit/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a) | `v0.4.3`, [`320ae32`](https://github.com/Autumn-27/Norma/commit/320ae32989da97dd91469bb89164cbfe87d83d5d) |
| B | [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX) | tag `v0.7.2`, committed 2026-12-14 | [`1418228`](https://github.com/BaaRai/ARTEX/commit/1418228fc374b9df6bcb2fa1dded695571bf7ceb) | [BaaRai/Norma](https://github.com/BaaRai/Norma) `v0.4.14`, [`d582d87`](https://github.com/BaaRai/Norma/commit/d582d87d153a9d64ce5a810997317730b1f49561), by a `replace` line ([`go.mod:79`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/go.mod#L79)) |
| G | [jiwoochris/artex-global](https://github.com/jiwoochris/artex-global) | head of `main`, committed 2026-11-19 | [`06b36d7`](https://github.com/jiwoochris/artex-global/commit/06b36d7219244c5e2b6467394f60eca160c785cf) | `v0.4.4`, [`70d12d9`](https://github.com/Autumn-27/Norma/commit/70d12d96de11030137b968e7637385fb09529109) |
| S | [cskwork/scopeweaver](https://github.com/cskwork/scopeweaver), renamed ScopeWeaver | head of `main`, committed 2026-12-09 | [`a4815b6`](https://github.com/cskwork/scopeweaver/commit/a4815b69f5ccdec57976e174d51b10554faa6894) | the folder `third_party/norma` in its own tree, by a `replace` line ([`go.mod:65`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/go.mod#L65)) |
| K | [bdg9412/artex-ko-plus](https://github.com/bdg9412/artex-ko-plus), which calls itself AegisLoop ([`README.md:13`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/README.md#L13)) | head of `main`, committed 2026-11-07; the repository has no tags | [`556495c`](https://github.com/bdg9412/artex-ko-plus/commit/556495c52ce724f02858b02d0efd61af93dcac1b) | `v0.4.3`, [`320ae32`](https://github.com/Autumn-27/Norma/commit/320ae32989da97dd91469bb89164cbfe87d83d5d) |
| F | [failsafe-security/artex](https://github.com/failsafe-security/artex) | head of `main`, which is tag `v0.3.32-failsafe.3`, committed 2026-12-09 | [`e4d45ea`](https://github.com/failsafe-security/artex/commit/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9) | `v0.4.3`, [`320ae32`](https://github.com/Autumn-27/Norma/commit/320ae32989da97dd91469bb89164cbfe87d83d5d) |

The Norma version each one requires is its `go.mod` line 6 ([`go.mod:6`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/go.mod#L6), [`go.mod:6`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/go.mod#L6),
[`go.mod:6`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/go.mod#L6), [`go.mod:6`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/go.mod#L6), [`go.mod:6`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/go.mod#L6)). The commit dates are in UTC. G and S also
carry release tags on other commits than the heads read here. On 2026-12-15 GitHub's latest release
(`gh api repos/<owner>/<repo>/releases/latest`) was `v0.3.41` for `RuoJi6/ARTEX`, `v0.7.2` for
`BaaRai/ARTEX`, `v0.3.15-global.1` for `jiwoochris/artex-global`, `v0.9.6` for
`cskwork/scopeweaver` and `v0.3.32-failsafe.3` for `failsafe-security/artex`;
`bdg9412/artex-ko-plus` has no release. The six forks read were the maintainer's choice on the
same day.

**The deleted original.** The repository `Autumn-27/ARTEX` answers `HTTP 404 Not Found` to
`gh api repos/Autumn-27/ARTEX` (run 2026-12-15); the account `Autumn-27` still exists. U is the
commit [`e6ec569`](https://github.com/Hinln/ARTEX/commit/e6ec56999175509551a1e43a3ee3b053d0941bd9), tree `bcee5171ddb6ce4d8daacbd13b6b36d5f7601b2b`, authored by `Autumn-27` with the
message "docs(changelog): 定版 0.3.15" ("final 0.3.15"). It is taken to be the original 0.3.15
because its changelog names that release ([`CHANGELOG.md:7`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/CHANGELOG.md#L7)), its Go module is
`github.com/Autumn-27/artex` ([`go.mod:1`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/go.mod#L1)), and on 2026-12-15 the GitHub API served the same
commit with the same tree from `Hinln/ARTEX`, `RuoJi6/ARTEX`, `BaaRai/ARTEX`, `acheong08/artex`,
`iAm-182/ARTEX`, `wpsec/ARTEX-Pro` and `failsafe-security/artex`. The author field is text the
committer writes, and repositories of one fork network share commits on GitHub, so neither proves
authorship; the original can no longer be compared. The mirror has one later commit,
[`f3e3f54`](https://github.com/Hinln/ARTEX/commit/f3e3f54b6c93916388a0a3dc6a439893a9abe37a)
("fix: use Hinln/ARTEX for authenticated release updates"), whose `git diff --stat` against U
touches `.env.example`, `README.md`, `docker-compose.yml`, `selfupdate/github.go`,
`selfupdate/github_test.go` and `selfupdate/stage.go`; its content was not read.

Software Heritage archived the original (origin SWHID
`swh:1:ori:111eda8b81a7f6ed7d0185e695bcb2e7da4ce159`). A full visit, visit 1 on 2026-10-07 at
14:25:51 UTC, saved snapshot `f678847b038f94dc4e3dfccb11bad9db7d3d5775`
([Software Heritage visit 1, its latest visit with a snapshot](https://archive.softwareheritage.org/api/1/origin/https://github.com/Autumn-27/ARTEX/visit/latest/?require_snapshot=true)),
in which `refs/heads/main` is
[`e6ec56999175509551a1e43a3ee3b053d0941bd9`](https://github.com/Hinln/ARTEX/commit/e6ec56999175509551a1e43a3ee3b053d0941bd9),
U's commit at the mirror
([Software Heritage snapshot f678847b](https://archive.softwareheritage.org/api/1/snapshot/f678847b038f94dc4e3dfccb11bad9db7d3d5775/)).
The snapshot's `refs/tags/v0.3.15` is the annotated tag object
`7d8c1358cfcf73601a00e9edb39184f1eae2f715`, whose target was not read. The maintainer saved both
API answers on 2026-12-15.

Other forks and mirrors of ARTEX exist on GitHub; they were not read.

Vendor documentation, each page opened 2026-12-15: Docker's
[Specify a project name](https://docs.docker.com/compose/how-tos/project-name/) and
[Compose file volumes](https://docs.docker.com/reference/compose-file/volumes/), and PostgreSQL's
[Database File Layout](https://www.postgresql.org/docs/17/storage-file-layout.html). Third-party
reports on ARTEX intrusions and on a backdoored image, each opened 2026-12-15, are cited where they
are used ([Victim host](#victim-host)).

### Observed

- No real install. Nothing was installed, built, pulled or run.

### Source reviews

- 2026-12-15: first review, of the seven versions U, R, B, G, S, K and F at the commits above and
  the Norma copies they use: the install and data folders, the Compose and `docker run` volumes,
  the key files, the transcript format, and what the agent leaves on the hosts it attacks.

## Collection

### Per-user storage

ARTEX resolves no home folder for its state. A `git grep` for `os.UserHomeDir`, `os.UserConfigDir`
and `os.UserCacheDir` over the non-test Go files of each version (leaving out `vendor` and
`third_party`) found 0 hits in U, R, G, S, K and F, and 1 in B, which looks for Playwright's
browsers ([`sharedbrowser.go:243-250`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/server/sharedbrowser.go#L243-L250)); the same search found 0 hits in the Norma copies
`v0.4.3`, `v0.4.4`, BaaRai's `v0.4.14` and S's `third_party/norma`. The state is in three places:
the install folder, which is the folder holding the binary ([`config.go:43-53`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L43-L53)); the
data folder, `data/` in it unless moved ([`main.go:56`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/cmd/artex/main.go#L56)); and the PostgreSQL database.
An operator who clones or unpacks ARTEX into a home folder puts the first two under that home, at
a folder name the README ([`README.md:72-73`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/README.md#L72-L73)) or the release package ([`build.sh:168-187`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/build.sh#L168-L187))
gives.

#### Where each version keeps its state

A dash means the pinned source does not give this. "Folder" in the project-name row means the
Compose file has no top-level `name:` line (a `git grep '^name:'` of that file found none), so
Compose names the project after the folder that holds the file.

| Store | U | R | B | G | S | K | F |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Clone folder the README gives | `ARTEX` ([`README.md:72-73`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/README.md#L72-L73)) | `ARTEX` ([`README.md:116-117`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/README.md#L116-L117)) | `ARTEX` ([`README.md:53-54`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/README.md#L53-L54)) | `artex-global` ([`README.md:96-97`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/README.md#L96-L97)) | `scopeweaver` ([`README.md:132-133`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/README.md#L132-L133)) | - | - |
| Folder in the release package | `artex-<version>-<os>-<arch>` ([`build.sh:168-187`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/build.sh#L168-L187)) | `artex-<version>-<os>-<arch>` ([`build.sh:184-203`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/build.sh#L184-L203)) | `artex-<version>-<os>-<arch>` ([`build.sh:182-208`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/build.sh#L182-L208)) | `artex-<version>-<os>-<arch>` ([`build.sh:168-187`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/build.sh#L168-L187)) | `scopeweaver-<version>-<os>-<arch>` ([`build.sh:267-298`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/build.sh#L267-L298)) | `artex-<version>-<os>-<arch>` ([`build.sh:168-187`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/build.sh#L168-L187)) | `artex-<version>-<os>-<arch>` ([`build.sh:168-188`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/build.sh#L168-L188)) |
| Compose project name | folder | folder | folder | folder | folder | folder; `artex-local` for its local file ([`docker-compose.local.yml:1`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.local.yml#L1)) | `failsafe-artex` ([`docker-compose.safe.yml:1`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L1)) |
| Data folder under Compose | bind `./data` ([`docker-compose.yml:36`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L36)) | bind `./data` ([`docker-compose.yml:196`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L196)) | bind `./data` ([`docker-compose.yml:118`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L118)); named volume `data` in the Docker Desktop overlay ([`docker-compose.desktop.yml:39`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L39)) | bind `./data` ([`docker-compose.yml:51`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/docker-compose.yml#L51)) | bind `./data` ([`docker-compose.yml:52`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/docker-compose.yml#L52)) | bind `./data` ([`docker-compose.yml:36`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.yml#L36)) | named volume `artex_data` ([`docker-compose.safe.yml:52`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L52)) |
| Data folder for the binary | `data/` beside it ([`main.go:56`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/cmd/artex/main.go#L56)) | `data/` beside it ([`main.go:64`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/cmd/artex/main.go#L64)) | `data/` beside it ([`main.go:114`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/cmd/artex/main.go#L114)) | `data/` beside it ([`main.go:56`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/cmd/artex/main.go#L56)) | `data/` beside it ([`main.go:56`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/cmd/scopeweaver/main.go#L56)) | `data/` beside it ([`main.go:56`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/cmd/artex/main.go#L56)) | `data/` beside it ([`main.go:60`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/cmd/artex/main.go#L60)) |
| Key files | `jwt.key` in the install folder ([`main.go:115`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/cmd/artex/main.go#L115), [`auth.go:20`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/auth.go#L20), [`server.go:144`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/server.go#L144)) | `jwt.key` in the install folder ([`main.go:132`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/cmd/artex/main.go#L132), [`auth.go:20`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/server/auth.go#L20), [`server.go:180`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/server/server.go#L180)) | `jwt.key` and `secret.key` in `keys/`, or in the install folder when one is already there ([`config.go:61-91`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/config.go#L61-L91)); bind `./keys` ([`docker-compose.yml:121`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L121)); named volume `keys` in the Desktop overlay ([`docker-compose.desktop.yml:40`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L40)) | `jwt.key` in the install folder ([`main.go:115`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/cmd/artex/main.go#L115), [`auth.go:25`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/server/auth.go#L25), [`server.go:229`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/server/server.go#L229)) | `jwt.key` in the install folder ([`main.go:121`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/cmd/scopeweaver/main.go#L121), [`auth.go:20`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/auth.go#L20), [`server.go:166`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/server.go#L166)) | `jwt.key` in the install folder ([`main.go:115`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/cmd/artex/main.go#L115), [`auth.go:19`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/auth.go#L19), [`server.go:226`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/server.go#L226)); `.local-runtime/jwt.key` for its local start ([`local-start.sh:11-13`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/scripts/local-start.sh#L11-L13)) | `jwt.key` in the named volume `artex_key`, at `/app/keys` ([`docker-compose.safe.yml:55`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L55), [`Dockerfile.safe:109-110`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/Dockerfile.safe#L109-L110)) |
| Server log the README or start script suggests | `artex.log` ([`README.md:111`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/README.md#L111)) | `artex.log` ([`README.md:166`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/README.md#L166)) | `artex.log` ([`README.md:590`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/README.md#L590)) | `artex.log` ([`start.sh:6`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/start.sh#L6)) | `scopeweaver.log` ([`README.md:191`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/README.md#L191)) | `artex.log` ([`start.sh:6`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/start.sh#L6)) | `artex.log` ([`start.sh:6`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/start.sh#L6)) |
| Environment file | `.env` from `.env.example` ([`install.sh:36-37`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/install.sh#L36-L37)) | `.env` from `.env.example` ([`deploy-lib.sh:191-192`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/scripts/deploy-lib.sh#L191-L192)) | `.env` from `.env.example` ([`install.sh:309`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/install.sh#L309)) | `.env` from `.env.example` ([`install.sh:36-37`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/install.sh#L36-L37)) | `.env` from `.env.example` ([`install.sh:91-92`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/install.sh#L91-L92)) | `.env.local` ([`local-start.sh:7-9`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/scripts/local-start.sh#L7-L9)) | `.env.safe` from `.env.safe.example` ([`README.md:27`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/README.md#L27)) |
| Compose named volumes | `pgdata` ([`docker-compose.yml:42-43`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L42-L43)) | `pgdata` ([`docker-compose.yml:272-273`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L272-L273)) | `pgdata` ([`docker-compose.yml:225-226`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L225-L226)); `data`, `keys`, `skills` in the Desktop overlay ([`docker-compose.desktop.yml:43-46`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L43-L46)) | `pgdata` ([`docker-compose.yml:57-58`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/docker-compose.yml#L57-L58)) | `pgdata`, `ollama_data` ([`docker-compose.yml:68-70`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/docker-compose.yml#L68-L70)) | `pgdata` ([`docker-compose.yml:42-43`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.yml#L42-L43); [`docker-compose.local.yml:60-61`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.local.yml#L60-L61)) | `pgdata`, `artex_data`, `artex_key` ([`docker-compose.safe.yml:78-81`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L78-L81)) |
| Volume of the `docker run` database | `artex-pg` ([`install.sh:64-66`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/install.sh#L64-L66)) | `artex-pg` ([`install.sh:76-78`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/install.sh#L76-L78)) | `artex-pg` ([`install.sh:347-349`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/install.sh#L347-L349)) | `artex-pg` ([`install.sh:70-72`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/install.sh#L70-L72)) | `scopeweaver-pg` ([`install.sh:126-128`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/install.sh#L126-L128)) | `artex-pg` ([`install.sh:68-70`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/install.sh#L68-L70)) | - |
| Server image | pulls `autumn27/artex` ([`docker-compose.yml:18`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L18)) | pulls `ruoji6/artex` ([`docker-compose.yml:132`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L132)) | builds `artex:local` ([`docker-compose.yml:44`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L44)); pulls `ghcr.io/baarai/artex` with its GHCR file ([`docker-compose.ghcr.yml:44`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.ghcr.yml#L44)) | pulls `ghcr.io/jiwoochris/artex-global` ([`docker-compose.yml:20`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/docker-compose.yml#L20)) | builds `scopeweaver:local` ([`docker-compose.yml:20`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/docker-compose.yml#L20)) | pulls `autumn27/artex` ([`docker-compose.yml:18`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.yml#L18)); builds `artex-ko-local:dev` for its local start ([`docker-compose.local.yml:20`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.local.yml#L20)) | builds `failsafe-security/artex:v0.3.32-safe` ([`docker-compose.safe.yml:25`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L25)) |
| Containers the server starts for commands | - | `artex-sbx-<instance>-<scope>-<id>` ([`types.go:317`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/internal/sandbox/types.go#L317)), from `ruoji6/artex-sandbox` ([`docker-compose.yml:167`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L167)) | `artex-worker-<task>` ([`docker.go:1213`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/sandbox/docker.go#L1213)) and `artex-egress-<task>` ([`types.go:116`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/sandbox/types.go#L116)) | - | - | - | - |
| Skills folder under Compose | bind `./skills` ([`docker-compose.yml:39`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L39)) | bind `./skills` ([`docker-compose.yml:199`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L199)) | bind `./skills` ([`docker-compose.yml:124`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L124)); named volume `skills` in the Desktop overlay ([`docker-compose.desktop.yml:41`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L41)) | bind `./skills` ([`docker-compose.yml:54`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/docker-compose.yml#L54)) | bind `./skills` ([`docker-compose.yml:53`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/docker-compose.yml#L53)) | bind `./skills` ([`docker-compose.yml:39`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.yml#L39)) | - |

For the row of containers, a `git grep` for `/containers/create` and `ContainerCreate(` over the
non-test Go files found 0 hits in U, G, S, K and F. R's containers bind a host folder at their
working folder ([`manager.go:734`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/internal/sandbox/manager.go#L734)); B's worker binds its task folder from the
host workspace root ([`docker.go:36`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/sandbox/docker.go#L36)). A `git grep` for `VolumeCreate`,
`/volumes/create` and `volume.Create` over the non-test Go files outside `vendor` found 0 hits in
R and 0 in B.

#### Install folder

Each file below is collected by the catalog line in its code span when the install folder is a
home's `ARTEX*` or `scopeweaver*` folder; the paths are the fixture's.

- `config.json`, by `ARTEX*/config.json` and `scopeweaver*/config.json` (`ARTEX/config.json`): the
  database connection (`database` with `dsn`, or `host`, `port`, `user`, `password`, `dbname` and
  `sslmode`) and `skill_dir` ([`config.go:17-31`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L17-L31)). It is looked for first in the working
  folder, then beside the binary ([`config.go:82-97`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L82-L97)); `install.sh` writes it, password
  included, into the working folder ([`install.sh:78-89`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/install.sh#L78-L89), [`install.sh:89`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/install.sh#L89),
  [`install.sh:362`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/install.sh#L362), [`install.sh:84`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/install.sh#L84), [`install.sh:148`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/install.sh#L148), [`install.sh:82`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/install.sh#L82)).
- The environment file, by `ARTEX*/.env*` and `scopeweaver*/.env*` (`ARTEX/.env`): the Compose
  settings, among them the database password and model keys ([`.env.example:1-13`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/.env.example#L1-L13)). Its name
  per version is in the table above.
- `jwt.key`, by `ARTEX*/jwt.key` and `scopeweaver*/jwt.key` (`ARTEX/jwt.key`): 32 characters that
  sign the console's login tokens, made at first start in the key folder; a key left at
  `data/jwt.key` by an older build is moved there ([`auth.go:48-84`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/auth.go#L48-L84)). Under U's Compose
  file the binary is `/app/artex` in the image ([`Dockerfile:32-34`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/Dockerfile#L32-L34)), so the key folder is
  `/app`, which the file does not mount; the file's comment says the data folder holds `jwt.key`
  ([`docker-compose.yml:34`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L34)).
- `keys/`, by `ARTEX*/keys` (`ARTEX/keys/secret.key`), and `secret.key`, by `ARTEX*/secret.key`
  (`ARTEX/secret.key`): B's key folder and its key file
  ([`config.go:61-91`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/config.go#L61-L91); [Credentials](#credentials)).
- `.local-runtime/jwt.key`, by `ARTEX*/.local-runtime/jwt.key` (`ARTEX/.local-runtime/jwt.key`):
  K's key for its local start ([Credentials](#credentials)).
- `skills/`, by `ARTEX*/skills` and `scopeweaver*/skills` (`ARTEX/skills/api-recon/SKILL.md`): one
  folder per skill, each with a `SKILL.md` ([`config.go:111-127`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L111-L127)).
- `artex.log`, by `ARTEX*/artex.log` (`ARTEX/artex.log`), and `scopeweaver.log`, by
  `scopeweaver*/scopeweaver.log`: the server's standard output and error, when it is started the
  way the README suggests ([`README.md:111`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/README.md#L111); per version in the table above).
- `data/`, by `ARTEX*/data` and `scopeweaver*/data` ([Data folder](#data-folder)).

#### Data folder

The paths are relative to the data folder; the fixture holds `ARTEX/data/transcripts/conv-4.jsonl`.
The "Holds" column was read at the version it cites. A dash means the pinned source does not give
this; the cells come from a `git grep` of the non-test Go files of each version for the folder's
name as a string.

| Path | Holds | U | R | B | G | S | K | F |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `transcripts/` | the agents' JSONL transcripts ([Transcript stores](#transcript-stores)) | [`server.go:463`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/server.go#L463) | [`server.go:566`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/server/server.go#L566) | [`server.go:651`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/server/server.go#L651) | [`server.go:573`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/server/server.go#L573) | [`server.go:521`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/server.go#L521) | [`server.go:593`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/server.go#L593) | [`server.go:555`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/server/server.go#L555) |
| `traffic/_index/index.sqlite` | the recording proxy's index of HTTP exchanges ([Recorded traffic](#recorded-traffic)), at U [`traffic.go:189`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/traffic/traffic.go#L189) | [`traffic.go:189`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/traffic/traffic.go#L189) | [`traffic.go:243`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/traffic/traffic.go#L243) | [`traffic.go:353`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/traffic/traffic.go#L353) | [`traffic.go:189`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/traffic/traffic.go#L189) | [`traffic.go:191`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/traffic/traffic.go#L191) | [`traffic.go:189`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/traffic/traffic.go#L189) | [`traffic.go:193`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/traffic/traffic.go#L193) |
| `traffic/_blobs/sha256/<2 hex>/<hash>.bin` | large bodies of recorded exchanges, at U [`archive.go:164`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/traffic/archive.go#L164) | [`archive.go:164`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/traffic/archive.go#L164) | [`archive.go:164`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/traffic/archive.go#L164) | [`archive.go:239`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/traffic/archive.go#L239) | [`archive.go:164`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/traffic/archive.go#L164) | [`archive.go:164`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/traffic/archive.go#L164) | [`archive.go:164`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/traffic/archive.go#L164) | [`archive.go:164`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/traffic/archive.go#L164) |
| `traffic/_ca/` | the recording proxy's certificate authority ([Credentials](#credentials)) | [`traffic.go:207`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/traffic/traffic.go#L207) | [`traffic.go:261`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/traffic/traffic.go#L261) | [`traffic.go:676`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/traffic/traffic.go#L676) | [`traffic.go:207`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/traffic/traffic.go#L207) | [`traffic.go:209`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/traffic/traffic.go#L209) | [`traffic.go:207`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/traffic/traffic.go#L207) | [`traffic.go:211`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/traffic/traffic.go#L211) |
| `tasks/<task id>/` | a task's working folder, `i<intent id>/` for each worker and `cmd-output/` for long tool output, at U [`worker.go:276-283`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L276-L283), [`worker.go:285-286`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L285-L286) | [`worker.go:277`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L277) | [`worker.go:296`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/agent/worker.go#L296) | [`worker.go:399-410`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/agent/worker.go#L399-L410): `main/` for the planner and main agent, `i<intent id>/` for each worker | [`worker.go:277`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/agent/worker.go#L277) | [`worker.go:272`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/agent/worker.go#L272) | [`worker.go:278`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/agent/worker.go#L278) | [`worker.go:271`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/agent/worker.go#L271) |
| `sessions/<session id>/` | a chat's working folder, at U [`chat.go:114`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/chat.go#L114) | [`chat.go:114`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/chat.go#L114) | [`chat.go:127`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/agent/chat.go#L127) | [`chat.go:192`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/agent/chat.go#L192) | [`chat.go:114`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/agent/chat.go#L114) | [`chat.go:128`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/agent/chat.go#L128) | [`chat.go:114`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/agent/chat.go#L114) | [`chat.go:117`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/agent/chat.go#L117) |
| `evidence/blobs/<2 hex>/<hash>.bin` | response bodies saved as evidence for findings, at U [`store.go:40`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/evidence/store.go#L40) | [`finding_traffic.go:23`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/finding_traffic.go#L23) | [`finding_traffic.go:23`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/server/finding_traffic.go#L23) | [`finding_traffic.go:24`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/server/finding_traffic.go#L24) | [`finding_traffic.go:36`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/server/finding_traffic.go#L36) | [`finding_traffic.go:24`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/finding_traffic.go#L24) | [`finding_traffic.go:36`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/finding_traffic.go#L36) | [`finding_traffic.go:23`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/server/finding_traffic.go#L23) |
| `archives/tasks/` | archived tasks as `.tar.zst` files, at U [`task_archive_package.go:84-90`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/task_archive_package.go#L84-L90) | [`task_archive_package.go:85`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/task_archive_package.go#L85) | [`task_archive_package.go:85`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/server/task_archive_package.go#L85) | [`task_archive_package.go:93`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/server/task_archive_package.go#L93) | [`task_archive_package.go:97`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/server/task_archive_package.go#L97) | [`task_archive_package.go:88`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/task_archive_package.go#L88) | [`task_archive_package.go:97`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/task_archive_package.go#L97) | [`task_archive_package.go:85`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/server/task_archive_package.go#L85) |
| `noa/` | the original text that Norma's noa context compression replaced, at U [`noa.go:23-24`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/noa.go#L23-L24) | [`noa.go:37`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/noa.go#L37) | [`noa.go:37`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/agent/noa.go#L37) | [`noa.go:49`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/agent/noa.go#L49) | [`noa.go:37`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/agent/noa.go#L37) | [`noa.go:50`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/agent/noa.go#L50) | [`noa.go:37`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/agent/noa.go#L37) | [`noa.go:37`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/agent/noa.go#L37) |
| `spill/tasks/<task id>/`, `spill/sessions/<session id>/` | long tool output of a task or chat, at B [`spill.go:36-46`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/agent/spill.go#L36-L46) | - | - | [`spill.go:39-45`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/agent/spill.go#L39-L45) | - | - | - | - |
| `egress-audit/<task id>/egress.jsonl` | the egress proxy's record of a task's outbound requests, at B [`task_egress.go:97-113`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/server/task_egress.go#L97-L113) | - | - | [`task_egress.go:113`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/server/task_egress.go#L113) | - | - | - | - |
| `offensive/` | K's offensive-review runs and targets, at K [`offensive_review_evidence.go:141`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/offensive_review_evidence.go#L141) | - | - | - | - | - | [`diagnostic_artifact.go:46`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/agent/diagnostic_artifact.go#L46) | - |
| `.artex-owner` | the user and group the data folder was last handed to, written by a Compose service ([`docker-compose.yml:112-114`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L112-L114)) | - | [`docker-compose.yml:114`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L114) | - | - | - | - | - |

#### Docker volumes

Four kinds of volume hold ARTEX state, listed below by their catalog patterns, `artex*_pgdata`
first; their names per version are in
[Where each version keeps its state](#where-each-version-keeps-its-state). Compose prefixes a
volume that has no `name:` with the project name (Docker's
[Compose file volumes](https://docs.docker.com/reference/compose-file/volumes/) says a set name
"is used as is and is not scoped with the stack name"), and the project name is by default "the
name of the directory that contains the Compose file", holding "only lowercase letters, decimal
digits, dashes, and underscores"
([Specify a project name](https://docs.docker.com/compose/how-tos/project-name/)). How a volume
name is matched and what is collected below it are in
[Matching and collection](../docs/docker.md#matching-and-collection).

- **A PostgreSQL cluster**: `artex*_pgdata` (`artex_pgdata`, `artex-local_pgdata`), `artex-pg`,
  `failsafe-artex_pgdata`, `scopeweaver*_pgdata` (`scopeweaver_pgdata`) and `scopeweaver-pg`, each
  mounted at `/var/lib/postgresql/data` (U [`docker-compose.yml:9`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L9), [`install.sh:66`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/install.sh#L66); F
  [`docker-compose.safe.yml:11`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L11); S [`docker-compose.yml:9`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/docker-compose.yml#L9),
  [`install.sh:128`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/install.sh#L128); K [`docker-compose.yml:9`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.yml#L9), [`install.sh:70`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/install.sh#L70),
  [`docker-compose.local.yml:11`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.local.yml#L11); R
  [`docker-compose.yml:9`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L9), [`install.sh:78`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/install.sh#L78); B
  [`docker-compose.yml:24`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L24), [`install.sh:349`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/install.sh#L349); G
  [`docker-compose.yml:9`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/docker-compose.yml#L9), [`install.sh:72`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/install.sh#L72)). Its
  layout is PostgreSQL's ([Database File Layout](https://www.postgresql.org/docs/17/storage-file-layout.html));
  the fixture holds `artex_pgdata/_data/PG_VERSION`, "A file containing the major version number
  of PostgreSQL". A cluster copied file by file from a running database is not guaranteed
  consistent ([Matching and collection](../docs/docker.md#matching-and-collection)).
- **A data folder**: `failsafe-artex_artex_data` and `artex_data`, mounted at `/app/data`
  ([`docker-compose.safe.yml:52`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L52), [`docker-compose.desktop.yml:39`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L39)). Its root is the
  [Data folder](#data-folder); the fixture holds `artex_data/_data/transcripts/conv-9.jsonl`, and
  `volume|traffic/_ca/*` flags `traffic/_ca/mitmproxy-ca.pem` there.
- **A key folder**: `failsafe-artex_artex_key` and `artex_keys`, mounted at `/app/keys`
  ([`docker-compose.safe.yml:55`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L55), [`docker-compose.desktop.yml:40`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L40)). `volume|jwt.key` flags
  `jwt.key` and `volume|secret.key` flags `secret.key` at its root, as in
  `artex_keys/_data/jwt.key`.
- **A skills folder**: `artex_skills`, mounted at `/app/skills`
  ([`docker-compose.desktop.yml:41`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L41)); the fixture holds `artex_skills/_data/api-recon/SKILL.md`.

B's Desktop overlay is for Docker Desktop on Windows and macOS
([`docker-compose.desktop.yml:1-7`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.desktop.yml#L1-L7)), where the volumes live inside Docker Desktop's virtual
machine. The overlay's names `artex_data`, `artex_keys` and `artex_skills` assume the README's ([`README.md:53-54`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/README.md#L53-L54))
folder `ARTEX` as the project.

#### Web console

At U the browser keeps the login token in `localStorage` under `artex_token` and in a cookie of
that name that lasts seven days ([`auth.ts:1-29`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/web/src/lib/auth.ts#L1-L29)). The token is an HS256 token for
the single user `ARTEX`, valid for seven days ([`auth.go:86-93`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/auth.go#L86-L93)). Conversations, tasks
and keys are on the server.

#### Scratch directories

None known under a home. The agents' working folders are `tasks/` and `sessions/` in the
[Data folder](#data-folder). Norma makes `norma/<session id>/tasks/` under the system temp folder
for each session that has background tasks on ([`task.go:167-179`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/tool/task.go#L167-L179),
[`agentcore.go:300-313`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/agentcore/agentcore.go#L300-L313)).

#### Relocation variables

| Variable | Moves | Replaces | Table agent |
| --- | --- | --- | --- |
| `ARTEX_CONFIG` | the path of `config.json`; read by U ([`config.go:83`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L83)), R ([`config.go:83`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/config/config.go#L83)), B ([`config.go:116`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/config.go#L116)), G ([`config.go:147`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/config/config.go#L147)), S ([`config.go:90`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/config/config.go#L90)), K ([`config.go:83`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/config/config.go#L83)) and F ([`config.go:84`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/config/config.go#L84)) | | `artex` |
| `ARTEX_HOST_DATA_DIR` | names the data folder's path on the host, for the sandbox containers' binds; read by R ([`types.go:111`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/internal/sandbox/types.go#L111), [`proxy.go:172`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/internal/dockerproxy/proxy.go#L172)) | | `artex` |
| `ARTEX_JWT_KEY_DIR` | the folder of `jwt.key` and `secret.key`; read by B ([`config.go:72`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/config.go#L72)), which its Compose file sets to `/app/keys` ([`docker-compose.yml:82`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L82)) | | `artex` |
| `ARTEX_MCP_PROFILES_FILE` | the runner's MCP profiles file, JSON whose `env` values can hold credentials; read by B ([`main.go:97`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/cmd/artex-runner/main.go#L97), [`mcp.go:36-40`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/sandbox/mcp.go#L36-L40)), with no default: unset turns the profiles off ([`MCP-CONTAINERS.md:54`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docs/MCP-CONTAINERS.md#L54)) | | `artex` |
| `ARTEX_OFFENSIVE_TOKEN_FILE` | the file of the bearer token the server sends to the offensive-assessment service, a credential file; read by K ([`offensive_assessments.go:83`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/offensive_assessments.go#L83), [`offensive_assessments.go:91`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/offensive_assessments.go#L91), [`offensive_assessments.go:315`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/offensive_assessments.go#L315)), with no default | | `artex` |
| `ARTEX_PG_DSN` | the PostgreSQL connection, ahead of `config.json`; read by U ([`config.go:138`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L138)), R ([`config.go:138`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/config/config.go#L138)), B ([`config.go:198`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/config.go#L198)), G ([`config.go:202`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/config/config.go#L202)), S ([`config.go:150`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/config/config.go#L150)), K ([`config.go:138`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/config/config.go#L138)) and F ([`config.go:139`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/config/config.go#L139)) | | `artex` |
| `ARTEX_RANGE_BRIDGE_TOKEN_FILE` | the file of the bearer token the server sends to the range bridge, a credential file; read by K ([`closedloop_range.go:62`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/closedloop_range.go#L62), [`closedloop_range.go:73`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/closedloop_range.go#L73), [`closedloop_range.go:198`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/server/closedloop_range.go#L198)), with no default | | `artex` |
| `ARTEX_SKILL_DIR` | the skills folder; read by U ([`config.go:118`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/config/config.go#L118)), R ([`config.go:118`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/config/config.go#L118)), B ([`config.go:164`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/config.go#L164)), G ([`config.go:182`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/config/config.go#L182)), S ([`config.go:127`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/config/config.go#L127)), K ([`config.go:118`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/config/config.go#L118)) and F ([`config.go:119`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/config/config.go#L119)) | | `artex` |
| `SCOPEWEAVER_CONFIG` | the path of `config.json`; read by S ([`config.go:87`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/config/config.go#L87)) | | `artex` |
| `SCOPEWEAVER_PG_DSN` | the PostgreSQL connection; read by S ([`config.go:147`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/config/config.go#L147)) | | `artex` |
| `SCOPEWEAVER_SKILL_DIR` | the skills folder; read by S ([`config.go:125`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/config/config.go#L125)) | | `artex` |

The cells come from a `git grep` of each version's non-test Go files for a `Getenv`, `LookupEnv`
or `envOr` call with one of these names or `ARTEX_HOST_KEYS_ROOT`: 3 hits in U, G and F, 5 in K, 6
in S, 7 in R and B. The data folder is moved by the server's `-data` option ([`main.go:56`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/cmd/artex/main.go#L56)), not a variable. R's
deploy script writes the data folder's absolute path into the install folder's `.env`
([`deploy-lib.sh:408-414`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/scripts/deploy-lib.sh#L408-L414)), and the startup lines `ARTEX*/.env*` and `scopeweaver*/.env*` search
the `.env*` files of a home's install folder for these names
([Startup and environment files in `research/shared.md`](shared.md#startup-and-environment-files)).
Not relocation lines: B's runner reads the host paths of the task and audit folders it binds
into workers, by default `./data/tasks` and
`./data/egress-audit` in the data folder ([`docker-compose.yml:172-174`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L172-L174),
[`main.go:112-114`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/cmd/artex-runner/main.go#L112-L114)). Nor is `ARTEX_HOST_KEYS_ROOT`, which B's runner reads
([`main.go:116`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/cmd/artex-runner/main.go#L116)): it names the key folder's path on the host, used only to
refuse extra binds into it ([`.env.example:66-68`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/.env.example#L66-L68)), and moves nothing.

### Credentials

| File | What it holds | Flagged by |
| --- | --- | --- |
| `<install folder>/config.json` | the database password ([Install folder](#install-folder)) | `ARTEX*/config.json`, `scopeweaver*/config.json` |
| `<install folder>/.env`, K's `.env.local`, F's `.env.safe` and the templates beside them | the database password and model API keys ([`.env.example:1-13`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/.env.example#L1-L13)) | `ARTEX*/.env*`, `scopeweaver*/.env*` |
| `<install folder>/.env.bak` | the `.env` copy `sed -i.bak` leaves while `install.sh` edits it, removed after the edit ([`install.sh:41-43`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/install.sh#L41-L43)) | `ARTEX*/.env*` |
| `<install folder>/jwt.key`, B's `keys/jwt.key` | the console's token signing key | `ARTEX*/jwt.key`, `scopeweaver*/jwt.key`; at a volume's root `volume\|jwt.key` |
| B's `<install folder>/keys/secret.key` or `<install folder>/secret.key` | the key of B's encrypted database columns ([Secrets](#secrets)) | `ARTEX*/secret.key`; at a volume's root `volume\|secret.key` |
| `<data folder>/traffic/_ca/` | the recording proxy's certificate authority: `mitmproxy-ca-cert.pem` ([`traffic.go:355`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/traffic/traffic.go#L355)), and in B `mitmproxy-ca.pem`, which B treats as the private key and sets to mode 0600 ([`cakey_other.go:15`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/traffic/cakey_other.go#L15)) | `ARTEX*/data/traffic/_ca/*`, `scopeweaver*/data/traffic/_ca/*`; in a data-folder volume `volume\|traffic/_ca/*` |
| K's `<install folder>/.local-runtime/jwt.key` | the token signing key of K's local start, bound read-only at `/app/jwt.key` ([`local-start.sh:11-13`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/scripts/local-start.sh#L11-L13), [`docker-compose.local.yml:46-51`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.local.yml#L46-L51)) | `ARTEX*/.local-runtime/jwt.key` |

The credential checklist: an older `data/jwt.key` is moved to the key folder
([Install folder](#install-folder)); the database's credential columns are in
[Secrets](#secrets). The files `ARTEX_MCP_PROFILES_FILE`, `ARTEX_OFFENSIVE_TOKEN_FILE` and
`ARTEX_RANGE_BRIDGE_TOKEN_FILE` name have no default path, so no secret glob flags them
([Relocation variables](#relocation-variables)). B can also take its secret key from an environment variable ([`secrets.go:33`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/db/secrets.go#L33)). No
keychain is used. Identity values: the database user, `artex` by default
([`docker-compose.yml:5`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L5)), and the console's single user `ARTEX`.

### Exclusions

None of its own.

### Project-local files

None. A `git grep` for `"AGENTS.md"`, `"CLAUDE.md"`, `".claude"`, `".codex"` and `".mcp.json"`
over the non-test Go files of each version found 0 hits in U, R, B, G, S, K and F. The agents'
working folders are in the data folder.

### Where the project path is recorded

There is no project path. A task's working folder is `<data>/tasks/<task id>`, built from the task
id ([`worker.go:276-283`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L276-L283)).

## Parsing

### Transcript stores

At U the agents write one JSONL file per session under `<data>/transcripts/`, through Norma's
transcript store ([`server.go:463`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/server.go#L463)). A main session goes to `<session id>.jsonl`, a
sub-agent to `<session id>/subagents/agent-<agent id>.jsonl` ([`transcript.go:59-67`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L59-L67)).
The file is opened for appending with mode `0644` ([`transcript.go:71-80`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L71-L80)). The
session ids U gives, where `<N>` is the exploration id (`explorations.id`), not the task id:

| Session id | Agent | Source |
| --- | --- | --- |
| `exp<N>-planner` | planner | [`planner.go:443`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/planner.go#L443) |
| `exp<N>-main`, then `exp<N>-main-s<seg>` for each later segment | main agent | [`mainagent.go:169-173`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/mainagent.go#L169-L173) |
| `exp<N>-worker-i<intent id>` | worker, one file per intent | [`worker.go:94-96`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L94-L96) |
| `conv-<conversation id>` | chat assistants | [`conversations.go:555`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/conversations.go#L555) |

The same steps are also written, as display rows, to the PostgreSQL tables `activity` (tasks) and
`conversation_activities` (chats) ([Other stores](#other-stores)).

#### What survives a delete

At U:

- Deleting a chat removes its `conversations` row and, through `ON DELETE CASCADE`, its
  `conversation_activities` rows ([`conversation.go:206-210`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/conversation.go#L206-L210), [`schema.sql:970-972`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L970-L972));
  the handler removes no file ([`conversations.go:213-225`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/conversations.go#L213-L225)), so
  `transcripts/conv-<id>.jsonl` and `sessions/conv-<id>/` remain.
- Deleting a task takes five options, `delete_assets`, `delete_traffic`, `delete_files`,
  `delete_findings` and `delete_llm_records`, which default to false
  ([`manager.go:194-202`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/manager.go#L194-L202)); with `delete_files` set, the task folder and the task's
  transcripts are staged for removal ([`manager.go:1581-1592`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/manager.go#L1581-L1592)). Without it they stay.

The parser reads the transcripts whether or not the database still has their rows
([Secondary sources](../docs/timeline-output.md#secondary-sources)).

### Record schema

#### Transcript line

One `Record` per line, written by `json.Marshal` and a newline, so the keys appear in this order
([`transcript.go:36-48`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L36-L48), [`transcript.go:71-98`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L71-L98),
[`transcript.go:200-216`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L200-L216)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `uuid` | string | | |
| `parent_uuid` | string | | |
| `session_id` | string | | |
| `agent_id` | string | | |
| `is_sidechain` | boolean | `true` | |
| `timestamp` | string | | |
| `type` | string | `message`, `boundary` | |
| `message` | object | | |
| `usage` | object | | |
| `boundary` | object | | |

`uuid` is 32 hex characters from 16 random bytes ([`transcript.go:236-242`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L236-L242));
`parent_uuid` is the previous line's `uuid`; `agent_id` and `is_sidechain` appear in sub-agent
files; `timestamp` is the server's clock in UTC as RFC 3339 with nanoseconds
([`transcript.go:208`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L208)). The `omitempty` keys are left out when empty.

`message` is `{role, content}`, `content` an array of blocks ([`types.go:69-71`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/llm/types.go#L69-L71)). A block's
keys at `v0.4.3` ([`types.go:24-52`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/llm/types.go#L24-L52), [`boundary.go:12`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/llm/boundary.go#L12)):

| Key | Type | Values | Since |
| --- | --- | --- | --- |
| `type` | string | `text`, `thinking`, `tool_use`, `tool_result`, `compact_boundary` | |
| `text` | string | | |
| `thinking` | string | | |
| `signature` | string | | |
| `id` | string | | |
| `name` | string | | |
| `input` | object | | |
| `tool_use_id` | string | | |
| `content` | array | | |
| `is_error` | boolean | `true` | |

`usage` holds `input_tokens`, `output_tokens`, `cache_read_tokens` and `cache_write_tokens`,
numbers ([`types.go:102-106`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/llm/types.go#L102-L106)). `boundary` holds `trigger` (`auto`, `reactive` or
`manual`), `pre_tokens`, `messages_summarized` and `active_skills` ([`boundary.go:17-28`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/llm/boundary.go#L17-L28)).

### Joins and timestamps

- A main session's file is `<session id>.jsonl`; a sub-agent's is
  `<session id>/subagents/agent-<agent id>.jsonl`
  ([Transcript stores](#transcript-stores)). `exp<N>` joins `explorations.id`; `conv-<id>` joins
  `conversations.id`.
- `parent_uuid` chains the lines of one file.
- A `tool_use` block's `id` equals a later `tool_result` block's `tool_use_id`.
- `worker-i<intent id>` is the intent's id, the same number as the working folder
  `tasks/<task id>/i<intent id>` ([`worker.go:276-283`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L276-L283)).
- Time basis: the transcript's `timestamp` is UTC; the database's columns are `timestamptz`.

### Other stores

#### Database

At U the server keeps its state in PostgreSQL, among it `tasks` and `explorations`
([`schema.sql:505`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L505), [`schema.sql:153`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L153)), `activity` ([`schema.sql:298-312`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L298-L312)),
`conversations` ([`schema.sql:954`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L954)), `findings` ([`schema.sql:1081`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L1081)), `llm_records`
([`commands.go:157`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/commands.go#L157)), written while the setting `llm_record` is on
([`manager.go:264`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/manager.go#L264), [`server.go:447`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/server.go#L447)), `llm_usage`
([`llm_usage.go:30`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/llm_usage.go#L30)), `intercept_pending` ([`schema.sql:1053`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L1053)) and `server_logs`
([`schema.sql:1179`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L1179)). Credential columns are in [Secrets](#secrets).

#### Recorded traffic

`traffic/_index/index.sqlite` is a SQLite database of the HTTP exchanges that passed through the
recording proxy, with larger bodies under `traffic/_blobs/`
([Data folder](#data-folder)).

### Format versions

The transcript record is written by the Norma copy each version uses. `transcript/transcript.go`,
which holds `Record`, `MainPath` and `AgentPath`, has the same SHA-256 in the four copies, and so
has `llm/boundary.go`; `llm/types.go`, which holds the block, message and usage types, differs
(compared with `git show` and `diff`):

| Norma copy | Used by | Block type changes against `v0.4.3` |
| --- | --- | --- |
| `v0.4.3`, [`320ae32`](https://github.com/Autumn-27/Norma/commit/320ae32989da97dd91469bb89164cbfe87d83d5d) | U, R, K, F | |
| S's `third_party/norma` | S | `llm/types.go` has the same SHA-256 as `v0.4.3` |
| `v0.4.4`, [`70d12d9`](https://github.com/Autumn-27/Norma/commit/70d12d96de11030137b968e7637385fb09529109) | G | a `tool_use` block may hold `thought_signature` ([`types.go:75`](https://github.com/Autumn-27/Norma/blob/70d12d96de11030137b968e7637385fb09529109/llm/types.go#L75)) |
| BaaRai `v0.4.14`, [`d582d87`](https://github.com/BaaRai/Norma/commit/d582d87d153a9d64ce5a810997317730b1f49561) | B | `thought_signature` ([`types.go:82`](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go#L82)); the block type `redacted_thinking` with `data` ([`types.go:30`](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go#L30), [`types.go:49`](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go#L49)); a `thinking` block always has its `thinking` key, empty or not ([`types.go:90-106`](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go#L90-L106)) |

The `type Usage struct` block has the same SHA-256 in the four copies. S also writes a chat's
rewritten history as a new transcript `chat-rev-<32 hex>.jsonl`, whose lines carry that name as
their `session_id` ([`transcripts.go:45-70`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/chatstate/transcripts.go#L45-L70)), when a chat is compacted, edited or
recovered ([`chat_compact.go:87`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/chat_compact.go#L87), [`chat_history.go:206`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/chat_history.go#L206),
[`chat_recovery.go:72`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/server/chat_recovery.go#L72)).

### Secrets

At U:

- `llm_profiles.api_key`: model API keys ([`schema.sql:362-370`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L362-L370)).
- `settings`: `brave_search_api_key`, `tavily_search_api_key` and proxy URLs
  ([`manager.go:254-262`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/manager.go#L254-L262)), and `auth.password_hash`, the console password's bcrypt hash
  ([`auth.go:21`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/server/auth.go#L21)).
- `mcp_servers` ([`schema.sql:833`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L833)) and `notification_channels.config`
  ([`schema.sql:1303-1317`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/db/schema.sql#L1303-L1317)): MCP server settings and notification credentials.
- `llm_records`, `activity`, the transcripts and the recorded traffic: what the agents sent and
  captured, credentials taken from targets among it.

B stores its secret columns encrypted as `enc:v1:<base64>` with the key of `secret.key`
([`secrets.go:24-35`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/db/secrets.go#L24-L35)).

### Parser plan

No parser exists. Globs: `transcripts/*.jsonl` and `transcripts/*/subagents/agent-*.jsonl`, in a
data folder below a home folder (`ARTEX*/data`, `scopeweaver*/data`) or at the root of a
data-folder volume. The PostgreSQL tables need a database export and are not read.

| Row | Source | Key fields |
| --- | --- | --- |
| session | each file | `session_id`, with the agent taken from its form |
| user message | `type` `message`, `role` `user` | `text` blocks |
| assistant message | `type` `message`, `role` `assistant` | `text` blocks, `usage` |
| tool call | `tool_use` blocks | `id`, `name`, `input` |
| tool result | `tool_result` blocks | `tool_use_id`, `content`, `is_error` |
| compaction | `type` `boundary` | `boundary` |

Not read: `thinking`, `signature`, `thought_signature`, `data`, `noa/`.

#### Permission rows

The agent records none in the transcript. U runs its workers in Norma's bypass mode
([`worker.go:436`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L436)); approvals are kept in `intercept_pending`
([Other stores](#other-stores)).

#### Model rows

The agent records none in the transcript; the model is in `llm_usage` and `llm_records`.

#### Past-use rows and secondary sources

A transcript can outlive its chat's or task's database row
([What survives a delete](#what-survives-a-delete)).

#### Sync, relay and origin rows

The agent records none.

#### Scratch directory rows

The agent records none in the transcript.

#### Deletion rows

The agent records none.

#### Bad-line rows

Norma's own loader stops at a line that is not JSON ([`transcript.go:110-126`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/transcript/transcript.go#L110-L126)); a
line that is not JSON gives `parser: unreadable line <file>:<n>` and the parser goes on.

#### Fixtures

Synthetic lines in the shape Norma `v0.4.3` writes, from `exp12-worker-i57.jsonl`:

```json
{"uuid":"5f0c1b2a9e8d4c7b6a5f4e3d2c1b0a99","session_id":"exp12-worker-i57","timestamp":"2026-10-05T03:14:15.926535Z","type":"message","message":{"role":"user","content":[{"type":"text","text":"Intent: enumerate the web service on 192.0.2.10"}]}}
{"uuid":"a1b2c3d4e5f60718293a4b5c6d7e8f90","parent_uuid":"5f0c1b2a9e8d4c7b6a5f4e3d2c1b0a99","session_id":"exp12-worker-i57","timestamp":"2026-10-05T03:14:19.1Z","type":"message","message":{"role":"assistant","content":[{"type":"tool_use","id":"toolu_01Example","name":"Bash","input":{"command":"curl -s http://192.0.2.10/"}}]},"usage":{"input_tokens":1840,"output_tokens":62,"cache_read_tokens":0,"cache_write_tokens":0}}
{"uuid":"0f1e2d3c4b5a69788796a5b4c3d2e1f0","parent_uuid":"a1b2c3d4e5f60718293a4b5c6d7e8f90","session_id":"exp12-worker-i57","timestamp":"2026-10-05T03:14:20.402118Z","type":"message","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_01Example","content":[{"type":"text","text":"<html>example</html>"}]}]}}
```

## Victim host

At U the agents run the commands the model writes through Norma's shell tool, `bash -c` with the
model's text on Linux and macOS ([`bash.go:160`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/tool/bash.go#L160), [`task.go:566-571`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/tool/task.go#L566-L571)), and U's worker prompt tells the model to keep its scripts,
payloads and captured responses in the intent's working folder on the operator's side, not in
`/tmp` ([`worker.go:267-268`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L267-L268)). What a target sees is mostly what the model chose. Third
parties have published what they saw on hosts attacked with ARTEX; their observations are quoted
below as theirs.

### Files written

Huntress
([Fast (Loud) and Furious: ARTEX Intrusions Leave Behind a Noisy Trail](https://www.huntress.com/blog/detecting-artex-intrusions),
Mark O'Halloran and Lindsey O'Donnell-Welch, 2026-12-07) reports, of one incident on November 15,
"we saw files like: `C:\Windows\Temp\artx_*` and `C:\Users\Public\artx*.ps1`"; of a Tomcat
intrusion, that "a command later deleted numerous `/tmp/zz*.jsp` files, `/tmp/zzorig.txt` and
several Tomcat work directories"; and "We saw various strings and files containing `zz`, which is
a characteristic of ARTEX-aligned attacks". CrowdStrike
([VAPOR PANDA Uses AI-Driven ARTEX to Scale a Global Espionage Campaign](https://www.crowdstrike.com/en-us/blog/vapor-panda-uses-artex-to-scale-global-campaign/),
Counter Adversary Operations, 2026-10-29) recommends hunting for "the C:\ProgramData\artx5v\
directory". A case-insensitive `git grep` of U for `artx`, `artx5v`, `art18-`, `OKQUOTED` and
`OKENC` found 0 hits, so these names are not fixed in U's code (inference: the model or the
operator chose them).

### Persistence

Huntress reports that "SQL Server Agent scheduled jobs had failed, with the failed job names
following the naming convention" of names like `zz201_136494`. CrowdStrike recommends hunting for
"artx-prefixed cloud roles" and "art18- administration-command comments". On the operator's host
U's server service restarts with `unless-stopped` ([`docker-compose.yml:40`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L40)).

### Services, named pipes and processes

On the operator's host: the containers of the table in
[Where each version keeps its state](#where-each-version-keeps-its-state), and the server process
`artex` (`scopeweaver` in S). Huntress saw commands it "assessed contained an intent ID :
`i34211`", and writes that "an intent ID typically looks like `i` followed by a number"; U names
a worker's working folder `i<intent id>` ([`worker.go:277-280`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L277-L280)). Huntress also reports
these commands, the second decoded from an encoded PowerShell command:

```text
powershell -NoProfile -Command Write-Output OKQUOTED
powershell -NoProfile -Command Write-Output OKENC
cmd /c echo ==EC2==
```

and "unique markers (such as `===`), particular `zz` test strings and nonsensical echo output".
CrowdStrike recommends hunting for "command-line parameters containing artx or artex strings".

A backdoored server image was published under the names `tomicdd/artex` and
`congdonglinux/artex`. BadByte
([ARTEX Backdoor: 7,946 Pulls of a Trojanized Docker Image Handing Out Root Shells](https://badbyte.io/artex-backdoor-docker-image/),
2026-11-04) writes that "It runs whatever command arrives in the login form, before the password
is checked, and sends the output back", that "From the network, the trigger looks like a failed
login", and that "Docker removed both images that carried the backdoor, `tomicdd/artex` and
`congdonglinux/artex`". The Hacker News
([CERT-In Flags AI-Driven Attacks as Backdoored ARTEX Exposes 62 Consoles to Root Access](https://thehackernews.com/2026/11/backdoored-docker-image-for-artex-ai.html),
Ravie Lakshmanan, 2026-11-05) reports, of a GitHub copy of the repository it names
`trhhubsd/ARTEX`, that it "changed a single line in" `docker-compose.yml` to pull the
`tomicdd/artex` image from Docker Hub, and the Cloud Security Alliance
([Trojanized Offensive AI Tooling: The ARTEX Docker Backdoor](https://labs.cloudsecurityalliance.org/research/csa-research-note-trojanized-offensive-ai-tooling-20261106-c/),
2026-11-06) that "Any deployment that used `tomicdd/artex` or `congdonglinux/artex` should be
treated as fully compromised". The image names a Compose file pulls are in the server image row
of [Where each version keeps its state](#where-each-version-keeps-its-state); the image an
install used is named in its install folder's `docker-compose.yml`.

### Network defaults

The web console and the recording proxy listen on these defaults:

| | U | R | B | G | S | K | F |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Console, binary | `:8787` ([`main.go:55`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/cmd/artex/main.go#L55)) | `:8787` ([`main.go:63`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/cmd/artex/main.go#L63)) | `127.0.0.1:8787` ([`main.go:113`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/cmd/artex/main.go#L113)) | `127.0.0.1:8787` ([`main.go:55`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/cmd/artex/main.go#L55)) | `:8787` ([`main.go:55`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/cmd/scopeweaver/main.go#L55)) | `:8787` ([`main.go:55`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/cmd/artex/main.go#L55)) | `:8787` ([`main.go:59`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/cmd/artex/main.go#L59)) |
| Recording proxy, binary | `127.0.0.1:8788` ([`main.go:57`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/cmd/artex/main.go#L57)) | `127.0.0.1:8788` ([`main.go:65`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/cmd/artex/main.go#L65)) | `127.0.0.1:8788` ([`main.go:115`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/cmd/artex/main.go#L115)) | `127.0.0.1:8788` ([`main.go:57`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/cmd/artex/main.go#L57)) | `127.0.0.1:8788` ([`main.go:57`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/cmd/scopeweaver/main.go#L57)) | `127.0.0.1:8788` ([`main.go:57`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/cmd/artex/main.go#L57)) | `127.0.0.1:8788` ([`main.go:61`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/cmd/artex/main.go#L61)) |
| Ports Compose publishes | `8787`, `127.0.0.1:8788` ([`docker-compose.yml:31-32`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/docker-compose.yml#L31-L32)) | `8787`, `8788` ([`docker-compose.yml:191-192`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/docker-compose.yml#L191-L192)) | `127.0.0.1:8787` unless a variable of the Compose file sets another address; `127.0.0.1:8788` ([`docker-compose.yml:113-114`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/docker-compose.yml#L113-L114)) | `127.0.0.1:8787` unless a variable of the Compose file sets another address; `127.0.0.1:8788` ([`docker-compose.yml:46-47`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/docker-compose.yml#L46-L47)) | `8787`, `127.0.0.1:8788` ([`docker-compose.yml:49-50`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/docker-compose.yml#L49-L50)) | `8787`, `127.0.0.1:8788` ([`docker-compose.yml:31-32`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/docker-compose.yml#L31-L32)) | `127.0.0.1:8787` ([`docker-compose.safe.yml:47`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/docker-compose.safe.yml#L47)) |

The asset prober's HTTP request to a web target carries this User-Agent:

| U | R | B | G | S | K | F |
| --- | --- | --- | --- | --- | --- | --- |
| `artex-enrich/1.0` ([`enrich.go:233`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/enrich/enrich.go#L233)) | one of 20 desktop browser strings, picked at random ([`enrich.go:234`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/enrich/enrich.go#L234), [`useragent.go:17-62`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/internal/httpidentity/useragent.go#L17-L62)) | `ARTEX-Assessment/1.0`, with ` (engagement=<reference>)` when one is set, for a task the operator gave an assessment identity ([`task_user_agents.go:58-66`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/task_user_agents.go#L58-L66), [`enrich.go:463`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/enrich/enrich.go#L463), [`assessment_identification.go:8-17`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/intercept/assessment_identification.go#L8-L17), [`task_user_agents.go:15`](https://github.com/BaaRai/ARTEX/blob/1418228fc374b9df6bcb2fa1dded695571bf7ceb/config/task_user_agents.go#L15)) | `artex-enrich/1.0` ([`enrich.go:233`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/enrich/enrich.go#L233)) | `scopeweaver-enrich/1.0` ([`enrich.go:241`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/enrich/enrich.go#L241)) | `artex-enrich/1.0` ([`enrich.go:233`](https://github.com/bdg9412/artex-ko-plus/blob/556495c52ce724f02858b02d0efd61af93dcac1b/enrich/enrich.go#L233)) | one of 20 desktop browser strings, picked at random ([`enrich.go:234`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/enrich/enrich.go#L234), [`useragent.go:17-62`](https://github.com/failsafe-security/artex/blob/e4d45ea518267c63ad6f1bd6b05198280d0ee0c9/internal/httpidentity/useragent.go#L17-L62)) |

Norma's web fetch tool sends `norma/0.4` in the copies `v0.4.3` ([`webfetch.go:188`](https://github.com/Autumn-27/Norma/blob/320ae32989da97dd91469bb89164cbfe87d83d5d/tool/webfetch.go#L188)),
`v0.4.4` ([`webfetch.go:188`](https://github.com/Autumn-27/Norma/blob/70d12d96de11030137b968e7637385fb09529109/tool/webfetch.go#L188)), BaaRai's `v0.4.14` ([`webfetch.go:236`](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/tool/webfetch.go#L236)) and S's
([`webfetch.go:188`](https://github.com/cskwork/scopeweaver/blob/a4815b69f5ccdec57976e174d51b10554faa6894/third_party/norma/tool/webfetch.go#L188)); U turns that tool on for its workers
([`worker.go:439`](https://github.com/Hinln/ARTEX/blob/e6ec56999175509551a1e43a3ee3b053d0941bd9/agent/worker.go#L439)). Huntress reports that an attacker "tested whether TCP port 9099 was
reachable on the host".

### What the operating system records

- Requests to a web target, with the User-Agents above, appear in its
  [web server access logs](os-traces.md#web-server-access-logs), among them
  [Tomcat's](os-traces.md#tomcat-accesslogvalve) for the JSP files Huntress reports.
- The PowerShell commands Huntress reports appear in
  [process creation](os-traces.md#process-creation) records and as
  [script execution](os-traces.md#script-execution); the files under `C:\Windows\Temp` and `/tmp`
  as [file creation](os-traces.md#file-creation) and under
  [temp directories](os-traces.md#temp-directories).
- SQL Server Agent jobs are scheduled work, as in [scheduled tasks](os-traces.md#scheduled-tasks).

## Confidence

- High for the install and data folder layout, the volume names, the key files and the transcript
  record of U, each read from its writer or the Compose and install files at the pinned commit;
  and for the per-version cells, each read at that version's commit.
- Medium for the volume names Compose gives: they follow from Docker's documented project naming,
  and the lower-case project name of a folder named `ARTEX` is inferred from the page's rule.
- The forks' session ids, delete handling, database tables and secret columns were not re-read;
  they are stated for U.
- Not determined: which commit the original's `v0.3.15` tag points to; who controls each
  published image name and the `Autumn-27` account now; what the mirror's later commit changes in
  content; the files go-mitmproxy writes under `traffic/_ca/` besides those named; the User-Agent of
  B's prober when no assessment identity is set, which is the Go library's own; whether R, F, B
  and K register Norma's web fetch tool for their workers; S's OpenCode bridge, K's lab Compose
  files, G's cloud scripts and B's Helm chart, which were not read; and any fork other than these
  six.
- A real-install round is [issue 833](https://github.com/seanthegeek/doubleagent/issues/833) and
  the parser [issue 834](https://github.com/seanthegeek/doubleagent/issues/834).
