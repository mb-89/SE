"""poster.html: one sheet for the wall of the office."""
# serves: D19, R53, R54
import html

from . import source

GROUPS = ("0800", "55", "50", "100")


def write(site, out, today):
    first = [p for p in site if p.fields.get("poster", "").lower() == "yes" and p.status != "draft" and not p.since]
    items = "\n".join(f"<li>{html.escape(p.title)}</li>" for p in first)
    source.put(out, "poster.html", "<!DOCTYPE html>\n<html><head><title>On the wall</title></head><body>\n"
               f'<h1>{"&#8201;".join(GROUPS)}</h1>\n<ol>\n{items}\n</ol>\n'
               f"<p>Printed {today.strftime('%-d %B %Y')}</p>\n</body></html>\n")
