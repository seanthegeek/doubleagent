# Pydantic AI library

[pydantic/pydantic-ai](https://github.com/pydantic/pydantic-ai) at
[`0ba01f92be3fc361f89970502cd6e7dd3611aec3`](https://github.com/pydantic/pydantic-ai/commit/0ba01f92be3fc361f89970502cd6e7dd3611aec3),
MIT. The `clai` and CLAI 2.0 CLIs are in the catalog as `pydantic-clai`;
see [pydantic-clai.md](../pydantic-clai.md). The library itself has no
default path under the home: a grep of `pydantic_ai_slim`,
`pydantic_graph` and `pydantic_evals` for `expanduser`, `Path.home`, `XDG`
and `platformdirs` finds only the CLI and a user-supplied workspace
directory
([workspaces/local.py:126](https://github.com/pydantic/pydantic-ai/blob/0ba01f92be3fc361f89970502cd6e7dd3611aec3/pydantic_ai_slim/pydantic_ai/workspaces/local.py#L126)).
Message history is returned to the caller.
