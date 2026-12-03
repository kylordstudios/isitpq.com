/** Load, validate and migrate the YAML registry entries in `data/entries/`. */

import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import AjvModule, { type ValidateFunction } from "ajv/dist/2020.js";
import addFormatsModule from "ajv-formats";
import { LineCounter, parseDocument } from "yaml";
import { LATEST, migrate, type Doc } from "./migrations.ts";
import type { Entry, EntryData } from "./model.ts";

// ajv and ajv-formats are CommonJS; normalize the default export across Node and Vite.
const Ajv2020 = (AjvModule as unknown as { default?: typeof AjvModule }).default ?? AjvModule;
const addFormats =
  (addFormatsModule as unknown as { default?: typeof addFormatsModule }).default ??
  addFormatsModule;

export const ROOT = process.cwd();
export const SCHEMA_DIR = path.join(ROOT, "schemas");
export const DATA_DIR = path.join(ROOT, "data", "entries");

export const SLUG_RE = /^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$/;
/** Top-level paths the site uses itself. */
export const RESERVED_SLUGS = new Set(["api", "schemas", "_astro", "404", "index"]);

export class ValidationError extends Error {
  problems: string[];
  constructor(errors: string[]) {
    super(`${errors.length} validation error(s):\n  ${errors.join("\n  ")}`);
    this.problems = errors;
  }
}

export function schemaVersions(schemaDir = SCHEMA_DIR): number[] {
  return readdirSync(schemaDir)
    .map((f) => /^entry\.v(\d+)\.schema\.json$/.exec(f))
    .filter((m): m is RegExpExecArray => m !== null)
    .map((m) => Number(m[1]))
    .sort((a, b) => a - b);
}

const validators = new Map<string, ValidateFunction>();

function validatorFor(version: number, schemaDir: string): ValidateFunction {
  const key = `${schemaDir}:${version}`;
  let v = validators.get(key);
  if (!v) {
    const schema = JSON.parse(
      readFileSync(path.join(schemaDir, `entry.v${version}.schema.json`), "utf8"),
    );
    const ajv = new Ajv2020({ allErrors: true, strict: true, strictRequired: false });
    addFormats(ajv);
    v = ajv.compile(schema);
    validators.set(key, v);
  }
  return v;
}

/** Checks JSON Schema cannot express (uniqueness inside lists). */
function semanticErrors(slug: string, doc: EntryData): string[] {
  const errors: string[] = [];
  const dups = (xs: string[]) => [...new Set(xs.filter((x, i) => xs.indexOf(x) !== i))];
  const components = doc.components ?? [];
  for (const id of dups(components.map((c) => c.id))) {
    errors.push(`components: duplicate id '${id}'`);
  }
  for (const c of components) {
    for (const t of dups(c.aspects.map((a) => a.type))) {
      errors.push(`components[${c.id}].aspects: duplicate type '${t}'`);
    }
  }
  if (doc.aliases?.includes(slug)) errors.push("aliases: an entry cannot alias its own slug");
  if (doc.depends_on?.includes(slug)) errors.push("depends_on: an entry cannot depend on itself");
  if (doc.part_of === slug) errors.push("part_of: an entry cannot be part of itself");
  return errors;
}

