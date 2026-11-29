"""Tests for mkdocs/hooks.py's rewrite of code spans, on synthetic Markdown, without MkDocs."""

from __future__ import annotations

import importlib.util
import pathlib
from types import ModuleType

HOOKS = pathlib.Path(__file__).resolve().parent.parent.parent / "mkdocs" / "hooks.py"


def load_hooks() -> ModuleType:
    """Import mkdocs/hooks.py by its path, as MkDocs loads it."""
    spec = importlib.util.spec_from_file_location("doubleagent_mkdocs_hooks", HOOKS)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


hooks = load_hooks()


def rewrite(markdown: str) -> str:
    """Return the page Markdown as on_page_markdown hands it to Python-Markdown."""
    return hooks.on_page_markdown(markdown, None, None, None)


TABLE_HEAD = "| Form | Meaning |\n| --- | --- |\n"


def test_a_table_cell_span_shows_the_pipe_alone() -> None:
    out = rewrite(TABLE_HEAD + "| `agent\\|glob` | a line |\n")
    assert "<code>agent&#124;glob</code>" in out
    assert "\\|" not in out.split("\n")[2]


def test_an_escaped_backslash_before_a_pipe_keeps_one_backslash() -> None:
    out = rewrite(TABLE_HEAD + "| `a\\\\|b` | x |\n")
    assert "<code>a&#92;&#124;b</code>" in out


def test_a_span_with_end_spaces_in_a_cell_shows_the_pipe_alone() -> None:
    out = rewrite(TABLE_HEAD + "| ` \\| archived=1` | x |\n")
    assert "<code>&nbsp;&#124; archived=1</code>" in out


def test_the_cells_of_a_row_are_kept() -> None:
    out = rewrite(TABLE_HEAD + "| `<true\\|false>` | `plain` and \\| text |\n")
    row = out.split("\n")[2]
    assert row == "| <code>&lt;true&#124;false&gt;</code> | `plain` and \\| text |"


def test_a_span_outside_a_table_keeps_its_backslash() -> None:
    text = "A line `x\\|y` of prose.\n"
    assert rewrite(text) == text


def test_a_fenced_block_keeps_its_backslash() -> None:
    text = "```text\n\n" + TABLE_HEAD + "| `x\\|y` | z |\n```\n"
    assert rewrite(text) == text


def test_a_table_right_after_a_fenced_block_is_rewritten() -> None:
    out = rewrite("```text\nx\n```\n\n" + TABLE_HEAD + "| `x\\|y` | z |\n")
    assert "<code>x&#124;y</code>" in out


def test_a_setext_heading_with_a_pipe_is_not_a_table() -> None:
    text = "a | `b\\|c`\n---\n"
    assert rewrite(text) == text


def test_a_backtick_left_open_in_one_cell_does_not_pair_across_the_pipe() -> None:
    out = rewrite(TABLE_HEAD + "| `a | `b\\|c` |\n")
    assert out.split("\n")[2] == "| `a | <code>b&#124;c</code> |"


def test_a_table_with_no_escaped_pipe_is_unchanged() -> None:
    text = TABLE_HEAD + "| `a` | `b` |\n"
    assert rewrite(text) == text


def test_a_paragraph_after_a_table_is_not_a_table() -> None:
    text = TABLE_HEAD + "| `a` | b |\n\nThen `c\\|d` in prose.\n"
    assert rewrite(text) == text


def test_a_list_item_holding_a_pipe_is_not_a_delimiter_row() -> None:
    text = "A line with `x\\|y` in it.\n- an item with a | pipe\n"
    assert rewrite(text) == text


def test_a_table_of_a_header_and_a_delimiter_row_rewrites_its_header_cells() -> None:
    out = rewrite("| `a\\|b` | c |\n| --- | --- |\n")
    assert out.split("\n")[0] == "| <code>a&#124;b</code> | c |"


def test_a_shorter_fence_inside_a_fenced_block_does_not_close_it() -> None:
    text = "````text\n```\n\n" + TABLE_HEAD + "| `x\\|y` | z |\n````\n"
    assert rewrite(text) == text


def test_a_fence_line_with_text_after_it_does_not_close_the_block() -> None:
    text = "```text\n``` more\n\n" + TABLE_HEAD + "| `x\\|y` | z |\n```\n"
    assert rewrite(text) == text


def test_an_indented_closing_fence_closes_its_block() -> None:
    out = rewrite("- an item\n\n  ```text\n  x\n  ```\n\n" + TABLE_HEAD + "| `x\\|y` | z |\n")
    assert "<code>x&#124;y</code>" in out
