# Logfire

[pydantic/logfire](https://github.com/pydantic/logfire) at
[`bae9db2c9926bdde91feae92ba9f423ebe95ed55`](https://github.com/pydantic/logfire/commit/bae9db2c9926bdde91feae92ba9f423ebe95ed55),
MIT, the observability SDK that Pydantic AI integrates with. `logfire
auth` writes user tokens to `~/.logfire/default.toml`
([auth.py:22-25](https://github.com/pydantic/logfire/blob/bae9db2c9926bdde91feae92ba9f423ebe95ed55/logfire-sdk/logfire/_internal/auth.py#L22-L25)),
and project credentials go to `./.logfire/logfire_credentials.json` in the
working directory
([config.py:144](https://github.com/pydantic/logfire/blob/bae9db2c9926bdde91feae92ba9f423ebe95ed55/logfire-sdk/logfire/_internal/config.py#L144),
[cli/\_\_init\_\_.py:710](https://github.com/pydantic/logfire/blob/bae9db2c9926bdde91feae92ba9f423ebe95ed55/logfire-sdk/logfire/_internal/cli/__init__.py#L710)).

**No catalog line:** Logfire is an observability SDK, not an agent; it
executes no tools. CLAI 2.0's own Logfire token is flagged inside the
`pydantic-clai` entry.
