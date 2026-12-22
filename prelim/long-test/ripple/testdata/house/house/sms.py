"""sms.txt: the short message to all phones when a page goes."""
# serves: D20, R55, R56
from . import source


def write(site, out, today):
    lines = []
    for page in site:
        if page.status == "retired" and page.since == today:
            lines.append(f"Do not use any more: {page.title}. {page.reason}"[:140] + " Tel 08005550100")
    source.put(out, "sms.txt", "".join(l + "\n" for l in lines))
