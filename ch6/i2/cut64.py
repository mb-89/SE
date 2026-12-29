#!/usr/bin/env python3
# traces: F54.e
"""6.4 cut check (ad hoc, until the Go plan tool PL1 replaces it). Reads ch6/i2/packages.yaml and checks:
fields and kinds, unique IDs, inputs that exist, no cycle, every requirement unit of the 5.6 trace and every 5.4
decision served, every standard name of 6.3 owned by exactly one package, every page of IF4.c its own page package,
card sizes against the DEC-U30 calibration, files owned by two unordered packages, and each trivial mark against the
rule of F56.g (DEC-U32). Schedules by count (DEC-U26): enablers first, then the longest chain.
Writes ch6/i2/packages.md. Usage: python3 -I ch6/i2/cut64.py [workers]. Exit 1 on an error."""
import json, os, re, sys
from collections import defaultdict
import yaml

D = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(D))
N = int(sys.argv[1]) if len(sys.argv) > 1 else 3


class Strict(yaml.SafeLoader):
    pass


def _no_dupes(loader, node, deep=False):
    keys = [loader.construct_object(k, deep=deep) for k, _ in node.value]
    dup = {k for k in keys if keys.count(k) > 1}
    if dup:
        raise yaml.constructor.ConstructorError(None, None, f'duplicate keys {sorted(dup)}', node.start_mark)
    return yaml.SafeLoader.construct_mapping(loader, node, deep)


Strict.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _no_dupes)
Y = yaml.load(open(os.path.join(D, 'packages.yaml')), Loader=Strict)

KINDS = {'spike', 'enabler', 'feature', 'port', 'tool', 'page', 'content'}
REQUIRED = ['title', 'element', 'review', 'kind', 'serves', 'in', 'do', 'out', 'where', 'test']
errors, warnings = [], []

# flatten: a package takes element, review and phase from its group unless it sets them
P, group_of = {}, {}
for gid, g in Y['groups'].items():
    for pid, p in g['packages'].items():
        if pid in P:
            errors.append(f'{pid}: ID used twice')
        q = {k: g.get(k) for k in ('element', 'review', 'phase')}
        q.update(p)
        q['id'], q['group'] = pid, gid
        P[pid], group_of[pid] = q, gid
        if not (pid == gid or pid.startswith(gid + '.')):
            errors.append(f'{pid}: not named after its group {gid}')
for p in P.values():
    for f in REQUIRED:
        if p.get(f) in (None, '', []) and f != 'in':
            errors.append(f"{p['id']}: no {f}")
    if p.get('kind') not in KINDS:
        errors.append(f"{p['id']}: kind {p.get('kind')} not in {sorted(KINDS)}")
    for i in p.get('in') or []:
        if i not in P:
            errors.append(f"{p['id']}: in names unknown {i}")

# cycles and the longest chain after each package
memo = {}
users = defaultdict(list)
for p in P.values():
    for i in p.get('in') or []:
        users[i].append(p['id'])


def tail(i, seen=()):
    if i in seen:
        errors.append('cycle: ' + ' > '.join(seen + (i,)))
        return 0
    if i not in memo:
        memo[i] = 1 + max([tail(u, seen + (i,)) for u in users[i]] or [0])
    return memo[i]


for i in P:
    tail(i)

# coverage: the units of the 5.6 trace, and the 5.4 decisions
trace = json.load(open(os.path.join(R, 'ch5', 'i2', 'fit', 'trace.json')))
units = [(u, how) for u, how, _f, _e in trace['rows']]
served = defaultdict(list)
for p in P.values():
    for s in p['serves']:
        served[s].append(p['id'])
cross = set(Y.get('cross_cutting') or [])


def covered(u):
    base = u.split('.')[0]
    return served.get(u) or served.get(base) or (['every package'] if base in cross else [])


missing_units = [u for u, how in units if how != 'backlogged' and not covered(u)]
for u in missing_units:
    errors.append(f'{u}: served by no package')
known_units = {u for u, _ in units} | {u.split('.')[0] for u, _ in units}
records = open(os.path.join(R, 'ch5', 'i2', 'records.md')).read()
sys.path.insert(0, os.path.join(R, 'tools'))
import raid  # noqa: E402
register = {e['file'] for e in raid.load(os.path.join(R, 'raid')) if e['type'] == 'decision'}
if not register:
    sys.exit('error: no decision found in raid/; nothing was written')
