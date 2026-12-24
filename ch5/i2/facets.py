#!/usr/bin/env python3
# traces: F54.e
"""5.1 facet engine: best option per facet that fits the box.

Reads ch4/i2/box/box.yaml, ch5/i2/criteria.yaml and every ch5/i2/facets/g*.yaml (the fresh scorers' marks).
Scores each option as the sum of weight times mark against its facet's datum (line A's option), picks the best of
each facet, then resolves the box's excluded pairs and conditions by searching the top options of the facets they
touch, losing as little as possible. Prints the optimal line, conflicts, close facets and ties; writes optimal.json.
Same input, same output.
"""
import glob, itertools, json, os, yaml
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
D = os.path.join(ROOT, 'ch5', 'i2')
box = yaml.safe_load(open(os.path.join(ROOT, 'ch4', 'i2', 'box', 'box.yaml')))
W = {c['name']: c['weight'] for c in yaml.safe_load(open(os.path.join(D, 'criteria.yaml')))}
facets = {name.split()[0]: (mod, name, opts) for mod, fs in box['rows'] for name, opts in fs}
A = box['lines']['A Baseline: old SE on the hub']
marks = {}
for p in sorted(glob.glob(os.path.join(D, 'facets', 'g*.yaml'))):
    g = yaml.safe_load(open(p))
    for k, v in g.items():
        if k in facets: marks[k] = v
missing = sorted(set(facets) - set(marks))

def score(f, i):
    opt = facets[f][2][i]
    m = marks.get(f, {}).get(opt)
    if m is None and i == A[f]: return 0
    if m is None: raise SystemExit(f'{f}: no marks for option {opt!r}')
    return sum(W[c] * v['mark'] for c, v in m.items())

S = {f: [score(f, i) for i in range(len(facets[f][2]))] for f in marks}
def ident(label): return label.split()[0], label.split()[1]
cell = {(f, o.split()[0]): i for f, (_, _, os_) in facets.items() for i, o in enumerate(os_)}
X = [(cell[ident(a)], ident(a)[0], cell[ident(b)], ident(b)[0], why) for a, b, why in box['excluded']]
K = [(ident(c)[0], cell[ident(c)], need, why) for c, _, why, need in box['conditions']]

def fits(line):
    bad = []
    for ia, fa, ib, fb, why in X:
        if line.get(fa) == ia and line.get(fb) == ib: bad.append(why)
    for f, i, need, why in K:
        if line.get(f) == i and need:
            if need[1] is None or line.get(need[0]) != need[1]: bad.append(why)
    return bad

def rank(f): return sorted(range(len(S[f])), key=lambda i: (-S[f][i], i != A[f], i))  # a tie keeps what exists (dec-003)
best = {f: rank(f)[0] for f in S}
conflicts = fits(best)
line = dict(best)
if conflicts:
    touched = sorted({f for _, fa, _, fb, _ in X for f in (fa, fb)} | {f for f, _, _, _ in K} |
                     {n[0] for _, _, n, _ in K if n} & set(S))
    touched = [f for f in touched if f in S]
    choice = None
    for combo in itertools.product(*[rank(f)[:4] for f in touched]):
        cand = dict(best, **dict(zip(touched, combo)))
        if fits(cand): continue
        total = sum(S[f][cand[f]] for f in touched)
        if choice is None or total > choice[0]: choice = (total, cand)
    line = choice[1]
total = sum(S[f][line[f]] for f in S)
close, ties = [], []
for f in S:
    r = rank(f)
    if len(r) > 1:
        lead = S[f][r[0]] - S[f][r[1]]
        if lead == 0: ties.append(f)
        elif lead <= min(W.values()): close.append(f)
out = dict(missing=missing, total=total, datum_total=0,
           line={f: facets[f][2][line[f]] for f in S},
           changed_from_best={f: [facets[f][2][best[f]], facets[f][2][line[f]]] for f in S if best[f] != line[f]},
           conflicts_in_best=conflicts, close=close, ties=ties,
           scores={f: {facets[f][2][i]: S[f][i] for i in range(len(S[f]))} for f in S},
           lines={name: sum(S[f][l[f]] for f in S) for name, l in box['lines'].items()})
json.dump(out, open(os.path.join(D, 'optimal.json'), 'w'), indent=1, ensure_ascii=False)
print(json.dumps({k: out[k] for k in ('missing', 'total', 'lines', 'changed_from_best', 'conflicts_in_best', 'close', 'ties')}, indent=1, ensure_ascii=False))
for f in S: print(f, '->', out['line'][f], S[f][line[f]], '(datum)' if line[f] == A[f] else '')
