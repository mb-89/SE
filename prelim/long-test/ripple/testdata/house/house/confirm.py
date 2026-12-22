"""confirm.csv: who has to confirm that they read a page."""
# serves: D15, R43, R44, R45
import csv
import io
import os

from . import source

AGAIN = 365


def write(site, out, today):
    path = os.path.join(os.path.dirname(site[0].folder), "read.csv") if site else ""
    if not os.path.exists(path):
        return
    with open(path, encoding="utf-8", newline="") as f:
        read = [(r["person"], r["page"], source.day(r["day"])) for r in csv.DictReader(f)]
    must = {p.name: p for p in site if p.fields.get("confirm", "").lower() == "yes" and p.status == "final"}
    table = io.StringIO()
    rows = csv.writer(table, lineterminator="\n")
    rows.writerow(["person", "page", "why"])
    for person in sorted({r[0] for r in read}):
        for name, page in sorted(must.items()):
            last = max((d for p, n, d in read if p == person and n == name and d), default=None)
            if last is None:
                rows.writerow([person, name, "never read"])
            elif page.changed and last < page.changed:
                rows.writerow([person, name, "changed since"])
            elif (today - last).days > AGAIN:
                rows.writerow([person, name, "once more"])
    source.put(out, "confirm.csv", table.getvalue())
