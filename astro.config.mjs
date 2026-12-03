// @ts-check
import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";
import { loadAll } from "./src/lib/registry.ts";

const SITE = "https://isitpq.com";
const aliasUrls = new Set(
  [...loadAll().values()].flatMap((e) => (e.data.aliases ?? []).map((a) => `${SITE}/${a}/`)),
);

export default defineConfig({
  site: SITE,
  build: { format: "directory" },
  integrations: [sitemap({ filter: (page) => !aliasUrls.has(page) })],
});
