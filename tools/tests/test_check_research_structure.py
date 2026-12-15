"""Tests for the convention rules and options of tools/check_research_structure.py."""

from __future__ import annotations

import pathlib

import check_research_structure as checker

FOOTER = """\
### Source reviews

None.

## Collection

### Per-user storage

{storage}

#### Scratch directories

None known.

#### Relocation variables

None known.

### Credentials

{credentials}

### Exclusions

None.

### Project-local files

None.

### Where the project path is recorded

None.

## Parsing

### Transcript stores

None.

#### What survives a delete

None.

### Record schema

{schema}

### Joins and timestamps

None.

### Other stores

None.

### Format versions

{formats}

### Secrets

None.

### Parser plan

None.

#### Permission rows

The agent records none.

#### Model rows

The agent records none.

#### Past-use rows and secondary sources

The agent records none.

#### Sync, relay and origin rows

The agent records none.

#### Scratch directory rows

The agent records none.

#### Deletion rows

The agent records none.

#### Bad-line rows

The agent records none.

#### Fixtures

None.

## Confidence

- High.
"""

GOOD_OBSERVED = "- **macOS CLI**: build 1.2.3, 2026-10-01, one listing per step."


def document(
    observed: str = GOOD_OBSERVED,
    storage: str = "The home holds `.alpha`.",
    credentials: str = "None.",
    schema: str = "None.",
    formats: str = "None.",
    intro: str = "Alpha is a test agent.",
) -> str:
    """Return a research document for agent `alpha` that passes every hard rule."""
    head = "# alpha\n\n%s\n\n## Source and evidence\n\nSource.\n\n### Observed\n\n%s\n\n" % (
        intro,
        observed,
    )
    return head + FOOTER.format(
        storage=storage, credentials=credentials, schema=schema, formats=formats
    )


def write_document(root: pathlib.Path, text: str, name: str = "alpha.md") -> pathlib.Path:
    """Write a research document under `root/research` and return its path."""
    path = root / "research" / name
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")
    return path


def run(root: pathlib.Path, capsys, *arguments: str) -> tuple[int, str]:
    """Run the checker on `root` and return its exit status and its stdout."""
    status = checker.main(list(arguments), root)
    return status, capsys.readouterr().out


def kinds(output: str) -> list[str]:
    """Return the finding kind of each finding line of the checker's output."""
    return [line.split(": ")[1].split(" ")[0] for line in output.splitlines() if " [" in line]


def baseline(root: pathlib.Path, agent: str = "alpha") -> pathlib.Path:
    """Return the baseline file of `agent` under `root`."""
    return root / "tools" / "drift-baseline" / ("%s.txt" % agent)


# --- A clean document and the hard rules -------------------------------------------------------


def test_clean_document_passes(tmp_path, capsys):
    write_document(tmp_path, document())
    status, output = run(tmp_path, capsys)
    assert status == 0, output
    assert kinds(output) == []


def test_hard_rule_still_fails_and_is_never_baselined(tmp_path, capsys):
    long_line = "word " * 30
    write_document(tmp_path, document(intro=long_line.strip()))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert "prose line longer than 100 characters" in output
    status, output = run(tmp_path, capsys, "--update-baseline")
    assert status == 1
    assert "prose line longer than 100 characters" in output
    assert not (tmp_path / "tools" / "drift-baseline").exists()


def test_relocation_variables_subsection_is_required_after_scratch_directories(tmp_path, capsys):
    clean = document()
    without = clean.replace("#### Relocation variables\n\nNone known.\n\n", "", 1)
    write_document(tmp_path, without)
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert "`Per-user storage` lacks the fixed subsection(s): Relocation variables" in output
    scratch = "#### Scratch directories\n\nNone known.\n\n"
    relocation = "#### Relocation variables\n\nNone known.\n\n"
    swapped = clean.replace(scratch + relocation, relocation + scratch, 1)
    assert swapped != clean
    write_document(tmp_path, swapped)
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert "`Per-user storage` fixed subsections out of order" in output


VICTIM_HOST = """\
## Victim host

### Files written

None found.

### Persistence

None found.

### Services, named pipes and processes

None found.

### Network defaults

None found.

### What the operating system records

None found.

"""


def with_victim_host(section: str = VICTIM_HOST, before: str = "## Confidence") -> str:
    """Return the clean document with `section` inserted before the heading `before`."""
    clean = document()
    assert before in clean
    return clean.replace(before, section + before, 1)


def test_victim_host_section_before_confidence_passes(tmp_path, capsys):
    write_document(tmp_path, with_victim_host())
    status, output = run(tmp_path, capsys)
    assert status == 0, output


def test_victim_host_section_in_another_place_fails(tmp_path, capsys):
    write_document(tmp_path, with_victim_host(before="## Parsing"))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert "H2 headings must be, in order" in output


def test_victim_host_section_needs_its_five_subsections_in_order(tmp_path, capsys):
    persistence = "### Persistence\n\nNone found.\n\n"
    files = "### Files written\n\nNone found.\n\n"
    cases = {
        "missing": VICTIM_HOST.replace(persistence, "", 1),
        "renamed": VICTIM_HOST.replace("### Network defaults", "### Network", 1),
        "swapped": VICTIM_HOST.replace(files + persistence, persistence + files, 1),
    }
    for name, section in cases.items():
        assert section != VICTIM_HOST, name
        write_document(tmp_path, with_victim_host(section))
        status, output = run(tmp_path, capsys)
        assert status == 1, name
        assert "Victim host must hold, in order" in output, name


def test_document_without_victim_host_section_is_unchanged(tmp_path, capsys):
    write_document(tmp_path, document())
    status, output = run(tmp_path, capsys)
    assert status == 0, output
    assert "Victim host" not in output


# --- The rules ---------------------------------------------------------------------------------


def test_observed_label_missing(tmp_path, capsys):
    write_document(tmp_path, document(observed="- macOS, CLI 1.2.3, 2026-10-01."))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert kinds(output) == ["observed-label-missing"]
    assert "observed-label-missing [alpha]: macOS, CLI 1.2.3, 2026-10-01." in output


