# Microsoft Agent Framework

[microsoft/agent-framework](https://github.com/microsoft/agent-framework) at
[`279d97f75cb2e7eee885dcdc2c741ef7361ee903`](https://github.com/microsoft/agent-framework/commit/279d97f75cb2e7eee885dcdc2c741ef7361ee903),
MIT
([LICENSE](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/LICENSE)),
with Python, .NET and Go code; the successor to AutoGen and Semantic
Kernel. It writes nothing under the home by default:

- `FileCheckpointStorage` requires a path
  ([_checkpoint.py:534-551](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/python/packages/core/agent_framework/_workflows/_checkpoint.py#L534-L551)).
- The harness file memory goes to `{cwd}/agent-file-memory`
  ([_harness/_agent.py:186-190](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/python/packages/core/agent_framework/_harness/_agent.py#L186-L190)).
- DevUI keeps conversations in memory
  ([_conversations.py:215](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/python/packages/devui/agent_framework_devui/_conversations.py#L215)).
- The .NET `FileSystemAgentSessionStore` writes `$HOME/.checkpoints` only
  inside a Foundry-hosted container (default `/home/session`) and
  `{cwd}/.checkpoints` locally
  ([FileSystemAgentSessionStore.cs:27-34](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/dotnet/src/Microsoft.Agents.AI.Foundry.Hosting/FileSystemAgentSessionStore.cs#L27-L34),
  [106-121](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/dotnet/src/Microsoft.Agents.AI.Foundry.Hosting/FileSystemAgentSessionStore.cs#L106-L121)).

It does execute on the host: it ships `LocalShellTool`
([shell/_tool.py:71](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/python/packages/tools/agent_framework_tools/shell/_tool.py#L71)).
`agent-framework-claude` drives Claude Code through `claude_agent_sdk`
([claude/_agent.py:37](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/python/packages/claude/agent_framework_claude/_agent.py#L37)),
and `agent-framework-github-copilot` drives the Copilot SDK
([github_copilot/_agent.py:60](https://github.com/microsoft/agent-framework/blob/279d97f75cb2e7eee885dcdc2c741ef7361ee903/python/packages/github_copilot/agent_framework_github_copilot/_agent.py#L60)),
so those sessions land in the `claude-code` and `copilot-cli` state
directories, which the catalog already covers. That last point is an
inference that was not traced into either SDK.

**No catalog line:** no default state under the home. No compose file or
named volume. Confidence high.
