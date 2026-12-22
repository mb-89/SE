"""The tables of the long test: table.py ROOT."""
import collections, glob, json, os, re, sys

root = sys.argv[1]
ARMS = ["plain", "sentence", "method", "se"]
runs = {}
for f in sorted(glob.glob(root + "/*/log.jsonl")):
    arm, n = os.path.basename(os.path.dirname(f)).split("-")
    runs.setdefault(arm, {})[n] = [json.loads(l) for l in open(f)]


def of(row):
    return f"{len(row['first'] or [])}f {row['sendbacks']}s {len(row['broken'])}b {row['dollars']:.2f}"


print("per change, each run: faults at the first try, send-backs, old checks broken, dollars")
for c in range(10):
    print(c, *[f"{a}: " + " / ".join(of(r[c]) if c < len(r) and "broken" in r[c] else "-" for r in runs.get(a, {}).values()) for a in ARMS], sep=" | ")
print("\nper chain")
for a in ARMS:
    for n, r in runs.get(a, {}).items():
        s = lambda k: sum(x[k] for x in r)
        z = r[-1]["size"]
        print(a, n, f"changes {len(r)}", f"first faults {sum(len(x.get('first') or []) for x in r)}", f"send-backs {s('sendbacks')}", f"asks {s('asks')}",
              f"broken {sum(len(x.get('broken', [])) for x in r)}", f"left {r[-1]['left']}", f"${s('dollars'):.2f}", f"{s('seconds'):.0f} s", f"out {s('out') / 1000:.0f}k",
              f"read {s('read')} written {s('written')}", f"code {z['code']} test {z['test']} doc {z['doc']}", sep=" | ")
print("\nsessions of the changes 1 to 9 that opened a record (by tool calls that name it)")
for a in ARMS:
    for n in runs.get(a, {}):
        seen = collections.Counter()
        for c in range(1, 10):
            names = set()
            for f in glob.glob(f"{root}/{a}-{n}/c{c}-t*.jsonl"):
                for l in open(f):
                    if '"tool_use"' not in l:
                        continue
                    for b in (json.loads(l).get("message") or {}).get("content") or []:
                        if isinstance(b, dict) and b.get("type") == "tool_use":
                            t = json.dumps(b["input"])
                            if b["name"] in ("Read", "Grep") or b["name"] == "Bash" and re.search(r"\b(cat|sed -n|head|tail|grep)\b", t):
                                names |= {m for m in re.findall(r"[\w-]+\.md|git log|git show", t)}
                                if re.search(r"docs/\*|docs/?[ ;\"]", t):
                                    names.add("docs/*")
            seen.update(names)
        print(a, n, dict(seen.most_common(9)))
