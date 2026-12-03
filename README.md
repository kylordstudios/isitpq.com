# isitpq.com

A community registry of post-quantum cryptography support in software, services and
protocols. Each entry says whether a product uses post-quantum key exchange and
authentication, since which version, with sources.

- Data: one YAML file per entry in [`data/entries/`](data/entries/), validated against
  [`schemas/`](schemas/). See [CONTRIBUTING.md](CONTRIBUTING.md).
- Site: [Astro](https://astro.build/), static output, deployed to GitHub Pages on every
  push to `main`.
- API: `/api/index.json` lists all entries; `/api/<name>.json` has the full entry.

## Layout

| Path                    | Contents                                                        |
| ----------------------- | --------------------------------------------------------------- |
| `data/entries/*.yaml`   | Registry entries. The file name is the URL.                     |
| `schemas/`              | JSON Schema per data format version. Never edit a released one. |
| `src/lib/registry.ts`   | Loads, validates and migrates entries. Used by the build.       |
| `src/lib/migrations.ts` | Upgrades older data format versions to the latest.              |
| `src/lib/verdict.ts`    | Turns statuses into the answers on the page.                    |
| `src/pages/`            | Entry pages, index, JSON API, published schemas.                |

## Development

Requires Node.js 22.23.4 or later. With Nix, `nix-shell` provides it, or run `direnv allow` once
to load it automatically.

```sh
npm install
npm run dev        # http://localhost:4321
npm run validate   # check data/entries/ only
npm test
npm run build      # into dist/
npm run format
```

`.mcp.json` configures the [Astro Docs MCP server](https://docs.astro.build/en/guides/build-with-ai/)
for AI coding tools.
