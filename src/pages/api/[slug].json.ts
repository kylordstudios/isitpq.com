import type { APIRoute, GetStaticPaths } from "astro";
import { apiSummary, json } from "../../lib/api.ts";
import { getEntries } from "../../lib/entries.ts";
import type { Entry } from "../../lib/model.ts";

export const getStaticPaths = (async () => {
  const all = await getEntries();
  return all.map((entry) => ({ params: { slug: entry.slug }, props: { entry, all } }));
}) satisfies GetStaticPaths;

export const GET: APIRoute = ({ props }) => {
  const { entry, all } = props as { entry: Entry; all: Entry[] };
  return json({ ...apiSummary(entry, all), entry: entry.data });
};
