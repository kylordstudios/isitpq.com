import { getCollection } from "astro:content";
import type { Entry } from "./model.ts";

/** All entries, sorted by display name. */
export async function getEntries(): Promise<Entry[]> {
  const all = await getCollection("entries");
  return all
    .map((e) => e.data as unknown as Entry)
    .sort((a, b) => a.data.name.localeCompare(b.data.name, "en", { sensitivity: "base" }));
}
