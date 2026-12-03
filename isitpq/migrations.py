"""Upgrade entry documents from older schema versions to the latest one.

Every data file declares ``schema_version``. The loader validates a file against
the JSON Schema of the version it declares, then runs the migrations below in
order until the document has version ``LATEST``. Templates and the JSON API only
ever see the latest model, so old files never have to be rewritten.

To introduce schema version N+1:

1. Copy ``schemas/entry.vN.schema.json`` to ``schemas/entry.vN+1.schema.json``
   and make the change there (keep the vN file unchanged).
2. Add a function ``_vN_to_vN+1(doc) -> doc`` and register it in ``MIGRATIONS``.
3. Bump ``LATEST`` and adapt the templates.
4. New and edited entries use the new version; existing entries keep working.
"""

from collections.abc import Callable
from typing import Any

Doc = dict[str, Any]

LATEST = 1

# MIGRATIONS[n] upgrades a document from version n to version n + 1.
MIGRATIONS: dict[int, Callable[[Doc], Doc]] = {}


class MigrationError(Exception):
    pass


def migrate(doc: Doc, migrations: dict[int, Callable[[Doc], Doc]] | None = None) -> Doc:
    """Return ``doc`` upgraded to ``LATEST``. ``doc`` must already be valid for its version."""
    migrations = MIGRATIONS if migrations is None else migrations
    version = doc["schema_version"]
    while version < LATEST:
        step = migrations.get(version)
        if step is None:
            raise MigrationError(f"no migration from schema_version {version} to {version + 1}")
        doc = step(doc)
        version += 1
        doc["schema_version"] = version
    return doc
