# AutoGen libraries

[microsoft/autogen](https://github.com/microsoft/autogen) at
[`027ecf0a379bcc1d09956d46d12d44a3ad9cee14`](https://github.com/microsoft/autogen/commit/027ecf0a379bcc1d09956d46d12d44a3ad9cee14),
code MIT. AutoGen Studio is in the catalog; see
[autogen-studio.md](../autogen-studio.md). The libraries (`autogen-core`,
`autogen-agentchat`, `autogen-ext`) write nothing under the home by
default:

- ChromaDB memory defaults to `./chroma_db` in the working directory
  ([_chroma_configs.py:127](https://github.com/microsoft/autogen/blob/027ecf0a379bcc1d09956d46d12d44a3ad9cee14/python/packages/autogen-ext/src/autogen_ext/memory/chromadb/_chroma_configs.py#L127)).
  `~/.chromadb_autogen` appears only in a docstring example
  ([_chromadb.py:93](https://github.com/microsoft/autogen/blob/027ecf0a379bcc1d09956d46d12d44a3ad9cee14/python/packages/autogen-ext/src/autogen_ext/memory/chromadb/_chromadb.py#L93)).
- Task-centric memory defaults to `./memory_bank/default`
  ([_memory_bank.py:57](https://github.com/microsoft/autogen/blob/027ecf0a379bcc1d09956d46d12d44a3ad9cee14/python/packages/autogen-ext/src/autogen_ext/experimental/task_centric_memory/_memory_bank.py#L57))
  and its page logs to `./pagelogs/default`
  ([page_logger.py:80](https://github.com/microsoft/autogen/blob/027ecf0a379bcc1d09956d46d12d44a3ad9cee14/python/packages/autogen-ext/src/autogen_ext/experimental/task_centric_memory/utils/page_logger.py#L80)).
- Mem0 defaults to the cloud client
  ([_mem0.py:28](https://github.com/microsoft/autogen/blob/027ecf0a379bcc1d09956d46d12d44a3ad9cee14/python/packages/autogen-ext/src/autogen_ext/memory/mem0/_mem0.py#L28)).

Searched for `expanduser`, `Path.home`, `homedir`, `platformdirs`,
`appdirs`, `user_*_dir`, `XDG_`, `APPDATA`, `LOCALAPPDATA`, `SpecialFolder`,
`"HOME"`, `"~/"`, `persist_directory`, `.db`, `sqlite`, `Path.cwd`,
`getcwd`, `CurrentDirectory`, compose files and `volumes`, leaving out
tests, samples and notebooks.

**No catalog line:** nothing is written under the home unless the
application chooses a path there. Confidence high.
