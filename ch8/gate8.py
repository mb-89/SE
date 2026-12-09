#!/usr/bin/env python3
"""Gate 8 lists: the cases that are not ready, sorted by how they are checked.

Usage: python3 ch8/gate8.py [--md]
Kinds, from the first words of each case's note:
  suite          checked by an I/O contract suite (runs with SE_REAL=1)
  runner         checked by the two runner modes or red mode
  demonstration  a person runs SE on a real machine or a real harness
  inspection     a person reads code, files or documents
  underspecified a contract or design does not say enough; a named gap
  runner-gap     the case runner cannot check the result yet
  other          none of the above
Eval cases are listed apart: an agent judges them at the gate.
"""
import collections, glob, json, os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

KINDS = [
    ('suite', r'^(Checked by the C\d+|Two halves\. The C\d+|The declaration is part)'),
    ('runner', r'^(Checked by the two runner modes|Holds only before the build)'),
    ('runner-gap', r'^Runner gap'),
    ('underspecified', r'^underspecified', ),
    ('demonstration', r'^(Demonstration|Needs |Timing )'),
    ('inspection', r'^(Inspection|Internal to|A rule over every element|A person reads)'),
    ('other', r''),
]


def cases():
    for f in sorted(glob.glob(os.path.join(ROOT, 'se/tests/cases/*.json'))):
        d = json.load(open(f))
        for c in (d if isinstance(d, list) else d.get('cases', [])):
            yield c


def kind(note):
    for k, pat in KINDS:
        if re.match(pat, note, re.I):
            return k
    return 'other'


def main():
    groups = collections.defaultdict(list)
    for c in cases():
        st = c.get('status')
        if st == 'eval':
            groups['eval'].append((c['id'], c.get('note') or c.get('eval') or ''))
        elif st == 'manual':
            note = (c.get('note') or c.get('manual') or '').strip()
            groups[kind(note)].append((c['id'], note))
    order = [k for k, _ in KINDS] + ['eval']
    if '--md' not in sys.argv:
        for k in order:
            print(f'{k:15} {len(groups[k]):3}  ' + ' '.join(i for i, _ in groups[k]))
        return
    for k in order:
        if not groups[k]:
            continue
        print(f'\n### {k} ({len(groups[k])})\n')
        for i, n in groups[k]:
            first = re.split(r'(?<=[.;:])\s', n, 1)[0] if n else ''
            print(f'- {i}: {first}')


if __name__ == '__main__':
    main()
