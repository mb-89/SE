# traces: F54.e
"""The RAID register, mechanically (ad hoc; F54.e, judged at the retro under F22.i).

The register is the folder raid/: one file for each entry, by the template se/std/item/raid. The name of a file is the ID of its
entry. IDs are never renamed or reused; gaps are fine. The state says what became of an entry. An entry no longer relevant may
be deleted; its ID stays used.

States: open | accepted | closed: <reason> | merged into <ID> | superseded by <ID or source>

Usage:
  python3 -I tools/raid.py check                  the register's rules; exit 1 on a breach
  python3 -I tools/raid.py heat                   the heat map: the live entries by probability and impact
  python3 -I tools/raid.py query [state] [type]   entries by state (open, accepted, closed, ...)
"""
import os, re, sys
import yaml

LIVE = ('open', 'accepted')
TYPES = {'risk': 'R', 'assumption': 'A', 'issue': 'I', 'dependency': 'DEP', 'decision': 'DEC', 'debt': 'D'}
IMPACT = {5: 'severe', 4: 'major', 3: 'moderate', 2: 'minor', 1: 'negligible'}
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def load(folder):
    """The entries of the register in the order of their IDs: the fields of the file, `file` its name and `text` what the entry
    says, without a section below it."""
    out = []
    for f in os.listdir(folder):
        if not f.endswith('.md') or f == 'README.md':
            continue
        with open(os.path.join(folder, f), encoding='utf-8') as h:
            head, body = re.fullmatch(r'---\n(.*?\n)---\n(.*)', h.read(), re.S).groups()
        out.append({**yaml.safe_load(head), 'file': f[:-3], 'text': re.split(r'^## ', body, flags=re.M)[0].strip()})
    return sorted(out, key=lambda e: key(e['file']))


def key(x):
    m = re.match(r'([A-Z]+)-?(\d+)([a-z]?)', x)
    return (m.group(1), int(m.group(2)), m.group(3)) if m else (x, 0, '')


def check(entries):
    """What is wrong, one line each."""
    errs, ids = [], {e.get('id') for e in entries}
    for e in entries:
        i, s = e['file'], str(e.get('state', 'open'))
        if e.get('id') != i:
            errs.append(f'{i}: the file has the ID {e.get("id")}; its name is its ID')
        if not re.fullmatch(TYPES.get(e.get('type'), '-') + r'\d+', i):
            errs.append(f'{i}: the type {e.get("type")} does not go with the ID; each type has its letters: {TYPES}')
        if not (s in LIVE or re.match(r'(closed:|merged into|superseded by) \S', s)):
            errs.append(f'{i}: state "{s}" is not one of open, accepted, closed: <reason>, merged into <ID>, superseded by <...>')
        if s.startswith('merged into ') and s.split()[2].rstrip('.,;') not in ids:
            errs.append(f'{i}: merged into an ID the register does not hold')
        if s in LIVE and not all(e.get(k) in range(1, 6) for k in ('probability', 'impact')):
            errs.append(f'{i}: a live entry needs a probability and an impact, 1 to 5')
        if not e['text']:
            errs.append(f'{i}: the entry has no text')
    return errs


def heat(entries):
    """The heat map as a Markdown table."""
    cells = {}
    for e in entries:
        if e.get('state', 'open') in LIVE:
            cells.setdefault((e['impact'], e['probability']), []).append(e['id'])
    rows = ['| Impact ↓ / Probability → | 1 | 2 | 3 | 4 | 5 |', '|---|---|---|---|---|---|']
    return '\n'.join(rows + [f'| {i} {name} | ' + ' | '.join(', '.join(cells.get((i, p), [])) for p in range(1, 6)) + ' |' for i, name in IMPACT.items()])


if __name__ == '__main__':
    cmd, *args = sys.argv[1:] or ['']
    if cmd not in ('check', 'heat', 'query'):
        sys.exit(__doc__)
    es = load(os.path.join(ROOT, 'raid'))
    if cmd == 'check':
        errs = check(es)
        print('\n'.join(errs) or 'ok')
        sys.exit(1 if errs else 0)
    if cmd == 'heat':
        print(heat(es))
    if cmd == 'query':
        want, typ = (args + ['open', None][len(args):])[:2]
        for e in es:
            if e.get('state', 'open').split(':')[0].split(' ')[0] == want and typ in (None, e['type']):
                print(f"{e['id']} | {e['type']} | P{e.get('probability')} I{e.get('impact')} | {e.get('state', 'open')} | {' '.join(e['text'].split())[:100]}")
