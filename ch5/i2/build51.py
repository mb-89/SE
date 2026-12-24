#!/usr/bin/env python3
# traces: F54.e
"""Build ch5/i2/5.1-pugh.md: the note head, the pugh fence (note51.py) and the tabs after it."""
import json, os, random, subprocess, sys, yaml
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
D = os.path.join(ROOT, 'ch5', 'i2'); sys.path.insert(0, os.path.join(ROOT, 'tools')); import pugh
sys.path.insert(0, D); import marks51
wo = marks51.load()
o = json.load(open(os.path.join(D, 'optimal.json')))
SR = yaml.safe_load(open(os.path.join(D, 'synergy-review.yaml')))
tmp = os.path.join(D, '.me.json')
json.dump({'marks': {k: {c: dict(v, basis=v.get('basis', 'guessed')) for c, v in wo[k].items()} for k in 'OW'}, 'vetoes': {}}, open(tmp, 'w'))
W, M, V = pugh.load(os.path.join(D, 'criteria.yaml'), tmp, 'A'); os.remove(tmp)
A = pugh.analyse(W, M, V)
live = [k for k in M if k not in V]
rnd = random.Random(5); wins = {}
for _ in range(10000):
    w = {c: max(0, W[c] + rnd.choice([-1, 0, 1])) for c in W}
    t = {k: sum(w[c] * M[k][c]['mark'] for c in W) for k in live}
    best = max(t.values()); top = [k for k in live if t[k] == best]
    key = top[0] if len(top) == 1 else 'tie'; wins[key] = wins.get(key, 0) + 1
fence = subprocess.run([sys.executable, os.path.join(D, 'note51.py')], capture_output=True, text=True, check=True).stdout
inter = "\n".join(f"- {' + '.join(i['cells'])}: {i['effect']}" for i in SR['interactions'])
draws = ', '.join(f'{k} {n:,}' for k, n in sorted(wins.items(), key=lambda x: -x[1]))
wo_diff = "\n".join(f"- **{d['facet']}** ({d['criterion']}, favours {d['favours']}): {d['because']}" for d in wo['differences'])
tail = f"""
## Matrix and sensitivity

The person's line W and the optimal line O (the best option per facet, from five fresh facet scorers in `facets/`), marked side by side against A by one fresh agent at the same level of detail (`scoring/marks-W-vs-O.yaml`). Totals and sensitivity by `tools/pugh.py`.

{pugh.report(W, M, A)}

Random weight changes of up to 1 on every criterion at once (10,000 seeded draws): {draws}.

Chapter 4's candidate lines B to E are not marked here: per-facet scoring replaced them, and O holds the best of every facet.

## Where W and O differ

{wo_diff}

Two facets of W changed after this marking; fresh agents marked the deltas, and the matrix includes them (`marks51.py`). 9a (serial merges through pull requests) changes no mark. 4d (jj, as O) raises state and recovery to 2 and lowers version moves to 0.

## The optimal line

{open(os.path.join(D, 'optimal.md')).read().split(chr(10), 2)[2]}

## Judgments for the person

Ties (the engine keeps what exists): {', '.join(o['ties'])}. Close facets (lead of at most 1 weight): {', '.join(o['close'])}.
Each is a row of the table in "The optimal line" with its runner-up.

## Interactions in W

Found by the 5.3 review (`synergy-review.yaml`).

{inter}

## Feasibility doubts

- **3c ACP:** spiked (`spikes/acp.md`). It works in a cloud box: SE must set the permission mode, and each turn costs about 1 s more. A local run is not tested yet. W and O share it.
- **2b Save in place:** W and O share O's doubt: the File System Access API works only in Chromium browsers.

## Efficiency is judged by proxy

No benchmark exists yet (I1), so the Efficiency marks are judgements: fewer agent turns, fewer tool calls and less
context per task, read from each option's description. They rank options; they do not measure them. The benchmark
(F55, with and without the hub, CR-17) replaces the proxy; a mark it contradicts is a change request.
"""
open(os.path.join(D, '5.1-pugh.md'), 'w').write(open(os.path.join(D, 'note-head.md')).read() + "\n" + fence + tail)
print(pugh.report(W, M, A)); print(draws)
