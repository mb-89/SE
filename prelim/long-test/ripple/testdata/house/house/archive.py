"""archive/: what was valid when, for the auditor."""
# serves: D9, R23, R24, R25, R26
import csv
import io

from . import source

KEEP = 12


def write(site, out, today):
    table = io.StringIO()
    rows = csv.writer(table, lineterminator="\n")
    rows.writerow(["page", "title", "author", "state", "checked", "since", "reason"])
    for page in site:
        if page.status == "retired" and page.since and months(page.since, today) > KEEP:
            continue
        rows.writerow([page.name, page.title, page.author, page.status, page.checked or "", page.since or "", page.reason])
        source.put(out, f"archive/{page.name}.txt", page.text)
    source.put(out, "archive/pages.csv", table.getvalue())


def months(first, last):
    return (last.year - first.year) * 12 + last.month - first.month - (last.day < first.day)
