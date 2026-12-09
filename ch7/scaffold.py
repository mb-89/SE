"""7.2 Tests and stand-ins, step 1 (tool): one draft test case per contract use and error (contract level), per design
behaviour (element level) and per use-case path (system level).
Inputs: ch6/contracts.json, ch6/designs.json, ch7/board-export.json (use cases), ch7/matrix.json (7.1).
Output: se/tests/cases/<source>.json, one file per contract, element and use case. A case that is not "draft" any more
is kept (matched by its text, renumbered if lines moved); the tool only adds new drafts and removes drafts whose source line is gone.
Each draft names its candidate requirements: for a contract, the requirements whose matrix row names it; for a
behaviour, the ids in the line, else the requirements the element covers; for a use case, the requirements made from
it. Step 2 (agent) writes setup, run and want, and keeps only the requirements the case really checks.
Usage: python3 ch7/scaffold.py   -> writes the case files, prints counts and the list ch7/tests.json for matrix.py"""
import sys
sys.exit('Retired by CR-14: it would recreate the case files of contract lines and design behaviours, and delete the story and requirement files.')
import json, os, re

C = json.load(open('ch6/contracts.json'))['contracts']
D = json.load(open('ch6/designs.json'))['designs']
B = json.load(open('ch7/board-export.json'))
M = json.load(open('ch7/matrix.json'))['rows']
OUT = 'se/tests/cases'
ID = re.compile(r'\b(?:[CFQ]\d+|IF\d+)\b')

def kind(text):
    t = text.strip('`" ')
    if t.startswith('se ') or '`se ' in text: return 'cli'
    if t.startswith('/se-'): return 'prompt'
    if 'hook' in text.lower(): return 'hook'
    return 'api'

def draft(cid, source, text, reqs, needs, level):
    run = want = None
    m = re.match(r'\s*`?(se [^`]+?|/se-[^`]+?)`?\s+->\s+(.*)', text)
    if m: run, want = m.group(1).strip(), {'stdout_contains': [m.group(2).strip().strip('"')]}
    return dict(id=cid, source=source, text=text, level=level, reqs=sorted(set(reqs)), needs=needs, kind=kind(text),
                wave=None, setup=[], run=run, want=want or {}, status='draft')

cases = {}
for cn, c in C.items():
    reqs = [r for r, row in M.items() if cn in row['contracts'] and row['needs_test']]
    needs = [c['owner'].split()[0]]
    cases[cn] = [draft(f'{cn}.u{i}', f'{cn} use {i}', t, reqs, needs, 'contract') for i, t in enumerate(c['uses'], 1)] + \
                [draft(f'{cn}.e{i}', f'{cn} error {i}', t, reqs, needs, 'contract') for i, t in enumerate(c['errors'], 1)]
for en, d in D.items():
    e = en.split()[0]
    own = [r for r in d.get('covers', {}) if r in M and M[r]['needs_test']]
    cases[e] = [draft(f'{e}.b{i}', f'{e} behaviour {i}', t, [r for r in ID.findall(t) if r in M] or own, [e], 'element')
                for i, t in enumerate(d.get('behaviour', []), 1)]
for un, u in B['ucs'].items():
    reqs = [r for r, x in B['reqs'].items() if un in (x.get('from') or []) or re.search(r'\b' + un + r'\b', x.get('why', '') or '')]
    els = sorted({e.split()[0] for r in reqs for e in M.get(r, {}).get('elements', [])})
    paths = []
    for part in re.split(r'\n', u['text']):
        k, _, body = part.partition(':')
        k = k.strip().lower()
        if k.startswith('main'): paths.append(('main', body.strip()))
        elif k.startswith('variation') or k.startswith('failure'):
            for i, s in enumerate([s.strip() for s in re.split(r'(?<=[.!?])\s+', body) if s.strip()], 1):
                paths.append((('v' if k.startswith('v') else 'f') + str(i), s))
    cases[un] = [draft(f'{un}.{p}', f'{un} {p}', t, reqs, els, 'system') for p, t in paths]

os.makedirs(OUT, exist_ok=True)
for f in os.listdir(OUT):
    if f.endswith('.json') and f[:-5] not in cases: os.remove(os.path.join(OUT, f))
n = dict(draft=0, kept=0)
for src, new in cases.items():
    path = os.path.join(OUT, src + '.json')
    old = {x['id']: x for x in json.load(open(path))} if os.path.exists(path) else {}
    by_text = {o['text']: o for o in old.values() if o['status'] != 'draft' and not o.get('added')}
    out = []
    for x in new:
        o = by_text.get(x['text'])   # matched by text: a line inserted above renumbers the ids, not the cases
        if o: out.append(dict(o, id=x['id'], source=x['source'])); n['kept'] += 1
        else: out.append(x); n['draft'] += 1
    out += [o for i, o in old.items() if o['status'] != 'draft' and i not in {x['id'] for x in new} and o.get('added')]   # cases step 2 added
    json.dump(out, open(path, 'w'), indent=1, ensure_ascii=False)
allc = [x for f in sorted(os.listdir(OUT)) for x in json.load(open(os.path.join(OUT, f)))]
json.dump([dict(id=x['id'], reqs=x['reqs']) for x in allc], open('ch7/tests.json', 'w'), indent=0)
from collections import Counter
print(f"{len(allc)} cases in {len(cases)} files; {dict(Counter(x['level'] for x in allc))}; kinds {dict(Counter(x['kind'] for x in allc))}; "
      f"run parsed {sum(1 for x in allc if x['run'])}; {n}")
