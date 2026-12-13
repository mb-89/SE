#!/usr/bin/env python3
"""6.5 package verification, step 1 and 2 (ad hoc, until the Go plan tool PL1 replaces it).

Step 1 (split): reads the verification column of each requirement (board-export/work.md) and the units of the 5.6
trace, and gives each verification sentence an owner (DEC-U33): the one package that serves it; the last package
of a chain when the packages that serve it are ordered; 6.6 when they are not. Cross-cutting requirements go to
every package's design input.
Step 2 (contracts): gives each package the owner-side contract tests of the standard names it writes or answers
(ch6/i2/contracts/contracts.json, which contracts63.py exports from contracts.cue). contracts.md lists every
generated test, also on the reader and caller side.
Writes ch6/i2/verification.md. Usage: python3 -I ch6/i2/verify65.py. Exit 1 on an error."""
import json, os, re, sys
from collections import defaultdict
import yaml

D = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(D))
errors = []

# requirements: the verification column, split per facet; facets that only name what is backlogged
ver, backlogged = {}, set()
for line in open(os.path.join(R, 'board-export', 'work.md')):
    m = re.match(r'\| ((?:F|IF|C|Q)\d+) \|', line)
    if not m:
        continue
    cells = [c.strip() for c in line.strip().strip('|').split(' | ')]
    rid, text = cells[0], cells[3]
    for fm in re.finditer(r'(?:^|<br>)([a-z])\. Backlogged:', cells[1]):
        backlogged.add(f'{rid}.{fm.group(1)}')
    parts = [p.strip() for p in re.split(r'<br>|; (?=[a-z](?:, [a-z])*[.:] )', text) if p.strip()]
    whole = []
    for p in parts:
        mm = re.match(r'^([a-z](?:\s*(?:,|and|to)\s*[a-z])*)\s*[.:]\s+(.*)$', p)
        if mm:
            letters = re.findall(r'[a-z]', mm.group(1))
            if ' to ' in mm.group(1):
                a, z = letters[0], letters[-1]
                letters = [chr(c) for c in range(ord(a), ord(z) + 1)]
            for x in letters:
                ver[f'{rid}.{x}'] = mm.group(2)
        else:
            whole.append(p)
    if whole:
        ver[rid] = '; '.join(whole)

# the cut
Y = yaml.safe_load(open(os.path.join(D, 'packages.yaml')))
P = {}
for gid, g in Y['groups'].items():
    for pid, p in g['packages'].items():
        q = {k: g.get(k) for k in ('element', 'milestone', 'review')}
        q.update(p)
        P[pid] = q
served = defaultdict(set)
for pid, p in P.items():
    if p['kind'] == 'spike':   # a spike delivers a note, not the function: it owns no verification sentence
        continue
    for s in p['serves']:
        served[s].add(pid)
cross = set(Y.get('cross_cutting') or [])
up = {}


def before(i):
    if i not in up:
        up[i] = set()
        for j in P[i].get('in') or []:
            up[i] |= {j} | before(j)
    return up[i]


def method(text):
    t = text.lower()
    for k in ('suite', 'test', 'inspection', 'demonstration', 'analysis'):
        if t.startswith(k) or f' {k}' in t[:20]:
            return 'suite test' if k == 'suite' else k
    return 'test'


# step 1: the split
trace = json.load(open(os.path.join(R, 'ch5', 'i2', 'fit', 'trace.json')))
rows = []
for u, how, _f, _e in trace['rows']:
    if how == 'backlogged':
        continue
    base = u.split('.')[0]
    text = ver.get(u) or ver.get(base)
    if not text and u in backlogged:
        rows.append((u, 'backlogged', '-', 'none', 'names what is backlogged; nothing to verify'))
        continue
    if not text:
        errors.append(f'{u}: no verification sentence')
        continue
    ps = served.get(u) or served.get(base) or set()
    if base in cross and not served.get(u):
        rows.append((u, 'every package', '-', method(text), text))
        continue
    if not ps:
        errors.append(f'{u}: served by no package')
        continue
    if len(ps) == 1:
        rows.append((u, 'one package', next(iter(ps)), method(text), text))
        continue
    last = [x for x in ps if ps - {x} <= before(x)]
    if last:
        rows.append((u, 'last of a chain', last[0] + ' (after ' + ', '.join(sorted(ps - {last[0]})) + ')', method(text), text))
    else:
        rows.append((u, '6.6', ', '.join(sorted(ps)), method(text), text))

