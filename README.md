# isitpq.com

A community registry of post-quantum cryptography support in software, services and
protocols. Each entry says whether a product protects confidentiality (key exchange,
encryption) and authentication (certificates, keys, signatures) against quantum attackers,
since which version, with sources.

- Data: one YAML file per entry in [`data/entries/`](data/entries/), validated against
  [`schemas/`](schemas/). See [CONTRIBUTING.md](CONTRIBUTING.md).
- Site: [Astro](https://astro.build/), static output, hosted on Cloudflare Pages.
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
| `tools/pqprobe/`        | CLI that tests TLS and SSH endpoints for PQ support.            |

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

## Deployment

Cloudflare Pages builds the site from this repository: production from `main`, and a
preview URL for every other branch and for pull requests from branches in this repository.
Pull requests from forks get no preview; GitHub Actions (`.github/workflows/ci.yml`)
validates and builds them. One-time setup in the Cloudflare dashboard:

1. Workers & Pages → Create → Pages → Connect to Git, and pick this repository.
2. Framework preset **Astro**: build command `npm run build`, output directory `dist`.
   The build reads the Node.js version from `.node-version`.
3. Add the environment variable `ASTRO_TELEMETRY_DISABLED=1`.
4. Custom domains → add `isitpq.com`.
5. Settings → Builds → Deploy hooks: create a hook for `main` and store its URL as the
   GitHub repository secret `CF_PAGES_DEPLOY_HOOK`. `.github/workflows/rebuild.yml` calls
   it every day, so end-of-life warnings and "possibly outdated" notices appear without a
   new commit.

The build writes `dist/_redirects` (301s for entry aliases such as `/chrome`).
`public/_headers` sets CORS on `/api/*` and `/schemas/*`. Test locally with
`npx wrangler pages dev dist`.

## Pull request reports

On every pull request, `.github/workflows/pr-report.yml` validates the data and builds a
report of added, changed and removed entries, with each changed answer, new sources to
check, link checks and warnings (files outside `data/entries/`, claims changed without a
new source, `last_verified` not updated). `.github/workflows/pr-report-comment.yml` posts
it as one PR comment that later runs update. Run it locally with
`npm run pr-report -- --base origin/main`.

`.mcp.json` configures the [Astro Docs MCP server](https://docs.astro.build/en/guides/build-with-ai/)
for AI coding tools.
