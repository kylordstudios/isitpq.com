import type { Entry } from "./model.ts";
import { aspectSummary, combine, headline, isEndOfLife, isStub, overall } from "./verdict.ts";
import { SITE_URL } from "../site.ts";

/** `all` lets a parent without components of its own report on its parts. */
export function apiSummary(e: Entry, all: Entry[] = []) {
  const parts = all.filter((o) => o.data.part_of === e.slug);
  const overview = isStub(e.data) && parts.length > 0;
  return {
    slug: e.slug,
    name: e.data.name,
    kind: e.data.kind,
    part_of: e.data.part_of,
    end_of_life: e.data.end_of_life?.date,
    ended: e.data.end_of_life ? isEndOfLife(e.data) : undefined,
    url: `${SITE_URL}/${e.slug}/`,
    verdict: overview ? combine(parts.map((p) => overall(p.data))).key : overall(e.data).key,
    headline: overview ? "Depends on which one you use" : headline(e.data),
    parts: parts.length ? parts.map((p) => p.slug) : undefined,
    aspects: Object.fromEntries([...aspectSummary(e.data)].map(([t, a]) => [t, a.key])),
  };
}

export const json = (body: unknown) =>
  new Response(JSON.stringify(body, null, 2), {
    headers: { "Content-Type": "application/json; charset=utf-8" },
  });