/** Parse one file, validate it against its declared schema version and migrate it. */
export function loadEntry(file: string, schemaDir = SCHEMA_DIR): Entry {
  const slug = path.basename(file, ".yaml");
  const rel = path.relative(ROOT, file);
  const fail = (errors: string[]): never => {
    throw new ValidationError(errors.map((e) => `${rel}: ${e}`));
  };

  const errors: string[] = [];
  if (!SLUG_RE.test(slug)) errors.push(`file name is not a valid slug (${SLUG_RE.source})`);
  if (RESERVED_SLUGS.has(slug)) errors.push(`slug '${slug}' is reserved`);

  // YAML 1.2 core schema: `yes`/`no` and dates stay strings; duplicate keys are errors.
  const lines = new LineCounter();
  const yamlDoc = parseDocument(readFileSync(file, "utf8"), {
    lineCounter: lines,
    uniqueKeys: true,
    prettyErrors: false,
  });
  if (yamlDoc.errors.length) {
    fail(
      yamlDoc.errors.map((e) => {
        const pos = lines.linePos(e.pos[0]);
        return `line ${pos.line}: ${e.message.split("\n")[0]}`;
      }),
    );
  }
  const doc = yamlDoc.toJS() as Doc;
  if (doc === null || typeof doc !== "object" || Array.isArray(doc)) {
    fail(["top level must be a mapping"]);
  }

  const versions = schemaVersions(schemaDir);
  if (!versions.includes(doc.schema_version)) {
    fail([`schema_version must be one of ${versions.join(", ")}, got ${doc.schema_version}`]);
  }

  const validate = validatorFor(doc.schema_version, schemaDir);
  if (!validate(doc)) {
    for (const err of validate.errors ?? []) {
      // ajv reports the failing `if` alongside the `then` error; it adds nothing.
      if (err.keyword === "if") continue;
      const pointer = err.instancePath.split("/").slice(1);
      const segs = pointer.map((p) => (/^\d+$/.test(p) ? Number(p) : p));
      const node = yamlDoc.getIn(segs, true) as { range?: [number, number] } | undefined;
      const where = node?.range ? `line ${lines.linePos(node.range[0]).line}, ` : "";
      const extra =
        err.keyword === "enum"
          ? ` (${(err.params as { allowedValues: unknown[] }).allowedValues.join(", ")})`
          : "";
      errors.push(`${where}${err.instancePath || "(top level)"}: ${err.message}${extra}`);
    }
  }
  if (!errors.length) errors.push(...semanticErrors(slug, doc as unknown as EntryData));
  if (errors.length) fail(errors);

  const data = migrate(doc) as unknown as EntryData;
  data.components ??= [];
  return { slug, file: rel, sourceVersion: doc.schema_version, data };
}

/** Load every entry and run cross-entry checks. Throws one ValidationError listing all problems. */
export function loadAll(dataDir = DATA_DIR, schemaDir = SCHEMA_DIR): Map<string, Entry> {
  const entries = new Map<string, Entry>();
  const errors: string[] = [];
  for (const name of readdirSync(dataDir).sort()) {
    const file = path.join(dataDir, name);
    if (name.endsWith(".yml")) {
      errors.push(`${path.relative(ROOT, file)}: use the .yaml extension`);
      continue;
    }
    if (!name.endsWith(".yaml")) continue;
    try {
      const entry = loadEntry(file, schemaDir);
      entries.set(entry.slug, entry);
    } catch (e) {
      if (e instanceof ValidationError) errors.push(...e.problems);
      else throw e;
    }
  }

  const owners = new Map<string, string>([...entries.keys()].map((s) => [s, s]));
  for (const entry of entries.values()) {
    for (const alias of entry.data.aliases ?? []) {
      if (owners.has(alias)) {
        errors.push(`${entry.file}: alias '${alias}' already used by '${owners.get(alias)}'`);
      } else if (RESERVED_SLUGS.has(alias)) {
        errors.push(`${entry.file}: alias '${alias}' is reserved`);
      } else {
        owners.set(alias, entry.slug);
      }
    }
    for (const dep of entry.data.depends_on ?? []) {
      if (!entries.has(dep)) errors.push(`${entry.file}: depends_on '${dep}' is not an entry`);
    }
    const parent = entry.data.part_of;
    if (parent && !entries.has(parent)) {
      errors.push(`${entry.file}: part_of '${parent}' is not an entry`);
    }
    for (const c of entry.data.components) {
      for (const a of c.aspects) {
        if (a.via && !entries.has(a.via.entry)) {
          errors.push(
            `${entry.file}: components[${c.id}] ${a.type}: via '${a.via.entry}' is not an entry`,
          );
        }
      }
    }
  }

  // part_of must form a tree.
  for (const entry of entries.values()) {
    const seen = new Set([entry.slug]);
    let parent = entry.data.part_of;
    while (parent && entries.has(parent)) {
      if (seen.has(parent)) {
        errors.push(`${entry.file}: part_of forms a cycle through '${parent}'`);
        break;
      }
      seen.add(parent);
      parent = entries.get(parent)!.data.part_of;
    }
  }

  if (errors.length) throw new ValidationError(errors);
  return entries;
}

export { LATEST };
