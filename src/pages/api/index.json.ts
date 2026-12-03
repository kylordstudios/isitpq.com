import type { APIRoute } from "astro";
import { apiSummary, json } from "../../lib/api.ts";
import { getEntries } from "../../lib/entries.ts";
import { LATEST } from "../../lib/migrations.ts";

export const GET: APIRoute = async () =>
  json({ model_version: LATEST, entries: (await getEntries()).map(apiSummary) });
