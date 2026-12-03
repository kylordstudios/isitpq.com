"""Build the static site into ``_site/``.

uv run isitpq            # validate and build
uv run isitpq --check    # validate only (what CI runs on pull requests)
"""

import argparse
import json
import shutil
import sys
from datetime import UTC, datetime
from pathlib import Path

from jinja2 import Environment, FileSystemLoader, StrictUndefined, select_autoescape
from markdown_it import MarkdownIt
from markupsafe import Markup

from . import verdict
from .loader import ROOT, SCHEMA_DIR, Entry, ValidationError, load_all
from .migrations import LATEST

PKG = Path(__file__).resolve().parent
OUT_DIR = ROOT / "_site"
SITE_URL = "https://isitpq.com"
REPO_URL = "https://github.com/thomwiggers/isitpq.com"

_md = MarkdownIt("commonmark", {"html": False})


def markdown(text: str | None) -> Markup:
    return Markup(_md.render(text or ""))


def markdown_inline(text: str | None) -> Markup:
    return Markup(_md.renderInline(text or ""))


def make_env() -> Environment:
    env = Environment(
        loader=FileSystemLoader(PKG / "templates"),
        autoescape=select_autoescape(),
        undefined=StrictUndefined,
        trim_blocks=True,
        lstrip_blocks=True,
    )
    env.filters["markdown"] = markdown
    env.filters["markdown_inline"] = markdown_inline
    env.globals.update(
        aspect_answer=verdict.aspect_answer,
        aspect_labels=verdict.ASPECT_LABELS,
        site_url=SITE_URL,
        repo_url=REPO_URL,
        build_date=datetime.now(UTC).date().isoformat(),
    )
    return env


def view_model(entry: Entry, entries: dict[str, Entry]) -> dict:
    data = entry.data
    return {
        "slug": entry.slug,
        "data": data,
        "overall": verdict.overall(data),
        "headline": verdict.headline(data)[1],
        "summary": verdict.aspect_summary(data),
        "since": {t: verdict.summary_since(data, t) for t in verdict.ASPECT_ORDER},
        "depends_on": [(s, entries[s].data["name"]) for s in data.get("depends_on", [])],
        "used_by": sorted(
            (
                (other.slug, other.data["name"])
                for other in entries.values()
                if entry.slug in other.data.get("depends_on", [])
            ),
            key=lambda x: x[1].lower(),
        ),
        "edit_url": f"{REPO_URL}/edit/main/data/entries/{entry.path.name}",
    }


def api_record(entry: Entry) -> dict:
    data = entry.data
    return {
        "slug": entry.slug,
        "url": f"{SITE_URL}/{entry.slug}/",
        "verdict": verdict.overall(data).key,
        "headline": verdict.headline(data)[1],
        "aspects": {t: a.key for t, a in verdict.aspect_summary(data).items()},
        "entry": data,
    }


def write(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def build(entries: dict[str, Entry], out: Path = OUT_DIR) -> None:
    if out.exists():
        shutil.rmtree(out)
    out.mkdir(parents=True)
    env = make_env()

    models = sorted(
        (view_model(e, entries) for e in entries.values()),
        key=lambda m: m["data"]["name"].lower(),
    )
    for m in models:
        write(out / m["slug"] / "index.html", env.get_template("entry.html").render(e=m))
        for alias in m["data"].get("aliases", []):
            write(
                out / alias / "index.html",
                env.get_template("redirect.html").render(target=f"/{m['slug']}/"),
            )

    write(out / "index.html", env.get_template("index.html").render(entries=models))
    write(out / "404.html", env.get_template("404.html").render())

    api = out / "api"
    for e in entries.values():
        write(api / f"{e.slug}.json", json.dumps(api_record(e), indent=2, ensure_ascii=False))
    index = {
        "model_version": LATEST,
        "entries": [
            {k: v for k, v in api_record(e).items() if k != "entry"}
            | {"name": e.data["name"], "kind": e.data["kind"]}
            for e in sorted(entries.values(), key=lambda e: e.slug)
        ],
    }
    write(api / "index.json", json.dumps(index, indent=2, ensure_ascii=False))

    shutil.copytree(PKG / "static", out / "static")
    shutil.copytree(SCHEMA_DIR, out / "schemas")
    write(out / "CNAME", "isitpq.com\n")
    urls = [f"{SITE_URL}/"] + [f"{SITE_URL}/{m['slug']}/" for m in models]
    write(
        out / "sitemap.xml",
        '<?xml version="1.0" encoding="UTF-8"?>\n'
        '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
        + "".join(f"  <url><loc>{u}</loc></url>\n" for u in urls)
        + "</urlset>\n",
    )


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--check", action="store_true", help="validate the data only")
    parser.add_argument("--out", type=Path, default=OUT_DIR, help="output directory")
    args = parser.parse_args(argv)

    try:
        entries = load_all()
    except ValidationError as e:
        print(f"{len(e.errors)} validation error(s):", file=sys.stderr)
        for err in e.errors:
            print(f"  {err}", file=sys.stderr)
        return 1

    migrated = sum(e.source_version < LATEST for e in entries.values())
    print(f"{len(entries)} entries valid (schema v{LATEST}; {migrated} migrated from older)")
    if not args.check:
        build(entries, args.out)
        print(f"site written to {args.out}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
