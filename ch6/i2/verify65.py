#!/usr/bin/env python3
# traces: F54.e
"""6.5 package verification, step 1 and 2 (ad hoc, until the Go plan tool PL1 replaces it).

Step 1 (split): reads the verification column of each requirement (board-export/work.md) and the units of the 5.6
trace, and gives each verification sentence an owner (DEC-U33): the one package that serves it; the last package
of a chain when the packages that serve it are ordered; 6.6 when they are not. Cross-cutting requirements go to
every package's design input.
Step 2 (contracts): gives every generated contract test (go run ./tests/contracts/list) to one package of its instance's element.
Step 3 (agent): moves a 6.6 sentence that a story acceptance test checks in full out of 6.6 (verify65-stories.yaml).
Writes ch6/i2/verification.md, and beside it trace65.json: every facet with its sentence (TR1), and the chain from each
requirement up to its use cases, stories and value propositions (F31), with the one way of each that the cockpit draws
on a card (ways_of). Usage: python3 -I ch6/i2/verify65.py. Exit 1 on an error; a value that is lost on the way is a warning."""
import json, os, re, subprocess, sys
from collections import defaultdict
import yaml

D = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(D))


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


def cue_export(d):
    """The concrete view of the contracts: `cue export` of contracts.cue. No JSON copy is kept (MSG1.4)."""
    import shutil, subprocess
    c = shutil.which('cue') or os.path.expanduser('~/go/bin/cue')
    r = subprocess.run([c, 'export', '.', '--out', 'json'], cwd=d, capture_output=True, text=True)
    if r.returncode:
        sys.exit('error: cue export of ' + d + ' failed:\n' + r.stderr)
    return json.loads(r.stdout)


def verification_column(lines):
    """The verification column of the requirements (board-export/work.md), split per facet: (ver, backlogged). ver maps
    each unit (F56.a, or a whole requirement such as Q13) to its sentence; backlogged holds the facets that only name
    what is backlogged; facet_letters maps each requirement to the letters of its facets."""
    ver, backlogged, facet_letters = {}, set(), {}
    for line in lines:
        m = re.match(r'\| ((?:F|IF|C|Q)\d+) \|', line)
        if not m:
            continue
        cells = [c.strip() for c in line.strip().strip('|').split(' | ')]
        rid, text = cells[0], cells[3]
        facet_letters[rid] = re.findall(r'(?:^|<br>)([a-z])\. ', cells[1])
        for fm in re.finditer(r'(?:^|<br>)([a-z])\. Backlogged:', cells[1]):
            backlogged.add(f'{rid}.{fm.group(1)}')
        parts = [p.strip() for p in re.split(r'<br>|; (?=[a-z](?:, [a-z])*[.:] )', text) if p.strip()]
        whole = []
        for p in parts:
            mm = re.match(r'^([a-z](?:\s*(?:,|and|to)\s*[a-z])*)\s*[.:]\s+(.*)$', p)
            if mm:
                letters = re.findall(r'\b[a-z]\b', mm.group(1))   # not the letters of "and"
                if ' to ' in mm.group(1):
                    a, z = letters[0], letters[-1]
                    letters = [chr(c) for c in range(ord(a), ord(z) + 1)]
                for x in letters:
                    ver[f'{rid}.{x}'] = mm.group(2)
            else:
                whole.append(p)
        if whole:
            ver[rid] = '<br>'.join(whole)
    return ver, backlogged, facet_letters


def trace_of(ver, backlogged, letters=None):
    """The trace a card is checked against (TR1): every facet that has a 6.5 verification sentence, with it. A card
    serves only these facets, and its O2 names only their units (SEChecks.traceProblems in the cockpit). A sentence
    for the whole requirement ("Test per facet ...") is each of its facets' sentence too, so each facet is in the
    trace."""
    units = dict(ver)
    for rid, xs in (letters or {}).items():
        if rid in ver:
            for x in xs:
                units.setdefault(f'{rid}.{x}', ver[rid])
    return {'source': 'board-export/work.md, the verification column; written by ch6/i2/verify65.py',
            'facets': {u: units[u] for u in sorted(units) if u not in backlogged}}


