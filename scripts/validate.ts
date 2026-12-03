// Validate data/entries/ without building the site: `npm run validate`.
import { LATEST, loadAll, ValidationError } from "../src/lib/registry.ts";

try {
  const entries = [...loadAll().values()];
  const migrated = entries.filter((e) => e.sourceVersion < LATEST).length;
  console.log(
    `${entries.length} entries valid (schema v${LATEST}; ${migrated} migrated from older)`,
  );
} catch (e) {
  if (!(e instanceof ValidationError)) throw e;
  console.error(e.message);
  process.exit(1);
}
