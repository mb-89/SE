"""Board elements for the chapter 5 outputs, from the ch5 data files. Writes a CHANGES.json for tools/board.py."""
import json, sys, re
sys.path.insert(0, '/home/user/SE/tools'); import board, pugh
C4 = '/home/user/SE/ch4/'; C5 = '/home/user/SE/ch5/'
snap = sys.argv[1]; out = sys.argv[2]
E = board.load_dump(snap); g = lambda i: E[i]['data']
def table(x, y, cols, rows):
    return dict(type='table', size='small', x=x, y=y, cols={f'c{j+1}': {'at': j+1, 'w': w} for j, (n, w) in enumerate(cols)},
                rows=dict({'r0': dict({'at': 0}, **{f'c{j+1}': n for j, (n, w) in enumerate(cols)})},
                          **{f'r{i+1}': dict({'at': i+1}, **{f'c{j+1}': str(v) for j, v in enumerate(r)}) for i, r in enumerate(rows)}))
def shape(x, y, w, h, t): return dict(type='shape', shape='rect', x=x, y=y, w=w, h=h, text=t)
def text(x, y, t): return dict(type='text', x=x, y=y, text=t)
S = {}; U = {}
X, Y = -8780, 12000
cr = json.load(open(C4 + 'criteria.json')); M = json.load(open(C5 + 'marks.json')); Wn = json.load(open(C5 + 'winner.json'))
W, marks, vetoes = pugh.load(C4 + 'criteria.json', C5 + 'marks.json', 'L0'); A = pugh.analyse(W, marks, vetoes)
marks['W'] = Wn['marks']; Tw = pugh.total(W, Wn['marks'])
basis = {}
for k, row in M['marks'].items():
    for c, m in row.items(): basis[m['basis']] = basis.get(m['basis'], 0) + 1
S['e949'] = text(X, Y, 'Chapter 5 outputs: first pass on SE itself')
S['e950'] = text(X, Y + 60, '5.1 Pugh matrix (marks against L0, by a fresh agent; W = the declared winner after 5.3)')
rows = [[c['name'], c['weight']] + [f"{marks[k][c['name']]['mark']:+d}" if k != 'L0' else '0' for k in ['L0', 'L1', 'L2', 'L3', 'L4', 'W']] for c in cr]
rows.append(['Total', ''] + [str(A['totals'][k]) + (' veto' if k in vetoes else '') for k in ['L0', 'L1', 'L2', 'L3', 'L4']] + [str(Tw)])
S['e951'] = table(X, Y + 110, [('Criterion', 150), ('Weight', 60)] + [(k, 70) for k in ['L0', 'L1', 'L2', 'L3', 'L4', 'W']], rows)
S['e952'] = shape(X + 760, Y + 110, 760, 470,
 "**5.1 findings**\n"
 f"- Suggestion L1 Harness-native ({A['totals']['L1']}), then L2 ({A['totals']['L2']}), L4 ({A['totals']['L4']}), L0 (0). L3 vetoed: it breaks C1 to C4, F10, F19, F23, F25 and F29 by design.\n"
 "- The choice holds: no one-step mark flips it; L2 wins only if Tools, Harness portability or Without an agent weigh 7. Pareto front: L1, L2.\n"
 f"- Basis of the 44 marks: {basis.get('guessed',0)} guessed, {basis.get('sourced',0)} sourced, {basis.get('measured',0)} measured. No criterion where nobody differs.\n"
 "- Weak spots of L1: Tools, Harness portability and Without an agent (L2 better): the input to 5.3.\n"
 "- Feasibility doubt that could veto L1, L2 and L4: three tiers need nested subagents (C1). Spiked in 5.2.\n"
 "- Note with the pugh fence and the checklist: `ch5/5.1-pugh.md`. Engine: `tools/pugh.py`.")
S['e953'] = shape(X + 1540, Y + 110, 700, 470, open(C5 + 'spikes.md').read().replace('# 5.2 Spikes\n\n## Spike 1', '**5.2 Spike 1**').replace('## ', '**'))
gk = Wn['grafts']
S['e954'] = shape(X, Y + 640, 1520, 260, "**5.3 Selection**\n" + '\n'.join(f'- Kept {k}: {v}' for k, v in gk['kept'].items()) + '\n' + '\n'.join(f'- Dropped {k}: {v}' for k, v in gk['dropped'].items()) +
 f"\n- Declared winner W: L1 with G1 and G4, total {Tw} against L1's {A['totals']['L1']}. Fit check: no exclusion, no trimming removal. Each graft was marked by the same fresh agent; doubts were checked against the vendors' docs.")
rd = json.load(open(C5 + 'raid-decisions.json'))
S['e955'] = table(X, Y + 940, [('ID', 60), ('Decision, rejected, tripwire and fallback', 1200), ('P', 40), ('I', 40)], [[r[0], r[2], r[3], r[4]] for r in rd if r[0].startswith('DEC')])
ms = json.load(open(C5 + 'measure.json')); El = json.load(open(C5 + 'elements.json'))['elements']
d4 = json.load(open(C4 + 'step44.out.json')); O = {o['id']: o for o in d4['options']}
S['e956'] = table(X, Y + 1700, [('Element', 170), ('Options', 420), ('Functions', 200), ('Crossing', 70), ('Depth', 55), ('Driver', 420)],
 [[n, ', '.join(e['options']), ', '.join(ms['elements'][n]['functions']), len(ms['elements'][n]['crossing']), ms['elements'][n]['depth'], e['driver'] + ('. Moves: ' + e['move'] if e.get('move') else '')] for n, e in El.items()])