def test_observed_label_missing_exempts_no_real_install(tmp_path, capsys):
    forms = (
        "- No real install.",
        "- No real install: nothing was run.",
        "No real install.",
        "No real install: the parser rests on source\nat one commit.",
    )
    for text in forms:
        write_document(tmp_path, document(observed=text))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), text


def test_observed_bullets_reads_the_no_install_paragraph_form():
    lines: list[str] = ["### Observed", "", "Intro.", "", "No real install: on source"]
    lines += ["at one commit.", "", "More.", ""]
    span = checker.Span(("Source and evidence", "Observed"), 3, 1, len(lines))
    found = checker.observed_bullets(lines, span)
    assert found == [(5, "No real install: on source at one commit.")]


def test_observed_cell_duplicate(tmp_path, capsys):
    observed = GOOD_OBSERVED + "\n- **macOS CLI**: build 1.2.4, 2026-10-02."
    write_document(tmp_path, document(observed=observed))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert kinds(output) == ["observed-cell-duplicate"]
    assert "observed-cell-duplicate [alpha]: macOS CLI - the cell of line" in output


def test_observed_cells_with_distinct_labels_pass(tmp_path, capsys):
    observed = GOOD_OBSERVED + "\n- **Windows CLI**: build 1.2.4, 2026-10-02."
    write_document(tmp_path, document(observed=observed))
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def test_latest_version_missing(tmp_path, capsys):
    observed = "- **macOS CLI**: 2026-10-01 ([issue 5](https://example.com/issues/5.1)). " + (
        "Earlier builds observed: 1.2.2 (2026-09-01)."
    )
    write_document(tmp_path, document(observed=observed))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert kinds(output) == ["latest-version-missing"]
    assert "latest-version-missing [alpha]: macOS CLI" in output


def test_latest_version_present_passes(tmp_path, capsys):
    observed = GOOD_OBSERVED + " Earlier builds observed: 1.2.2 (2026-09-01)."
    write_document(tmp_path, document(observed=observed))
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def test_earlier_builds_malformed(tmp_path, capsys):
    cases = (
        GOOD_OBSERVED + " Earlier builds observed: 1.2.2 (September 2026).",
        GOOD_OBSERVED + " Earlier builds observed: 1.2.2 (2026-09-01). Then a listing.",
    )
    for observed in cases:
        write_document(tmp_path, document(observed=observed))
        status, output = run(tmp_path, capsys)
        assert status == 1, observed
        assert kinds(output) == ["earlier-builds-malformed"], observed
        assert "earlier-builds-malformed [alpha]: macOS CLI - " in output, observed


def test_earlier_builds_placed_forms():
    accepted = (
        "**macOS CLI**: 1.2.3. Earlier builds observed: 1.2.2 (2026-09-01).",
        "**macOS CLI**: 1.2.3. Earlier builds observed: 1.2.2 (2026-09-01), 1.2.1\n(2026-08-01).",
        "**macOS CLI**: 1.2.3, no earlier build.",
    )
    for bullet in accepted:
        assert checker.earlier_builds_placed(bullet), bullet
    rejected = (
        "**macOS CLI**: 1.2.3. Earlier builds observed: 1.2.2.",
        "**macOS CLI**: Earlier builds observed: 1.2.2 (2026-09-01). Then 1.2.3.",
        "**macOS CLI**: 1.2.3. Earlier builds observed: 1.2.2 (2026-09-01)",
    )
    for bullet in rejected:
        assert not checker.earlier_builds_placed(bullet), bullet


def test_version_without_change(tmp_path, capsys):
    write_document(tmp_path, document(schema="The `id` key is written since 2.1.309."))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert kinds(output) == ["version-without-change"]
    detail = "version-without-change [alpha]: The id key is written since 2.1.309. - "
    assert detail in output


def test_version_without_change_detail_is_each_sentence(tmp_path, capsys):
    schema = "The `id` key is written since 2.1.309. The `name` key is too, since 2.1.309."
    write_document(tmp_path, document(schema=schema))
    findings = checker.convention_findings(
        tmp_path / "research/alpha.md",
        (tmp_path / "research/alpha.md").read_text(encoding="utf-8"),
        checker.load_link_check(),
        tmp_path,
    )
    assert [finding.detail for finding in findings] == [
        "The id key is written since 2.1.309.",
        "The name key is too, since 2.1.309.",
    ]


def test_version_with_format_entry_link_or_range_passes(tmp_path, capsys):
    cases = (
        {"schema": "The `id` key is written since 2.1.309.", "formats": "- 2.1.309 adds `id`."},
        {"schema": "The `id` key is written since 2.1.309\n([notes](https://example.com))."},
        {"schema": "The `id` key changed between 2.1.296 and 2.1.309."},
    )
    for case in cases:
        write_document(tmp_path, document(**case))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), case


def test_version_phrase_in_format_versions_or_source_and_evidence_passes(tmp_path, capsys):
    write_document(
        tmp_path,
        document(observed=GOOD_OBSERVED + " Written since 1.2.0.", formats="Since 1.1.0 only."),
    )
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def test_duplicate_fact(tmp_path, capsys):
    fact = "The file `auth.json` holds the access token."
    write_document(tmp_path, document(storage=fact, credentials=fact))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert kinds(output) == ["duplicate-fact"]
    detail = "duplicate-fact [alpha]: The file auth.json holds the access token. - `auth.json`"
    assert detail in output


def test_duplicate_fact_absent_for_other_span_section_part_or_short_key(tmp_path, capsys):
    fact = "The file `auth.json` holds the access token."
    cases = (
        {"storage": fact, "credentials": "The file `token.json` holds the access token."},
        {"storage": fact, "schema": fact},
        {"storage": fact + " " + fact},
        {"storage": "Holds `a`.", "credentials": "Holds `a`."},
    )
    for case in cases:
        write_document(tmp_path, document(**case))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), case


