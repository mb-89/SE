#!/usr/bin/env python3
# traces: F54.e
"""Score element structures by Decoupling Level and propagation cost over the decision DSM.

Decoupling Level (Mo, Cai, Kazman, Xiao and Feng, ICSE 2016): a design rule hierarchy puts the most depended-on
modules in layer 1 and the modules nothing depends on in the last layer. Each upper-layer module scores
size/N x (1 - its dependents below / units below); each last-layer module scores size/N, with a penalty
1/log5(size) when it has more than 5 units. DL is the sum. Propagation cost (MacCormack, Rusnak and Baldwin):
share of unit pairs (x, y) where x depends on y directly or indirectly.

A candidate groups decisions into elements; design rules stay single units. An element that depends on itself
through others (a cycle) is one module, as in a design rule hierarchy.
Evenness (1 - Gini of the element sizes) leaves out infrastructure elements (the decisions listed under
"infrastructure" in candidates.yaml): infrastructure may be many small elements that everyone uses. M-score still
counts every element, so tangled infrastructure is still punished. Signal = sqrt(M x evenness).
Checks on chosen.yaml: fan-in per infrastructure element, counting users of the design rules it owns (used by fewer than two elements is a bad sign).
Input: decisions-dsm-agreed.yaml (or $DSM), candidates.yaml, chosen.yaml. Writes dl.json and prints a table.
"""
import json, math, os, sys, yaml
D = os.path.dirname(os.path.abspath(__file__))
dsm = yaml.safe_load(open(os.path.join(D, os.environ.get('DSM', 'decisions-dsm-agreed.yaml'))))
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
    # M-score (Pisch, Cai, Kazman, Lefever and Fang, ESEM 2024): size penalty in every layer, cross-layer
    # dependency density and inner density instead of DL's last-layer-only penalty.
    ms = 0.0
    for c, us in M.items():
        size = len(us)
        sp = 1 / math.log(size, 5) if size >= 5 else 1
        lower = [u for x in G if layer[x] > layer[c] for u in M[x]]
        if layer[c] == last or not lower:
            clddp = 0
        else:
            edges = sum(1 for u in lower for v in dep[u] if v in us)
            clddp = edges / (len(lower) * size)
        imcp = sum(1 for u in us for v in dep[u] if v in us) / ((size - 1) * size) if size >= 5 else 0
        ms += size / N * sp * (1 - clddp) * (1 - imcp)
    cyc = [sorted(us) for c, us in M.items() if sum(1 for m in mods if comp[m] == c) > 1]
    return {'M': round(ms, 3), 'DL': round(dl, 3), 'modules': len(M), 'layers': len(set(layer.values())),
            'largest': max(len(us) for us in M.values()), 'merged by cycles': cyc}

def balance(sizes, mu=7, top=None):
    """Component balance after Bouwers, Correia, van Deursen and Visser (WICSA 2011): system breakdown (1 at mu
    components, falling linearly to 0 at 1 and at top) times size uniformity (1 - Gini of the sizes)."""
    n = len(sizes); top = top or 3 * mu
    sb = 0 if n <= 1 or n >= top else ((n - 1) / (mu - 1) if n <= mu else (top - n) / (top - mu))
    xs = sorted(sizes); tot = sum(xs)
    gini = sum((2 * (i + 1) - n - 1) * x for i, x in enumerate(xs)) / (n * tot) if n > 1 and tot else 0
    return round(sb * (1 - gini), 3)

if __name__ == '__main__':
    cands = yaml.safe_load(open(os.path.join(D, 'candidates.yaml')))
    infra = set(cands.pop('infrastructure', []))
    def even(sizes):
        xs = sorted(sizes); n = len(xs); tot = sum(xs)
        return 1 - (sum((2 * (i + 1) - n - 1) * x for i, x in enumerate(xs)) / (n * tot) if n > 1 and tot else 0)
    decs = set(dsm['deps'])
    res = {'propagation cost': round(pc(), 3), 'units': N, 'candidates': {}}
    for name, c in cands.items():
        flat = [u for g in c['groups'] for u in g]
        assert sorted(flat) == sorted(decs), (name, sorted(decs - set(flat)), sorted(set(flat) - decs))
        r = score(c['groups'])
        r['balance'] = balance([len(g) for g in c['groups']])
        r['evenness'] = round(even([len(g) for g in c['groups'] if not set(g) <= infra]), 3)
        r['signal'] = round(math.sqrt(r['M'] * r['evenness']), 3)
        res['candidates'][name] = {**r, 'why': c['why']}
    json.dump(res, open(os.path.join(D, 'dl.json'), 'w'), indent=1, ensure_ascii=False)
    print('propagation cost', res['propagation cost'], 'over', N, 'units')
    for k, v in res['candidates'].items():
        print(f"{k:40} M {v['M']:.3f}  even {v['evenness']:.3f}  signal {v['signal']:.3f}  bal {v['balance']:.3f}  DL {v['DL']:.3f}  modules {v['modules']:3}  layers {v['layers']}  largest {v['largest']}  cycles {len(v['merged by cycles'])}")

    ch = yaml.safe_load(open(os.path.join(D, 'chosen.yaml')))
    el = {x: e['element'] for e in ch['elements'] for x in e['decisions']}
    print('fan-in per infrastructure element (chosen):')
    for e in ch['elements']:
        if e['layer'] != 'Infrastructure': continue
        mine = set(e['decisions']) | set(e.get('owns', []))  # its decisions and the design rules it owns (its port)
        users = sorted({el[x] for x, ys in dsm['deps'].items() for y in ys if y in mine and el[x] != e['element']})
        print(f"  {e['element']:16} {len(users)}  {', '.join(users)}{'  <- bad sign' if len(users) < 2 else ''}")