decisions = sorted(set(re.findall(r'\bDEC-\d+[a-z]\b', records)))
missing_decs = [d for d in decisions if d not in served]
for d in missing_decs:
    errors.append(f'{d}: decision served by no package')
known_decs = set(decisions) | set(re.findall(r'\bDEC-U\d+\b', records)) | register
for s, ps in served.items():
    if s.startswith('DEC'):
        if s not in known_decs:
            errors.append(f'{s}: unknown decision, served by {ps}')
    elif s not in known_units:
        errors.append(f'{s}: unknown requirement or facet, served by {ps}')

def contracts_view():
    """The concrete view of the contracts that SE runs, a family as its members (MSG2). No copy of it is kept."""
    import subprocess
    r = subprocess.run(['go', 'run', './tests/contracts/write', '-view'], cwd=os.path.join(R, 'se'), capture_output=True,
                       encoding='utf-8')
    if r.returncode:
        sys.exit('error: the view of the contracts failed:\n' + r.stderr)
    return json.loads(r.stdout)


# standard names: each written or answered by exactly one package
names_y = contracts_view()
std_names = list(names_y['values']) + list(names_y['requests'])
owner = defaultdict(list)
for p in P.values():
    for n in p.get('names') or []:
        owner[n].append(p['id'])
for n in std_names:
    if len(owner[n]) != 1:
        errors.append(f'name {n}: owned by {owner[n] or "no package"}')
for n in owner:
    if n not in std_names:
        errors.append(f'name {n}: not in the contracts ({owner[n]})')

# pages: each page of IF4.c is its own page package
for page, pid in (Y.get('pages') or {}).items():
    if pid not in P:
        errors.append(f'page {page}: package {pid} unknown')
    elif P[pid]['kind'] != 'page':
        errors.append(f'page {page}: {pid} is not of kind page')
for p in P.values():
    if p['kind'] == 'page' and p['id'] not in (Y.get('pages') or {}).values():
        errors.append(f"{p['id']}: page package not in the page list")

# trivial (F56.g, DEC-U32): the planner marks boilerplate; a mark must meet the person nowhere and stand on fixed
# interfaces: reviewed by the person, no page or spike, no person channel, no command or page action, no spike input
FACING = tuple(Y.get('person_facing') or [])
tool_elements = set()   # side tools the person runs as `se tool <name>` in a story: a command outside the hub
for f in sorted(os.listdir(os.path.join(R, 'stories'))):
    if not f.endswith('.md'):
        continue
    for t in re.findall(r'se tool ([a-z][a-z-]*)', open(os.path.join(R, 'stories', f)).read()):
        tool_elements.add(t.replace('-', ' ').capitalize())
facing_names = {n for sec in ('values', 'requests') for n, s in (names_y.get(sec) or {}).items()
                if s.get('commands') or s.get('actions')}
for p in P.values():
    if not p.get('trivial'):
        continue
    why = []
    if p['review'] != 'person':
        why.append('its review is not by the person')
    if p['kind'] in ('page', 'spike'):
        why.append(f"kind {p['kind']}")
    why += [f'serves {s}, a person channel' for s in p['serves'] if str(s).startswith(FACING)]
    why += [f'owns {n}, a command or page action' for n in p.get('names') or [] if n in facing_names]
    why += [f'waits on spike {i}' for i in p.get('in') or [] if i in P and P[i]['kind'] == 'spike']
    if p['element'] in tool_elements:
        why.append(f"element {p['element']} is a side tool the person runs (se tool)")
    for w in why:
        errors.append(f"{p['id']}: marked trivial, but {w}")

# card size (DEC-U30): about 40 words; do about 10, out a few words, tests short phrases
words = lambda v: len(' '.join(map(str, v)).split()) if isinstance(v, list) else len(str(v).split())
size = {}
for p in P.values():
    size[p['id']] = sum(words(p.get(f, '')) for f in ('title', 'do', 'out', 'test'))
    if words(p['do']) > 16:
        warnings.append(f"{p['id']}: process sentence of {words(p['do'])} words (about 10)")
    if words(p['out']) > 8:
        warnings.append(f"{p['id']}: output of {words(p['out'])} words (a few)")
    if size[p['id']] > 60:
        warnings.append(f"{p['id']}: card of {size[p['id']]} words (about 40)")

