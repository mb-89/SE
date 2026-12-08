"""E2 design evidence: mark what a change makes suspect, from the traces (F37, story 3.2).
Cheap medium: a Python sketch over the real chapter 3 to 6 data of this book. Not the product.
A change names items (requirements, use cases, flows). The sketch follows the trace links down,
chapter by chapter, and lists each item that traces to a changed item. Only those are reworked.
It also names each chapter it cannot reach, so the person can decide (F37).
Iteration 1, run on F11 F12 F35 F36 F37 UC5 UC11, followed each requirement of a changed use case and every flow
of a suspect function, in and out. UC5 pulled in F8, a broad requirement of four use cases, and the shared stores
(repo, installation) pulled in the rest: 42 options and 18 contracts for one change. Iteration 2 (marked v2):
a requirement of a changed use case is a neighbour to check, not a suspect to rework, and is not followed down;
flows follow only what a suspect function makes (its outputs) and what a person gives it (actor inputs).
Usage: e2_suspects.py ITEM [ITEM ...]   e.g. e2_suspects.py F11 F12 F35 F36 F37 UC5 UC11"""
import json, sys, os, collections
ROOT = os.path.join(os.path.dirname(__file__), '..', '..')
def J(p): return json.load(open(os.path.join(ROOT, p)))

changed = set(sys.argv[1:])
R = J('ch4/ch3.json')['reqs']
F = J('ch4/functions.json')
crit = J('ch4/criteria.json')
omap = J('ch4/option_functions.json')
s44 = J('ch4/step44.out.json')
meas = J('ch5/measure.json')['elements']
alloc = J('ch5/allocation.json')
C = J('ch6/contracts.json')['contracts']
D = J('ch6/designs.json')['designs']

out = collections.OrderedDict()
# chapter 3: requirements that come from a changed use case
reqs = {r for r in changed if r in R}
out['3 requirements'] = sorted(reqs)
out['3 check only (v2)'] = sorted({r for r, v in R.items() if set(v['from']) & changed} - reqs)
# chapter 4: functions that serve a suspect requirement, their flows, criteria, options, candidate lines
fns = {f['id'] for f in F['functions'] if set(f['reqs']) & reqs}
def actor_in(x): return 'from' in F['flows'].get(x, {})
flows = {x for f in F['functions'] if f['id'] in fns for x in f['out'] + [i for i in f['in'] if actor_in(i)]} | (changed & set(F['flows']))  # v2
out['4.1 functions'] = sorted(fns)
out['4.1 flows'] = sorted(flows)
out['4.2 criteria'] = sorted(c['name'] for c in crit if set(c['reqs']) & reqs)
opts = {o for o, v in omap.items() if set(v.get('add', [])) & fns}
opts |= {o['id'] for o in s44['options'] if set(o.get('flows', '').replace(',', ' ').split()) & fns}
out['4.3 options'] = sorted(opts, key=lambda x: (x.split('.')[0], int(x.split('.')[1])))
out['4.4 candidate lines'] = sorted(n for n, L in s44['lines'].items() if set(L) & opts)
# chapter 5: elements that hold a suspect function, qualities allocated over a suspect requirement
els = {e for e, v in meas.items() if set(v['functions']) & fns}
out['5.5 elements'] = sorted(els)
out['5.6 qualities'] = sorted(q for q in alloc if q in reqs)
# chapter 6: contracts over a suspect flow, designs that cover a suspect requirement or offer such a contract
con = {c for c, k in C.items() if set(k['flows']) & flows}
out['6.1 contracts'] = sorted(con)
out['6.2 designs'] = sorted(e for e, d in D.items() if set(d['covers']) & reqs or set(d['offers']) & con)
# reach: a new requirement no function serves stops the trace; the person decides
unreached = sorted(r for r in reqs if not any(r in f['reqs'] for f in F['functions']))
for k, v in out.items(): print(f'{k:22} {len(v):3}  {", ".join(v)}')
print('not reached (no function serves them yet; enter them in 4.1):', ', '.join(unreached) or 'none')
print('chapters 7 to 10: not reached (no trace data yet)')
