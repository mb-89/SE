"""sitemap.xml: the addresses for the search engines."""
# serves: D5, R13, R14
from . import source

ADDRESS = "https://handbook.example.org/"


def write(site, out, today):
    lines = ['<?xml version="1.0" encoding="UTF-8"?>', '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">']
    for page in site:
        if page.status != "draft" and page.status != "retired":
            last = f"<lastmod>{page.changed:%Y-%m-%d}</lastmod>" if page.changed else ""
            lines.append(f"<url><loc>{ADDRESS}{page.name}.html</loc>{last}</url>")
    source.put(out, "sitemap.xml", "\n".join(lines + ["</urlset>"]) + "\n")
