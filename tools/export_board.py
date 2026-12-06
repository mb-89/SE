"""Export the concept-book board to Markdown for a goldfish gate review.

Input: the file that db_list(collection="elements", as_file=true) saves.
Output: <out>/work.md (chapters and RAID register) and <out>/method.md (Methods page).
Gate review containers are left out, so the reviewer is not anchored on earlier reviews.
Usage: python3 -I export_board.py <elements-file> <out-dir>
"""
import json, os, sys

src, out = sys.argv[1], sys.argv[2]
els = {}
for line in open(src):
    i = line.find('{')
    if i < 0:
        continue
    try:
        o = json.loads(line[i:])
    except ValueError:
        continue
    els[o['id']] = o['data']


def inside(d, k):
    c = els[k]
    return c['x'] <= d.get('x', 0) <= c['x'] + c['w'] and c['y'] <= d.get('y', 0) <= c['y'] + c['h']


def table(d):
    cols = sorted(d['cols'], key=lambda c: d['cols'][c]['at'])
    rows = sorted(d['rows'].values(), key=lambda r: r['at'])
    lines = []
    for n, r in enumerate(rows):
        lines.append('| ' + ' | '.join(str(r.get(c, '')).replace('\n', '<br>') for c in cols) + ' |')
        if n == 0:
            lines.append('|' + '---|' * len(cols))
    return '\n'.join(lines)


def text(d):
    return table(d) if d.get('type') == 'table' else (d.get('text') or '').strip()


reviews = [k for k, d in els.items() if d.get('type') == 'container' and 'review' in (d.get('text') or '').lower()]


def section(title, cont=None, page=None):
    items = []
    for k, d in els.items():
        if d.get('type') == 'arrow' or k in reviews or k == cont:
            continue
        if page is not None:
            if d.get('page') != page:
                continue
        elif d.get('page') is not None or not inside(d, cont) or any(inside(d, r) for r in reviews):
            continue
        t = text(d)
        if t:
            items.append((d.get('y', 0), d.get('x', 0), t))
    items.sort()
    return f'# {title}\n\n' + '\n\n'.join(t for *_, t in items) + '\n'


chapters = sorted((d['x'], k) for k, d in els.items()
                  if d.get('type') == 'container' and not d.get('page') and (d.get('text') or '').startswith('Chapter'))
note = ("Note: a text export of a board. Each output card sits beside its step and is joined to it "
        "by a dotted line on the board; the export loses those lines.\n\n")
parts = [section(els[k]['text'], k) for _, k in chapters] + [section('RAID register', page='p4')]
os.makedirs(out, exist_ok=True)
open(os.path.join(out, 'work.md'), 'w').write(note + '\n\n'.join(parts))
open(os.path.join(out, 'method.md'), 'w').write(section('Methods', page='p2'))
print('chapters:', [els[k]['text'][:40] for _, k in chapters])
