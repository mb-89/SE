"""labels.txt: the addresses to stick on the kits and the doors."""
# serves: D17, R48, R49
from . import source

HOST = "handbook.example.org"


def write(site, out, today):
    lines = []
    for page in site:
        if page.status == "draft":
            continue
        lines.append(f"{page.title.upper()[:28]:<28} {HOST}/{page.name}.html")
    source.put(out, "labels.txt", "\n".join(lines) + "\n")
