#!/usr/bin/env python3
# traces: F22.g
"""How wide each connection between two modules is: the different elements of the second that the first names (functions, methods, types,
fields, values, constants). The owner's challenge for each overhaul: halve the widest ones, and keep a change inside its module.

Usage: wide.py <names.txt> [<names.txt of before>] [--top 25]
names.txt is the output of names.go.txt for one checkout. A module is a folder below se/internal, and each program below se/cmd. The kit is what
all may use (KIT below): its connections are counted apart, for a word that all share is no coupling of two modules.
It does not see: a name of an event or of a request that both write as text, and how often a call runs."""
import collections, sys

KIT = {'io', 'msg', 'module', 'api', 'errid', 'cli', 'keep', 'atonce', 'testkit', 'tools'}


def module(p):
    q = p.split('/')
    return q[2] if q[:2] == ['se', 'internal'] and len(q) > 3 else '/'.join(q[:3]) if q[1:2] == ['cmd'] else '/'.join(q[:2])


def read(path):
    out = collections.defaultdict(set)
    for l in open(path, encoding='utf-8'):
        a, b, names = l.rstrip('\n').split('\t')
        if module(a) != module(b) and 'testkit' not in a and not a.endswith('_test.go'):
            out[module(a), module(b)] |= {b.rsplit('/', 1)[0] + ':' + n for n in names.split()}
    return out


def main(a):
    top = int(a[a.index('--top') + 1]) if '--top' in a else 25
    files = [x for i, x in enumerate(a) if x != '--top' and (i == 0 or a[i - 1] != '--top')]
    now, was = read(files[0]), read(files[1]) if len(files) > 1 else None
    for title, ok in (('between two modules', lambda k: k[1] not in KIT), ('into the kit', lambda k: k[1] in KIT)):
        total = lambda x: sum(len(v) for k, v in x.items() if ok(k))
        n = lambda x: sum(1 for k in x if ok(k))
        print(f'{title}: {total(now)} elements over {n(now)} connections' + (f'; before {total(was)} over {n(was)}' if was else ''))
        for k, v in sorted(((k, v) for k, v in now.items() if ok(k)), key=lambda x: (-len(x[1]), x[0]))[:top]:
            print(f'  {len(v):4d}  {k[0]} -> {k[1]}' + (f'  (before {len(was.get(k, ()))})' if was else ''))


if __name__ == '__main__':
    main(sys.argv[1:])
