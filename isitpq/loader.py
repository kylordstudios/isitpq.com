"""Load, validate and migrate the YAML registry entries."""

import copy
import json
import re
from dataclasses import dataclass, field
from functools import cache
from pathlib import Path
from typing import Any

import yaml
from jsonschema import Draft202012Validator, FormatChecker

from .migrations import LATEST, migrate

ROOT = Path(__file__).resolve().parent.parent
SCHEMA_DIR = ROOT / "schemas"
DATA_DIR = ROOT / "data" / "entries"

SLUG_RE = re.compile(r"^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$")
# Top-level paths the site uses itself.
RESERVED_SLUGS = {"api", "static", "schemas", "about", "contribute", "404", "index"}


class ValidationError(Exception):
    def __init__(self, errors: list[str]):
        super().__init__("\n".join(errors))
        self.errors = errors


class _StrictLoader(yaml.SafeLoader):
    """SafeLoader that rejects duplicate keys and keeps dates as strings."""


# Drop the implicit timestamp resolver: "2025-04-08" stays a string.
_StrictLoader.yaml_implicit_resolvers = {
    ch: [(tag, rx) for tag, rx in resolvers if tag != "tag:yaml.org,2002:timestamp"]
    for ch, resolvers in yaml.SafeLoader.yaml_implicit_resolvers.items()
}


def _construct_mapping(loader: _StrictLoader, node: yaml.MappingNode, deep: bool = False):
    seen = set()
    for key_node, _ in node.value:
        key = loader.construct_object(key_node, deep=deep)
        if key in seen:
            raise yaml.constructor.ConstructorError(
                None, None, f"duplicate key {key!r}", key_node.start_mark
            )
        seen.add(key)
    return loader.construct_mapping(node, deep=deep)


_StrictLoader.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _construct_mapping)


@cache
def schema_validator(version: int) -> Draft202012Validator:
    path = SCHEMA_DIR / f"entry.v{version}.schema.json"
    schema = json.loads(path.read_text())
    return Draft202012Validator(schema, format_checker=FormatChecker())


def available_schema_versions() -> list[int]:
    return sorted(
        int(p.name.removeprefix("entry.v").removesuffix(".schema.json"))
        for p in SCHEMA_DIR.glob("entry.v*.schema.json")
    )


@dataclass
class Entry:
    slug: str
    path: Path
    source_version: int
    data: dict[str, Any] = field(repr=False)


def _check_semantics(slug: str, doc: dict[str, Any]) -> list[str]:
    """Checks JSON Schema cannot express (uniqueness within lists)."""
    errors = []
    comp_ids = [c["id"] for c in doc["components"]]
    for dup in {i for i in comp_ids if comp_ids.count(i) > 1}:
        errors.append(f"components: duplicate id {dup!r}")
    for comp in doc["components"]:
        types = [a["type"] for a in comp["aspects"]]
        for dup in {t for t in types if types.count(t) > 1}:
            errors.append(f"components[{comp['id']}].aspects: duplicate type {dup!r}")
    if slug in doc.get("aliases", []):
        errors.append("aliases: an entry cannot alias its own slug")
    if slug in doc.get("depends_on", []):
        errors.append("depends_on: an entry cannot depend on itself")
    return errors


def load_entry(path: Path) -> Entry:
    """Parse one file, validate it against its declared schema version and migrate it."""
    slug = path.stem
    errors: list[str] = []
    if not SLUG_RE.match(slug):
        errors.append(f"file name {path.name!r} is not a valid slug ({SLUG_RE.pattern})")
    if slug in RESERVED_SLUGS:
        errors.append(f"slug {slug!r} is reserved")

    try:
        doc = yaml.load(path.read_text(encoding="utf-8"), Loader=_StrictLoader)
    except yaml.YAMLError as e:
        raise ValidationError([f"{path}: YAML error: {e}"]) from e

    if not isinstance(doc, dict):
        raise ValidationError([f"{path}: top level must be a mapping"])
    version = doc.get("schema_version")
    if not isinstance(version, int) or version not in available_schema_versions():
        raise ValidationError(
            [
                f"{path}: schema_version must be one of {available_schema_versions()}, "
                f"got {version!r}"
            ]
        )

    for err in sorted(schema_validator(version).iter_errors(doc), key=lambda e: list(e.path)):
        loc = "/".join(str(p) for p in err.absolute_path) or "(top level)"
        errors.append(f"{loc}: {err.message}")
    if not errors:
        errors.extend(_check_semantics(slug, doc))
    if errors:
        raise ValidationError([f"{path}: {e}" for e in errors])

    data = migrate(copy.deepcopy(doc))
    assert data["schema_version"] == LATEST
    return Entry(slug=slug, path=path, source_version=version, data=data)


def load_all(data_dir: Path = DATA_DIR) -> dict[str, Entry]:
    """Load every entry and run cross-entry checks. Raises ValidationError listing all problems."""
    entries: dict[str, Entry] = {}
    errors: list[str] = []
    for path in sorted(data_dir.glob("*")):
        if path.suffix == ".yml":
            errors.append(f"{path}: use the .yaml extension")
            continue
        if path.suffix != ".yaml":
            continue
        try:
            entry = load_entry(path)
        except ValidationError as e:
            errors.extend(e.errors)
            continue
        entries[entry.slug] = entry

    owners: dict[str, str] = {slug: slug for slug in entries}
    for slug, entry in entries.items():
        for alias in entry.data.get("aliases", []):
            if alias in owners:
                errors.append(f"{entry.path}: alias {alias!r} already used by {owners[alias]!r}")
            elif alias in RESERVED_SLUGS:
                errors.append(f"{entry.path}: alias {alias!r} is reserved")
            else:
                owners[alias] = slug
        for dep in entry.data.get("depends_on", []):
            if dep not in entries:
                errors.append(f"{entry.path}: depends_on {dep!r} is not an entry")

    if errors:
        raise ValidationError(errors)
    return entries
