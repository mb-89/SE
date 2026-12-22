"""feed.xml: what changed in the last thirty days, for those who follow the handbook."""
# serves: D6, R15, R16, R17
import datetime
import email.utils
from xml.sax.saxutils import escape

from . import source
from .sitemap import ADDRESS


def write(site, out, today):
    entries = []
    for page in site:
        moved = page.since or page.changed
        if page.status == "draft" or not moved or (today - moved).days not in range(0, 31):
            continue
        gone = "" if page.status == "final" else f" ({page.status})"
        about = ", ".join(title for title, _ in page.sections())
        entries.append((moved, f"<item><title>{escape(page.title + gone)}</title><link>{ADDRESS}{page.name}.html</link>"
                        f"<pubDate>{stamp(moved)}</pubDate><description>{escape(about)}</description></item>"))
    entries.sort(key=lambda e: e[0], reverse=True)
    source.put(out, "feed.xml", '<?xml version="1.0" encoding="UTF-8"?>\n<rss version="2.0"><channel><title>Handbook</title>\n'
               + "\n".join(e[1] for e in entries) + "\n</channel></rss>\n")


def stamp(day):
    noon = datetime.datetime.combine(day, datetime.time(12), datetime.timezone.utc)
    return email.utils.format_datetime(noon)
