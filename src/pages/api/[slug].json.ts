import type { APIRoute, GetStaticPaths } from "astro";
import { apiSummary, json } from "../../lib/api.ts";
import { getEntries } from "../../lib/entries.ts";
import type { Entry } from "../../lib/model.ts";

export const getStaticPaths = (async () =>
  (await getEntries()).map((entry) => ({
    params: { slug: entry.slug },
    props: { entry },
  }))) satisfies GetStaticPaths;

export const GET: APIRoute = ({ props }) => {
  const { entry } = props as { entry: Entry };
  return json({ ...apiSummary(entry), entry: entry.data });
};
