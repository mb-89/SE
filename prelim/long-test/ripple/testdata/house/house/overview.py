"""index.html: the list of the pages, with what is in them."""
# serves: D3, R7, R8, R9
import html

from . import source

SHORT = "Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split()


def write(site, out, today):
    rows = []
    for page in sorted(site, key=lambda p: p.title.lower()):
        if page.status == "final":
            rows.append(row(page, today))
    source.put(out, "index.html", "<!DOCTYPE html>\n<html><head><title>Handbook</title></head><body>\n<h1>Handbook</h1>\n<ul>\n"
               + "\n".join(rows) + "\n</ul>\n</body></html>\n")


def row(page, today):
    when = ""
    if page.checked:
        when = f" <small>{page.checked.day} {SHORT[page.checked.month - 1]} {page.checked.year}</small>"
        if today.toordinal() - page.checked.toordinal() > 365:
            when += " <em>being checked</em>"
    parts = "".join(f"<li>{html.escape(title)}</li>" for title, _ in page.sections())
    return (f'<li><a href="{page.name}.html">{html.escape(page.title)}</a>{when}'
            + (f"<ul>{parts}</ul>" if parts else "") + "</li>")
