import type { APIRoute } from "astro";
import { apiSummary, json } from "../../lib/api.ts";
import { getEntries } from "../../lib/entries.ts";
import { LATEST } from "../../lib/migrations.ts";

export const GET: APIRoute = async () => {
  const all = await getEntries();
  return json({ model_version: LATEST, entries: all.map((e) => apiSummary(e, all)) });
};