def test_bare_doc_reference(tmp_path, capsys):
    write_document(tmp_path, document(storage="The vendor documentation names `.alpha`."))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert kinds(output) == ["bare-doc-reference"]
    assert (
        'bare-doc-reference [alpha]: The vendor documentation names .alpha. - names "documentation"'
        in (output)
    )


def test_doc_reference_with_reference_link_or_bare_url_fails(tmp_path, capsys):
    for storage in (
        "The [vendor documentation][docs] names `.alpha`.\n\n[docs]: https://example.com/docs",
        "The vendor documentation at https://example.com/docs names `.alpha`.",
    ):
        write_document(tmp_path, document(storage=storage))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (1, ["bare-doc-reference"]), storage


def test_linked_doc_reference_passes(tmp_path, capsys):
    storage = "The [vendor documentation](https://example.com/docs#paths) names `.alpha`."
    write_document(tmp_path, document(storage=storage))
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def details(root: pathlib.Path, kind: str) -> list[str]:
    """Return the details of the findings of `kind` for `root/research/alpha.md`, in order."""
    path = root / "research" / "alpha.md"
    findings = checker.convention_findings(
        path, path.read_text(encoding="utf-8"), checker.load_link_check(), root
    )
    return [finding.detail for finding in findings if finding.kind == kind]


def test_earlier_program_words_in_prose(tmp_path, capsys):
    words = {
        "The analyzer reads `a.json`.": "the analyzer",
        "The Python analyzer reads it.": "the python analyzer",
        "the analyser reads it.": "the analyser",
        "The collector flags `auth.json`.": "the collector",
        "the collector's size limit.": "the collector",
        "The collectors read only `workspace`.": "the collectors",
        "Both collectors take it.": "both collectors",
        "The sh collector takes it.": "the sh collector",
        "The PowerShell collector takes it.": "the powershell collector",
        "Taken since collector 1.18.0.": "collector 1.18.0",
        "Read since analyzer 0.20.1.": "analyzer 0.20.1",
        "Read by the\nanalyzer.": "the analyzer",
    }
    for storage, detail in words.items():
        write_document(tmp_path, document(storage=storage))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (1, ["earlier-program-name"]), storage
        assert details(tmp_path, "earlier-program-name") == [detail], storage


def test_earlier_program_words_in_short_and_prefixed_versions(tmp_path, capsys):
    versions = {
        "Read since analyzer 0.17.": "analyzer 0.17",
        "Taken since collector v1.18.0.": "collector v1.18.0",
    }
    for storage, detail in versions.items():
        write_document(tmp_path, document(storage=storage))
        assert details(tmp_path, "earlier-program-name") == [detail], storage


def test_earlier_program_words_are_reported_wherever_they_stand(tmp_path, capsys):
    """A document meaning another kind of collector names that kind; the bare word is reported."""
    reported = (
        "Spans go to the collector at localhost:4317.",
        "Logs go to the collector the user configures.",
    )
    for storage in reported:
        write_document(tmp_path, document(storage=storage))
        assert details(tmp_path, "earlier-program-name") == ["the collector"], storage
    write_document(
        tmp_path, document(storage="Spans go to the OpenTelemetry collector at localhost:4317.")
    )
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def test_earlier_program_words_skip_link_titles_and_urls(tmp_path, capsys):
    """Unmasked, the title reads "the analyzer" and the URL's last segment starts one."""
    clean = (
        "See [x](https://e.com 'the analyzer') for `.alpha`.",
        "See https://e.com/the analyzer output for `.alpha`.",
    )
    for storage in clean:
        write_document(tmp_path, document(storage=storage))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), storage


def test_earlier_program_words_report_the_line_they_start_on(tmp_path, capsys):
    write_document(tmp_path, document(storage="Read by the\nanalyzer."))
    _, output = run(tmp_path, capsys)
    number = document(storage="Read by the\nanalyzer.").split("\n").index("Read by the") + 1
    assert "research/alpha.md:%d: earlier-program-name [alpha]: the analyzer - " % number in output


def test_earlier_program_words_leave_other_collectors_and_code_alone(tmp_path, capsys):
    clean = (
        "A garbage collector runs every minute.",
        "Logs go to the telemetry collector and an OpenTelemetry collector.",
        "Logs go to a collector the user configures.",
        "Its `security_analyzer` key names an analyzer.",
        "The file `the analyzer.txt` holds `collector 1.2`.",
        'The agent logs "the collector stopped" on exit.',
        "The [vendor page](https://example.com/the-collector-1.2) names `.alpha`.",
        "Collection reads the analysis output.",
    )
    for storage in clean:
        write_document(tmp_path, document(storage=storage))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), storage


def test_the_collector_document_stays_a_split_phrase_failure_alone(tmp_path, capsys):
    write_document(tmp_path, document(storage="See the collector document."))
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert '"the collector document" assumes two documents' in output
    assert kinds(output) == []


def test_earlier_program_identifiers_in_code_spans(tmp_path, capsys):
    spans = {
        "Lines go through `iter_jsonl`.": "iter_jsonl",
        "Bad lines go through `error_rows(path)`.": "error_rows",
        "Opened through `sqlite_util.py`.": "sqlite_util.py",
        "Opened through `sqlite_util`.": "sqlite_util",
        "Selected by `wants()`.": "wants()",
        "The parser's `secondary()` gives it.": "secondary()",
        "`secondary_tolerance()` is 600 seconds.": "secondary_tolerance",
        'Selected by `artifact.rel == ".alpha/a.db"`.': "artifact.rel",
        'Its `SCHEMA["Step"]` names the field.': "SCHEMA",
        "Read by `Find-Projects`.": "Find-Projects",
        "See `parsers/base.py`.": "parsers/base.py",
        "Like `CodexParser`.": "CodexParser",
        "Built by `build_antigravity_app`.": "build_antigravity_app",
        "Decoded with `zstandard.ZstdDecompressor()`.": "zstandard",
    }
    for schema, detail in spans.items():
        write_document(tmp_path, document(schema=schema))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (1, ["earlier-program-name"]), schema
        assert details(tmp_path, "earlier-program-name") == [detail], schema