LEVELS = ['requirement', 'use case', 'story', 'value proposition']   # the chain, bottom to top
# The kinds of file in it, each with its level and where its text stands.
FILES = {'use-case': (LEVELS[1], r'^Main path[^:\n]*: (.*)'), 'story': (LEVELS[2], r'^\*\*Want\*\*\s*\n+((?:.+\n?)+)')}


def _named(text, sep):
    """The short name a text starts with ("Send back: the person ..."), and the rest: ('', text) without one."""
    m = re.match(r'([^.:;|]{2,45})' + re.escape(sep) + r' (?=\S)', text)
    if not m or re.search(r'\b(shall|should)\b', m.group(1)):
        return '', text
    return m.group(1), text[m.end():]


def _item(kind, title, text, up, path='', why=''):
    text = text.replace('<br>', '\n').strip()
    return {k: v for k, v in (('kind', kind), ('title', title), ('text', text[:1].upper() + text[1:]),
                              ('why', why.replace('<br>', '\n')), ('path', path), ('up', up)) if v or k == 'up'}


def from_cell(cell):
    """The From cell of a requirement, as {letter: names}; the letter '' is the requirement itself. Its first line names
    what the requirement serves, the main use case and the main value proposition first; a line `c: ...` or `a, b: ...`
    names what differs for those parts. The word EVERY marks what holds for every issue. (names, errors)."""
    out, errors = {}, []
    for n, line in enumerate(cell.split('<br>')):
        m = re.match(r'([a-z](?:, [a-z])*): (.*)', line.strip())
        if n and not m:
            errors.append(f'the From line {line.strip()!r} names no part, expected `c: ...`')
            continue
        line = re.sub(r'UC(\d+) to UC(\d+)', lambda r: ', '.join(f'UC{i}' for i in range(int(r[1]), int(r[2]) + 1)), m[2] if m else line)
        for x in m[1].split(', ') if m else ['']:
            out[x] = [u.strip() for u in line.split(',') if u.strip() not in ('', '-')]
    return out, errors


def items_of(work, files, work_path='board-export/work.md'):
    """The chain as (items, errors). `work` is the text of work.md, `files` maps the path of each use case and story to
    its text. An item is {kind, title, text, why, path, up}: `up` names the items it serves. A facet has no kind, its
    `up` is its requirement, and what its own From line names. A requirement goes up by its From column, a use case and
    a story by the `traces` of its front matter. A risk, a decision and the like is an item only where a From column
    names it."""
    out, errors, raid, off, rows = {}, [], {}, set(), []
    for line in work.split('\n'):
        m = re.match(r'\| ((?:F|IF|C|Q)\d+) \| ', line)
        if m:
            rows.append((m.group(1), [c.strip() for c in line.strip().strip('|').split(' | ')]))
        m = re.match(r'\| ([A-Z]+\d+) \| (Risk|Assumption|Issue|Dependency|Decision|Debt) \| (.*?) \| ', line)
        if m:
            raid[m.group(1)] = _item(m.group(2).lower(), '', m.group(3), [], work_path)
    for rid, c in rows:
        parts = re.split(r'(?:^|<br>)(?=[a-z]\. )', c[1])
        title, text = _named(parts[0], '.')
        # a requirement whose text starts with no name takes the first words of its Adds column
        title = title or re.split(r'[,;:.] ', c[6])[0].replace('*', '')
        source, bad = from_cell(c[5])
        errors += [f'{rid}: {e}' for e in bad]
        out[rid] = _item(LEVELS[0], title, text, source.pop(''), work_path, c[4])
        if rid[0] == 'Q':
            m = re.match(r'([A-Z][a-z]+: [^,]+)', c[2])
            if m:
                out[rid]['quality'] = m[1]
            else:
                errors.append(f'{rid}: names no ISO quality, expected such as `Flexibility: installability` in the column Quality')
        for p in parts[1:]:
            title, text = _named(p[3:], ':')
            if title != 'Backlogged':
                out[f'{rid}.{p[0]}'] = _item('', title, text, [rid] + source.pop(p[0], []))
        errors += [f'{rid}: the From line of {x!r} names no part of it' for x in source]
    for path, text in sorted(files.items()):
        m = re.match(r'---\n(.*?)\n---\n(.*)', text, re.S)
        front = yaml.safe_load(m.group(1)) if m else {}
        if front.get('kind') not in FILES:
            continue
        if front.get('state') == 'backlogged':
            off.add(front['id'])
            continue
        kind, where = FILES[front['kind']]
        says = re.search(where, m.group(2), re.M)
        if not says:
            errors.append(f'{path}: has no text of a {kind}, expected {where}')
        out[front['id']] = _item(kind, front['title'], says.group(1) if says else '', front.get('traces') or [], path)
    for m in re.finditer(r'^\*\*([^*\n]+)\*\*\n(Need: .*\nSE: .*\nMeasure: .*)$', work, re.M):
        out[m.group(1)] = _item(LEVELS[3], '', m.group(2), [], work_path)
    if QUALITY in out:
        out[QUALITY]['implied'] = True
    for x in out.values():
        if 'quality' in x and QUALITY in out and QUALITY not in x['up']:
            x['up'].append(QUALITY)
    for x in out.values():
        x['up'] = [u for u in x['up'] if u not in off]
    for i, way in ways_of(out).items():
        out[i].update(way)
    for i, x in list(out.items()):
        x['up'] = [u for u in x['up'] if u != EVERY]
        for u in x['up']:
            if u in raid:
                out.setdefault(u, raid[u])
            elif u not in out:
                errors.append(f'{i} names {u!r}, which is no use case, story, value proposition, requirement or RAID entry')
    return out, errors


