#!/usr/bin/env python3
"""Score element structures by Decoupling Level and propagation cost over the decision DSM.

Decoupling Level (Mo, Cai, Kazman, Xiao and Feng, ICSE 2016): a design rule hierarchy puts the most depended-on
modules in layer 1 and the modules nothing depends on in the last layer. Each upper-layer module scores
size/N x (1 - its dependents below / units below); each last-layer module scores size/N, with a penalty
1/log5(size) when it has more than 5 units. DL is the sum. Propagation cost (MacCormack, Rusnak and Baldwin):
share of unit pairs (x, y) where x depends on y directly or indirectly.

A candidate groups decisions into elements; design rules stay single units. An element that depends on itself
through others (a cycle) is one module, as in a design rule hierarchy.
Input: decisions-dsm.json, candidates.json. Writes dl.json and prints a table.
"""
import json, math, os, sys
D = os.path.dirname(os.path.abspath(__file__))
dsm = json.load(open(os.path.join(D, 'decisions-dsm.json')))
units = list(dsm['rules']) + list(dsm['deps'])
dep = {u: set(dsm['deps'].get(u, [])) for u in units}
N = len(units)

def closure(g):
    out = {}
    for u in g:
        seen, st = set(), list(g[u])
        while st:
            v = st.pop()
            if v not in seen:
                seen.add(v); st.extend(g.get(v, ()))
        out[u] = seen
    return out

def pc():
    c = closure(dep)
    return sum(len(c[u] - {u}) for u in units) / (N * N)

def score(groups):
    """groups: list of lists of decision ids; every decision must appear once."""
    of = {}
    for k, g in enumerate(groups):
        for u in g:
            of[u] = f'E{k}'
    for u in units:
        of.setdefault(u, u)
    mods = {}
    for u in units:
        mods.setdefault(of[u], set()).add(u)
    mg = {m: {of[v] for u in us for v in dep[u]} - {m} for m, us in mods.items()}
    # Cycles between modules: merge strongly connected components (Tarjan).
    idx, low, on, st, comp, n = {}, {}, set(), [], {}, [0]
    def tarjan(v):
        idx[v] = low[v] = n[0]; n[0] += 1; st.append(v); on.add(v)
        for w in mg[v]:
            if w not in idx:
                tarjan(w); low[v] = min(low[v], low[w])
            elif w in on:
                low[v] = min(low[v], idx[w])
        if low[v] == idx[v]:
            while True:
                w = st.pop(); on.discard(w); comp[w] = v
                if w == v:
                    break
    sys.setrecursionlimit(10000)
    for v in mg:
        if v not in idx:
            tarjan(v)
    M = {}
    for m, us in mods.items():
        M.setdefault(comp[m], set()).update(us)
    G = {c: {comp[w] for m in mods if comp[m] == c for w in mg[m]} - {c} for c in M}
    dependents = {c: set() for c in G}
    for c, ds in G.items():
        for d in ds:
            dependents[d].add(c)
    layer = {}
    def lay(c):
        if c not in layer:
            layer[c] = 1 + max((lay(d) for d in G[c]), default=0)
        return layer[c]
    for c in G:
        lay(c)
    last = max(layer.values()) + 1
    for c in G:
        if not dependents[c]:
            layer[c] = last
    rev = closure({c: dependents[c] for c in G})  # who depends on c, directly or not
    dl = 0.0
    for c, us in M.items():
        size = len(us)
        if layer[c] == last:
            dl += size / N * (1 if size <= 5 else 1 / math.log(size, 5))
        else:
            below = sum(len(M[x]) for x in G if layer[x] > layer[c])
            deps = sum(len(M[x]) for x in rev[c])
            dl += size / N * (1 - deps / below) if below else size / N
    cyc = [sorted(us) for c, us in M.items() if sum(1 for m in mods if comp[m] == c) > 1]
    return {'DL': round(dl, 3), 'modules': len(M), 'layers': len(set(layer.values())),
            'largest': max(len(us) for us in M.values()), 'merged by cycles': cyc}

if __name__ == '__main__':
    cands = json.load(open(os.path.join(D, 'candidates.json')))
    decs = set(dsm['deps'])
    res = {'propagation cost': round(pc(), 3), 'units': N, 'candidates': {}}
    for name, c in cands.items():
        flat = [u for g in c['groups'] for u in g]
        assert sorted(flat) == sorted(decs), (name, sorted(decs - set(flat)), sorted(set(flat) - decs))
        res['candidates'][name] = {**score(c['groups']), 'why': c['why']}
    json.dump(res, open(os.path.join(D, 'dl.json'), 'w'), indent=1, ensure_ascii=False)
    print('propagation cost', res['propagation cost'], 'over', N, 'units')
    for k, v in res['candidates'].items():
        print(f"{k:28} DL {v['DL']:.3f}  modules {v['modules']:3}  layers {v['layers']}  largest {v['largest']}  cycles {len(v['merged by cycles'])}")
