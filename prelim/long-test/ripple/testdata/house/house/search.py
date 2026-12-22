"""search.json: the words of the pages for the search on the phone."""
# serves: D4, R10, R11, R12
import json

from . import source


def write(site, out, today):
    entries = []
    for page in site:
        if page.status in ("draft", "retired"):
            continue
        entries.append({"page": page.name, "title": page.title, "date": str(page.checked or ""), "words": words(page)})
    entries.sort(key=lambda e: e["date"], reverse=True)
    source.put(out, "search.json", json.dumps(entries, ensure_ascii=False, indent=1) + "\n")


def words(page):
    found = set()
    for title, section in page.sections():
        if not title.lower().startswith("internal"):
            found.update(w.strip(".,:;!?()").lower() for w in section.astext().split())
    return sorted(w for w in found if len(w) > 2)