# stack 5.4 to 5.6 vertically by estimated height
def below(k, gap=40):
    b = board.box(S[k]); return b[1] + b[3] + gap
S['e955']['y'] = Y + 940
S['e956']['y'] = below('e955')
A6 = json.load(open(C5 + 'allocation.json')); wk = json.load(open(C5 + 'walk.json'))
def bud(b):
    if not b: return ''
    if isinstance(b, str): return b
    return '; '.join(f"{k}: " + ', '.join(f"{a} {v}" for a, v in d.items()) for k, d in b.items())
S['e957'] = table(X, below('e956'), [('Req', 50), ('On', 300), ('How', 620), ('Budget', 560)], [[q, ', '.join(a['on']), a['why'], bud(a['budget'])] for q, a in A6.items()])
S['e958'] = table(X, below('e957'), [('Req', 50), ('Damage', 60), ('Verdict', 90), ('Carried by, or the hinge', 900), ('Fitness test', 430)],
  [[x['id'], x['damage'], x['verdict'], (x.get('carried_by') or '') + (' Hinge: ' + x['hinge'] if x.get('hinge') and x['verdict'] != 'addressed' else ''), x.get('test', '')] for x in wk['scenarios']])
ms = json.load(open(C5 + 'measure.json'))
cnt = {}
for x in wk['scenarios']: cnt[x['verdict']] = cnt.get(x['verdict'], 0) + 1
S['e959'] = shape(X, below('e958'), 1520, 330, "**5.5 and 5.6 findings**\n"
 f"- Elements: 9, seeded from the 8 cluster rows; the clustering tool (`ch5/step55.ts`) grouped only the learning options, so each element names its driver. Every function sits on one element.\n"
 f"- Trace (tool, `ch5/arch.py measure`): {len(ms['requirements']['functional_reached'])} of {ms['requirements']['functional']} functional requirements reach an element through their functions; the 14 qualities no function carries are named on elements (table above).\n"
 f"- Walk by a fresh agent: " + ', '.join(f'{v} {k}' for k, v in cnt.items()) + ". The first walk found 3 unaddressed (Q7, Q14, Q16) and 5 cycles: sent back to 5.5, fixed, walked again.\n"
 f"- Loops left: {len(ms['loops'])}, both a call and its result (E4-E5 work order, E7-E8 test set).\n"
 "- The walk's three biggest risks: " + ' '.join(f'({i+1}) {r}' for i, r in enumerate(wk['risks'])) + " Each scenario at risk is a RAID risk (R5 to R17).\n"
 "- Every quality has an automatic fitness test: candidates for chapter 7.")
S['e960'] = shape(X, below('e959'), 1520, 470, "**5.7 Gate preparation** (the author's pass)\n"
 "- Every step has its outputs: 5.1 matrix and note, 5.2 one spike, 5.3 grafts and the declared winner, 5.4 eight records, 5.5 elements, 5.6 allocation, budgets and walk. Ok.\n"
 "- Spikes: the one doubt that could veto the winner (nested subagents, C1) was spiked; no guessed mark flips the winner (tool), so no other spike. Ok.\n"
 "- The matrix computes the winner against what exists today (L0). Ok.\n"
 "- Graft check in the box: 4 grafts, 2 kept, 2 dropped, each with its reason. Ok.\n"
 "- Each architectural decision has a record with rejected options and requirements: DEC2 to DEC9. Ok.\n"
 "- Each function on one element; each crossing flow typed; each element and move names its driver. Ok.\n"
 "- Every requirement reaches the structure (34 F through functions, 16 others through functions, 14 named on elements); the budgets add up (install 5 min, next step 30 s, landing 5 min, suite 2 min). Ok.\n"
 "- Each quality has a fresh agent's verdict: 4 addressed, 13 at risk (RAID R5 to R17), 0 unaddressed. Ok.\n"
 "- Effort: about 12 minutes wall clock; workers: scoring 214k tokens, walk 154k, docs check 109k, spike 62k plus one `claude -p` run.\n"
 "Open: no outside review yet; the goals and passes-when are still drafts.")
rd = json.load(open(C5 + 'raid-decisions.json'))
n0 = len(g('e321')['rows'])
U['e321'] = {'rows': {f'r{n0+i}': dict({'at': n0+i}, **{f'c{j+1}': str(v) for j, v in enumerate(r)}) for i, r in enumerate(rd)}}
t = g('e926')['text']
U['e926'] = {'text': t.replace('- Guess: the order and the bands are mine; correct them. No candidate existed when this was written.', '- Order, weights and bands: delegated to the agent by the person. No candidate existed when they were written.').replace('- Gap for chapter 3: no requirement traces to Modularity or Without an agent. They stay criteria, judged on the value proposition alone.\n', '')}
json.dump(dict(set=S, update=U), open(out, 'w'), ensure_ascii=False)
print({k: len(json.dumps(v)) for k, v in S.items()})
