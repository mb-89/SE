# traces: F54.e
"""Export the concept-book board to Markdown for a goldfish gate review.

Input: the file that db_list(collection="elements", as_file=true) saves.
Output: <out>/work.md (chapters, RAID register, step models) and <out>/method.md (Methods page).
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


# Where the rows of a table of the board live now, by the head of the table: the export leaves it out (BD1.1, BD1.2).
MOVED = {'| ID | Requirement |': 'requirements/', '| ID | Type | Entry |': 'raid/'}


def text(d):
    if d.get('type') != 'table':
        return (d.get('text') or '').strip()
    t = table(d)
    return next((f'The rows are the files in `{home}`.' for head, home in MOVED.items() if t.startswith(head)), t)


reviews = [k for k, d in els.items() if d.get('type') == 'container' and 'review' in (d.get('text') or '').lower()]
contexts = [k for k, d in els.items() if d.get('type') == 'container' and (d.get('text') or '') == 'Context diagram']


def context(k):
    # the context as lines: who connects to whom, through what (the board draws these as arrows)
    def name(i):
        return (els[i].get('text') or i).replace('**', '').replace('\n', ' ')
    groups = [g for g, d in els.items() if d.get('type') == 'container' and g != k and inside(d, k)]
    lines = ['Context diagram']
    for g in groups:
        kids = [name(i) for i, d in els.items() if d.get('type') == 'shape' and inside(d, g)]
        lines.append(f"- {name(g)}: {'; '.join(kids)}")
    for i, d in els.items():
        if d.get('type') == 'arrow' and d.get('from') in els and d.get('to') in els \
                and inside(els[d['from']], k) and inside(els[d['to']], k):
            sign = '⇄' if d.get('head') == 'both' else '→'
            lines.append(f"- {name(d['from'])} {sign} {name(d['to'])}: {d.get('label', '')}")
    return '\n'.join(lines)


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
        elif any(inside(d, c) for c in contexts):
            continue
        t = text(d)
        if t:
            items.append((d.get('y', 0), d.get('x', 0), t))
    for c in contexts:
        if cont is not None and c != cont and inside(els[c], cont):
            items.append((els[c]['y'], els[c]['x'], context(c)))
    items.sort()
    return f'# {title}\n\n' + '\n\n'.join(t for *_, t in items) + '\n'


chapters = sorted((d['x'], k) for k, d in els.items()
                  if d.get('type') == 'container' and not d.get('page') and (d.get('text') or '').startswith('Chapter'))
note = ("Note: a text export of a board. Each output card sits beside its step and is joined to it "
        "by a dotted line on the board; the export loses those lines.\n\n")
parts = [section(els[k]['text'], k) for _, k in chapters] + [section('RAID register', page='p4')]


def step_name(d):
    rows = sorted(d.get('rows', {}).values(), key=lambda r: r['at'])
    return rows[0].get('c1', '') if rows and str(rows[0].get('c2', '')).startswith('Step model') else None


# step models (SIPOC tables) that sit outside every chapter container, sorted by step number
loose = sorted((step_name(d), k) for k, d in els.items() if d.get('type') == 'table' and not d.get('page')
               and step_name(d) and not any(inside(d, c) for _, c in chapters))
parts.append('# Step models\n\n' + '\n\n'.join(table(els[k]) for _, k in loose) + '\n')
os.makedirs(out, exist_ok=True)
open(os.path.join(out, 'work.md'), 'w').write(note + '\n\n'.join(parts))
open(os.path.join(out, 'method.md'), 'w').write(section('Methods', page='p2'))
print('chapters:', [els[k]['text'][:40] for _, k in chapters])
