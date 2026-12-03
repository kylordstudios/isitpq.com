// @ts-check
import { writeFileSync } from "node:fs";
import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";
import { loadAll } from "./src/lib/registry.ts";

/**
 * Write Cloudflare Pages redirects: each alias (e.g. /chrome) gets a 301 to its entry.
 * Pages applies _redirects before static assets.
 * @returns {import("astro").AstroIntegration}
 */
function aliasRedirects() {
  return {
    name: "isitpq:alias-redirects",
    hooks: {
      "astro:build:done": ({ dir, logger }) => {
        const lines = [...loadAll().values()].flatMap((e) =>
          (e.data.aliases ?? []).flatMap((a) => [
            `/${a} /${e.slug}/ 301`,
            `/${a}/ /${e.slug}/ 301`,
          ]),
        );
        writeFileSync(new URL("_redirects", dir), lines.join("\n") + "\n");
        logger.info(`_redirects: ${lines.length / 2} aliases`);
      },
    },
  };
}

export default defineConfig({
  site: "https://isitpq.com",
  build: { format: "directory" },
  integrations: [sitemap(), aliasRedirects()],
});