def test_earlier_program_identifiers_need_a_whole_word_in_a_code_span(tmp_path, capsys):
    clean = (
        "Lines go through iter_jsonl in prose.",
        "The `error_rows_total` key counts them.",
        "The `CURRENT_SCHEMA_VERSION` constant and `schema_version` key.",
        "The agent's `wants` key and `has_secondary_index` flag.",
        "Its `my_error_rows` and `x.iter_jsonl` fields.",
        "The `file_mtime` and `session_dir` keys.",
        "The `sqlite_utils` package.",
    )
    for schema in clean:
        write_document(tmp_path, document(schema=schema))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), schema


def test_earlier_schema_table_is_the_name_alone_or_its_subscript(tmp_path, capsys):
    for schema in ("The parser's `SCHEMA` lists them.", 'Its `SCHEMA["Step"]` names it.'):
        write_document(tmp_path, document(schema=schema))
        assert details(tmp_path, "earlier-program-name") == ["SCHEMA"], schema
    for schema in ("The repository's `SCHEMA.md` lists them.", "The shell's `$SCHEMA` names it."):
        write_document(tmp_path, document(schema=schema))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), schema


def test_earlier_schema_table_reports_the_line_it_is_on(tmp_path, capsys):
    text = document(schema="First line.\nThe parser's `SCHEMA` lists them.")
    write_document(tmp_path, text)
    _, output = run(tmp_path, capsys)
    number = text.split("\n").index("The parser's `SCHEMA` lists them.") + 1
    assert "research/alpha.md:%d: earlier-program-name [alpha]: SCHEMA - " % number in output


def test_earlier_program_identifier_detail_is_each_name(tmp_path, capsys):
    write_document(tmp_path, document(schema="Both `iter_jsonl` and `error_rows` (`iter_jsonl`)."))
    assert details(tmp_path, "earlier-program-name") == ["iter_jsonl", "error_rows", "iter_jsonl"]


def test_since_collector_version_is_an_earlier_program_name_not_a_version_phrase(tmp_path, capsys):
    write_document(tmp_path, document(schema="Collected since collector 1.5.0."))
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (1, ["earlier-program-name"])


NOT_OBSERVED = "Source-derived; not observed on any real install."


def test_not_observed_marker_in_a_document_with_no_install(tmp_path, capsys):
    for observed in ("No real install.", "- No real install: source at one commit."):
        write_document(tmp_path, document(observed=observed, schema="Rows. " + NOT_OBSERVED))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (1, ["not-observed-without-install"]), observed
        assert details(tmp_path, "not-observed-without-install") == [NOT_OBSERVED], observed


def test_not_observed_marker_wrapped_across_lines_is_found(tmp_path, capsys):
    schema = "Rows are source-derived; not observed on\nany real install."
    write_document(tmp_path, document(observed="No real install.", schema=schema))
    assert details(tmp_path, "not-observed-without-install") == [
        "Rows are source-derived; not observed on any real install."
    ]


def test_not_observed_marker_beside_note_bullets_with_no_cell_label(tmp_path, capsys):
    observed = "- No real install: source at one commit.\n- The scheduler layout is a note."
    write_document(tmp_path, document(observed=observed, schema="Rows. " + NOT_OBSERVED))
    assert details(tmp_path, "not-observed-without-install") == [NOT_OBSERVED]


def test_not_observed_marker_reads_every_observed_entry(tmp_path, capsys):
    """The no-install entry and a cell label count wherever they stand among the entries."""
    reported = (
        "- The scheduler layout is a note.\n- No real install: source at one commit.",
        "- No real install: source.\n- **macOS CLI** 1.2.3, 2026-10-01: no colon.",
        "- No real install: source.\n- **macOS, CLI**: 1.2.3, 2026-10-01.",
    )
    for observed in reported:
        write_document(tmp_path, document(observed=observed, schema="Rows. " + NOT_OBSERVED))
        assert details(tmp_path, "not-observed-without-install") == [NOT_OBSERVED], observed
    observed = "- No real install: Windows.\n" + GOOD_OBSERVED
    write_document(tmp_path, document(observed=observed, schema="Rows. " + NOT_OBSERVED))
    assert details(tmp_path, "not-observed-without-install") == []


def test_not_observed_marker_needs_the_no_install_words_at_an_entry_start(tmp_path, capsys):
    observed = "- The rounds were never run, so No real install: stands in the plan."
    write_document(tmp_path, document(observed=observed, schema="Rows. " + NOT_OBSERVED))
    assert details(tmp_path, "not-observed-without-install") == []


def test_not_observed_marker_matches_any_case_and_keeps_code_spans(tmp_path, capsys):
    schema = "Rows of `a.json`: Not Observed on any real install."
    write_document(tmp_path, document(observed="No real install.", schema=schema))
    assert details(tmp_path, "not-observed-without-install") == [
        "Rows of a.json: Not Observed on any real install."
    ]


def test_not_observed_marker_passes_in_an_observed_section_with_no_entries(tmp_path, capsys):
    write_document(tmp_path, document(observed="The rounds are pending.", schema=NOT_OBSERVED))
    assert details(tmp_path, "not-observed-without-install") == []


def test_not_observed_marker_passes_beside_an_observed_cell(tmp_path, capsys):
    cases = (
        {"observed": GOOD_OBSERVED, "schema": NOT_OBSERVED},
        {"observed": GOOD_OBSERVED + "\n- No real install: Windows.", "schema": NOT_OBSERVED},
        {"observed": "No real install.", "schema": "Rows rest on source."},
        {"observed": "No real install.", "storage": NOT_OBSERVED},
    )
    for case in cases:
        write_document(tmp_path, document(**case))
        status, output = run(tmp_path, capsys)
        assert (status, kinds(output)) == (0, []), case


# --- Setting names in a Victim host section ----------------------------------------------------


