"""Turn aspect statuses into the short answers shown on the site."""

from dataclasses import dataclass
from typing import Any

ASPECT_LABELS = {
    "key-exchange": "Key exchange",
    "authentication": "Authentication",
    "signatures": "Signatures",
    "encryption": "Encryption",
}
ASPECT_ORDER = list(ASPECT_LABELS)


@dataclass(frozen=True)
class Answer:
    key: str  # CSS class and machine-readable value
    label: str  # short text shown in badges
    icon: str  # shown next to the label so the answer does not rely on color
    rank: int  # higher is better


YES = Answer("yes", "Yes", "✔", 5)
OPT_IN = Answer("opt-in", "Opt-in", "◐", 4)
PARTIAL = Answer("partial", "Partial", "◐", 3)
PLANNED = Answer("planned", "Planned", "◷", 2)
NO = Answer("no", "No", "✘", 1)
UNKNOWN = Answer("unknown", "Unknown", "?", 0)
NOT_APPLICABLE = Answer("n-a", "N/A", "–", -1)


def aspect_answer(aspect: dict[str, Any]) -> Answer:
    status = aspect["status"]
    if status == "supported":
        return YES if aspect["default"] else OPT_IN
    if status == "partial":
        return PARTIAL
    return {
        "planned": PLANNED,
        "none": NO,
        "unknown": UNKNOWN,
        "not-applicable": NOT_APPLICABLE,
    }[status]


def combine(answers: list[Answer]) -> Answer:
    """Combine answers for the same aspect across components, or across aspects.

    All "Yes" gives "Yes". Any positive answer mixed with something weaker gives
    "Partial". Otherwise the best of the remaining answers wins.
    """
    relevant = [a for a in answers if a is not NOT_APPLICABLE]
    if not relevant:
        return NOT_APPLICABLE
    known = [a for a in relevant if a is not UNKNOWN]
    if not known:
        return UNKNOWN
    if all(a is YES for a in relevant):
        return YES
    if all(a is OPT_IN for a in relevant):
        return OPT_IN
    if any(a in (YES, OPT_IN, PARTIAL) for a in known):
        return PARTIAL
    return max(known, key=lambda a: a.rank)


def aspect_summary(entry: dict[str, Any]) -> dict[str, Answer]:
    """Per aspect type, the combined answer over all components (in display order)."""
    by_type: dict[str, list[Answer]] = {}
    for comp in entry["components"]:
        for aspect in comp["aspects"]:
            by_type.setdefault(aspect["type"], []).append(aspect_answer(aspect))
    return {t: combine(by_type[t]) for t in ASPECT_ORDER if t in by_type}


def overall(entry: dict[str, Any]) -> Answer:
    return combine(list(aspect_summary(entry).values()))


def headline(entry: dict[str, Any]) -> tuple[Answer, str]:
    """The answer to "is it post-quantum?" and the sentence shown for it."""
    summary = aspect_summary(entry)
    answer = combine(list(summary.values()))
    yes = [ASPECT_LABELS[t].lower() for t, a in summary.items() if a is YES]
    if answer is YES:
        return answer, "Yes"
    if yes:
        return answer, "Yes, for " + " and ".join(yes)
    return answer, {
        OPT_IN: "Only if enabled",
        PARTIAL: "Partially",
        PLANNED: "Not yet",
        NO: "No",
        UNKNOWN: "Unknown",
        NOT_APPLICABLE: "Not applicable",
    }[answer]


def summary_since(entry: dict[str, Any], aspect_type: str) -> str | None:
    """The version from which an aspect holds, if a single component defines it."""
    found = [a for c in entry["components"] for a in c["aspects"] if a["type"] == aspect_type]
    if len(found) == 1:
        return found[0].get("since") or found[0].get("since_date")
    return None
