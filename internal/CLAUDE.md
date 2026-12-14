# internal/CLAUDE.md

@AGENTS.md

Notes for Claude Code on this workstation:

- `DOUBLEAGENT_UPDATE_GOLDEN=1` here rewrites only the macOS view of the
  collection's expected files; the Linux and Windows files come from a run
  on the CI runner or a lab VM.
- The `regenerate-expected-output.yml` workflow writes the Windows files
  (and the macOS ones) as a patch on the CI runners. The Linux files still
  need a run on Linux (CI runner or lab VM), committed and pushed before
  the workflow runs (see "Expected output of `collect`" in
  `docs/testing.md`).