# files: two packages that own the same path, or one inside the other, must be ordered
reach = {}


def after(i):
    if i not in reach:
        reach[i] = set()
        for j in P[i].get('in') or []:
            reach[i] |= {j} | after(j)
    return reach[i]


shared = tuple(Y.get('shared') or [])
paths = [(w, p['id']) for p in P.values() for w in p['where']]
for a in range(len(paths)):
    for b in range(a + 1, len(paths)):
        (wa, ia), (wb, ib) = paths[a], paths[b]
        if ia == ib or not (wa == wb or (wa.endswith('/') and wb.startswith(wa)) or (wb.endswith('/') and wa.startswith(wb))):
            continue
        if wa.startswith(shared) or wb.startswith(shared):
            continue
        if ia not in after(ib) and ib not in after(ia):
            warnings.append(f'{ia} ({wa}) and {ib} ({wb}) own the same path but are not ordered')

# schedule by count: one package per worker per round, enablers first, then the longest chain
done, rnd, start, worker = set(), 0, {}, {}
while len(done) < len(P) and not errors:
    ready = [i for i in P if i not in done and all(j in done for j in P[i].get('in') or [])]
    if not ready:
        errors.append('schedule stuck')
        break
    ready.sort(key=lambda i: (P[i].get('phase') != 'enabler', -memo[i], i))
    for w, i in enumerate(ready[:N]):
        start[i], worker[i] = rnd + 1, w + 1
    done |= set(ready[:N])
    rnd += 1

# write packages.md
groups = Y['groups']
L = ['# 6.4 Work packages', '',
     'Generated by `cut64.py` from `packages.yaml`. Draft: the cut prepares each work package; a worker writes its design input in the loop (DEC-U30). No time estimates (DEC-U26).', '',
     f'{len(P)} work packages in {len(groups)} groups; {sum(1 for p in P.values() if p.get("phase") == "enabler")} in the enabler phase; '
     f'{sum(1 for p in P.values() if p["kind"] == "page")} pages; {sum(1 for p in P.values() if p["kind"] == "spike")} spikes; {sum(1 for p in P.values() if p.get("trivial"))} trivial (F56.g). '
     f'Card size: median {sorted(size.values())[len(size) // 2]} words. On {N} workers the schedule takes {rnd} rounds.', '',
     f'Checks: {len(errors)} errors, {len(warnings)} warnings. Units of the 5.6 trace served: {len(units) - len(missing_units)} of {len(units)} (1 backlogged); decisions of 5.4 served: {len(decisions) - len(missing_decs)} of {len(decisions)}; standard names owned: {sum(1 for n in std_names if len(owner[n]) == 1)} of {len(std_names)}.', '']
if errors:
    L += ['## Errors', ''] + [f'- {e}' for e in errors] + ['']
if warnings:
    L += ['## Warnings', ''] + [f'- {w}' for w in warnings] + ['']
L += ['## Carried to 6.4', '', '| Item | Where the cut put it |', '|---|---|'] + [f'| {k} | {v} |' for k, v in (Y.get('carried') or {}).items()]
L += ['', '## Pages', '', '| Page | Work package |', '|---|---|'] + [f'| {k} | {v} |' for k, v in (Y.get('pages') or {}).items()]
L += ['', '## Work packages', '']
for gid, g in groups.items():
    L += [f"### {gid} {g['title']}", '', f"{g['element']}; review: {g['review']}" + ('; enabler phase' if g.get('phase') == 'enabler' else ''), '',
          '| ID | Title | Kind | Do | Out | In | Serves | Round |', '|---|---|---|---|---|---|---|---|']
    for pid in g['packages']:
        p = P[pid]
        L.append(f"| {pid} | {p['title']}{' (trivial)' if p.get('trivial') else ''} | {p['kind']} | {p['do']} | {p['out']} | {', '.join(p.get('in') or []) or '-'} | {', '.join(p['serves'])} | {start.get(pid, '-')} |")
    L.append('')
open(os.path.join(D, 'packages.md'), 'w').write('\n'.join(L) + '\n')
print(f"{len(P)} work packages, {len(groups)} groups; {rnd} rounds on {N} workers; {len(errors)} errors, {len(warnings)} warnings")
for e in errors:
    print('ERROR', e)
for w in warnings[:60]:
    print('warn ', w)
sys.exit(1 if errors else 0)
