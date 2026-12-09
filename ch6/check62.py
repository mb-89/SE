#!/usr/bin/env python3
"""6.2 check: each allocated requirement is in a design (or a named gap); the parts of each budget add up;
nothing has two owners; full designs have principle, behaviour, alternatives and evidence; evidence files exist.
Usage: ch6/check62.py ch6/designs.json   Deterministic."""
import json, sys, os, re
D = json.load(open(sys.argv[1]))['designs']
f = json.load(open('ch4/functions.json')); m = json.load(open('ch5/measure.json')); a = json.load(open('ch5/allocation.json'))
fn = {x['id']: x for x in f['functions']}
errs, gaps = [], []
for el, v in m['elements'].items():
    need = {r for x in v['functions'] for r in fn[x]['reqs']} | {q for q, b in a.items() if el in b['on']}
    cov = D[el]['covers']
    for r in sorted(need - set(cov)): errs.append(f'{el}: {r} allocated, not in the design')
    for r, how in cov.items():
        if how.startswith('gap:'): gaps.append(f'{el}: {r} {how}')
    if D[el]['depth'] == 'full':
        for k in ('principle', 'behaviour', 'alternatives', 'evidence'):
            if not D[el].get(k): errs.append(f'{el}: full design without {k}')
        if D[el].get('evidence') and not os.path.exists(D[el]['evidence']['file']): errs.append(f'{el}: evidence file missing')
owners = {}
for el, d in D.items():
    for p in d['owns'] + d.get('code', []):
        for q, o in owners.items():
            if o != el and (p == q or p.startswith(q.rstrip('/') + '/') or q.startswith(p.rstrip('/') + '/')): errs.append(f'{p}: owned by {el} and {o}')
        owners[p] = el
def mins(s):
    n = re.match(r'([\d.]+)\s*(s|min)', s); return float(n.group(1)) * (60 if n.group(2) == 'min' else 1)
budgets = []
for path, parts in a['Q2']['budget'].items():
    total = mins(path.split()[-2] + ' ' + path.split()[-1]); s = sum(mins(v) for v in parts.values())
    budgets.append(f'Q2 {path}: parts {s:g} s of {total:g} s' + ('' if s <= total else '  <- over'))
    if s > total: errs.append(f'Q2 {path} over budget')
q11 = a['Q11']['budget']; n11 = len(m['elements']); k11 = next(k for k in q11 if k != 'reserve')
s11 = n11 * mins(q11[k11]) + mins(q11['reserve'])
budgets.append(f'Q11 suite: {n11} x {q11[k11]} + {q11["reserve"]} = {s11:g} s of 120 s' + ('' if s11 <= 120 else '  <- over'))
for k, v in a['Q1']['budget']['overhead per use, measured without an agent on each change'].items():
    el = k.split(':')[0]; amount = v.split()[0] + ' ' + v.split()[1]
    if not any(amount in c for c in D[el]['constraints']): errs.append(f'{el}: Q1 part "{k} {v}" not in its constraints')
print(f'designs {len(D)} ({sum(d["depth"] == "full" for d in D.values())} full); owned paths {len(owners)}; errors {len(errs)}; named gaps {len(gaps)}')
for b in budgets: print(' ', b)
for g in gaps: print('  gap', g)
for e in errs: print('  error', e)
sys.exit(1 if errs else 0)