EVERY = 'every'   # the word of a From cell that names no item
# The value proposition that every quality requirement serves, where the project has it, after the one its From cell
# names. Above the requirements nobody knows a concrete quality, so a story leads to it without naming it (`implied`):
# which quality it is stands in the item of the requirement (`quality`).
QUALITY = 'Quality'


def _names(items, i, kind, seen=()):
    """The items of a kind that i names; where it names none, those of the requirements it names."""
    up = items[i]['up']
    own = [u for u in up if items.get(u, {}).get('kind') == kind]
    if own:
        return own
    seen = {*seen, i}
    return [v for u in up if u not in seen and items.get(u, {}).get('kind') == LEVELS[0] for v in _names(items, u, kind, seen)]


def _values(items, i):
    """The values that i serves: those it names; else, where it names a use case, that of the story, if the use case has
    one story and this names one value; else those of the requirements it names, or of its story."""
    up, cases = items[i]['up'], _names(items, i, LEVELS[1])
    values = _names(items, i, LEVELS[3])
    if values and (values[0] in up or not cases or cases[0] not in up):
        return values
    stories = _names(items, cases[0], LEVELS[2]) if cases else []
    only = _names(items, stories[0], LEVELS[3]) if len(stories) == 1 else []
    return only if len(only) == 1 else values


def ways_of(items):
    """What the cockpit draws of each requirement and part: {id: {way: [use case, story, value proposition], every}}.
    The way is the first use case it names, else that of its requirement; the first of its values; and the first story
    of the use case that names the value, else the first. A step nobody names is None. `every` marks what holds for
    every issue: it is not what one issue is for."""
    out = {}
    for i, x in items.items():
        if x.get('kind', LEVELS[0]) != LEVELS[0]:
            continue
        case = (_names(items, i, LEVELS[1]) or [None])[0]
        stories = _names(items, case, LEVELS[2]) if case else []
        values = _values(items, i)
        story = next((s for s in stories if values and values[0] in items[s]['up']), stories[0] if stories else None)
        out[i] = {'way': [case, story, values[0] if values else None]}
        # a part with a From line of its own says there whether it holds for every issue
        if EVERY in items[i if 'kind' in x or x['up'][1:] else x['up'][0]]['up']:
            out[i]['every'] = True
    return out


