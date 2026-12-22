"""The letter of the week, as plain text for the mail."""
# serves: D10, R27, R28, R29, R30
import datetime

from docutils import nodes

WEEK = datetime.timedelta(days=7)


def text(site, today):
    new, gone, due = [], [], []
    for page in site:
        if page.status == "final" and page.changed and today - WEEK < page.changed <= today:
            new.append(f"* {page.title}, checked on {written(page.checked or page.changed)}\n  {first_words(page)}")
        if page.status == "retired" and page.since and today - WEEK < page.since <= today:
            gone.append(f"* {page.title}: {page.reason}")
        if page.status == "final" and page.checked and age(page.checked, today) >= 11:
            due.append(f"* {page.title} ({initials(page.author)})")
    parts = ["Hello,"]
    for head, lines in (("New this week:", new), ("Please do not use any more:", gone), ("Please check soon:", due)):
        if lines:
            parts.append(head + "\n" + "\n".join(lines))
    if len(parts) == 1:
        parts.append("Nothing changed this week.")
    return "\n\n".join(parts + ["Emergency line, day and night: +49 800 5550100"])


def written(day):
    return day.strftime("%d %B %Y").lstrip("0")


def age(first, today):
    """Whole months."""
    n = (today.year - first.year) * 12 + today.month - first.month
    return n - 1 if today.day < first.day else n


def first_words(page):
    for title, section in page.sections():
        if title.startswith("Internal:"):
            continue
        for p in section.findall(nodes.paragraph):
            return " ".join(p.astext().split()[:20])
    return ""


def initials(name):
    return "".join(w[0] + "." for w in name.split())
