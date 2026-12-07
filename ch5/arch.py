#!/usr/bin/env python3
"""Chapter 5 tools on the declared winner: decision record drafts (5.4), the element seed (5.5),
element numbers, and the requirement count (5.6).

Usage:
  arch.py records WINNER            -> ch5/records.json  (one draft per row with more than one option)
  arch.py seed WINNER               -> ch5/seed.json     (one element per option; allocation; element edges)
  arch.py measure ELEMENTS.json     -> ch5/measure.json  (numbers per element; requirement count)
ELEMENTS.json: {"elements": {name: {"options": [ids], "functions": [fids]}}}; "functions" is optional and
overrides the allocation that the options give.
"""
import json, sys, re, itertools
sys.path.insert(0, '/home/user/SE/tools')
from trace import coverage

C4 = '/home/user/SE/ch4/'; C5 = '/home/user/SE/ch5/'
F = json.load(open(C4 + 'functions.json')); fns = {f['id']: f for f in F['functions']}
d4 = json.load(open(C4 + 'step44.out.json')); O = {o['id']: o for o in d4['options']}
hand = json.load(open(C4 + 'option_functions.json'))
reqs = json.load(open(C4 + 'ch3.json'))['reqs']
cover = coverage(F, O, hand)
BUS = {b['store'] for b in json.load(open(C4 + 'step41.out.json'))['bus']}  # shared stores: every element touches them
# stores the decisions keep as repository files (DEC3 state from the repo, DEC6 config and ratchet file): read from the repository, so no element-to-element flow
BUS |= {'state', 'config', 'findings'}

def line(name):
    if name == 'W':
        w = json.load(open(C5 + 'winner.json')); return w['name'], w['line']
    m = [k for k in d4['lines'] if k.startswith(name)]
    if len(m) != 1: raise SystemExit(f'winner {name}: matches {m}')
    return m[0], d4['lines'][m[0]]

def records(win):
    wname, L = line(win)
    marks = json.load(open(C5 + 'marks.json'))['marks'] if True else {}
    out = []
    for k, cl in F['clusters'].items():
        mine = [i for i in L if i.startswith(k + '.')]
        others = {}
        for n, M in d4['lines'].items():
            if n == wname: continue
            s = tuple(i for i in M if i.startswith(k + '.'))
            if s and set(s) != set(mine): others.setdefault(s, []).append(n.split(' ')[0])
        unused = [i for i in O if i.startswith(k + '.') and not any(i in M for M in d4['lines'].values())]
        if not others and not unused: continue
        rq = sorted({q for f in cl['functions'] for q in fns[f]['reqs']}, key=lambda x: (x[0], int(re.sub(r'\D', '', x) or 0)))
        why = []
        for cand, row in marks.items():
            for crit, m in row.items():
                if any(re.search(r'\b' + re.escape(i) + r'\b', m.get('because', '')) for i in set(mine) | {x for s in others for x in s}):
                    why.append(f"{cand} {crit} {m['mark']:+d}: {m['because']}")
        out.append(dict(row=f"{k} {cl['name']}", chosen=[f"{i} {O[i]['name']}" for i in mine],
                        rejected=[dict(options=[f"{i} {O[i]['name']}" for i in s], in_candidates=c) for s, c in others.items()],
                        unused=[f"{i} {O[i]['name']}" for i in unused], requirements=rq,
                        evidence=[f"{i}: {O[i]['evidence'][:100]}" for i in mine], mark_reasons=why))
    json.dump(out, open(C5 + 'records.json', 'w'), ensure_ascii=False, indent=1)
    print(f'{len(out)} record drafts for {wname}')

