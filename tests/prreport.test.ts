import { describe, expect, it } from "vitest";
import type { EntryData } from "../src/lib/model.ts";
import { MARKER, renderReport, warnings, type ReportInput } from "../src/lib/prreport.ts";

const entry = (over: Partial<EntryData> = {}): EntryData => ({
  schema_version: 1,
  name: "Example",
  kind: "library",
  homepage: "https://example.org/",
  last_verified: "2026-01-01",
  components: [
    {
      id: "tls",
      name: "TLS",
      aspects: [
        {
          type: "confidentiality",
          status: "supported",
          default: true,
          since: "2.0",
          sources: [{ url: "https://example.org/2.0" }],
        },
        { type: "authentication", status: "unknown" },
      ],
    },
  ],
  ...over,
});

const input = (over: Partial<ReportInput>): ReportInput => ({
  files: [],
  errors: [],
  entryCount: 1,
  changes: [],
  ...over,
});

describe("PR report", () => {
  it("warns about files outside data/entries/", () => {
    const w = warnings(
      input({
        files: [
          { status: "M", path: "data/entries/example.yaml" },
          { status: "M", path: "src/lib/verdict.ts" },
        ],
      }),
    );
    expect(w).toHaveLength(1);
    expect(w[0]).toContain("`src/lib/verdict.ts` (M)");
    expect(w[0]).not.toContain("example.yaml");
  });

  it("warns when a claim changes without a new source or last_verified", () => {
    const before = entry();
    const after = entry();
    after.components[0].aspects[0].since = "1.9";
    const w = warnings(input({ changes: [{ slug: "example", kind: "changed", before, after }] }));
    expect(w.join("\n")).toContain("`last_verified` is unchanged");
    expect(w.join("\n")).toContain(
      "tls/confidentiality: the claim changed but no source was added",
    );
  });

  it("does not warn when the change comes with a new source", () => {
    const before = entry();
    const after = entry({ last_verified: "2026-02-01" });
    after.components[0].aspects[0].since = "1.9";
    after.components[0].aspects[0].sources!.push({ url: "https://example.org/1.9" });
    expect(
      warnings(input({ changes: [{ slug: "example", kind: "changed", before, after }] })),
    ).toEqual([]);
  });

  it("renders added and changed entries", () => {
    const before = entry();
    const after = entry({ last_verified: "2026-02-01" });
    after.components[0].aspects[1] = {
      type: "authentication",
      status: "none",
      sources: [{ title: "Docs", url: "https://example.org/certs" }],
    };
    const md = renderReport(
      input({
        changes: [
          { slug: "new", kind: "added", after: entry({ name: "New" }) },
          { slug: "example", kind: "changed", before, after },
        ],
      }),
    );
    expect(md.startsWith(MARKER)).toBe(true);
    expect(md).toContain("✅ All 1 entries are valid.");
    expect(md).toContain("**Entries:** 1 added, 1 changed, 0 removed.");
    expect(md).toContain("### ➕ New (`new`)");
    expect(md).toContain(
      "| TLS | Authentication | ? Unknown | ✘ No | status: unknown → none; sources: +1 −0 |",
    );
    expect(md).toContain("- [Docs](https://example.org/certs)");
  });

  it("lists validation errors", () => {
    const md = renderReport(input({ errors: ["data/entries/x.yaml: line 3, /kind: bad"] }));
    expect(md).toContain("❌ **1 validation error(s).**");
    expect(md).toContain("data/entries/x.yaml: line 3");
  });
});
