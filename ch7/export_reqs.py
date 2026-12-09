"""Exports the chapter 3 requirements (board e336, e337), the RAID register (e321) and the chapter 2 story rows
to ch7/board-export.json. Chapter 7 writes one acceptance case per story row.
Input: the file db_list(collection="elements", as_file=true) saves. Use cases are kept from the earlier export.
A story is a container on page p1 whose text starts "Story <id>: <title>"; its rows come from the table inside it
whose first row is "You do | SE does".
Usage: python3 -I ch7/export_reqs.py <elements-file>"""
import json, sys, datetime, re

els = {}
for line in open(sys.argv[1]):
    i = line.find('{')
    if i < 0: continue
    try: o = json.loads(line[i:])
    except ValueError: continue
    els[o['id']] = o['data']

def rows(eid):
    return sorted(els[eid]['rows'].values(), key=lambda r: r['at'])

old = json.load(open('ch7/board-export.json'))
reqs = {}
for eid in ('e336', 'e337'):
    for r in rows(eid):
        rid = str(r.get('a', '')).strip()
        if not rid or rid == 'ID' or not r.get('b'): continue
        reqs[rid] = {'text': r['b'], 'kind': r.get('c', ''), 'verification': r.get('d', ''), 'why': r.get('e', ''), 'from': r.get('f', '')}
raid = {}
for r in rows('e321'):
    rid = str(r.get('c1', '')).strip()
    if not rid or rid == 'ID' or not r.get('c3'): continue
    raid[rid] = {'type': r.get('c2', ''), 'entry': r['c3'], 'P': r.get('c4', ''), 'I': r.get('c5', ''), 'from': r.get('c6', '')}
def inside(d, c):
    x, y = d.get('x'), d.get('y')
    return isinstance(x, (int, float)) and isinstance(y, (int, float)) and c['x'] <= x <= c['x'] + c['w'] and c['y'] <= y <= c['y'] + c['h']
stories = []
for cid, c in els.items():
    m = re.match(r'Story ([\d.]+): (.+)', str(c.get('text', '')))
    if c.get('type') != 'container' or c.get('page', 'p1') != 'p1' or not m: continue
    for tid, t in els.items():
        if t.get('type') != 'table' or t.get('page', 'p1') != 'p1' or not inside(t, c): continue
        rs = rows(tid); cols = sorted(t['cols'], key=lambda k: t['cols'][k]['at'])
        if not rs or [rs[0].get(k) for k in cols[:2]] != ['You do', 'SE does']: continue
        stories.append({'id': m.group(1), 'title': m.group(2).strip(), 'board': tid,
                        'rows': [{'you_do': r.get(cols[0], ''), 'se_does': r.get(cols[1], '')} for r in rs[1:]]})
stories.sort(key=lambda s: [int(p) for p in s['id'].split('.')])
out = {'exported': f'{datetime.date.today()} from board e336, e337 (requirements), e321 (RAID) and the chapter 2 story tables; use cases from their UC cards',
       'reqs': reqs, 'raid': raid, 'ucs': old['ucs'], 'stories': stories}
json.dump(out, open('ch7/board-export.json', 'w'), indent=1, ensure_ascii=False)
gone = sorted(set(old['reqs']) - set(reqs)); new = sorted(set(reqs) - set(old['reqs']))
print(f'{len(reqs)} requirements, {len(raid)} RAID rows, {len(stories)} stories with {sum(len(s["rows"]) for s in stories)} rows; new: {new}; gone: {gone}')
