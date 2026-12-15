# Atomic Agents

[BrainBlend-AI/atomic-agents](https://github.com/BrainBlend-AI/atomic-agents) at
[`d2b61b90b2816dbdf9f42f8638b7d375bf08cd11`](https://github.com/BrainBlend-AI/atomic-agents/commit/d2b61b90b2816dbdf9f42f8638b7d375bf08cd11)
(2026-10-04), `atomic-agents` 2.10.3, MIT. The library, the
`atomic-assembler` TUI, `atomic-forge` tools, and a Claude Code plugin that
installs into Claude Code's own directory, which is already collected.

A grep of the whole tree for `Path.home`, `expanduser`, `platformdirs`,
`appdirs`, `XDG`, `APPDATA` finds only an example application
(`atomic-examples/fastapi-memory`, `~/.fastapi_memory_user_id`) and a
caller-supplied path in the PDF tool. Chat history is in memory and
serialized only to a string the caller stores
([chat_history.py:253](https://github.com/BrainBlend-AI/atomic-agents/blob/d2b61b90b2816dbdf9f42f8638b7d375bf08cd11/atomic-agents/atomic_agents/context/chat_history.py#L253)).
The assembler clones the tool repository into `tempfile.mkdtemp()`
([utils.py:15](https://github.com/BrainBlend-AI/atomic-agents/blob/d2b61b90b2816dbdf9f42f8638b7d375bf08cd11/atomic-assembler/atomic_assembler/utils.py#L15))
and logs to `./atomic_assembler.log` only with logging enabled
([main.py:7-15](https://github.com/BrainBlend-AI/atomic-agents/blob/d2b61b90b2816dbdf9f42f8638b7d375bf08cd11/atomic-assembler/atomic_assembler/main.py#L7-L15)).
No credentials on disk, no Docker volumes. Neither the library nor the
forge tools execute shell commands (a grep for `subprocess` and
`os.system` in `atomic_agents/`, `atomic-assembler/` and
`atomic-forge/tools/` finds nothing); applications may add such tools.

**No catalog line:** no state of its own under the home. Confidence high.