def victim_files(body: str) -> str:
    """Return the clean document whose Victim host `Files written` text is `body`."""
    host = VICTIM_HOST.replace("### Files written\n\nNone found.", "### Files written\n\n" + body)
    assert host != VICTIM_HOST
    return with_victim_host(host)


def setting_details(root: pathlib.Path) -> list[str]:
    """Return the details of the `victim-setting-name` findings of `alpha`, in order."""
    return details(root, "victim-setting-name")


def reported(root: pathlib.Path, capsys, body: str) -> list[str]:
    """Return the setting-name details of a document whose `Files written` text is `body`.

    The run's exit status is checked to agree: 1 when anything is reported, else 0.
    """
    write_document(root, victim_files(body))
    status, output = run(root, capsys)
    found = setting_details(root)
    assert set(kinds(output)) <= {"victim-setting-name"}, output
    assert status == (1 if found else 0), (body, output)
    return found


def assert_guarded(root: pathlib.Path, capsys, guarded: str, control: str) -> None:
    """Assert that `guarded` passes while `control`, the same text without the guard, is reported.

    The control is what makes a pass case prove its guard: without it, a case could pass because
    nothing in it was ever a candidate.
    """
    assert reported(root, capsys, control), ("control not reported", control)
    assert reported(root, capsys, guarded) == [], guarded


def test_victim_host_reports_setting_names(tmp_path, capsys):
    cases = {
        "The unit sets `FOO_BAR` for the service.": ["FOO_BAR"],
        "The unit sets FOO_BAR for it.": ["FOO_BAR"],
        "It writes `STRIX_DISABLE_PROXY=1` to a file.": ["STRIX_DISABLE_PROXY"],
        "It runs `ssh <SSH_USER>@<SSH_HOST>` by hand.": ["SSH_USER", "SSH_HOST"],
        "It reads S3_BUCKET and S3_BUCKET_V2 here.": ["S3_BUCKET", "S3_BUCKET_V2"],
        "The JVM reads _JAVA_OPTIONS and `__FOO_BAR` here.": ["_JAVA_OPTIONS", "__FOO_BAR"],
        "It reads FOO_BAR.": ["FOO_BAR"],
        "It reads FOO_BAR, then stops.": ["FOO_BAR"],
        "It reads (FOO_BAR).": ["FOO_BAR"],
        "It reads $FOO_BAR and %BAZ_QUX% here.": ["FOO_BAR", "BAZ_QUX"],
    }
    for body, wanted in cases.items():
        assert reported(tmp_path, capsys, body) == wanted, body


def test_victim_host_reports_code_spans_that_start_with_a_flag(tmp_path, capsys):
    flags = ("--dry-run", "-sV -T4 -Pn", "--output=/tmp/x", "-p 80,443", "-Wl,-z", "-T4")
    for flag in flags:
        assert reported(tmp_path, capsys, "The scan adds `%s` to it." % flag) == [flag], flag
    for flag in ("-rwx", "-rwxr-xr-xr"):
        assert reported(tmp_path, capsys, "It adds `%s` to it." % flag) == [flag], flag


def test_victim_host_name_guards_each_hold_alone(tmp_path, capsys):
    """Each guard of `ENV_NAME` passes its case, and the same text without it is reported."""
    cases = {
        "after a letter": ("It reads xFOO_BAR here.", "It reads x FOO_BAR here."),
        "after a digit": ("It reads 2FOO_BAR here.", "It reads 2 FOO_BAR here."),
        "after an underscore": ("It reads x_FOO_BAR here.", "It reads x FOO_BAR here."),
        "after a slash": ("It writes `/opt/FOO_BAR`.", "It writes `opt FOO_BAR`."),
        "after a backslash": ("It reads `C:\\FOO_BAR` here.", "It reads `C: FOO_BAR` here."),
        "after a period": ("It reads x.FOO_BAR here.", "It reads x. FOO_BAR here."),
        "after a hyphen": ("It reads x-FOO_BAR here.", "It reads x FOO_BAR here."),
        "before a letter": ("It reads FOO_BARx here.", "It reads FOO_BAR x here."),
        "before an underscore": ("It reads FOO_BAR_ here.", "It reads FOO_BAR here."),
        "before a slash": ("It reads FOO_BAR/x here.", "It reads FOO_BAR x here."),
        "before a backslash": ("It reads `FOO_BAR\\x` here.", "It reads `FOO_BAR x` here."),
        "before a hyphen": ("It reads FOO_BAR-x here.", "It reads FOO_BAR x here."),
        "before a period and a word": ("It reads FOO_BAR.md here.", "It reads FOO_BAR. md here."),
        "a registry root": ("It writes HKEY_CURRENT_USER keys.", "It writes HKEX_CURRENT_USER."),
        "a digit first": ("It reads 2FA_CODE here.", "It reads FA_CODE here."),
        "two underscores together": ("It reads FOO__BAR here.", "It reads FOO_BAR here."),
        "no underscore": ("It reads PATH and HOME here.", "It reads PATH_HOME here."),
        "lower case": ("It reads Foo_Bar here.", "It reads FOO_BAR here."),
    }
    for guarded, control in cases.values():
        assert_guarded(tmp_path, capsys, guarded, control)


def test_victim_host_name_in_a_link_target_or_url_passes(tmp_path, capsys):
    cases = {
        "link target": ("See [doc](FOO_BAR) here.", "See [doc] FOO_BAR here."),
        "fragment": ("See [a](x.md#FOO_BAR) for it.", "See [a] x.md#FOO_BAR for it."),
        "target across lines": (
            'See [a](https://example.com/x\n  "FOO_BAR") here.',
            'See [a] https://example.com/x\n  "FOO_BAR" here.',
        ),
        "url": (
            "See https://example.com/path?FOO_BAR=1 for it.",
            "See example.com/path?FOO_BAR=1 for it.",
        ),
    }
    for guarded, control in cases.values():
        assert_guarded(tmp_path, capsys, guarded, control)


