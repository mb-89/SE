"""Compile the chapter 5 outputs into chapter5.md from the ch5 data files."""
import json, sys
sys.path.insert(0, '/home/user/SE/tools'); import pugh
C4 = '/home/user/SE/ch4/'
W, marks, vetoes = pugh.load(C4 + 'criteria.json', 'marks.json', 'L0'); A = pugh.analyse(W, marks, vetoes)
wn = json.load(open('winner.json')); marks['W'] = wn['marks']
ms = json.load(open('measure.json')); El = json.load(open('elements.json'))['elements']; Al = json.load(open('allocation.json')); wk = json.load(open('walk.json'))
rd = json.load(open('raid-decisions.json'))
def bud(b):
    if not b: return ''
    if isinstance(b, str): return b
    return '; '.join(f"{k}: " + (', '.join(f'{a} {v}' for a, v in d.items()) if isinstance(d, dict) else str(d)) for k, d in b.items())
K = ['L0', 'L1', 'L2', 'L3', 'L4', 'W']; MM = {k: marks[k] for k in K}
L = ['---', 'title: "Chapter 5 outputs: first pass on SE itself"', 'date: 2026-12-07', '---', '', '# Chapter 5 outputs: first pass on SE itself', '',
 'Files: the 5.1 note with the pugh fence is [[5.1-pugh]]; the spike is [[spikes]]; the decision records are [[5.4-records]]. Data: `marks.json`, `marks-grafts.json`, `winner.json`, `elements.json`, `measure.json`, `allocation.json`, `walk.json`. Tools: `tools/pugh.py`, `ch5/arch.py`, `ch5/step55.ts`.', '',
 '## 5.1 Pugh matrix', '', 'Marks against L0 by a fresh agent; W is the declared winner after 5.3.', '', pugh.report(W, MM, pugh.analyse(W, MM, vetoes)), '',
 'Vetoes: ' + '; '.join(f'{k}: {v}' for k, v in vetoes.items()), '',
 '## 5.2 Spikes', '', open('spikes.md').read().split('\n', 2)[2], '', '## 5.3 Selection', '']
L += [f'- Kept {k}: {v}' for k, v in wn['grafts']['kept'].items()] + [f'- Dropped {k}: {v}' for k, v in wn['grafts']['dropped'].items()]
L += [f"- Declared winner W: L1 with {', '.join(sorted(wn['grafts']['kept']))} ({pugh.total(W, wn['marks'])} against L1's {A['totals']['L1']}). Line: {', '.join(wn['line'])}.", '',
 '## 5.4 Decision records', '', 'In [[5.4-records]]; DEC2 to DEC9 go to the RAID register.', '',
 '## 5.5 Element structure', '', '| Element | Options | Functions | Crossing flows | Depth | Driver |', '|---|---|---|---|---|---|']
for n, e in El.items():
    m = ms['elements'][n]
    L.append(f"| {n} | {', '.join(e['options'])} | {', '.join(m['functions'])} | {', '.join(m['crossing'])} | {m['depth']} | {e['driver']}{'. Moves: ' + e['move'] if e.get('move') else ''} |")
L += ['', f"Loops left: {'; '.join(a + ' and ' + b for a, b in ms['loops'])}, each a call and its result. State, config and findings are repository files.", '',
 '## 5.6 Allocation and fit', '', f"Trace: {len(ms['requirements']['functional_reached'])} of {ms['requirements']['functional']} functional requirements reach an element through their functions; {len(ms['requirements']['other_reached_by_function'])} other requirements also reach through functions; {len(Al)} qualities are named on elements:", '',
 '| Req | On | How | Budget |', '|---|---|---|---|']
for q, a in Al.items(): L.append(f"| {q} | {', '.join(a['on'])} | {a['why']} | {bud(a['budget'])} |")
L += ['', 'Quality walk by a fresh agent (run twice: the first walk found Q7, Q14, Q16 unaddressed and 5 cycles; sent back to 5.5 and fixed):', '',
 '| Req | Damage | Verdict | Carried by, or hinge | Fitness test |', '|---|---|---|---|---|']
for x in wk['scenarios']:
    L.append(f"| {x['id']} | {x['damage']} | {x['verdict']} | {x.get('carried_by', '')}{' Hinge: ' + x['hinge'] if x.get('hinge') and x['verdict'] != 'addressed' else ''} | {x.get('test', '')} |")
L += ['', 'Biggest risks: ' + ' '.join(f'({i+1}) {r}' for i, r in enumerate(wk['risks'])), '', '## RAID additions', '', '| ID | Type | Entry | P | I | From |', '|---|---|---|---|---|---|'] + [f'| {" | ".join(r)} |' for r in rd]
L += ['', "## 5.7 Gate preparation (the author's pass)", '',
 '- Every step has its outputs. Ok.', '- The one doubt that could veto the winner (nested subagents, C1) was spiked; no guessed mark flips the winner (tool). Ok.',
 '- The matrix computes the winner against what exists today (L0). Ok.', '- Graft check: 4 grafts, 2 kept, 2 dropped, each with its reason. Ok.',
 '- Each architectural decision has a record: DEC2 to DEC9. Ok.', '- Each function on one element; each crossing flow typed; each element names its driver. Ok.',
 '- Every requirement reaches the structure; the budgets add up (install 5 min, next step 30 s, landing 5 min, suite 2 min). Ok.',
 "- Each quality has a fresh agent's verdict: 4 addressed, 13 at risk (R5 to R17), 0 unaddressed. Ok.",
 '- Effort: about 12 minutes wall clock; workers about 540k tokens (scoring 214k, walk 154k, docs check 109k, spike 62k) plus one `claude -p` run.']
open('chapter5.md', 'w').write('\n'.join(L)); print(len('\n'.join(L)))
