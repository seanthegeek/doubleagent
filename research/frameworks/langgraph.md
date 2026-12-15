# LangGraph

[langchain-ai/langgraph](https://github.com/langchain-ai/langgraph) at
[`39c523eb0af1d192f739fd2b7ddfea38f3002a2a`](https://github.com/langchain-ai/langgraph/commit/39c523eb0af1d192f739fd2b7ddfea38f3002a2a),
MIT. Ships `langgraph`, checkpoint savers (memory, SQLite, PostgreSQL),
`prebuilt`, `langgraph-cli` and SDKs. `langgraph dev` imports
`langgraph_api.cli.run_server` from the separate `langgraph-api` package
([cli.py:790-820](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/cli/langgraph_cli/cli.py#L790-L820)),
whose in-memory runtime is `langgraph-runtime-inmem`. **Neither package is
in this repository.** They were read from the PyPI wheels
`langgraph_api-0.15.2-py3-none-any.whl` (sha256 `dda39356…943d`, Elastic
License 2.0) and `langgraph_runtime_inmem-0.35.2-py3-none-any.whl` (sha256
`bc6133fe…5557`, Elastic-2.0), so those citations are wheel paths, not
links.

No default path under the home: a grep of `libs/` for `expanduser`,
`Path.home`, `platformdirs`, `appdirs`, `XDG`, `APPDATA` finds nothing
outside tests, and neither wheel has `expanduser` or `Path.home`.
`InMemorySaver` is the default checkpointer
([checkpoint/memory/\_\_init\_\_.py:34](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L34)),
and `SqliteSaver.from_conn_string(conn_string)` takes a caller-supplied
path
([checkpoint/sqlite/\_\_init\_\_.py:104](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/checkpoint-sqlite/langgraph/checkpoint/sqlite/__init__.py#L104)).

`langgraph dev` writes `.langgraph_api/` in its working directory (the
project), holding pickled `PersistentDict` files
([checkpoint/memory/\_\_init\_\_.py:637](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/checkpoint/langgraph/checkpoint/memory/__init__.py#L637)):
`.langgraph_checkpoint.<n>.pckl`, thread checkpoints
(`langgraph_runtime_inmem/checkpoint.py:59-70`); `.langgraph_ops.pckl`,
runs, threads, assistants and crons (`database.py:82-100`, `165-166`);
`.langgraph_retry_counter.pckl` (`database.py:100`); and `store.pckl`,
`store.vectors.pckl`, the long-term store (`store.py:83-85`). They are
pickles, which the parsers must never unpickle.

`langgraph up` writes a compose file with a `langgraph-postgres`
(pgvector pg16) service mounting `langgraph-data:/var/lib/postgresql/data`,
unless `--postgres-uri` is given
([docker.py:207-209](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/cli/langgraph_cli/docker.py#L207-L209),
[233-242](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/cli/langgraph_cli/docker.py#L233-L242),
[296-298](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/cli/langgraph_cli/docker.py#L296-L298)).
Compose runs with `--project-directory <config dir>` and no `-p`
([cli.py:961-968](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/cli/langgraph_cli/cli.py#L961-L968)),
so the volume is `<dirname>_langgraph-data`; the prefix comes from
Compose's documented default, not from this source. It holds a raw
PostgreSQL cluster. No credentials are written; the default PostgreSQL
password is the literal `postgres` (`docker.py:239`). LangGraph Studio is a
web UI on smith.langchain.com in this version. LangGraph executes only
user-supplied tools, through `ToolNode`
([prebuilt/tool_node.py:622](https://github.com/langchain-ai/langgraph/blob/39c523eb0af1d192f739fd2b7ddfea38f3002a2a/libs/prebuilt/langgraph/prebuilt/tool_node.py#L622)).

**No catalog line:** state is in memory, at an application-chosen path,
or in the project directory, and nothing records LangGraph project paths
for discovery. A `PROJECT_CATALOG` line `.langgraph_api` would only help
when another agent's state names the project, and a `*_langgraph-data`
volume line would collect a PostgreSQL cluster the analysis commands cannot parse;
both are manual steps in [coverage.md](../../docs/coverage.md) instead.
Confidence high (source and wheels); the source repository for
`langgraph-api` and `langgraph-runtime-inmem` was not found.