def test_victim_host_line_numbers_survive_a_link_target_across_lines(tmp_path, capsys):
    body = 'See [a](x.md\n  "title") and FOO_BAR.\nThen FOO_BAR again with `--dry-run`.'
    write_document(tmp_path, victim_files(body))
    _, output = run(tmp_path, capsys)
    text = (tmp_path / "research" / "alpha.md").read_text(encoding="utf-8").split("\n")
    lines = [line for line in output.splitlines() if "victim-setting-name" in line]
    assert len(lines) == 2, output
    for line in lines:
        number = int(line.split(":")[1])
        wanted = "and FOO_BAR." if "FOO_BAR" in line else "--dry-run"
        assert wanted in text[number - 1], (line, text[number - 1])


def test_victim_host_flag_guards_each_hold_alone(tmp_path, capsys):
    """Each case passes, and the same span with its first word made a flag is reported."""
    cases = {
        "program first": ("Stopped with `xalgorix --stop`.", "Stopped with `--stop`."),
        "a number": ("It returns `-1` then.", "It returns `-x` then."),
        "a file name": ("It writes `--config.json` then.", "It writes `--config` then."),
        "two hyphens and a digit": ("It prints `--1` then.", "It prints `--x` then."),
        "three hyphens": ("It prints `---x` then.", "It prints `--x` then."),
    }
    for guarded, control in cases.values():
        assert_guarded(tmp_path, capsys, guarded, control)


def test_victim_host_file_mode_is_not_a_flag(tmp_path, capsys):
    modes = ("-rw-------", "-rwxr-xr-x root", "-rwsr-xr-x", "-rwxrwxrwt", "-rwSr-Sr-T")
    for mode in modes:
        assert checker.FLAG_SPAN.fullmatch(mode), mode
        control = mode.replace("-rw", "-rq", 1)
        assert_guarded(tmp_path, capsys, "Mode `%s` on the file." % mode, "Mode `%s`." % control)


def test_victim_host_fenced_text_passes(tmp_path, capsys):
    fenced = "Starts with:\n\n```text\n--no-sandbox\nSTRIX_DISABLE_PROXY=1\n```"
    control = "Starts with:\n\n`--no-sandbox`\nSTRIX_DISABLE_PROXY=1"
    assert_guarded(tmp_path, capsys, fenced, control)


def test_victim_host_allows_text_that_is_not_a_setting_name(tmp_path, capsys):
    cases = {
        "file and header names": "Adds to `authorized_keys`, sends POST with `User-Agent`.",
        "payload": "The shell reads `$_GET['cmd']` from the request.",
    }
    for name, body in cases.items():
        assert reported(tmp_path, capsys, body) == [], name


def test_victim_host_setting_is_reported_on_its_line(tmp_path, capsys):
    body = "First line.\nSecond line with `--dry-run` and FOO_BAR.\nThird: FOO_BAR, `--dry-run`."
    write_document(tmp_path, victim_files(body))
    _, output = run(tmp_path, capsys)
    lines = [line for line in output.splitlines() if "victim-setting-name" in line]
    assert len(lines) == 2, output
    text = (tmp_path / "research" / "alpha.md").read_text(encoding="utf-8").split("\n")
    for line in lines:
        assert line.startswith("research/alpha.md:")
        assert "Second line" in text[int(line.split(":")[1]) - 1], line


def test_victim_host_setting_is_reported_once_for_each_name(tmp_path, capsys):
    write_document(
        tmp_path, victim_files("Sets `FOO_BAR`.\n\nSets FOO_BAR again, and `--dry-run`.")
    )
    status, output = run(tmp_path, capsys, "--update-baseline")
    assert status == 0, output
    lines = baseline(tmp_path).read_text(encoding="utf-8").splitlines()
    assert lines == [
        "check_research_structure|victim-setting-name|--dry-run",
        "check_research_structure|victim-setting-name|FOO_BAR",
    ]


def test_victim_host_flags_span_broken_across_lines_is_one_line_of_text(tmp_path, capsys):
    assert reported(tmp_path, capsys, "It adds `--dry-run\n  -sV   -T4` to it.") == [
        "--dry-run -sV -T4"
    ]


def test_setting_names_outside_the_victim_host_section_pass(tmp_path, capsys):
    clean = document(storage="The home holds `.alpha`, read through `FOO_BAR` and `--dry-run`.")
    write_document(tmp_path, clean)
    assert run(tmp_path, capsys)[0] == 0
    storage = "The home holds `.alpha`, read through `FOO_BAR`."
    write_document(tmp_path, with_victim_host().replace("The home holds `.alpha`.", storage))
    assert "FOO_BAR" in (tmp_path / "research" / "alpha.md").read_text(encoding="utf-8")
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def test_victim_host_name_on_the_section_last_line_is_reported(tmp_path, capsys):
    head, _ = VICTIM_HOST.rsplit("None found.\n\n", 1)
    write_document(tmp_path, with_victim_host(head + "It reads `FOO_BAR`.\n"))
    assert "`FOO_BAR`.\n## Confidence" in (tmp_path / "research" / "alpha.md").read_text("utf-8")
    status, output = run(tmp_path, capsys)
    assert (status, setting_details(tmp_path)) == (1, ["FOO_BAR"]), output


def test_names_and_flags_in_the_section_after_victim_host_pass(tmp_path, capsys):
    after = "## Confidence\n\nIt reads `FOO_BAR` and `--dry-run`.\n"
    text = with_victim_host().replace("## Confidence\n", after, 1)
    write_document(tmp_path, text)
    assert "`FOO_BAR` and `--dry-run`" in (tmp_path / "research" / "alpha.md").read_text("utf-8")
    status, output = run(tmp_path, capsys)
    assert (status, kinds(output)) == (0, []), output


def test_a_baselined_victim_setting_passes(tmp_path, capsys):
    write_document(tmp_path, victim_files("It sets `FOO_BAR`."))
    assert run(tmp_path, capsys)[0] == 1
    assert run(tmp_path, capsys, "--update-baseline")[0] == 0
    assert run(tmp_path, capsys)[0] == 0


# --- The baseline ------------------------------------------------------------------------------


