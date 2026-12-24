#!/usr/bin/env python3
# traces: F54.e
"""6.1 check (ad hoc, until the runner's case generator AT1.2 replaces it). Reads stories/story-*.md.
Each row of a story's table has one usage under "## Usage", with the row's "You do" text as its heading. A row
where SE does nothing needs no usage. A usage with a fenced block needs an "# expect:" line. A usage without a
fenced block is prose: SE acts on its own, or you act outside SE; it is listed, not an error.
A story with `backlogged:` in its front matter is skipped. Usage: python3 -I ch6/i2/usage61.py. Exit 1 on an error."""
import glob, os, re, sys

R = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
errors, prose, n_rows, n_usage = [], [], 0, 0
for f in sorted(glob.glob(os.path.join(R, 'stories', 'story-*.md'))):
    st = os.path.basename(f)[:-3]
    t = open(f).read()
    if re.search(r'^backlogged:', t.split('\n---', 2)[1] if t.startswith('---') else '', re.M):
        continue   # a backlog mark in the front matter only (G6-9)
    rows = []
    for line in t.split('\n## ')[0].splitlines():
        c = [x.strip() for x in line.strip().strip('|').split('|')]
        if line.startswith('| ') and len(c) == 2 and c[0] != 'You do' and not c[0].startswith('---'):
            rows.append(c)
    if '\n## Usage' not in t:
        errors.append(f'{st}: no "## Usage" section')
        continue
    u = t.split('\n## Usage', 1)[1].split('\n## ', 1)[0]
    blocks = {m.group(1).strip(): m.group(2) for m in re.finditer(r'^### (.+?)\n(.*?)(?=^### |\Z)', u, re.M | re.S)}
    for you, se in rows:
        n_rows += 1
        if you not in blocks:
            if se:
                errors.append(f'{st}: row "{you}" has no usage')
            continue
        n_usage += 1
        b = blocks[you]
        if '```' not in b:
            prose.append(f'{st}: {you}')
        elif not re.search(r'#\s*expect:', b):
            errors.append(f'{st}: usage "{you}" has a block but no "# expect:" line')
    for h in blocks:
        if h not in [r[0] for r in rows]:
            errors.append(f'{st}: usage "{h}" matches no row')
print(f'{n_rows} rows, {n_usage} usages, {len(prose)} in prose; errors {len(errors)}')
for p in prose:
    print('prose', p)
for e in errors:
    print('ERROR', e)
sys.exit(1 if errors else 0)
