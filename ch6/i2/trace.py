#!/usr/bin/env python3
# traces: F31.a, F54.e
"""The trace that the flow tool checks a card against (flow.yaml: trace), until SE writes it itself. Reads requirements/, use-cases/, stories/,
raid/ and the value propositions of board-export/work.md. Writes ch6/i2/trace65.json: every facet with the sentence that verifies it
(TR1), and the chain from each requirement up to its use cases, stories and value propositions (F31), with the one way of each
that the cockpit draws on a card (ways_of). Usage: python3 -I ch6/i2/trace.py. Exit 1 on an error; a value that is lost on the way is a
warning."""
import json, os, re, sys
import yaml

D = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(D))
ORDER = ['F', 'IF', 'C', 'Q']   # the order in which the scripts list them


def load(root):
    """The fields of each requirement, in the order of ORDER and their numbers."""
    d = os.path.join(root, 'requirements')
    out = []
    for f in os.listdir(d):
        with open(os.path.join(d, f), encoding='utf-8') as h:
            out.append(yaml.safe_load(h.read().split('---\n')[1]))
    return sorted(out, key=lambda r: (ORDER.index(r['id'].rstrip('0123456789')), int(re.sub(r'\D', '', r['id']))))


def lettered(r):
    """The facets of a requirement that have a letter; none where it is one sentence."""
    return [f for f in r['facets'] if 'letter' in f]


def waits(x):
    """Whether a requirement or a facet is backlogged."""
    return x.get('state') == 'backlogged'


def verification_of(reqs):
    """The verification of the requirements: (ver, backlogged). ver maps each unit (F56.a, or a whole requirement such as
    Q13) to its sentence; where all facets of a requirement have one sentence, it is the one of the requirement too.
    backlogged holds the facets that wait."""
    ver, backlogged = {}, set()
    for r in reqs:
        says = {f['letter']: f['verification']['pass'].replace('\n', '<br>') for f in lettered(r) if not waits(f)}
        backlogged |= {f'{r["id"]}.{f["letter"]}' for f in lettered(r) if waits(f)}
        ver.update({f'{r["id"]}.{x}': t for x, t in says.items()})
        if not says:
            says = {'': r['facets'][0]['verification']['pass'].replace('\n', '<br>')}
        if len(set(says.values())) == 1:
            ver[r['id']] = next(iter(says.values()))
    return ver, backlogged


def trace_of(ver):
    """The trace a card is checked against (TR1): every facet that has a verification sentence, with it. A card
    serves only these facets."""
    return {'source': 'the verification of each file in requirements/; written by ch6/i2/trace.py',
            'facets': {u: ver[u] for u in sorted(ver)}}


LEVELS = ['requirement', 'use case', 'story', 'value proposition']   # the chain, bottom to top
# The kinds of file in it, each with its level and where its text stands.
FILES = {'use-case': (LEVELS[1], r'^Main path[^:\n]*: (.*)'), 'story': (LEVELS[2], r'^\*\*Want\*\*\s*\n+((?:.+\n?)+)')}


def _item(kind, title, text, up, path='', why=''):
    text = text.replace('<br>', '\n').strip()
    return {k: v for k, v in (('kind', kind), ('title', title), ('text', text[:1].upper() + text[1:]),
                              ('why', why.replace('<br>', '\n')), ('path', path), ('up', up)) if v or k == 'up'}


RAID = 'se-std/item/raid'   # the template of an entry of the RAID register


def _quality(names):
    """The qualities of a requirement as one name: "Flexibility: adaptability and installability"."""
    of, _, first = names[0].partition(': ')
    more = [n.removeprefix(of + ': ') for n in names[1:]]
    return of[:1].upper() + of[1:] + ''.join([': ' + ' and '.join([first] + more)] if first else [])


def items_of(reqs, work, files, work_path='board-export/work.md'):
    """The chain as (items, errors). `reqs` are the fields of the requirements, `work` is the text of work.md, `files` maps
    the path of each use case, story and RAID entry to its text. An item is {kind, title, text, why, path, up}: `up` names
    the items it serves. A facet has no kind, its `up` is its requirement, and what it traces to itself. Each item goes up by the
    `traces` of its front matter. The word EVERY there marks what holds for every issue. A risk, a decision and the like is
    an item only where a requirement traces to it."""
    out, errors, raid, off = {}, [], {}, set()
    for r in reqs:
        rid = r['id']
        out[rid] = _item(LEVELS[0], r['title'], r['statement'], list(r['traces']), f'requirements/{rid}.md', r['why'])
        if r['kind'] == 'quality':
            if r.get('qualities'):
                out[rid]['quality'] = _quality(r['qualities'])
            else:
                errors.append(f'{rid}: names no ISO quality, expected such as `flexibility: installability` in its qualities')
        for f in lettered(r):
            if not waits(f):
                out[f'{rid}.{f["letter"]}'] = _item('', f['name'], f['text'], [rid] + f.get('traces', []))
    for path, text in sorted(files.items()):
        m = re.match(r'---\n(.*?)\n---\n(.*)', text, re.S)
        front = yaml.safe_load(m.group(1)) if m else {}
        if front.get('template') == RAID:
            raid[front['id']] = _item(front['type'], '', m.group(2), [], path)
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


EVERY = 'every'   # the word in `traces` that names no item
# The value proposition that every quality requirement serves, where the project has it, after the one that it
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
        # a part with traces of its own says there whether it holds for every issue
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
                           f'remedy: name {v} in the `traces` of the story that delivers it, or correct the `traces` of {i.split(".")[0]}')
    return out


def dump_trace(trace):
    """The trace as JSON with one line per facet and per item, so that a diff shows what changed."""
    one = lambda x: json.dumps(x, ensure_ascii=False)
    table = lambda d: '{\n' + ',\n'.join(f'  {one(k)}: {one(v)}' for k, v in d.items()) + '\n }'
    return '{\n' + ',\n'.join(f' {one(k)}: {table(v) if isinstance(v, dict) else one(v)}' for k, v in trace.items()) + '\n}\n'


def main():
    reqs = load(R)
    ver, _ = verification_of(reqs)
    facets = trace_of(ver)
    files = {f'{d}/{f}': open(os.path.join(R, d, f)).read() for d in ('use-cases', 'stories', 'raid')
             for f in os.listdir(os.path.join(R, d)) if f.endswith('.md')}
    items, errors = items_of(reqs, open(os.path.join(R, 'board-export', 'work.md')).read(), files)
    errors += [f'{u}: has a verification sentence, and is no requirement and no facet of one' for u in facets['facets'] if u not in items]
    with open(os.path.join(D, 'trace65.json'), 'w') as f:
        f.write(dump_trace({**facets, 'levels': LEVELS, 'items': items}))
    for w in lost(items):
        print('WARNING', w)
    for e in errors:
        print('ERROR', e)
    print(f'{len(facets["facets"])} sentences, {len(items)} items; errors {len(errors)}')
    sys.exit(1 if errors else 0)


if __name__ == '__main__':
    main()
