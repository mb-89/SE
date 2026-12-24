#!/usr/bin/env python3
# traces: F54.e
"""Pugh engine: totals, vetoes, the suggestion, the Pareto front, weak spots and sensitivity.

Usage: pugh.py CRITERIA.yaml MARKS.yaml [--datum L0] [--prefer L2] [--json OUT.json]

CRITERIA.yaml: [{name, weight}, ...]. MARKS.yaml: {marks: {cand: {criterion: {mark, because, basis}}},
vetoes: {cand: reason}}. The datum marks 0 on every criterion. The same input gives the same output.
"""
import argparse, json, itertools, yaml

def load(crit_path, marks_path, datum):
    C = yaml.safe_load(open(crit_path)); M = yaml.safe_load(open(marks_path))
    W = {c['name']: c['weight'] for c in C}
    marks = {datum: {c: {'mark': 0, 'basis': 'datum'} for c in W}}
    marks.update(M['marks'])
    for k, row in marks.items():
        miss = set(W) - set(row)
        if miss: raise SystemExit(f'{k}: no mark for {sorted(miss)}')
    return W, marks, M.get('vetoes', {})

def total(W, row, w_override=None):
    w = dict(W, **(w_override or {}))
    return sum(w[c] * row[c]['mark'] for c in W)

def analyse(W, marks, vetoes, prefer=None):
    T = {k: total(W, r) for k, r in marks.items()}
    live = [k for k in marks if k not in vetoes]
    order = sorted(live, key=lambda k: (-T[k], k))
    win = order[0]
    tie = [k for k in live if k != win and T[k] == T[win]]
    def dominates(a, b):
        ge = all(marks[a][c]['mark'] >= marks[b][c]['mark'] for c in W)
        return ge and any(marks[a][c]['mark'] > marks[b][c]['mark'] for c in W)
    pareto = [a for a in live if not any(dominates(b, a) for b in live if b != a)]
    weak = [dict(criterion=c, better=k, by=marks[k][c]['mark'] - marks[win][c]['mark'])
            for c in W for k in live if marks[k][c]['mark'] > marks[win][c]['mark']]
    # weight flips: smallest change of one weight that lets a rival win (or tie)
    wflips = []
    for c in W:
        best = None
        for r in live:
            if r == win: continue
            dm = marks[r][c]['mark'] - marks[win][c]['mark']
            gap = T[win] - T[r]
            if dm == 0: continue
            delta = gap / dm  # weight change that ties
            if W[c] + delta < 0: continue
            if best is None or abs(delta) < abs(best[1]): best = (r, delta)
        if best: wflips.append(dict(criterion=c, rival=best[0], weight=W[c], change=round(best[1], 2)))
    wflips.sort(key=lambda x: abs(x['change']))
    # mark flips: one step on one mark lets a rival win or tie
    mflips = []
    for r in live:
        if r == win: continue
        for c in W:
            if marks[r][c]['mark'] < 2 and T[r] + W[c] >= T[win]:
                mflips.append(dict(candidate=r, criterion=c, step=+1, mark=marks[r][c]['mark'], basis=marks[r][c].get('basis'), result='tie' if T[r] + W[c] == T[win] else 'flip'))
            if marks[win][c]['mark'] > -2 and T[win] - W[c] <= T[r] and win in marks:
                mflips.append(dict(candidate=win, criterion=c, step=-1, mark=marks[win][c]['mark'], basis=marks[win][c].get('basis'), rival=r, result='tie' if T[win] - W[c] == T[r] else 'flip'))
    same = [c for c in W if len({marks[k][c]['mark'] for k in marks}) == 1]
    pref = None
    if prefer and prefer != win:
        need = []
        for c in W:
            dm = marks[prefer][c]['mark'] - marks[win][c]['mark']
            if dm: need.append(dict(criterion=c, weight=W[c], change=round((T[win] - T[prefer]) / dm, 2)))
        pref = sorted([n for n in need if W[n['criterion']] + n['change'] >= 0], key=lambda x: abs(x['change']))
    return dict(totals=T, order=order + sorted(vetoes), winner=win, tie=tie, vetoes=vetoes, pareto=pareto,
                weak_spots=weak, weight_flips=wflips, mark_flips=mflips, no_difference=same, prefer=pref)

def report(W, marks, A):
    L = ['| Criterion | Weight | ' + ' | '.join(marks) + ' |', '|---|---|' + '---|' * len(marks)]
    for c in W:
        L.append(f'| {c} | {W[c]} | ' + ' | '.join(f"{marks[k][c]['mark']:+d}" if k != list(marks)[0] else '0' for k in marks) + ' |')
    L.append('| **Total** | | ' + ' | '.join(str(A['totals'][k]) + (' (veto)' if k in A['vetoes'] else '') for k in marks) + ' |')
    L += ['', f"Suggestion: **{A['winner']}**" + (f" (tie with {', '.join(A['tie'])})" if A['tie'] else ''),
          f"Pareto front: {', '.join(A['pareto'])}",
          'Weak spots of the suggestion: ' + ('; '.join(f"{w['criterion']} ({w['better']} +{w['by']})" for w in A['weak_spots']) or 'none'),
          'Smallest weight change that flips or ties: ' + ('; '.join(f"{w['criterion']} {w['weight']}→{w['weight']+w['change']:g} for {w['rival']}" for w in A['weight_flips'][:5]) or 'none'),
          'One-step marks that flip or tie: ' + ('; '.join(f"{m['candidate']} {m['criterion']} {m['mark']:+d}{m['step']:+d} ({m['basis']}, {m['result']})" for m in A['mark_flips']) or 'none'),
          'No candidate differs on: ' + (', '.join(A['no_difference']) or 'none')]
    if A['prefer'] is not None:
        L.append('Weight changes the preferred candidate needs: ' + '; '.join(f"{p['criterion']} {p['weight']}→{p['weight']+p['change']:g}" for p in A['prefer'][:5]))
    return '\n'.join(L)

if __name__ == '__main__':
    ap = argparse.ArgumentParser()
    ap.add_argument('criteria'); ap.add_argument('marks')
    ap.add_argument('--datum', default='L0'); ap.add_argument('--prefer'); ap.add_argument('--json')
    a = ap.parse_args()
    W, marks, vetoes = load(a.criteria, a.marks, a.datum)
    A = analyse(W, marks, vetoes, a.prefer)
    print(report(W, marks, A))
    if a.json: json.dump(A, open(a.json, 'w'), ensure_ascii=False, indent=1)
