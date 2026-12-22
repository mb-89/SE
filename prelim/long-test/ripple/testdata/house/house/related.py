"""related.json: for each page, the three that share the most words with it."""
# serves: D21, R57, R58
import json

from . import search, source


def write(site, out, today):
    words = {p.name: set(search.words(p)) for p in site if p.status not in ("draft", "retired")}
    near = {}
    for name, mine in words.items():
        others = sorted(((len(mine & w), n) for n, w in words.items() if n != name), key=lambda x: (-x[0], x[1]))
        near[name] = [n for shared, n in others[:3] if shared]
    source.put(out, "related.json", json.dumps(near, indent=1) + "\n")
