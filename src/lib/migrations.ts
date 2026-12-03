/**
 * Upgrade entry documents from older schema versions to the latest one.
 *
 * Every data file declares `schema_version`. The loader validates a file against
 * the JSON Schema of the version it declares, then runs the migrations below in
 * order until the document has version `LATEST`. Pages and the JSON API only see
 * the latest model, so old files never have to be rewritten.
 *
 * To introduce schema version N+1:
 *
 * 1. Copy `schemas/entry.vN.schema.json` to `schemas/entry.vN+1.schema.json` and
 *    make the change there. Keep the vN file unchanged.
 * 2. Register a function upgrading a vN document to vN+1 in `MIGRATIONS[N]`.
 * 3. Bump `LATEST`, and update the types in `model.ts` and the pages.
 */

export type Doc = Record<string, unknown> & { schema_version: number };
export type Migration = (doc: Doc) => Doc;

export const LATEST = 1;

/** MIGRATIONS[n] upgrades a document from version n to version n + 1. */
export const MIGRATIONS: Record<number, Migration> = {};

export class MigrationError extends Error {}

/** Return `doc` upgraded to `latest`. `doc` must already be valid for its own version. */
export function migrate(
  doc: Doc,
  migrations: Record<number, Migration> = MIGRATIONS,
  latest: number = LATEST,
): Doc {
  let version = doc.schema_version;
  let current = structuredClone(doc);
  while (version < latest) {
    const step = migrations[version];
    if (!step) {
      throw new MigrationError(`no migration from schema_version ${version} to ${version + 1}`);
    }
    current = step(current);
    version += 1;
    current.schema_version = version;
  }
  return current;
}
