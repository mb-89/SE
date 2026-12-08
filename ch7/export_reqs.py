"""Exports the chapter 3 requirements (board e336, e337) and the RAID register (e321) to ch7/board-export.json.
Input: the file db_list(collection="elements", as_file=true) saves. Use cases are kept from the earlier export.
Usage: python3 -I ch7/export_reqs.py <elements-file>"""
import json, sys, datetime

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
out = {'exported': f'{datetime.date.today()} from board e336, e337 (requirements) and e321 (RAID); use cases from their UC cards',
       'reqs': reqs, 'raid': raid, 'ucs': old['ucs']}
json.dump(out, open('ch7/board-export.json', 'w'), indent=1, ensure_ascii=False)
gone = sorted(set(old['reqs']) - set(reqs)); new = sorted(set(reqs) - set(old['reqs']))
print(f'{len(reqs)} requirements, {len(raid)} RAID rows; new: {new}; gone: {gone}')