def test_baselined_finding_passes_and_stale_line_fails(tmp_path, capsys):
    write_document(tmp_path, document(observed="- macOS, CLI 1.2.3."))
    assert run(tmp_path, capsys, "--update-baseline")[0] == 0
    key = "check_research_structure|observed-label-missing|macOS, CLI 1.2.3."
    assert baseline(tmp_path).read_text(encoding="utf-8") == key + "\n"
    assert run(tmp_path, capsys)[0] == 0
    write_document(tmp_path, document())
    status, output = run(tmp_path, capsys)
    assert status == 1
    assert 'stale: remove "%s" from tools/drift-baseline/alpha.txt' % key in output


def test_update_baseline_removes_stale_line_and_keeps_other_checkers(tmp_path, capsys):
    write_document(tmp_path, document())
    path = baseline(tmp_path)
    path.parent.mkdir(parents=True)
    stale = "check_research_structure|observed-label-missing|macOS, CLI 1.2.3."
    other = "check_tables_research|line-unnamed|.alpha"
    path.write_text("%s\n%s\n" % (stale, other), encoding="utf-8")
    assert run(tmp_path, capsys)[0] == 1
    assert run(tmp_path, capsys, "--update-baseline")[0] == 0
    assert path.read_text(encoding="utf-8") == other + "\n"
    assert run(tmp_path, capsys)[0] == 0


def test_file_argument_leaves_other_documents_baseline_lines_alone(tmp_path, capsys):
    write_document(tmp_path, document())
    beta = write_document(tmp_path, document().replace("# alpha", "# beta"), "beta.md")
    path = baseline(tmp_path)
    path.parent.mkdir(parents=True)
    path.write_text("check_research_structure|observed-label-missing|macOS x\n", encoding="utf-8")
    assert run(tmp_path, capsys, str(beta))[0] == 0
    assert run(tmp_path, capsys)[0] == 1


# --- --before ----------------------------------------------------------------------------------


def test_before_reports_a_lost_observed_label(tmp_path, capsys):
    earlier = document(observed=GOOD_OBSERVED + "\n- **Windows CLI**: build 1.2.3.")
    write_document(tmp_path / "old", earlier)
    write_document(tmp_path, document())
    status, output = run(tmp_path, capsys, "--before", str(tmp_path / "old" / "research"))
    assert status == 1
    assert "research/alpha.md: lost observed label: Windows CLI" in output
    assert "lost observed label: macOS CLI" not in output


def test_before_reports_a_lost_key_table_row(tmp_path, capsys):
    header = "| Key | Type | Values | Since |\n| --- | --- | --- | --- |\n"
    earlier = header + "| `id` | string | | 1.0 |\n| `name` | string | | 1.0 |"
    old = tmp_path / "old" / "collectors" / "alpha.md"
    old.parent.mkdir(parents=True)
    old.write_text(document(schema=earlier), encoding="utf-8")
    write_document(tmp_path, document(schema=header + "| `name` | string | | 1.0 |"))
    status, output = run(tmp_path, capsys, "--before", str(tmp_path / "old"))
    assert status == 1
    assert "research/alpha.md: lost key row: `id`" in output
    assert "lost key row: `name`" not in output


# --- The heuristics ----------------------------------------------------------------------------


def test_observed_label_forms():
    accepted = {
        "**macOS CLI**: x": "macOS CLI",
        "**Windows desktop app**: x": "Windows desktop app",
        "**Linux lab container:** x": "Linux lab container",
        "**FreeBSD CLI**:": "FreeBSD CLI",
    }
    for text, label in accepted.items():
        assert checker.observed_label(text) == label, text
    rejected = (
        "**Windows, CLI** (issue 83): x",
        "**macOS CLI** x",
        "**macOS CLI:**: x",
        "**Windows desktop app**. x",
        "**macOS VS Code extension.** x",
        "**Ubuntu CLI**: x",
        "**macOS**: x",
        "macOS CLI: x",
        "- **macOS CLI**: x",
    )
    for text in rejected:
        assert checker.observed_label(text) is None, text


def test_earlier_builds_forms():
    one = "x. Earlier builds observed: 2.1.296 (2026-10-13)."
    assert checker.earlier_builds(one) == [("2.1.296", "2026-10-13")]
    two = "Earlier builds observed: CLI 2.1.296 (2026-10-13), 2.1.295\n(2026-10-11)."
    assert checker.earlier_builds(two) == [("CLI 2.1.296", "2026-10-13"), ("2.1.295", "2026-10-11")]
    rejected = (
        "Earlier builds observed: 2.1.296.",
        "Earlier builds observed: 2.1.296 (October 2026).",
        "Earlier builds observed: 2.1.296 (2026-10-13)",
        "Earlier builds: 2.1.296 (2026-10-13).",
    )
    for text in rejected:
        assert checker.earlier_builds(text) is None, text


def test_version_tokens_forms():
    assert checker.version_tokens("CLI 2.1.310, kernel 7.0") == ["2.1.310", "7.0"]
    assert checker.version_tokens("macOS 26 build 25G83 on 2026-10-23") == []
    assert checker.version_tokens("[issue](https://x.com/v1.2/5) and https://y.org/3.4") == []
    assert checker.version_tokens("x. Earlier builds observed: 1.2.2 (2026-09-01).") == []


def test_version_phrases_forms():
    accepted = {
        "written since 2.1.309.": ("since 2.1.309", "2.1.309"),
        "Added in CLI 1.3 and": ("Added in CLI 1.3", "1.3"),
        "since `v0.30.7` the": ("since v0.30.7", "0.30.7"),
        "introduced in version 4.0.1": ("introduced in version 4.0.1", "4.0.1"),
        "New in build 26.1013.40934.": ("New in build 26.1013.40934", "26.1013.40934"),
    }
    for line, phrase in accepted.items():
        assert checker.version_phrases(line) == [phrase], line
    rejected = (
        "since collector 1.5.0",
        "Since analyzer 0.17.0",
        "changed between 2.1.296 and 2.1.309",
        "since the 2.1 line",
        "since 2026-10-13",
        "added in the last two builds 2.1",
        "are unchanged since `v0.30.7`",
        "Unchanged since 4.3.5",
    )
    for line in rejected:
        assert checker.version_phrases(line) == [], line


