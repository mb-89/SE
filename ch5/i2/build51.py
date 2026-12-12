#!/usr/bin/env python3
"""Build ch5/i2/5.1-pugh.md: the note head, the pugh fence (note51.py) and the tabs after it."""
import json, os, random, subprocess, sys
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
D = os.path.join(ROOT, 'ch5', 'i2'); sys.path.insert(0, os.path.join(ROOT, 'tools')); import pugh
m = json.load(open(os.path.join(D, 'scoring', 'marks.json')))
tmp = os.path.join(D, '.me.json')
json.dump({'marks': {k: m[k] for k in 'BCDE'}, 'vetoes': {v['line']: v['requirement'] for v in m['vetoes']}}, open(tmp, 'w'))
W, M, V = pugh.load(os.path.join(D, 'criteria.json'), tmp, 'A'); os.remove(tmp)
A = pugh.analyse(W, M, V)
live = [k for k in M if k not in V]
rnd = random.Random(5); wins = {}
for _ in range(10000):
    w = {c: max(0, W[c] + rnd.choice([-1, 0, 1])) for c in W}
    t = {k: sum(w[c] * M[k][c]['mark'] for c in W) for k in live}
    best = max(t.values()); top = [k for k in live if t[k] == best]
    key = top[0] if len(top) == 1 else 'tie'; wins[key] = wins.get(key, 0) + 1
fence = subprocess.run([sys.executable, os.path.join(D, 'note51.py')], capture_output=True, text=True, check=True).stdout
doubts = "\n".join(f"- **{d['line']}**: {d['doubt']} Settled by: {d['settled_by']}" for d in m['doubts'])
lifted = "\n".join(f"- **{v['line']}** would break {v['requirement']}: {v['because']} {v['lifted']}." for v in m.get('vetoes_lifted', []))
draws = ', '.join(f'{k} {n:,}' for k, n in sorted(wins.items(), key=lambda x: -x[1]))
tail = f"""
## Matrix and sensitivity

Marks against A by a fresh scoring agent (`scoring/marks.json`); totals and sensitivity by `tools/pugh.py`.

{pugh.report(W, M, A)}

Random weight changes of up to 1 on every criterion at once (10,000 seeded draws): {draws}.

## Vetoes looked ahead

No line is vetoed. The scorer proposed two vetoes; each falls to a graft or to the tool rule:

{lifted}

## Feasibility doubts

{doubts}
"""
open(os.path.join(D, '5.1-pugh.md'), 'w').write(open(os.path.join(D, 'note-head.md')).read() + "\n" + fence + tail)
print(pugh.report(W, M, A)); print(draws)
