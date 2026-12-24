#!/usr/bin/env python3
# traces: F54.e
"""6.5 package verification, step 1 and 2 (ad hoc, until the Go plan tool PL1 replaces it).

Step 1 (split): reads the verification of each facet of a requirement (requirements/) and the units of the 5.6
trace, and gives each verification sentence an owner (DEC-U33): the one package that serves it; the last package
of a chain when the packages that serve it are ordered; 6.6 when they are not. Cross-cutting requirements go to
every package's design input.
Step 2 (contracts): gives every generated contract test of contracts.md to one package of its instance's element.
Step 3 (agent): moves a 6.6 sentence that a story acceptance test checks in full out of 6.6 (verify65-stories.yaml).
Writes ch6/i2/verification.md. The trace that the flow tool reads is trace.py's, and so are the requirements and their chain here.
Usage: python3 -I ch6/i2/verify65.py. Exit 1 on an error; a value that is lost on the way is a warning."""
import json, os, re, sys
from collections import defaultdict
import yaml

D = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(D))
sys.path.insert(0, D)
from trace import items_of, load, lost, trace_of, verification_of  # noqa: E402


# The elements that have another name now than in the plan, which is a record.
PLANNED = {'Sentinel': 'Checks'}


def load_plan(text):
    """The cut: packages.yaml as (Y, P, errors). P maps each package id to its card with the group's element and
    review."""
    errors = []
    Y = yaml.load(text, Loader=_KeepDuplicates)
    P = {}
    for gid, g in Y['groups'].pairs:
        if gid in dict(Y['groups'].dups):
            errors.append(f'{gid}: duplicate group id')
        for pid, p in g['packages'].pairs:
            if pid in P:
                errors.append(f'{pid}: duplicate package id')
                continue
            q = {k: g.get(k) for k in ('element', 'review')}
            q.update(p)
            q['group'] = gid
            P[pid] = q
            e = p.get('estimate_min')
            if isinstance(e, bool) or not isinstance(e, (int, float)) or e <= 0:
                errors.append(f'{pid}: no estimate_min (DEC-U68)')
    errors = list(dict.fromkeys(errors))
    return Y, P, errors


class _Pairs(dict):
    """A mapping that keeps every key in order, also a repeated one (pairs), and the repeats (dups)."""


class _KeepDuplicates(yaml.SafeLoader):
    """A safe loader whose mappings keep their repeated keys, so that load_plan can refuse them. A plain load keeps
    the last one and loses the first without a word."""


def _pairs(loader, node):
    m = _Pairs()
    m.pairs, seen, m.dups = [], set(), []
    for k, v in node.value:
        key, val = loader.construct_object(k, deep=True), loader.construct_object(v, deep=True)
        m.pairs.append((key, val))
        if key in seen:
            m.dups.append((key, val))
        seen.add(key)
        m[key] = val
    return m


_KeepDuplicates.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _pairs)


def contracts_page():
    """The page of the contracts that SE runs. No copy of it is kept."""
    import subprocess
    import tempfile
    with tempfile.TemporaryDirectory() as t:
        p = os.path.join(t, 'contracts.md')
        r = subprocess.run(['go', 'run', './tests/contracts/write', p], cwd=os.path.join(R, 'se'), capture_output=True, encoding='utf-8')
        if r.returncode:
            sys.exit('error: the page of the contracts failed:\n' + r.stderr)
        return open(p, encoding='utf-8').read()