def lost(items):
    """Where a requirement or a part states a value, and no story of any of its use cases names it."""
    out = []
    for i, x in items.items():
        if x.get('kind', LEVELS[0]) != LEVELS[0] or ('kind' not in x and not x['up'][1:]):
            continue
        cases = _names(items, i, LEVELS[1])
        stories = list(dict.fromkeys(s for c in cases for s in _names(items, c, LEVELS[2])))
        for v in _values(items, i):
            if v != QUALITY and stories and not any(v in items[s]['up'] for s in stories):
                out.append(f'{i} states {v}, and no story on its way names it ({", ".join(cases)}: {", ".join(stories)}); '
                           f'remedy: name {v} in the `traces` of the story that delivers it, or correct the From cell')
    return out


def dump_trace(trace):
    """The trace as JSON with one line per facet and per item, so that a diff shows what changed."""
    one = lambda x: json.dumps(x, ensure_ascii=False)
    table = lambda d: '{\n' + ',\n'.join(f'  {one(k)}: {one(v)}' for k, v in d.items()) + '\n }'
    return '{\n' + ',\n'.join(f' {one(k)}: {table(v) if isinstance(v, dict) else one(v)}' for k, v in trace.items()) + '\n}\n'


def contract_tests():
    """The list of the contract tests per instance, as SE's generator gives it now."""
    return subprocess.run(['go', 'run', './tests/contracts/list'], cwd=os.path.join(R, 'se'), stdout=subprocess.PIPE, check=True, encoding='utf-8').stdout


def main():

    # requirements: the verification column, split per facet; facets that only name what is backlogged
    work = open(os.path.join(R, 'board-export', 'work.md')).read()
    ver, backlogged, letters = verification_column(work.splitlines())

    # the cut
    Y, P, errors = load_plan(open(os.path.join(D, 'packages.yaml')).read())
    # the chain up from the requirements
    facets = trace_of(ver, backlogged, letters)
    files = {f'{d}/{f}': open(os.path.join(R, d, f)).read() for d in ('use-cases', 'stories')
             for f in os.listdir(os.path.join(R, d)) if f.endswith('.md')}
    items, wrong = items_of(work, files)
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

    # step 2: every generated contract test to one package (go run ./tests/contracts/list in se/). A test of an
    # instance on a name goes to the package of the instance's element that owns the name; else to the first package
    # of that element that waits on the name's owner; else to the element's first package that is not a spike.
    N = cue_export(os.path.join(D, 'contracts'))
    ports = yaml.safe_load(open(os.path.join(D, 'contracts', 'ports.yaml')))
    elem = {k: v['element'] for k, v in ports.items() if isinstance(v, dict) and 'element' in v}
    owner_of = {n: pid for pid, p in P.items() for n in p.get('names') or []}
    for n in list(N['values']) + list(N['requests']):
        if n not in owner_of:
            errors.append(f'name {n}: no package owns it')
    order = list(P)
    contract = defaultdict(list)
    inst = name = None
    for line in contract_tests().splitlines():
        m = re.match(r'### (\w+) \(', line)
        if m:
            inst = m.group(1)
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
         'Generated by `verify65.py` from the verification column of the requirements, the 5.6 trace, '
         '`packages.yaml` and `contracts/contracts.cue`. A test is written where all it needs is known (DEC-U33). No '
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
          '`go run ./tests/contracts/list` in `se/` lists the tests in full.', '',
          '| Package | Sentences | Contract tests |', '|---|---|---|']
    for pid in P:
        if pkg[pid] or contract[pid]:
            c = defaultdict(int)
            for n, _t in contract[pid]:
                c[n] += 1
            L.append(f"| {pid} | {', '.join(sorted(pkg[pid])) or '-'} | {', '.join(f'`{n}` {k}' for n, k in sorted(c.items())) or '-'} |")
    open(os.path.join(D, 'verification.md'), 'w').write('\n'.join(L) + '\n')
    with open(os.path.join(D, 'trace65.json'), 'w') as f:
        f.write(dump_trace({**facets, 'levels': LEVELS, 'items': items}))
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
