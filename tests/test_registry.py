import textwrap
from pathlib import Path

import pytest

from isitpq import verdict
from isitpq.build import build
from isitpq.loader import ValidationError, load_all, load_entry
from isitpq.migrations import MigrationError, migrate

MINIMAL = """\
schema_version: 1
name: Example
kind: library
homepage: https://example.org/
last_verified: "2026-01-01"
components:
  - id: tls
    name: TLS
    aspects:
{aspects}
"""


def write_entry(tmp_path: Path, aspects: str, name: str = "example.yaml") -> Path:
    path = tmp_path / name
    path.write_text(MINIMAL.format(aspects=textwrap.indent(textwrap.dedent(aspects), " " * 6)))
    return path


def test_repository_data_is_valid_and_builds(tmp_path):
    entries = load_all()
    assert {"googlechrome", "openssl", "openssh", "curl", "rustls", "golang", "github.com"} <= set(
        entries
    )
    build(entries, tmp_path / "site")
    assert (tmp_path / "site" / "github.com" / "index.html").exists()
    assert (tmp_path / "site" / "chrome" / "index.html").exists()  # alias redirect


def test_minimal_entry_loads(tmp_path):
    entry = load_entry(write_entry(tmp_path, "- type: key-exchange\n  status: none\n"))
    assert entry.slug == "example"
    assert verdict.overall(entry.data) is verdict.NO


@pytest.mark.parametrize(
    ("aspects", "message"),
    [
        # supported needs sources and default
        ("- type: key-exchange\n  status: supported\n", "'default' is a required property"),
        # unquoted version parses as a float
        (
            "- type: key-exchange\n  status: none\n  since: 3.5\n",
            "is not of type 'string'",
        ),
        # unknown aspect type
        ("- type: quantum-vibes\n  status: none\n", "is not one of"),
        # YAML boolean instead of status
        ("- type: key-exchange\n  status: yes\n", "is not one of"),
        # duplicate aspect type in one component
        (
            "- type: key-exchange\n  status: none\n- type: key-exchange\n  status: none\n",
            "duplicate type",
        ),
        # duplicate YAML key
        ("- type: key-exchange\n  status: none\n  status: unknown\n", "duplicate key"),
    ],
)
def test_invalid_entries_are_rejected(tmp_path, aspects, message):
    with pytest.raises(ValidationError) as exc:
        load_entry(write_entry(tmp_path, aspects))
    assert message in str(exc.value)


def test_bad_slug_and_unknown_schema_version(tmp_path):
    with pytest.raises(ValidationError, match="not a valid slug"):
        load_entry(write_entry(tmp_path, "- type: key-exchange\n  status: none\n", "Bad_Name.yaml"))
    path = tmp_path / "future.yaml"
    path.write_text("schema_version: 99\n")
    with pytest.raises(ValidationError, match="schema_version must be one of"):
        load_entry(path)


def test_cross_entry_checks(tmp_path):
    aspects = "- type: key-exchange\n  status: none\n"
    write_entry(tmp_path, aspects, "a.yaml")
    b = write_entry(tmp_path, aspects, "bb.yaml")
    b.write_text(b.read_text() + "aliases: [a]\ndepends_on: [missing]\n")
    with pytest.raises(ValidationError) as exc:
        load_all(tmp_path)
    assert "alias 'a' already used" in str(exc.value)
    assert "depends_on 'missing'" in str(exc.value)


def test_migration_chain(monkeypatch):
    import isitpq.migrations as m

    monkeypatch.setattr(m, "LATEST", 3)
    steps = {
        1: lambda d: {k: v for k, v in d.items() if k != "old"} | {"renamed": d["old"]},
        2: lambda d: {**d, "added": True},
    }
    out = m.migrate({"schema_version": 1, "old": "x"}, steps)
    assert out == {"schema_version": 3, "renamed": "x", "added": True}
    with pytest.raises(MigrationError):
        m.migrate({"schema_version": 1, "old": "x"}, {1: steps[1]})


def test_migrate_latest_is_identity():
    doc = {"schema_version": 1, "name": "x"}
    assert migrate(dict(doc)) == doc


def test_combine():
    Y, OPT, N = verdict.YES, verdict.OPT_IN, verdict.NO
    U, NA = verdict.UNKNOWN, verdict.NOT_APPLICABLE
    assert verdict.combine([Y, Y, NA]) is Y
    assert verdict.combine([Y, N]) is verdict.PARTIAL
    assert verdict.combine([Y, U]) is verdict.PARTIAL
    assert verdict.combine([OPT, OPT]) is OPT
    assert verdict.combine([N, verdict.PLANNED]) is verdict.PLANNED
    assert verdict.combine([U, NA]) is U
