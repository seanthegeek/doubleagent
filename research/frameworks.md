# Agent frameworks and self-hosted platforms: default-path sweep

The sweep of sixteen
agent frameworks, framework studios and self-hosted agent platforms, checked for a default per-user
directory that `collect` could gather with catalog lines. It is not an
agent document. The frameworks that got a catalog agent each have their
own document, linked from the table; the pages under `frameworks/`, also
linked from the table, hold the evidence for the ones that got no catalog
line, and the reason.

Three kinds of software were checked:

- **Libraries** (AutoGen, Microsoft Agent Framework, Semantic Kernel,
  LangGraph, Pydantic AI, Atomic Agents, CAMEL, CrewAI, MetaGPT). A library
  runs inside someone else's application, so it gets a catalog line only
  when it writes to a fixed place under the home by default, whatever the
  application.
- **CLIs and studios** built on a library (AutoGen Studio, `clai` and
  CLAI 2.0, TaskWeaver, the CrewAI and MetaGPT CLIs, the legacy Open
  Interpreter SDK and CLI).
- **Self-hosted platforms** (Dify, Flowise, Langflow, n8n, IntentKit),
  checked against `DOCKER_VOLUMES` as well as the home, and against the
  manual steps in [coverage.md](../docs/coverage.md) for state outside the
  home.

"Default" means a path the software writes or reads without the user
choosing it: a constant, an `appdirs` or `platformdirs` directory, or
`Path.home()` joined with a fixed name. Paths the caller must pass, paths
relative to the working directory, and in-memory stores do not count.

Repositories were shallow-cloned on 2026-10-06 and only read; nothing was
installed or run. Two PyPI wheels that are not in any repository were
downloaded and unpacked for reading ([LangGraph](frameworks/langgraph.md)).

## Summary

