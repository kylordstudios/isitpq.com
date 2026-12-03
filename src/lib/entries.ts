import { getCollection } from "astro:content";
import type { Entry } from "./model.ts";

/** "Parent › Name" for parts of another entry, else the name. */
export function displayName(entry: Entry, bySlug: Map<string, Entry>): string {
  const parent = entry.data.part_of ? bySlug.get(entry.data.part_of) : undefined;
  return parent ? `${displayName(parent, bySlug)} › ${entry.data.name}` : entry.data.name;
}

/** All entries, sorted by display name, parts after their parent. */
export async function getEntries(): Promise<Entry[]> {
  const all = await getCollection("entries");
  const entries = all.map((e) => e.data as unknown as Entry);
  const bySlug = new Map(entries.map((e) => [e.slug, e]));
  return entries.sort((a, b) =>
    displayName(a, bySlug).localeCompare(displayName(b, bySlug), "en", { sensitivity: "base" }),
  );
}