def test_link_near_forms():
    lines = ["since 2.1", "see [notes](https://x.com)", "plain", "plain", "[a](#b)"]
    assert checker.link_near(lines, 0)
    assert checker.link_near(lines, 1)
    assert not checker.link_near(lines, 2)
    assert checker.link_near(lines, 3)
    for text in ("[notes](https://x.com/a)", "[Format versions](#format-versions)"):
        assert checker.has_link(text), text
    for text in ("[a] b", "`https` scheme", "(a)[b]"):
        assert not checker.has_link(text), text


def test_reference_link_and_bare_url_are_not_links():
    for text in ("[a][ref]", "[a][]", "https://x.com/a", "<https://x.com/a>"):
        assert not checker.has_link(text), text
        assert not checker.link_near([text, "plain"], 0), text


def test_names_version_forms():
    assert checker.names_version("- 2.1.309 adds a key", "2.1.309")
    assert checker.names_version("- v0.30.7: new", "0.30.7")
    assert not checker.names_version("- 2.1.3090 adds", "2.1.309")
    assert not checker.names_version("- 12.1.309 adds", "2.1.309")
    assert not checker.names_version("- 2.1.309.1 adds", "2.1.309")


def test_sentence_key_forms():
    sentence = "- The file `a.json` holds [the key](#key) , `b`."
    assert checker.sentence_key(sentence) == "The file holds the key,."
    assert checker.sentence_key("1. Holds   `x`\n  too.") == "Holds too."
    assert checker.sentence_key(sentence, keep_code=True) == "The file a.json holds the key, b."
    assert checker.sentence_key("Rewrites `.a/b`.", keep_code=True) == "Rewrites .a/b."


def test_sentences_forms():
    paragraph = "Reads `a.b. C` here. Then [x](y.md#a. B) too! `z` ends. e.g. lower stays."
    assert checker.sentences(paragraph) == [
        "Reads `a.b. C` here.",
        "Then [x](y.md#a. B) too!",
        "`z` ends. e.g. lower stays.",
    ]


def test_documentation_reference_forms():
    accepted = {
        "The vendor documentation says": "documentation",
        "per the Docs page": "Docs page",
        "the Changelogs list": "Changelogs",
        "its release notes for": "release notes",
        "the README names": "README",
        "the kiro.dev documentation says so": "documentation",
        "the paths come from the documentation, not from source": "documentation",
        "Some official documentation was consulted.": "documentation",
    }
    for sentence, phrase in accepted.items():
        assert checker.documentation_reference(sentence) == phrase, sentence
    rejected = (
        "the file `README.md` holds",
        "a readme file",
        "documented in",
        "docs/ folder",
        "No vendor documentation names it.",
        "it is not in the changelog",
        "a build without release notes",
        "a key (binary changelog; observed)",
        '"marketplace cache ... staging directories" (str changelog).',
        "the strings changelog of the build names it",
        "The embedded changelog's newest heading is `1.2`.",
        "the bundled README lists it",
        "the collector documentation names it as a manual step",
        "the analyzer documentation and the project documentation",
        "No official OpenAI desktop app and CLI documentation was found.",
        "`.claude/cache` (the changelog and the model catalog), `.claude/x`",
        "Levels are L1 (source) and L2 (kiro.dev documentation).",
    )
    for sentence in rejected:
        assert checker.documentation_reference(sentence) is None, sentence


def test_key_table_rows_forms():
    lines = [
        "| Key | Type | Values | Builds |",
        "| --- | --- | --- | --- |",
        "| `id` |  string | | 1.0 |",
        "|  `a  b` | number | | |",
        "",
        "| Key | Type | Meaning |",
        "| --- | --- | --- |",
        "| `other` | string | x |",
        "| Key | Type | Values | Since |",
        "|---|---|---|---|",
        "| `since` | bool | | 2.0 |",
        "text",
        "| `after` | x | | |",
    ]
    assert checker.key_table_rows(lines) == ["`id`", "`a b`", "`since`"]


def test_the_rules_files_beside_the_documents_are_not_research_documents(tmp_path):
    for name in (
        "AGENTS.md",
        "CLAUDE.md",
        "README.md",
        "frameworks.md",
        "c2-frameworks.md",
        "offensive-frameworks.md",
        "os-traces.md",
        "scanners.md",
        "zed.md",
    ):
        (tmp_path / name).write_text("# %s\n" % name, encoding="utf-8")
    assert [path.name for path in checker.research_files(tmp_path)] == ["zed.md"]


def test_the_c2_pages_in_the_subfolder_are_not_research_documents(tmp_path):
    (tmp_path / "c2-frameworks").mkdir()
    (tmp_path / "c2-frameworks" / "sliver.md").write_text("# sliver\n", encoding="utf-8")
    (tmp_path / "zed.md").write_text("# zed\n", encoding="utf-8")
    assert [path.name for path in checker.research_files(tmp_path)] == ["zed.md"]
    assert not checker.is_agent_document(tmp_path / "c2-frameworks" / "sliver.md", tmp_path)
    assert not checker.is_agent_document(tmp_path / "c2-frameworks.md", tmp_path)
    assert not checker.is_agent_document(tmp_path / "offensive-frameworks.md", tmp_path)


def test_the_sweep_pages_in_the_subfolders_are_not_research_documents(tmp_path):
    for folder in ("frameworks", "offensive-frameworks"):
        (tmp_path / folder).mkdir()
        (tmp_path / folder / "page.md").write_text("# page\n", encoding="utf-8")
    (tmp_path / "zed.md").write_text("# zed\n", encoding="utf-8")
    assert [path.name for path in checker.research_files(tmp_path)] == ["zed.md"]
    for folder in ("frameworks", "offensive-frameworks"):
        assert not checker.is_agent_document(tmp_path / folder / "page.md", tmp_path)