| Framework | Repository and commit | Default per-user path | Catalog agent | Evidence |
| --- | --- | --- | --- | --- |
| AutoGen (libraries and Studio) | [microsoft/autogen](https://github.com/microsoft/autogen) [`027ecf0`](https://github.com/microsoft/autogen/commit/027ecf0a379bcc1d09956d46d12d44a3ad9cee14) | Studio: `~/.autogenstudio`; libraries: none | `autogen-studio`, see [autogen-studio.md](autogen-studio.md); libraries none, see [AutoGen libraries](frameworks/autogen-libraries.md) | source |
| Microsoft Agent Framework | [microsoft/agent-framework](https://github.com/microsoft/agent-framework) [`279d97f`](https://github.com/microsoft/agent-framework/commit/279d97f75cb2e7eee885dcdc2c741ef7361ee903) | none | none, see [Microsoft Agent Framework](frameworks/microsoft-agent-framework.md) | source |
| Semantic Kernel | [microsoft/semantic-kernel](https://github.com/microsoft/semantic-kernel) [`64005c7`](https://github.com/microsoft/semantic-kernel/commit/64005c77870a3b8a157f8aefefd45093f1e6fc00) | none (opt-in MSAL cache `sk.msal.cache`) | none, see [Semantic Kernel](frameworks/semantic-kernel.md) | source |
| TaskWeaver | [microsoft/TaskWeaver](https://github.com/microsoft/TaskWeaver) [`d44ddef`](https://github.com/microsoft/TaskWeaver/commit/d44ddef23f90059fb17999d3095db4240e98f955) | none; state in the project directory | none, see [TaskWeaver](frameworks/taskweaver.md) | source |
| CrewAI | [crewAIInc/crewAI](https://github.com/crewAIInc/crewAI) [`e836a19`](https://github.com/crewAIInc/crewAI/commit/e836a191cfe524feb519c6952a458c9f1e1ff0ef) | `~/.local/share/<project>`, `~/Library/Application Support/<project>`, `AppData/Local/CrewAI`; `~/.config/crewai`, `~/.crewai` | `crewai`, see [crewai.md](crewai.md) | source |
| LangGraph | [langchain-ai/langgraph](https://github.com/langchain-ai/langgraph) [`39c523e`](https://github.com/langchain-ai/langgraph/commit/39c523eb0af1d192f739fd2b7ddfea38f3002a2a) | none; `.langgraph_api` in the project directory | none, see [LangGraph](frameworks/langgraph.md) | source and PyPI wheels |
| Pydantic AI (library, `clai`, CLAI 2.0; Logfire noted) | [pydantic/pydantic-ai](https://github.com/pydantic/pydantic-ai) [`0ba01f9`](https://github.com/pydantic/pydantic-ai/commit/0ba01f92be3fc361f89970502cd6e7dd3611aec3), [pydantic/logfire](https://github.com/pydantic/logfire) [`bae9db2`](https://github.com/pydantic/logfire/commit/bae9db2c9926bdde91feae92ba9f423ebe95ed55) | library: none; `clai`: `~/.pydantic-ai`; CLAI 2.0: `~/.config/pydantic-clai2`; Logfire: `~/.logfire` | `pydantic-clai`, see [pydantic-clai.md](pydantic-clai.md); library and Logfire none, see [Pydantic AI library](frameworks/pydantic-ai-library.md) and [Logfire](frameworks/logfire.md) | source |
| MetaGPT | [FoundationAgents/MetaGPT](https://github.com/FoundationAgents/MetaGPT) [`11cdf46`](https://github.com/FoundationAgents/MetaGPT/commit/11cdf466d042aece04fc6cfd13b28e1a70341b1f) | `~/.metagpt` | `metagpt`, see [metagpt.md](metagpt.md) | source |
| CAMEL | [camel-ai/camel](https://github.com/camel-ai/camel) [`24fde60`](https://github.com/camel-ai/camel/commit/24fde60ad739b4be8f8f533fea9ba54256fbc4a2) | `~/.camel/gmail_token.json`, `~/.camel/skills`, `~/.config/camel` | `camel-ai`, see [camel-ai.md](camel-ai.md) | source |
| Atomic Agents | [BrainBlend-AI/atomic-agents](https://github.com/BrainBlend-AI/atomic-agents) [`d2b61b9`](https://github.com/BrainBlend-AI/atomic-agents/commit/d2b61b90b2816dbdf9f42f8638b7d375bf08cd11) | none | none, see [Atomic Agents](frameworks/atomic-agents.md) | source |
| IntentKit | [crestalnetwork/intentkit](https://github.com/crestalnetwork/intentkit) [`afc8cc4`](https://github.com/crestalnetwork/intentkit/commit/afc8cc44255210db6352f7437e569ed8b88ed5e1) | none; Postgres in Compose volumes | none, see [IntentKit](frameworks/intentkit.md) | source |
| Open Interpreter, legacy Python SDK | [openinterpreter/openinterpreter](https://github.com/openinterpreter/openinterpreter) [`13061d2`](https://github.com/openinterpreter/openinterpreter/commit/13061d2ce0ac35344f04c5285e795415cccf259d) (v0.4.2) | platformdirs `open-interpreter`, older `Open Interpreter*`; `~/.cache/open-interpreter` | added to `open-interpreter`, see [open-interpreter.md](open-interpreter.md) | source and the 0.4.3 sdist |
| Dify | [langgenius/dify](https://github.com/langgenius/dify) [`519ef8b`](https://github.com/langgenius/dify/commit/519ef8b8c2d75f597b8a1dfff79ef4b8c5013e3e) | server: none (bind mounts beside the compose file); `difyctl`: `~/.config/difyctl` | `dify`, see [dify.md](dify.md) | source |
| Flowise | [FlowiseAI/Flowise](https://github.com/FlowiseAI/Flowise) [`9291856`](https://github.com/FlowiseAI/Flowise/commit/9291856d1ea4a4ceea9f8fef8ce14f4f6c81e8eb) | `~/.flowise` | `flowise`, see [flowise.md](flowise.md) | source |
| Langflow | [langflow-ai/langflow](https://github.com/langflow-ai/langflow) [`504c02f`](https://github.com/langflow-ai/langflow/commit/504c02fc47e76087b82b0e7cbe4186e9cdd916d4) | platformdirs cache dir `langflow`, `~/.langflow`; Desktop `com.LangflowDesktop` | `langflow`, see [langflow.md](langflow.md) | source; Desktop from docs only |
| n8n | [n8n-io/n8n](https://github.com/n8n-io/n8n) [`0e1c754`](https://github.com/n8n-io/n8n/commit/0e1c7549997f43053fda83534b597875b0310df6) | `~/.n8n`, `~/.n8n-local-gateway`, `~/.n8n-gateway` | `n8n`, see [n8n.md](n8n.md) | source |

The Docker volumes added in the same round are Dify's
`*dify_agent_local_sandbox_home` and `*dify_agent_local_sandbox_workspace`,
Langflow's `*langflow-data`, and n8n's `*n8n_data` and `*n8n-data`; the
evidence is in each agent's document.
