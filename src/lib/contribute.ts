/** Links that send visitors to GitHub to improve the registry. */

import { REPO_URL, SITE_URL } from "../site.ts";

export const CONTRIBUTING_URL = `${REPO_URL}/blob/main/CONTRIBUTING.md`;

/** Entries not verified for this many days are flagged as possibly outdated. */
export const STALE_AFTER_DAYS = 180;

export const editUrl = (file: string) => `${REPO_URL}/edit/main/${file}`;

/** An issue for people who know a fact but do not want to open a pull request. */
export function issueUrl(slug: string, name: string): string {
  const params = new URLSearchParams({
    title: `Correction for ${name}`,
    body: [
      `Page: ${SITE_URL}/${slug}/`,
      "",
      "**What is wrong or missing?**",
      "",
      "",
      "**Source** (release notes, changelog, vendor announcement):",
      "",
    ].join("\n"),
  });
  return `${REPO_URL}/issues/new?${params}`;
}

export function newEntryTemplate(slug = "example", name = "Example"): string {
  const today = new Date().toISOString().slice(0, 10);
  return `# yaml-language-server: $schema=../../schemas/entry.v1.schema.json
# Fill this in, then press "Commit changes..." to open a pull request.
# Field reference: ${CONTRIBUTING_URL}
schema_version: 1
name: ${name}
kind: library # application, browser, cloud-service, hardware, language, library, operating-system, protocol, service, tool
homepage: https://example.org/
last_verified: "${today}"
components:
  - id: tls
    name: TLS
    aspects:
      - type: confidentiality
        status: unknown # supported, partial, planned, none, unknown, not-applicable
        # default: true # required for supported/partial: is PQ on without configuration?
        # since: "1.2.3"
        # algorithms: [X25519MLKEM768]
        # sources: # required unless status is unknown or not-applicable
        #   - title: Release notes
        #     url: https://example.org/releases
      - type: authentication
        status: unknown
`;
}

/** GitHub's web editor, opened on a new pre-filled file in data/entries/. */
export function newEntryUrl(slug?: string): string {
  const params = new URLSearchParams({
    filename: `${slug ?? "your-product"}.yaml`,
    value: newEntryTemplate(slug, slug ?? "Example"),
  });
  return `${REPO_URL}/new/main/data/entries?${params}`;
}

export function daysSince(date: string, now = new Date()): number {
  const then = new Date(date.length === 7 ? `${date}-01` : date);
  return Math.floor((now.getTime() - then.getTime()) / 86_400_000);
}
