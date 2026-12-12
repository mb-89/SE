# 4.1: cluster the function DSM and compare the clusters with the subject rows of 4.4.
# Two functions are joined when one puts a message type that the other takes. A type read by many functions says
# little about who belongs together, so each join is weighted 1 / (readers of that type). `log` is left out (everyone).
import json, itertools, html
m = json.load(open("model.json"))
F = [f for f in m["functions"] if f["kind"] != "hub"]
ids = [f["id"] for f in F]
readers = {}
for f in F:
    for t in f["sub"]:
        if t != "*": readers.setdefault(t, set()).add(f["id"])
W = {(a, b): 0.0 for a in ids for b in ids}
T = {(a, b): [] for a in ids for b in ids}
for f in F:
    for t in f["pub"]:
        if t == "log": continue
        for r in readers.get(t, ()):
            if r != f["id"]:
                W[(f["id"], r)] += 1 / len(readers[t]); T[(f["id"], r)].append(t)
S = {(a, b): W[(a, b)] + W[(b, a)] for a in ids for b in ids}  # undirected
total = sum(S[(a, b)] for a, b in itertools.combinations(ids, 2))
deg = {a: sum(S[(a, b)] for b in ids if b != a) for a in ids}
def Q(groups):  # Newman modularity
    return sum(S[(a, b)] / total - deg[a] * deg[b] / (2 * total) ** 2 * 2 for g in groups for a, b in itertools.combinations(g, 2)) \
        - sum(deg[a] ** 2 / (2 * total) ** 2 for g in groups for a in g)
def inside(groups):
    return sum(S[(a, b)] for g in groups for a, b in itertools.combinations(g, 2)) / total
# greedy agglomeration on modularity, then single moves until no gain
groups = [[a] for a in ids]
while True:
    best = None
    for i, j in itertools.combinations(range(len(groups)), 2):
        g = [x for k, x in enumerate(groups) if k not in (i, j)] + [groups[i] + groups[j]]
        q = Q(g)
        if best is None or q > best[0]: best = (q, g)
    if best[0] <= Q(groups) + 1e-12: break
    groups = best[1]
moved = True
while moved:
    moved = False
    for a in ids:
        src = next(g for g in groups if a in g)
        for dst in groups:
            if dst is src: continue
            trial = [[x for x in g if x != a] + ([a] if g is dst else []) for g in groups]
            trial = [g for g in trial if g]
            if Q(trial) > Q(groups) + 1e-9:
                groups, moved = trial, True; break
        if moved: break
name = {f["id"]: f["name"] for f in F}
SUBJ = [["d1", "d5", "c14"], ["d2"], ["d3", "c1"], ["d4"], ["c2", "c3", "c5"], ["c4", "c7"], ["c6", "c8", "c9"], ["c10", "c11", "c12"], ["c13", "d6"]]
SUBJ_NAMES = ["2 Person and pages", "3 Agent binding", "4 Record and state", "5 Installation", "6 Process engine", "7 Settings and guards", "8 Checks, trace and tests", "9 Landing and flow", "10 Learning"]
groups.sort(key=lambda g: min(ids.index(x) for x in g))
res = {"subject": {"Q": round(Q(SUBJ), 3), "inside": round(inside(SUBJ), 3), "groups": SUBJ},
       "clusters": {"Q": round(Q(groups), 3), "inside": round(inside(groups), 3), "groups": groups}}
json.dump(res, open("cluster.json", "w"), indent=1)
print(json.dumps({k: (v["Q"], v["inside"]) for k, v in res.items()}))
for g in groups:
    rows = sorted({n for n, s in zip(SUBJ_NAMES, SUBJ) for x in g if x in s}, key=SUBJ_NAMES.index)
    print([f"{x.upper()} {name[x]}" for x in g], "<- rows", rows)
# picture: the DSM ordered both ways
def grid(order, gs, title, stats):
    gi = {x: k for k, g in enumerate(gs) for x in g}
    mx = max(S.values())
    h = [f'<div class="p"><h2>{html.escape(title)}</h2><p>{stats}</p><table><tr><td></td>' + "".join(f'<td class="h">{x.upper()}</td>' for x in order) + "</tr>"]
    for a in order:
        h.append(f'<tr><td class="h l">{a.upper()} {html.escape(name[a])}</td>')
        for b in order:
            v = S[(a, b)] if a != b else 0
            same = gi[a] == gi[b]
            shade = int(255 - 200 * (v / mx)) if v else 255
            border = "2px solid #0f172a" if same else "1px solid #e2e8f0"
            bg = f"rgb({shade},{shade},255)" if v else ("#f1f5f9" if same else "white")
            h.append(f'<td style="background:{bg};outline:{"1px solid #94a3b8" if same else "none"}" title="{", ".join(T[(a,b)]+T[(b,a)])}"></td>')
        h.append("</tr>")
    return "".join(h) + "</table></div>"
o1 = [x for g in SUBJ for x in g]; o2 = [x for g in groups for x in g]
page = ('<html><head><meta charset="utf-8"><style>body{font-family:Segoe UI,Arial,sans-serif;margin:20px;color:#0f172a}'
        '.p{display:inline-block;vertical-align:top;margin-right:30px}table{border-collapse:collapse}td{width:18px;height:18px;padding:0;font-size:10px}'
        'td.h{width:auto;padding:0 3px;color:#334155}td.l{text-align:right;white-space:nowrap}h2{font-size:16px;margin:0}p{font-size:12px;color:#475569;margin:2px 0 8px}</style></head><body>'
        '<h1 style="font-size:20px">Function DSM ordered two ways</h1><p>Darker cell = stronger tie (message types shared, weighted by how few functions read them). Grey band = same group.</p>'
        + grid(o1, SUBJ, "By subject (the rows of 4.4)", f'Ties inside groups: {res["subject"]["inside"]:.0%} · modularity {res["subject"]["Q"]}')
        + grid(o2, groups, "By clustering", f'Ties inside groups: {res["clusters"]["inside"]:.0%} · modularity {res["clusters"]["Q"]}')
        + "</body></html>")
open("cluster.html", "w").write(page)
