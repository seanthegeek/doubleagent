"""Tests for which files tools/check_research_links.py checks by default."""

from __future__ import annotations

import pathlib

import check_research_links as links


def test_the_default_list_holds_the_c2_pages_in_the_subfolder(tmp_path: pathlib.Path):
    research = tmp_path / "research"
    (research / "c2-frameworks").mkdir(parents=True)
    for name in ("zed.md", "c2-frameworks.md", "c2-frameworks/sliver.md", "c2-frameworks/note.txt"):
        (research / name).write_text("# page\n", encoding="utf-8")
    found = [path.relative_to(research).as_posix() for path in links.research_documents(tmp_path)]
    assert found == ["c2-frameworks.md", "zed.md", "c2-frameworks/sliver.md"]


def test_the_default_list_holds_the_sweep_pages_in_their_subfolders(tmp_path: pathlib.Path):
    research = tmp_path / "research"
    for folder in ("c2-frameworks", "frameworks", "offensive-frameworks"):
        (research / folder).mkdir(parents=True)
    names = (
        "zed.md",
        "frameworks.md",
        "scanners.md",
        "frameworks/langgraph.md",
        "frameworks/note.txt",
        "offensive-frameworks/artemis.md",
        "c2-frameworks/sliver.md",
    )
    for name in names:
        (research / name).write_text("# page\n", encoding="utf-8")
    found = [path.relative_to(research).as_posix() for path in links.research_documents(tmp_path)]
    assert found == [
        "frameworks.md",
        "scanners.md",
        "zed.md",
        "c2-frameworks/sliver.md",
        "frameworks/langgraph.md",
        "offensive-frameworks/artemis.md",
    ]
