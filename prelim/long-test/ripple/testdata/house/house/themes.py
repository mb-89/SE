"""themes.html: the pages by their theme."""
# serves: D22, R59, R60
import html

from . import source


def write(site, out, today):
    themes = {}
    for page in site:
        if page.status == "final":
            for theme in (t.strip() for t in page.fields.get("theme", "other").split(",")):
                themes.setdefault(theme, []).append(page)
    parts = []
    for theme in sorted(themes):
        parts.append(f"<h2>{html.escape(theme)}</h2>")
        for page in themes[theme]:
            seen = f"{page.checked.day}.&nbsp;{page.checked:%B}&nbsp;{page.checked.year}" if page.checked else "never"
            inner = "; ".join(html.escape(t) for t, _ in page.sections())
            parts.append(f'<p><a href="{page.name}.html">{html.escape(page.title)}</a> ({seen}): {inner}</p>')
    source.put(out, "themes.html", "<!DOCTYPE html>\n<html><head><title>Themes</title></head><body>\n" + "\n".join(parts)
               + "\n</body></html>\n")
