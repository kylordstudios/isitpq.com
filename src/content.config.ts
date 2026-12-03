import { defineCollection } from "astro:content";
import { loadAll } from "./lib/registry.ts";

// All validation and schema migration happens in loadAll(); a single invalid file
// fails the build with a list of every problem found.
const entries = defineCollection({
  loader: async () => [...loadAll().values()].map((e) => ({ id: e.slug, ...e })),
});

export const collections = { entries };
