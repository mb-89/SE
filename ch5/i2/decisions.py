#!/usr/bin/env python3
# traces: F54.e
"""Write ch5/i2/decisions.md: per facet the engine's winner, its runner-up, and the person's decision (walk.json)."""
import json, os
D = os.path.dirname(os.path.abspath(__file__)); R = os.path.dirname(os.path.dirname(D))
o = json.load(open(os.path.join(D, 'optimal.json'))); b = json.load(open(os.path.join(R, 'ch4', 'i2', 'box', 'box.json')))
W = json.load(open(os.path.join(D, 'walk.json'))); A = b['lines']['A Baseline: old SE on the hub']
L = ["# 5.1 decisions per facet", "", "Engine = best weighted marks against what exists today (old SE's option); a tie keeps what exists.",
     "Decision = the person's call in the walk; open = still to discuss. Facet marks with reasons: `facets/`.",
     "Grouped by the Gate 4 box rows, which ordered the walk; the elements are in `elements/blackboxes.md`.", ""]
n_open = 0
for mod, fs in b['rows']:
    L += [f"## {mod}", "", "| Facet | Engine pick (pts) | Runner-up (pts) | Decision |", "|---|---|---|---|"]
    for name, opts in fs:
        f = name.split()[0]; sc = sorted(o['scores'][f].items(), key=lambda x: -x[1]); w = o['line'][f]
        ru = [x for x in sc if x[0] != w][0]
        if f in W:
            d = W[f]['pick'] + ('' if W[f]['pick'] == w else ' (changed)') + ': ' + W[f]['note']
        else:
            n_open += 1; d = '**open**'
        L.append(f"| {name} | {w} ({o['scores'][f][w]}) | {ru[0]} ({ru[1]}) | {d} |")
    L.append("")
L.insert(5, f"Decided {len(W)} of {len(o['line'])}; open {n_open}.\n")
open(os.path.join(D, 'decisions.md'), 'w').write("\n".join(L))
print(n_open)