def main():

    # the requirements, with the verification of each facet
    reqs = load(R)
    work = open(os.path.join(R, 'board-export', 'work.md')).read()
    ver, backlogged = verification_of(reqs)

    # the cut
    Y, P, errors = load_plan(open(os.path.join(D, 'packages.yaml')).read())
    # the chain up from the requirements
    facets = trace_of(ver)
    files = {f'{d}/{f}': open(os.path.join(R, d, f)).read() for d in ('use-cases', 'stories', 'raid')
             for f in os.listdir(os.path.join(R, d)) if f.endswith('.md')}
    items, wrong = items_of(reqs, work, files)
    errors += wrong + [f'{u}: has a verification sentence, and is no requirement and no facet of one'
                       for u in facets['facets'] if u not in items]

    served = defaultdict(set)
    for pid, p in P.items():
        if p['kind'] == 'spike':   # a spike delivers a note, not the function: it owns no verification sentence
            continue
        for s in p['serves']:
            served[s].add(pid)
    cross = set(Y.get('cross_cutting') or [])
    up = {}


    def before(i):
        if i not in P:  # a card that came after the plan was cut, such as MSG1.7
            return set()
        if i not in up:
            up[i] = set()
            for j in P[i].get('in') or []:
                up[i] |= {j} | before(j)
        return up[i]


    def method(text):
        t = text.lower()
        for k in ('suite', 'test', 'inspection', 'demonstration', 'analysis'):
            if t.startswith(k) or f' {k}' in t[:20]:
                return 'suite test' if k == 'suite' else k
        return 'test'


    # step 1: the split
    trace = json.load(open(os.path.join(R, 'ch5', 'i2', 'fit', 'trace.json')))
    rows = []
    for u, how, _f, _e in trace['rows']:
        if how == 'backlogged':
            continue
        base = u.split('.')[0]
        text = ver.get(u) or ver.get(base)
        if not text and u in backlogged:
            rows.append((u, 'backlogged', '-', 'none', 'names what is backlogged; nothing to verify'))
            continue
        if not text:
            errors.append(f'{u}: no verification sentence')
            continue
        ps = served.get(u) or served.get(base) or set()
        if base in cross and not served.get(u):
            rows.append((u, 'every package', '-', method(text), text))
            continue
        if not ps:
            errors.append(f'{u}: served by no package')
            continue
        if len(ps) == 1:
            rows.append((u, 'one package', next(iter(ps)), method(text), text))
            continue
        last = [x for x in ps if ps - {x} <= before(x)]
        if last:
            rows.append((u, 'last of a chain', last[0] + ' (after ' + ', '.join(sorted(ps - {last[0]})) + ')', method(text), text))
        else:
            rows.append((u, '6.6', ', '.join(sorted(ps)), method(text), text))

    # step 2: every generated contract test to one package (contracts.md, "Contract tests per instance"). A test of an
    # instance on a name goes to the package of the instance's element that owns the name; else to the first package
    # of that element that waits on the name's owner; else to the element's first package that is not a spike.
    page = contracts_page().split('## Contract tests per instance')[1].split('\n## ')[0]
    elem = {}
    owner_of = {n: pid for pid, p in P.items() for n in p.get('names') or []}
    for n in dict.fromkeys(re.findall(r'^- `([^`]+)`', page, re.M)):
        if n not in owner_of:
            print(f'WARNING name {n}: no package of the plan owns it')
    order = list(P)
    contract = defaultdict(list)
    inst = name = None
    for line in page.splitlines():
        m = re.match(r'### (\w+) \((.*)\): \d+ tests$', line)
        if m:
            inst = m.group(1)
            elem[inst] = PLANNED.get(m.group(2), m.group(2))
            continue
        m = re.match(r'- `([^`]+)`', line)
        if m:
            name = m.group(1)
            continue
        if not line.startswith('  - '):
            continue
        mine = [x for x in order if P[x]['element'] == elem[inst] and P[x]['kind'] != 'spike']
        if not mine:
            errors.append(f'instance {inst}: element {elem[inst]} has no package')
            continue
        own = owner_of.get(name)
        pick = own if own in mine else next((x for x in mine if own in before(x)), mine[0])
        contract[pick].append((name, line[4:].split(':')[0]))

    # step 3 (agent): 6.6 sentences that a story acceptance test already checks
    story = yaml.safe_load(open(os.path.join(D, 'verify65-stories.yaml'))) or {}
    six = {r[0] for r in rows if r[1] == '6.6'}
    for u, why in story.items():
        if u not in six:
            errors.append(f'verify65-stories.yaml: {u} is not a 6.6 sentence')
        for f in re.findall(r'story-[\w.-]+', why):
            if not os.path.exists(os.path.join(R, 'stories', f + '.md')):
                errors.append(f'verify65-stories.yaml: {u} names {f}, which does not exist')
    rows = [(u, 'story', why, m, t) if k == '6.6' and u in story else (u, k, o, m, t) for u, k, o, m, t in rows]

    # write
    by = defaultdict(list)
    for r in rows:
        by[r[1]].append(r)
    pkg = defaultdict(list)
    for u, kind, owner, m, t in rows:
        if kind in ('one package', 'last of a chain'):
            pkg[owner.split(' ')[0]].append(u)
    cnt = lambda k: len(by[k])
    L = ['# 6.5 Package verification', '',
         'Generated by `verify65.py` from the verification of the requirements, the 5.6 trace, '
         '`packages.yaml` and `se/internal/msg/contracts.cue`. A test is written where all it needs is known (DEC-U33). No '
         'package test is written here. Each package\'s worker writes its tests in the design input.', '',
         f'{len(rows)} verification sentences: {cnt("one package")} to one package, {cnt("last of a chain")} to the '
         f'last package of a chain, {cnt("6.6")} to 6.6, {cnt("every package")} cross-cutting, {cnt("backlogged")} backlogged. '
         f'{cnt("story")} 6.6 sentences already checked by a story acceptance test. '
         f'{sum(len(v) for v in contract.values())} generated contract tests in {sum(1 for v in contract.values() if v)} packages. '
         f'Errors: {len(errors)}.', '']
    if errors:
        L += ['## Errors', ''] + [f'- {e}' for e in errors] + ['']
    for k, title in (('6.6', 'To 6.6: packages that are not ordered'),
                     ('last of a chain', 'To the last package of a chain'),
                     ('one package', 'To one package'),
                     ('every package', 'Cross-cutting: every design input names how it keeps them'),
                     ('backlogged', 'Backlogged facets: nothing to verify'),
                     ('story', 'Checked by a story acceptance test (step 3)')):
        L += [f'## {title}', '', '| Unit | Owner | Method | Sentence |', '|---|---|---|---|']
        L += [f'| {u} | {o} | {m} | {t} |' for u, _k, o, m, t in sorted(by[k])] + ['']
    L += ['## Per package', '', 'The sentences and the generated contract tests each package must pass; they go on its card. '
          'The tests are listed in full in `contracts.md`.', '',
          '| Package | Sentences | Contract tests |', '|---|---|---|']
    for pid in P:
        if pkg[pid] or contract[pid]:
            c = defaultdict(int)
            for n, _t in contract[pid]:
                c[n] += 1
            L.append(f"| {pid} | {', '.join(sorted(pkg[pid])) or '-'} | {', '.join(f'`{n}` {k}' for n, k in sorted(c.items())) or '-'} |")
    open(os.path.join(D, 'verification.md'), 'w').write('\n'.join(L) + '\n')
    for w in lost(items):   # before the summary: the CI reads the last line
        print('WARNING', w)
    print(f'{len(rows)} sentences: one {cnt("one package")}, chain {cnt("last of a chain")}, 6.6 {cnt("6.6")}, '
          f'cross {cnt("every package")}, story {cnt("story")}; contract tests {sum(len(v) for v in contract.values())} '
          f'in {sum(1 for v in contract.values() if v)} packages; errors {len(errors)}')
    for e in errors:
        print('ERROR', e)
    sys.exit(1 if errors else 0)


if __name__ == '__main__':
    main()