# step 2: owner-side contract tests per package
N = json.load(open(os.path.join(D, 'contracts', 'contracts.json')))
contract = defaultdict(list)
for pid, p in P.items():
    for n in p.get('names') or []:
        if n in N['values']:
            s = N['values'][n]
            contract[pid].append(f"Sends `{n}` ({s['type']}): {len(s['examples'])} examples and the default")
        elif n in N['requests']:
            s = N['requests'][n]
            line = f"Answers `{n}`: {s['does']}; {len(s['examples'])} examples"
            for e in s['errors']:
                line += f'; error case: {e}'
            if s['reserved']:
                line += '; refuses an agent and tells the person (F64)'
            contract[pid].append(line)
        else:
            errors.append(f'{pid}: name {n} not in contracts.json')

# write
by = defaultdict(list)
for r in rows:
    by[r[1]].append(r)
pkg = defaultdict(list)
for u, kind, owner, m, t in rows:
    if kind in ('one package', 'last of a chain'):
        pkg[owner.split(' ')[0]].append(u)
cnt = lambda k: len(by[k])
L = ['# 6.5 Package verification', '',
     'Generated by `verify65.py` from the verification column of the requirements, the 5.6 trace, '
     '`packages.yaml` and `contracts/contracts.json`. A test is written where all it needs is known (DEC-U33): no '
     'package test is written here; each package\'s worker writes its tests in the design input.', '',
     f'{len(rows)} verification sentences: {cnt("one package")} to one package, {cnt("last of a chain")} to the '
     f'last package of a chain, {cnt("6.6")} to 6.6, {cnt("every package")} cross-cutting, {cnt("backlogged")} backlogged. '
     f'{sum(len(v) for v in contract.values())} owner-side contract tests in {len(contract)} packages. '
     f'Errors: {len(errors)}.', '',
     'Step 3 (agent) is open: drop each 6.6 sentence that a story acceptance test already checks, and check each '
     'allocation against the sentence\'s words.', '']
if errors:
    L += ['## Errors', ''] + [f'- {e}' for e in errors] + ['']
for k, title in (('6.6', 'To 6.6: packages that are not ordered'),
                 ('last of a chain', 'To the last package of a chain'),
                 ('one package', 'To one package'),
                 ('every package', 'Cross-cutting: every design input names how it keeps them'),
                 ('backlogged', 'Backlogged facets: nothing to verify')):
    L += [f'## {title}', '', '| Unit | Owner | Method | Sentence |', '|---|---|---|---|']
    L += [f'| {u} | {o} | {m} | {t} |' for u, _k, o, m, t in sorted(by[k])] + ['']
L += ['## Per package', '', 'The sentences and the owner-side contract tests each package must pass; they go on its card.', '',
      '| Package | Sentences | Contract tests |', '|---|---|---|']
for pid in P:
    if pkg[pid] or contract[pid]:
        L.append(f"| {pid} | {', '.join(sorted(pkg[pid])) or '-'} | {'<br>'.join(contract[pid]) or '-'} |")
open(os.path.join(D, 'verification.md'), 'w').write('\n'.join(L) + '\n')
print(f'{len(rows)} sentences: one {cnt("one package")}, chain {cnt("last of a chain")}, 6.6 {cnt("6.6")}, '
      f'cross {cnt("every package")}; contract tests {sum(len(v) for v in contract.values())}; errors {len(errors)}')
for e in errors:
    print('ERROR', e)
sys.exit(1 if errors else 0)
