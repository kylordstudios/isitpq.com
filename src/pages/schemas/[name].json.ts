// Publish the JSON Schemas at https://isitpq.com/schemas/entry.v<N>.schema.json.
import { readFileSync } from "node:fs";
import path from "node:path";
import type { APIRoute, GetStaticPaths } from "astro";
import { SCHEMA_DIR, schemaVersions } from "../../lib/registry.ts";

export const getStaticPaths = (() =>
  schemaVersions().map((v) => ({
    params: { name: `entry.v${v}.schema` },
  }))) satisfies GetStaticPaths;

export const GET: APIRoute = ({ params }) =>
  new Response(readFileSync(path.join(SCHEMA_DIR, `${params.name}.json`), "utf8"), {
    headers: { "Content-Type": "application/schema+json" },
  });
