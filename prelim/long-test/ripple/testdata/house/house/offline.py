"""offline.json: what the phone keeps for a cellar with no network."""
# serves: D13, R38, R39, R40
import json
import time

from . import source

YEAR = 31536000


def write(site, out, today):
    now = seconds(today)
    files = []
    for page in site:
        if page.status == "draft":
            continue
        entry = {"file": page.name + ".html"}
        if page.status != "retired" and page.checked:
            entry["keep"] = max(0, seconds(page.checked) + YEAR - now)
        else:
            entry["keep"] = 0
        files.append(entry)
    files.append({"file": "line.vcf", "keep": YEAR})
    source.put(out, "offline.json", json.dumps({"files": files}, indent=1) + "\n")


def seconds(day):
    return int(time.mktime(day.timetuple()) // 86400) * 86400
