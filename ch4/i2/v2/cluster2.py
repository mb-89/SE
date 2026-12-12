# 4.1 clustering study: what the DSM says once the buses are taken out (Baldwin and Clark's design rules;
# Sharman and Yassine's bus elements). Same weighting as cluster.py: a join counts 1 / (readers of its type).
import json, itertools
m = json.load(open("model.json"))
F = [f for f in m["functions"] if f["kind"] != "hub"]
name = {f["id"]: f["name"] for f in F}
SUBJ = [["d1","d5","c14"],["d2"],["d3","c1"],["d4"],["c2","c3","c5"],["c4","c7"],["c6","c8","c9"],["c10","c11","c12"],["c13","d6"]]
def build(drop_types, drop_fns=()):
    ids = [f["id"] for f in F if f["id"] not in drop_fns]
    rd = {}
    for f in F:
        if f["id"] in drop_fns: continue
        for t in f["sub"]:
            if t not in drop_types and t != "*": rd.setdefault(t, set()).add(f["id"])
    S = {}
    for f in F:
        if f["id"] in drop_fns: continue
        for t in f["pub"]:
            if t in drop_types: continue
            for r in rd.get(t, ()):
                if r != f["id"]:
                    k = tuple(sorted((f["id"], r))); S[k] = S.get(k, 0) + 1 / len(rd[t])
    return ids, S, rd
def score(ids, S, groups):
    tot = sum(S.values()) or 1; deg = {a: 0 for a in ids}
    for (a, b), w in S.items(): deg[a] += w; deg[b] += w
    gi = {x: k for k, g in enumerate(groups) for x in g}
    q = sum(w for (a, b), w in S.items() if gi[a] == gi[b]) / tot - sum((sum(deg[x] for x in g) / (2 * tot)) ** 2 for g in groups)
    inside = sum(w for (a, b), w in S.items() if gi[a] == gi[b]) / tot
    return round(q, 3), round(inside, 2)
def best(ids, S):
    groups = [[a] for a in ids]
    while True:
        cand = max(([x for k, x in enumerate(groups) if k not in (i, j)] + [groups[i] + groups[j]] for i, j in itertools.combinations(range(len(groups)), 2)), key=lambda g: score(ids, S, g)[0], default=None)
        if cand is None or score(ids, S, cand)[0] <= score(ids, S, groups)[0]: break
        groups = cand
    improved = True
    while improved:
        improved = False
        for a in ids:
            for d in range(len(groups)):
                if a in groups[d]: continue
                t = [[x for x in g if x != a] + ([a] if k == d and a not in g else []) for k, g in enumerate(groups)]
                t = [g for g in t if g]
                if score(ids, S, t)[0] > score(ids, S, groups)[0] + 1e-9: groups, improved = t, True; break
            if improved: break
    return sorted(groups, key=len, reverse=True)
def crossing(groups, drop_types, drop_fns=()):
    gi = {x: k for k, g in enumerate(groups) for x in g}; out = set()
    for f in F:
        if f["id"] in drop_fns: continue
        for t in f["pub"]:
            if t in drop_types: continue
            for r in F:
                if r["id"] in drop_fns or r["id"] == f["id"]: continue
                if t in r["sub"] and gi[f["id"]] != gi[r["id"]]: out.add(t)
    return sorted(out)
CASES = [
 ("0 As modelled", set(["log"]), ()),
 ("1 Ask-and-answer is a bus", {"log", "request", "answer"}, ()),
 ("2 Shared records are design rules too", {"log", "request", "answer", "item", "settings", "finding"}, ()),
]
res = []
for label, dt, dfn in CASES:
    ids, S, rd = build(dt, dfn)
    g = best(ids, S); subj = [[x for x in s if x in ids] for s in SUBJ]; subj = [s for s in subj if s]
    lonely = [x for x in ids if not any(x in k for k in S)]
    r = {"case": label, "bus_types": sorted(dt - {"log"}), "subject": score(ids, S, subj), "clusters": score(ids, S, g),
         "groups": [[f"{x.upper()} {name[x]}" for x in gg] for gg in g], "untied": lonely,
         "crossing_subject": crossing(subj, dt, dfn), "crossing_clusters": crossing(g, dt, dfn)}
    res.append(r)
    print(json.dumps({k: r[k] for k in ("case", "subject", "clusters", "untied", "crossing_subject", "crossing_clusters")}))
    for gg in r["groups"]: print("   ", gg)
json.dump(res, open("cluster2.json", "w"), indent=1)