def edges_of(alloc):
    """alloc: element -> set of functions. Edge A->B when a function in A makes a flow a function in B takes in."""
    E, via = {}, {}
    for a, b in itertools.permutations(alloc, 2):
        fl = sorted(({x for f in alloc[a] for x in fns[f]['out']} & {x for g in alloc[b] for x in fns[g]['in']}) - BUS)
        sh = sorted(alloc[a] & alloc[b])  # a function on both elements couples them both ways
        fl += [f'shared {f}' for f in sh]
        if fl: E.setdefault(a, []).append(b); via[f'{a}|{b}'] = fl
    return E, via

def seed(win):
    wname, L = line(win)
    alloc = {i: sorted(cover[i]) for i in L if cover[i]}
    multi = {f: [e for e in alloc if f in alloc[e]] for f in fns}
    E, via = edges_of({e: set(v) for e, v in alloc.items()})
    json.dump(dict(winner=wname, elements=list(alloc), names={i: O[i]['name'] for i in alloc}, allocation=alloc,
                   shared={f: e for f, e in multi.items() if len(e) > 1}, unallocated=[f for f, e in multi.items() if not e],
                   edges=E, via=via), open(C5 + 'seed.json', 'w'), ensure_ascii=False, indent=1)
    print(f'{len(alloc)} seed elements; functions on more than one element: {sum(1 for e in multi.values() if len(e) > 1)}; unallocated: {[f for f, e in multi.items() if not e]}')

def measure(path):
    El = json.load(open(path))['elements']
    alloc = {n: set(e.get('functions') or set().union(*(cover[i] for i in e['options']))) for n, e in El.items()}
    owner = {}
    for n, fs in alloc.items():
        for f in fs: owner.setdefault(f, []).append(n)
    E, via = edges_of(alloc)
    loops = sorted({tuple(sorted((a, b))) for a in E for b in E[a] if a in E.get(b, [])})
    nums = {}
    for n, fs in alloc.items():
        outf = {x for f in fs for x in fns[f]['out']}; inf = {x for f in fs for x in fns[f]['in']}
        made_elsewhere = {x for m, gs in alloc.items() if m != n for g in gs for x in fns[g]['out']}
        used_elsewhere = {x for m, gs in alloc.items() if m != n for g in gs for x in fns[g]['in']}
        cross = (outf & used_elsewhere) | (inf & made_elsewhere)
        bound = {x for x in outf | inf if F['flows'].get(x, {}).get('from') or F['flows'].get(x, {}).get('to')}
        nums[n] = dict(functions=sorted(fs), crossing=sorted(cross), boundary=sorted(bound & (outf | inf)),
                       depth=round(len(fs) / max(1, len(cross | bound)), 2),
                       untyped=[x for x in cross if not F['flows'].get(x, {}).get('type')],
                       options=El[n]['options'])
    reached = {q for f in owner for q in fns[f]['reqs']}
    fun = [q for q in reqs if q.startswith('F')]
    rest = [q for q in reqs if not q.startswith('F')]
    res = dict(elements=nums, loops=loops, edges=E, via=via,
               functions_unallocated=[f for f in fns if f not in owner], functions_shared={f: o for f, o in owner.items() if len(o) > 1},
               requirements=dict(functional=len(fun), functional_reached=sorted(q for q in fun if q in reached),
                                 functional_not_reached=sorted(q for q in fun if q not in reached),
                                 other_reached_by_function=sorted(q for q in rest if q in reached),
                                 other_to_allocate=sorted(q for q in rest if q not in reached)))
    json.dump(res, open(C5 + 'measure.json', 'w'), ensure_ascii=False, indent=1)
    print(f"{len(nums)} elements; loops {len(loops)}; unallocated {res['functions_unallocated']}; shared {len(res['functions_shared'])}; "
          f"F reached {len(res['requirements']['functional_reached'])}/{len(fun)}; other requirements to allocate {len(res['requirements']['other_to_allocate'])}")

if __name__ == '__main__':
    cmd, arg = sys.argv[1], sys.argv[2]
    {'records': records, 'seed': seed, 'measure': measure}[cmd](arg)
