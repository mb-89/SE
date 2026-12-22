"""speech/NAME.txt: a page as the phone reads it aloud while somebody drives."""
# serves: D18, R50, R51, R52
from docutils import nodes

from . import source

DIGITS = "zero one two three four five six seven eight nine".split()
CALL = [0, 8, 0, 0, 5, 5, 5, 0, 1, 0, 0]


def write(site, out, today):
    for page in site:
        if page.status in ("final",):
            source.put(out, f"speech/{page.name}.txt", spoken(page))


def spoken(page):
    lines = [page.title + "."]
    if page.checked:
        lines.append(f"Checked in {page.checked:%B} {page.checked.year}.")
    for title, section in page.sections():
        lines.append("Next: " + title + ".")
        lines.extend(p.astext().replace("\n", " ") for p in section.findall(nodes.paragraph))
    lines.append("In an emergency call " + " ".join(DIGITS[d] for d in CALL) + ".")
    return "\n".join(lines) + "\n"
