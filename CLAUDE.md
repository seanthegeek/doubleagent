# CLAUDE.md

@AGENTS.md

Each area directory of
[Where the rules are](AGENTS.md#where-the-rules-are) has a `CLAUDE.md` that
imports its `AGENTS.md` (those of `internal/parserkit/` and
`internal/growthtests/` import the parser rules); Claude Code loads a
directory's `CLAUDE.md` when it reads a file there, so a subagent's brief
names the area files its work needs.

Notes for Claude Code on this workstation:

- Go is installed under `/usr/local/go/bin`, which a tool call's shell does
  not have on its `PATH`: run
  `export PATH=/usr/local/go/bin:$PATH GOFLAGS=-tags=noasm,nounsafe` first,
  or a `make` target, which passes the tags itself and needs only the
  `PATH`. After editing the program, run the tests of the changed packages,
  then `make check` or the Go rows of
  [Quality gates](AGENTS.md#quality-gates). This Mac runs its own platform's
  tests; the Windows and Linux code is only vetted here (`make vet`), and its
  tests run on the CI runners or a lab VM.
- Pass `-q` to `doubleagent collect` from a tool call; without it, every
  collected path is logged to stderr.
- A live collection here gathers the author's own agent credentials: write
  it under the scratchpad and delete it afterwards.
- This Mac's `python3` is 3.14 without pytest. Make a venv in the scratchpad
  for the checkers under `tools/` and the lab tools under `lab/`
  (`python3 -m venv venv && venv/bin/pip install pytest ruff==0.16.10 pyright==1.1.414`)
  and run `-m pytest tools/tests lab/tests` from the repository root with
  that venv's python, and pyright with `--pythonpath venv/bin/python`. `uv`
  (Homebrew) installs any CPython: to run the tests under the minimum
  version, `uv python install 3.11`, then
  `uv venv --python 3.11 venv311 && uv pip install --python venv311/bin/python pytest`.
- This Mac has `/bin/dash` (the `make test-dash` run uses it), `uv` with
  `uvx`, and Homebrew's shellcheck and shfmt at the pinned versions, but no
  pwsh or checkbashisms; CI runs checkbashisms, and PSScriptAnalyzer
  runs on the Windows lab VM. Its `/bin/sh` is bash 3.2. The lab VMs can run
  together and beside local test runs.
- A Bash call with `run_in_background` and a subagent each re-invoke the
  session when they end, with the exit code and the output file: wait for
  that notification and read the file, never a loop that sleeps and polls
  for the process, in this session or in a brief
  ([Waiting for long-running checks](AGENTS.md#waiting-for-long-running-checks)).
  Bound a foreground command with
  `perl -e 'alarm N; exec @ARGV' -- <command>`, since macOS has no
  `timeout`.
- Reach the VMs with an ssh config file of host aliases kept in the
  scratchpad (`ssh -F`), since under fish a string of ssh flags in a
  variable is not word-split.
- Entering plan mode pauses every running subagent, and a read-only agent
  started under it makes no runs. Wait for the running units to report
  before entering plan mode, or tell the user which units it will pause.

## Orchestration

Work is split by model to keep Fable for the parts that need it.

- **Fable plans.** The main session scopes the task and reads what it
  needs. For a new feature or a change to one, it enters plan mode, designs
  the change, presents the plan to the user, and starts nothing until the
  user approves or amends it. Then it writes the brief and splits the work,
  naming each unit's model in the brief. Each statement in a plan, or in a
  question put to the user, about the current state of the code, the
  documents, CI or an agent's files cites the file and line, or the run,
  that shows it; one with neither, or resting on a run not yet made, is
  labelled `not checked`. A cited line or a label never stands in for the
  run [Proof before an issue](AGENTS.md#issues) asks for.
- **Sonnet implements by default; Opus for large or complex work.** Every
  implementation step goes to a subagent, one per self-contained unit, in
  parallel. `model: sonnet` for a routine, well-scoped unit: one package, a
  bug fix, a small feature, a fixture image entry with its coverage, a
  changelog or agents-page update. `model: opus` for a large multi-file unit
  (a research document rewrite, the rebuild of an agent's catalog lines,
  parser, fixtures and tests from its document, a new parser with its tests
  and growth cases, a checker with its tests, the integration that merges
  the pieces) or for a unit that is complex though contained: a join
  predicate, a reader for a specified format, a protobuf or SQLite decoder,
  a paired write and read where one side is easy to get silently wrong. The
  model is decided at planning time; when in doubt, Opus. When units touch
  the same files, give each `isolation: worktree`, have it commit on its
  branch without pushing, keep shared-file edits append-only, and send one
  more subagent, on the model of the larger unit, to merge the branches and
  resolve the overlaps (the parser registry, the growth-case list
  `growthSets()` in `internal/growthtests/growth_test.go`, the fixture image,
  expected-output files, the agents page).
- **Fable reviews.** The main session checks each diff against the brief
  and the research documents, runs the tests itself, fixes or sends back
  what is wrong, then commits, pushes and opens the pull request; the user
  merges and tags ([Conventions](AGENTS.md#conventions)). A subagent's
  report is evidence, not approval: a claim that tests pass is re-run. A
  pull request review (Copilot's findings, a cold reader's) is answered by
  Fable too.
- **Opus reads it cold.** After the main session commits and before it
  opens the pull request, one Opus subagent with nothing from the session
  reviews the committed diff from a bare prompt: read the root `AGENTS.md`
  and the `AGENTS.md` of every area the diff touches, read every changed
  file whole, run the gates the change needs under the notes above, ask
  whether the hunks agree with each other, label each finding substantive
  or wording. A substantive finding is fixed and the round repeated until
  one finds only wording. Copilot's review on the pull request is the second
  cold reader, never the first.
- **A review loop has a stated end.** The brief of each round of a loop of
  cold reviews names its scope (the commits no reviewer has read), what
  counts as must-fix (a crash, a hang, reading outside the collection, wrong
  output on evidence an agent really writes, cost growing faster than the
  input, each shown by a run and reached as
  [Proof before an issue](AGENTS.md#issues) says) and that a round with no
  must-fix ends the loop. Once a loop runs, a finding outside that
  definition becomes an issue only when it passes that proof, never a new
  unit, and no new class of work starts without the user's word. The
  must-fix definition lists kinds of defect a run can show; it never
  includes an open class such as "a condition no test holds", since a class
  with no last member has no last round.

The brief is one file in the scratchpad that every subagent of a round
reads, the cold reader excepted, so the rules are identical and each
prompt is only its assignment. It names the files to read first (the area
`AGENTS.md` files among them), the rules that must hold (the waiting rule
above among them), the files the agent may and may not touch, and the
report format. The brief of a refactor or a simplification gives, for each
item, the file and line that show what the item says of the code, tells the
agent to skip an item the code does not bear out, and asks the report for
each commit's count of the program's own code, as
[the rule on a change made to simplify the code](AGENTS.md#git-and-pull-requests)
counts it.

In a [real-install round](lab/AGENTS.md#real-install-rounds) of a CLI
agent, the main session that runs the lab pipeline is Fable: it runs
`lab/lab.sh` in the background and reads its output file when it ends.

When Fable becomes unavailable (a usage-limit or rate-limit error), say so
to the user in plain words, save the state of the work, stop the running
subagents, and wait; no other model stands in for the planning and review
steps. Never fabricate a report from a subagent that was cut off; relaunch
it.
