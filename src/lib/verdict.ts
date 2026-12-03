/** Turn aspect statuses into the short answers shown on the site. */

import type { Aspect, AspectType, EntryData } from "./model.ts";

export const ASPECT_LABELS: Record<AspectType, string> = {
  "key-exchange": "Key exchange",
  authentication: "Authentication",
  signatures: "Signatures",
  encryption: "Encryption",
};
export const ASPECT_ORDER = Object.keys(ASPECT_LABELS) as AspectType[];

export interface Answer {
  /** CSS class and machine-readable value. */
  key: string;
  /** Short text shown in badges. */
  label: string;
  /** Shown next to the label so the answer does not rely on color. */
  icon: string;
  /** Higher is better. */
  rank: number;
}

export const YES: Answer = { key: "yes", label: "Yes", icon: "✔", rank: 5 };
export const OPT_IN: Answer = { key: "opt-in", label: "Opt-in", icon: "◐", rank: 4 };
export const PARTIAL: Answer = { key: "partial", label: "Partial", icon: "◐", rank: 3 };
export const PLANNED: Answer = { key: "planned", label: "Planned", icon: "◷", rank: 2 };
export const NO: Answer = { key: "no", label: "No", icon: "✘", rank: 1 };
export const UNKNOWN: Answer = { key: "unknown", label: "Unknown", icon: "?", rank: 0 };
export const NOT_APPLICABLE: Answer = { key: "n-a", label: "N/A", icon: "–", rank: -1 };

export function aspectAnswer(aspect: Aspect): Answer {
  switch (aspect.status) {
    case "supported":
      return aspect.default ? YES : OPT_IN;
    case "partial":
      return PARTIAL;
    case "planned":
      return PLANNED;
    case "none":
      return NO;
    case "unknown":
      return UNKNOWN;
    case "not-applicable":
      return NOT_APPLICABLE;
  }
}

/**
 * Combine answers for one aspect across components, or for several aspects.
 *
 * All "Yes" gives "Yes", all "Opt-in" gives "Opt-in". A positive answer mixed with
 * anything weaker gives "Partial". Otherwise the best remaining answer wins.
 */
export function combine(answers: Answer[]): Answer {
  const relevant = answers.filter((a) => a !== NOT_APPLICABLE);
  if (!relevant.length) return NOT_APPLICABLE;
  const known = relevant.filter((a) => a !== UNKNOWN);
  if (!known.length) return UNKNOWN;
  if (relevant.every((a) => a === YES)) return YES;
  if (relevant.every((a) => a === OPT_IN)) return OPT_IN;
  if (known.some((a) => a === YES || a === OPT_IN || a === PARTIAL)) return PARTIAL;
  return known.reduce((best, a) => (a.rank > best.rank ? a : best));
}

/** Per aspect type, the combined answer over all components, in display order. */
export function aspectSummary(entry: EntryData): Map<AspectType, Answer> {
  const byType = new Map<AspectType, Answer[]>();
  for (const c of entry.components) {
    for (const a of c.aspects) {
      byType.set(a.type, [...(byType.get(a.type) ?? []), aspectAnswer(a)]);
    }
  }
  return new Map(
    ASPECT_ORDER.filter((t) => byType.has(t)).map((t) => [t, combine(byType.get(t)!)]),
  );
}

export function overall(entry: EntryData): Answer {
  return combine([...aspectSummary(entry).values()]);
}

/** The sentence answering "is it post-quantum?". */
export function headline(entry: EntryData): string {
  const summary = aspectSummary(entry);
  const answer = combine([...summary.values()]);
  if (answer === YES) return "Yes";
  const yes = [...summary]
    .filter(([, a]) => a === YES)
    .map(([t]) => ASPECT_LABELS[t].toLowerCase());
  if (yes.length) return `Yes, for ${yes.join(" and ")}`;
  const text: Record<string, string> = {
    "opt-in": "Only if enabled",
    partial: "Partially",
    planned: "Not yet",
    no: "No",
    unknown: "Unknown",
    "n-a": "Not applicable",
  };
  return text[answer.key];
}

/** The version from which an aspect holds, if exactly one component defines it. */
export function summarySince(entry: EntryData, type: AspectType): string | undefined {
  const found = entry.components.flatMap((c) => c.aspects).filter((a) => a.type === type);
  return found.length === 1 ? (found[0].since ?? found[0].since_date) : undefined;
}
