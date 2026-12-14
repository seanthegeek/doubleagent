# internal/CLAUDE.md

@AGENTS.md

Notes for Claude Code on this workstation:

- `DOUBLEAGENT_UPDATE_GOLDEN=1` here rewrites only the macOS view of the
  collection's expected files; the Linux and Windows files come from a run
  on the CI runner or a lab VM.
- The `regenerate-expected-output.yml` workflow writes the macOS and
  Windows files as a patch, for a session that cannot run those platforms
  (see "Expected output of `collect`" in `docs/testing.md`).
