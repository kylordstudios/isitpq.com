import type { Entry } from "./model.ts";
import { aspectSummary, headline, overall } from "./verdict.ts";
import { SITE_URL } from "../site.ts";

export function apiSummary(e: Entry) {
  return {
    slug: e.slug,
    name: e.data.name,
    kind: e.data.kind,
    part_of: e.data.part_of,
    url: `${SITE_URL}/${e.slug}/`,
    verdict: overall(e.data).key,
    headline: headline(e.data),
    aspects: Object.fromEntries([...aspectSummary(e.data)].map(([t, a]) => [t, a.key])),
  };
}

export const json = (body: unknown) =>
  new Response(JSON.stringify(body, null, 2), {
    headers: { "Content-Type": "application/json; charset=utf-8" },
  });
