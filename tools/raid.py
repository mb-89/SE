# traces: F54.e
"""The RAID register, mechanically (ad hoc until SE's Items element owns it; F54.e, judged at the retro under F22.i).

The register is the board table on the RAID page; every entry has an ID, a type, the entry text, P, I, From and a
State. IDs are never renamed or reused; gaps are fine. Its State says what became of it. An entry no longer relevant may be deleted; its ID stays used (board backlog: "Link model").

States: open | accepted | closed: <reason> | merged into <ID> | superseded by <ID or source>

Usage:
  python3 -I tools/raid.py check <elements-file>                 the register's rules; exit 1 on a breach
  python3 -I tools/raid.py check board-export/work.md           the same on the repository's Markdown export
  python3 -I tools/raid.py heat <elements-file>                  board ops (JSON) that rebuild the heat map
  python3 -I tools/raid.py query <elements-file> [state] [type]  entries by state (open, accepted, closed, ...)
"""
import json, re, sys

LIVE = ('open', 'accepted')


def load(src):
    els = {}
    for line in open(src):
        i = line.find('{')
        if i < 0:
            continue
        try:
            o = json.loads(line[i:])
        except ValueError:
            continue
        els[o['id']] = o
    return els


def load_md(src):
    """The register and the heat map from the board's Markdown export (board-export/work.md), for check and query.
    The register's columns start at c1 (its first cell is "ID"); the heat map's start at c0, as on the board."""
    els, rows, off = {}, None, 0
    for line in open(src).read().split('\nRAID register\n', 1)[-1].splitlines():
        if not line.startswith('|'):
            rows = None
            continue
        c = [x.strip() for x in line.strip().strip('|').split('|')]
        if c[0].startswith('---'):
            continue
        if rows is None:
            k = f'md{len(els) + 1}'
            els[k] = {'id': k, 'version': 0, 'data': {'type': 'table', 'page': 'p4', 'rows': {}}}
            rows, off = els[k]['data']['rows'], 1 if c[0] == 'ID' else 0
        rows[f'r{len(rows)}'] = dict({f'c{i + off}': v for i, v in enumerate(c)}, at=len(rows))
    return els


def tables(els):
    reg = heat = None
    for k, o in els.items():
        d = o['data']
        if d.get('type') != 'table' or d.get('page') != 'p4':
            continue
        head = min(d['rows'].values(), key=lambda r: r['at'])
        if head.get('c1') == 'ID' and head.get('c3') == 'Entry':
            reg = k
        elif str(head.get('c0', '')).startswith('Impact'):
            heat = k
    return reg, heat


def entries(els, reg):
    rows = els[reg]['data']['rows']
    return [(k, r) for k, r in sorted(rows.items(), key=lambda x: x[1]['at']) if r.get('c1') != 'ID']


def state(r):
    return (r.get('c7') or '').strip()


def check(els, reg):
    errs, seen = [], set()
    ids = {r['c1'] for _, r in entries(els, reg)}
    for k, r in entries(els, reg):
        i, s = r.get('c1', ''), state(r)
        if i in seen:
            errs.append(f'{k}: ID {i} is not unique')
        seen.add(i)
        if not (s in LIVE or s.startswith('closed: ') or s.startswith('merged into ') or s.startswith('superseded by ')):
            errs.append(f'{i}: state "{s}" is not one of open, accepted, closed: <reason>, merged into <ID>, superseded by <...>')
        if s.startswith('merged into ') and s.split()[2].rstrip('.,;') not in ids:
            errs.append(f'{i}: merged into an ID the register does not hold')
        if s in LIVE and not (str(r.get('c4', '')).isdigit() and str(r.get('c5', '')).isdigit()):
            errs.append(f'{i}: a live entry needs P and I')
    return errs


def key(x):
    m = re.match(r'([A-Z]+)-?(\d+)([a-z]?)', x)
    return (m.group(1), int(m.group(2)), m.group(3)) if m else (x, 0, '')


def heat(els, reg, hk):
    cells = {}
    for _, r in entries(els, reg):
        if state(r) in LIVE:
            cells.setdefault((int(r['c5']), int(r['c4'])), []).append(r['c1'])
    rows = {}
    for k, r in els[hk]['data']['rows'].items():
        if str(r.get('c0', '')).startswith('Impact'):
            continue
        imp = int(str(r['c0']).split()[0])
        rows[k] = {f'c{p}': ', '.join(sorted(cells.get((imp, p), []), key=key)) for p in range(1, 6)}
    return [{'op': 'update', 'path': f'elements/{hk}', 'ifVersion': els[hk]['version'], 'data': {'rows': rows}}]


if __name__ == '__main__':
    cmd, src = sys.argv[1], sys.argv[2]
    els = load_md(src) if src.endswith('.md') else load(src)
    reg, hk = tables(els)
    if cmd == 'check':
        errs = check(els, reg)
        print('\n'.join(errs) or 'ok')
        sys.exit(1 if errs else 0)
    if cmd == 'heat':
        print(json.dumps(heat(els, reg, hk), ensure_ascii=False))
    if cmd == 'query':
        want = sys.argv[3] if len(sys.argv) > 3 else 'open'
        typ = sys.argv[4] if len(sys.argv) > 4 else None
        for _, r in entries(els, reg):
            if state(r).split(':')[0].split(' ')[0] == want and (typ is None or r.get('c2') == typ):
                print(f"{r['c1']} | {r.get('c2')} | P{r.get('c4')} I{r.get('c5')} | {state(r)} | {r.get('c3', '')[:100]}")
