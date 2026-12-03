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

GitHub Actions builds the site and uploads it to Cloudflare Pages
(`.github/workflows/deploy.yml`). Cloudflare's own Git builds cannot clone this
repository, because it uses SHA-256 object IDs.

- Pushes to `main` deploy to production. A daily run redeploys `main`, so end-of-life
  warnings and "possibly outdated" notices stay current without a new commit.
- Pull requests from branches in this repository get a preview deployment, with its URL
  in a PR comment. The most recent preview is also at <https://preview.isitpq.com>. Pull requests from forks get no preview; `ci.yml` still checks them.

One-time setup:

1. In the Cloudflare Pages project: Settings → Builds → Branch control, turn off automatic
   deployments for production and preview branches. Remove any deploy hooks.
2. Add the custom domain `isitpq.com` under Custom domains. You can remove the
   `ASTRO_TELEMETRY_DISABLED` variable from the project: the workflow sets it.
3. Create a Cloudflare API token with the permission Account → Cloudflare Pages → Edit.
4. For `preview.isitpq.com`: after the first pull request preview, add it under the
   project's Custom domains, then in DNS change its CNAME target to
   `preview.<project>.pages.dev`. Keep the record proxied.
5. In GitHub: add the secrets `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`, and the
   repository variable `CLOUDFLARE_PAGES_PROJECT` with the Pages project's name.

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
