# Readable picture of the clustering study: modules as boxes, the narrow message types between them as labelled lines.
import json, math, html
exec(open("cluster2.py").read().split("CASES = [")[0])  # reuse build, score, best
DT = {"log", "request", "answer", "item", "settings", "finding"}
ids, S, rd = build(DT)
clusters = best(ids, S)
CL_NAMES = {"d2": "Agent runtime", "d1": "Cockpit", "c6": "Quality gate", "d3": "Merge queue"}
def nm(g):
    for k, v in CL_NAMES.items():
        if k in g: return v
    return name[g[0]] if len(g) == 1 else "group"
SUBJ_N = ["Person and pages", "Agent binding", "Record and state", "Installation", "Process engine", "Settings and guards", "Checks, trace, tests", "Landing and flow", "Learning"]
subj = [[x for x in s if x in ids] for s in SUBJ]
def links(groups):
    gi = {x: k for k, g in enumerate(groups) for x in g}; L = {}
    for f in F:
        for t in f["pub"]:
            if t in DT: continue
            for r in F:
                if r["id"] != f["id"] and t in r["sub"] and gi[f["id"]] != gi[r["id"]]:
                    k = tuple(sorted((gi[f["id"]], gi[r["id"]]))); L.setdefault(k, set()).add(t)
    return L
def panel(groups, names, title, x0, sc, fixed=None):
    n = len(groups); cx, cy, R = x0 + 400, 480, 300; pos = []
    for i in range(n):
        a = -math.pi / 2 + 2 * math.pi * i / n; pos.append((cx + R * math.cos(a), cy + R * math.sin(a)))
    if fixed: pos = [(x0 + x, y) for x, y in fixed]
    o = [f'<text x="{x0+20}" y="60" font-size="22" font-weight="700">{html.escape(title)}</text>',
         f'<text x="{x0+20}" y="88" font-size="15" fill="#475569">{html.escape(sc)}</text>']
    L = links(groups)
    for (i, j), ts in L.items():
        (x1, y1), (x2, y2) = pos[i], pos[j]
        o.append(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="#94a3b8" stroke-width="{1+1.5*len(ts)}"/>')
        mx, my = (x1 + x2) / 2, (y1 + y2) / 2; lab = ", ".join(sorted(ts))
        o.append(f'<rect x="{mx-4*len(lab)-4}" y="{my-10}" width="{8*len(lab)+8}" height="18" rx="4" fill="white" opacity=".9"/><text x="{mx}" y="{my+4}" font-size="12" text-anchor="middle" fill="#334155">{html.escape(lab)}</text>')
    for (x, y), g, t in zip(pos, groups, names):
        h = 34 + 17 * len(g); w = 210
        o.append(f'<rect x="{x-w/2}" y="{y-h/2}" width="{w}" height="{h}" rx="10" fill="#eff6ff" stroke="#2563eb" stroke-width="1.5"/>')
        o.append(f'<text x="{x}" y="{y-h/2+20}" font-size="14" font-weight="700" text-anchor="middle">{html.escape(t)}</text>')
        for k, f in enumerate(g):
            o.append(f'<text x="{x}" y="{y-h/2+38+17*k}" font-size="12.5" text-anchor="middle" fill="#1e293b">{f.upper()} {html.escape(name[f])}</text>')
    return o, len(L), sum(len(v) for v in L.values())
qs, ins = score(ids, S, subj); qc, inc = score(ids, S, clusters)
p1, n1, t1 = panel(subj, SUBJ_N, "Your subject rows", 0, f"ties inside a group: {ins:.0%} · modularity {qs}")
big = [g for g in clusters if len(g) > 1]; small = [g for g in clusters if len(g) == 1]
clusters = big + small
fixed = [(380, 230), (680, 230), (680, 700), (380, 700)][:len(big)] + [(115, 300 + 150 * k) for k in range(len(small))]
p2, n2, t2 = panel(clusters, [nm(g) for g in clusters], "Clusters computed from the ties", 800, f"ties inside a group: {inc:.0%} · modularity {qc}", fixed)
svg = ['<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="980" font-family="Segoe UI, Arial, sans-serif">',
       '<rect width="1600" height="980" fill="white"/>',
       '<rect x="20" y="900" width="1560" height="60" rx="8" fill="#fef3c7" stroke="#d97706"/>',
       '<text x="40" y="926" font-size="15" font-weight="700">Design rules (the bus): request, answer, item, settings, finding, log</text>',
       '<text x="40" y="948" font-size="13" fill="#334155">Every module may read and write these through the hub. They are fixed early and tested as contracts, so they are left out of the clustering. Lines show only the other message types.</text>',
       '<line x1="800" y1="40" x2="800" y2="880" stroke="#e2e8f0" stroke-width="2"/>'] + p1 + p2 + ['</svg>']
open("cluster-map.svg", "w").write("\n".join(svg))
open("cluster-map.html", "w").write('<html><body style="margin:0">' + "\n".join(svg) + "</body></html>")
print("subject: links", n1, "type crossings", t1, "| clusters: links", n2, "type crossings", t2)
