"""rota.csv: which page is checked in which month of the coming year."""
# serves: D16, R46, R47
import csv
import io

from . import source


def write(site, out, today):
    table = io.StringIO()
    rows = csv.writer(table, lineterminator="\n")
    rows.writerow(["month", "page", "by"])
    plan = []
    for page in site:
        if page.status == "final" and page.author:
            plan.append((turn(page.checked, today), page.name, page.author))
    for (year, month), name, author in sorted(plan):
        rows.writerow([f"{year}-{month:02}", name, "".join(w[0] for w in author.split())])
    source.put(out, "rota.csv", table.getvalue())


def turn(checked, today):
    """The next month in which the page has its turn; at the latest this one."""
    if checked is None:
        return today.year, today.month
    year, month = checked.year + 1, checked.month
    return max((year, month), (today.year, today.month))
