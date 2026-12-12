#!/usr/bin/env python3
"""5.5 steps 1-4: seed one element per option of W, derive the element DSM, propose clusters, measure.

Inputs: ch4/i2/v2/model.json (functions and typed flows), dmm.json (each facet's option -> the functions it realizes),
../walk.json (W's options), ../records.json (decisions). The design-rule types of Gate 4 (request, answer, item,
settings, finding) and log are the bus: they are taken out before clustering, as in the 4.1 study.
Writes elements.json and elements.md.
"""
import json, os, sys, itertools
D = os.path.dirname(os.path.abspath(__file__)); I2 = os.path.dirname(D); R = os.path.dirname(os.path.dirname(I2))
sys.path.insert(0, os.path.join(R, 'ch4', 'i2', 'v2'))
cwd = os.getcwd(); os.chdir(os.path.join(R, 'ch4', 'i2', 'v2'))
import cluster2 as c  # build(), score(), best() of the 4.1 study
os.chdir(cwd)
BUS = {'log', 'request', 'answer', 'item', 'settings', 'finding'}
m = json.load(open(os.path.join(R, 'ch4', 'i2', 'v2', 'model.json')))
fn = {f['id']: f for f in m['functions'] if f['kind'] != 'hub'}
dmm = json.load(open(os.path.join(D, 'dmm.json')))
walk = json.load(open(os.path.join(I2, 'walk.json')))

# Step 2: function DSM (weighted as in 4.1), then option DSM = DMM^T . F . DMM, plus a tie for a shared function.
ids, S, rd = c.build(BUS)
F = {}
for (a, b), w in S.items():
    F[(a, b)] = F[(b, a)] = w
opts = list(dmm)
O = {}
for x, y in itertools.combinations(opts, 2):
    w = sum(F.get((a, b), 0) for a in dmm[x] for b in dmm[y]) + sum(1 for a in dmm[x] if a in dmm[y])
    if w:
        O[(x, y)] = w

# Step 3: propose clusters over the option DSM (the 4.1 greedy modularity with refinement).
groups = c.best(opts, O)
q, inside = c.score(opts, O, groups)
# Candidate structures to compare: the tool's proposal, the Gate 4 modules, and the agent's moves (moves.json).
mv = json.load(open(os.path.join(D, 'moves.json'))) if os.path.exists(os.path.join(D, 'moves.json')) else {}
cands = {'tool': groups, **{k: v['groups'] for k, v in mv.items()}}
def summary(gs):
    gi_ = {o: k for k, g in enumerate(gs) for o in g}
    fg = {}
    for k, g in enumerate(gs):
        for o in g:
            for f in dmm[o]:
                fg.setdefault(f, set()).add(k)
    cut = sorted(f for f, ks in fg.items() if len(ks) > 1)
    ef = [set(f for o in g for f in dmm[o]) for g in gs]
    links = set()
    for a, A in enumerate(ef):
        for b, B in enumerate(ef):
            if a != b:
                for t in {t for f in A - B for t in fn[f]['pub'] if t not in BUS}:
                    if any(t in fn[x]['sub'] for x in B - A):
                        links.add((a, b, t))
    pairs = {(a, b) for a, b, t in links}
    loops = sorted({tuple(sorted(p)) for p in pairs if (p[1], p[0]) in pairs})
    big = max(len(g) for g in gs)
    return {'elements': len(gs), 'Q': c.score(opts, O, gs)[0], 'narrow links': len(links), 'loops': len(loops),
            'functions cut': len(cut), 'largest (options)': big}
table = {k: summary(v) for k, v in cands.items()}

# Step 4: measure each element.
def fns(g):
    return sorted({f for o in g for f in dmm[o]})
gi = {o: k for k, g in enumerate(groups) for o in g}
fgroup = {}
for k, g in enumerate(groups):
    for f in fns(g):
        fgroup.setdefault(f, set()).add(k)
els = []
for k, g in enumerate(groups):
    mine = set(fns(g))
    out_types = sorted({t for f in mine for t in fn[f]['pub'] if t not in BUS
                        for r in fn.values() if t in r['sub'] and r['id'] not in mine})
    in_types = sorted({t for f in mine for t in fn[f]['sub'] if t not in BUS and t != '*'
                       for p in fn.values() if t in p['pub'] and p['id'] not in mine})
    bus = sorted({t for f in mine for t in fn[f]['pub'] + fn[f]['sub'] if t in BUS})
    shared_fns = sorted(f for f in mine if len(fgroup[f]) > 1)
    crossing = len(out_types) + len(in_types)
    els.append({'element': k + 1, 'options': {o: walk[o]['pick'] for o in g}, 'functions': {f: fn[f]['name'] for f in sorted(mine)},
                'narrow_out': out_types, 'narrow_in': in_types, 'bus': bus, 'crossing': crossing,
                'depth': round(len(mine) / crossing, 2) if crossing else None,
                'shared_functions': shared_fns, 'decisions': len(g)})
# Loops between elements over narrow types.
edges = set()
for a in els:
    for b in els:
        if a is not b and set(a['narrow_out']) & set(b['narrow_in']) and set(a['functions']) - set(b['functions']):
            for t in set(a['narrow_out']) & set(b['narrow_in']):
                if any(t in fn[f]['sub'] for f in b['functions']) and any(t in fn[f]['pub'] for f in a['functions']):
                    edges.add((a['element'], b['element']))
loops = sorted({tuple(sorted(e)) for e in edges if (e[1], e[0]) in edges})
json.dump({'candidates': table, 'q': q, 'inside': inside, 'elements': els, 'edges': sorted(edges), 'loops': loops},
          open(os.path.join(D, 'elements.json'), 'w'), indent=1, ensure_ascii=False)
print(json.dumps(table, indent=0)); print(f'Q {q}, ties inside {inside}, {len(groups)} elements; loops {loops}')
for e in els:
    print(e['element'], list(e['functions'].values()), '| out', e['narrow_out'], '| in', e['narrow_in'], '| depth', e['depth'],
          '| shared', e['shared_functions'], '|', list(e['options']))
