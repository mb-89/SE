#!/usr/bin/env python3
# traces: F54.e
"""Board write planner for the SE whiteboard artifact.

Turns a set of element changes into the fewest db_write calls the board rules allow:
  call 1: the claim (its own call, as the board asks)
  call 2..n: elements (<=50 ops a call), then board/meta order, the "Next free id" note, the claim clear.
It reads versions from a snapshot (db_list as_file output), so every update carries ifVersion.

Usage:
  board.py plan SNAPSHOT_ELEMENTS SNAPSHOT_BOARD CHANGES.json --claim NAME [--out DIR]
CHANGES.json: {"set": {id: data, ...}, "update": {id: partial, ...}, "delete": [id, ...]}
  New ids must be free and numbered from the "Next free id" note up.
Output: DIR/call1.json, DIR/call2.json ... (compact JSON op lists to paste into db_write),
and a report: sizes, overlaps with existing elements, element count against the 800 limit.
"""
import json, re, sys, os, argparse

NOTE_ID = 'e385'
LIMIT = 800
MAX_OPS = 50

def load_dump(path):
    out = {}
    for line in open(path):
        i = line.find('{')
        if i < 0: continue
        try: e = json.loads(line[i:])
        except ValueError: continue
        if 'id' in e: out[e['id']] = e
    return out

def box(d):
    x, y = d.get('x'), d.get('y')
    if not isinstance(x, (int, float)) or not isinstance(y, (int, float)): return None
    if d.get('type') == 'table':
        w = sum(c.get('w', 100) for c in d.get('cols', {}).values())
        h = 0
        for r in d.get('rows', {}).values():
            lines = 1
            for k, c in d['cols'].items():
                t = str(r.get(k, ''))
                chars = max(1, c.get('w', 100) // 7)
                lines = max(lines, sum(1 + len(p) // chars for p in t.split('\n')))
            h += 8 + 16 * lines
        return x, y, w, h
    return x, y, d.get('w', 300), d.get('h', 40)

def overlap(a, b):
    return a[0] < b[0] + b[2] and b[0] < a[0] + a[2] and a[1] < b[1] + b[3] and b[1] < a[1] + a[3]

def compact(o): return json.dumps(o, ensure_ascii=False, separators=(',', ':'))

def plan(a):
    els = load_dump(a.elements); brd = load_dump(a.board)
    ch = json.load(open(a.changes))
    sets, upds, dels = ch.get('set', {}), ch.get('update', {}), ch.get('delete', [])
    note = els[NOTE_ID]['data']['text']
    nxt = int(re.search(r'Next free id: e(\d+)', note).group(1))
    new = [i for i in sets if i not in els]
    errs = []
    for i in new:
        m = re.fullmatch(r'e(\d+)', i)
        if not m or int(m.group(1)) < nxt: errs.append(f'{i}: not a free id (next free is e{nxt})')
    for i in list(upds) + dels:
        if i not in els: errs.append(f'{i}: update or delete of a missing element')
    if errs: sys.exit('\n'.join(errs))
    meta = brd['meta']; order = meta['data']['order']
    order2 = [i for i in order if i not in dels] + [i for i in new if i not in order]
    count = len(order2)
    # overlaps on the same page, new or moved elements against the rest
    rep = []
    touched = {**sets, **{k: {**els[k]['data'], **v} for k, v in upds.items()}}
    for i, d in touched.items():
        bi = box(d)
        if not bi: continue
        for j, e in els.items():
            if j == i or j in touched or j in dels: continue
            if e['data'].get('page', 'p1') != d.get('page', 'p1'): continue
            bj = box(e['data'])
            if bj and overlap(bi, bj) and e['data'].get('type') not in ('container', 'arrow'):
                rep.append(f'overlap: {i} with {j}')
    ids = sorted(set(new) | set(upds) | set(dels))
    claim_path = f'board/claim-{a.claim}'
    cl = brd.get(f'claim-{a.claim}')
    c1 = [{'op': 'update' if cl else 'set', 'path': claim_path, 'data': {'ids': ids}, **({'ifVersion': cl['version']} if cl else {})}]
    ops = [{'op': 'set', 'path': f'elements/{i}', 'data': d, **({'ifVersion': els[i]['version']} if i in els else {})} for i, d in sets.items()]
    ops += [{'op': 'update', 'path': f'elements/{i}', 'ifVersion': els[i]['version'], 'data': d} for i, d in upds.items()]
    ops += [{'op': 'delete', 'path': f'elements/{i}', 'ifVersion': els[i]['version']} for i in dels]
    top = max([nxt - 1] + [int(i[1:]) for i in new])
    tail = []
    if order2 != order:
        tail.append({'op': 'update', 'path': 'board/meta', 'ifVersion': meta['version'], 'data': {'order': order2}})
    if top >= nxt:
        tail.append({'op': 'update', 'path': f'elements/{NOTE_ID}', 'ifVersion': els[NOTE_ID]['version'],
                     'data': {'text': note.replace(f'Next free id: e{nxt}', f'Next free id: e{top + 1}')}})
    # claim version after call 1 is (old version + 1), or 1 when new
    tail.append({'op': 'update', 'path': claim_path, 'ifVersion': (cl['version'] + 1) if cl else 1, 'data': {'ids': {'__delete__': True}}})
    calls = [c1]
    body = ops + tail
    while body:
        calls.append(body[:MAX_OPS]); body = body[MAX_OPS:]
    os.makedirs(a.out, exist_ok=True)
    for n, c in enumerate(calls, 1):
        open(os.path.join(a.out, f'call{n}.json'), 'w').write(compact(c))
    print(f'calls: {len(calls)} (claim + {len(calls) - 1}); ops: {sum(map(len, calls))}; '
          f'bytes: {[len(compact(c)) for c in calls]}; elements after: {count}/{LIMIT}')
    print(f'new: {new}; updates: {list(upds)}; deletes: {dels}; next free id after: e{top + 1}')
    for r in rep[:30]: print(r)
    if count > LIMIT: sys.exit('over the element limit')

if __name__ == '__main__':
    p = argparse.ArgumentParser(); s = p.add_subparsers(dest='cmd', required=True)
    q = s.add_parser('plan'); q.add_argument('elements'); q.add_argument('board'); q.add_argument('changes')
    q.add_argument('--claim', required=True); q.add_argument('--out', default='board-plan')
    a = p.parse_args(); plan(a)
