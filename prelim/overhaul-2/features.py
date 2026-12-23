#!/usr/bin/env python3
# traces: F22.g
"""What each feature costs: reads features.yaml, counts the lines of each feature with count.py, adds the time of its tests from
times.yaml, and writes both back, from "nobody would miss it" to "the core".

A person or an agent writes name, files, miss (1: nobody would miss it, to 5: the core), serves, seen, loss. The first feature whose
pattern fits a file gets it, so a small feature stands above the package that holds it. A file that no feature has is named.
Usage: features.py
"""
import os, re, yaml
import count

HERE = os.path.dirname(os.path.abspath(__file__))
FILE = os.path.join(HERE, 'features.yaml')


def main():
    d = yaml.safe_load(open(FILE, encoding='utf-8'))
    times = yaml.safe_load(open(os.path.join(HERE, 'times.yaml'), encoding='utf-8'))['packages']
    _, each = count.count(os.path.dirname(os.path.dirname(HERE)), d['at'])
    fs, share, whole, rest = d['features'], {}, {}, {}
    for f in fs:
        f['lines'] = {'program': 0, 'tests': 0, 'data': 0}
    for p, (kind, lines, _c) in each.items():
        if kind in ('texts', 'generated') or p.startswith('prelim/overhaul-2/'):
            continue
        name = re.sub(r'_(real_|contract_|unix_|windows_)?test\.go$', '.go', p)
        f = next((f for f in fs if any(re.search(x, p) or re.search(x, name) for x in f['files'])), None)
        k = {'program': 'program', 'tests': 'tests'}.get(kind, 'data')
        if f is None:
            rest[p] = lines
            continue
        f['lines'][k] += lines
        if p.endswith('_test.go'):  # the time of a package is shared by the lines of its tests
            at = os.path.dirname(p)[3:]
            whole[at] = whole.get(at, 0) + lines
            share.setdefault(f['name'], {})
            share[f['name']][at] = share[f['name']].get(at, 0) + lines
    for f in fs:
        f['seconds'] = round(sum(sum(times.get(at, {}).values()) * n / whole[at] for at, n in share.get(f['name'], {}).items()))
        f['all'] = sum(f['lines'].values())
    fs.sort(key=lambda f: (f['miss'], -f['all']))
    d['sum'] = {'lines': sum(f['all'] for f in fs), 'seconds': sum(f['seconds'] for f in fs)}
    total = 0
    for f in fs:
        total += f['all']
        f['with all above'] = f"{100 * total / d['sum']['lines']:.0f} %"
    keys = ['name', 'miss', 'all', 'lines', 'seconds', 'with all above', 'serves', 'seen', 'loss', 'files']
    d['features'] = [{k: f[k] for k in keys if k in f} for f in fs]
    with open(FILE, 'w', encoding='utf-8') as out:
        out.write('# What each feature of SE costs, from "nobody would miss it" (miss: 1) to the core (miss: 5). features.py counts it.\n')
        yaml.safe_dump(d, out, sort_keys=False, allow_unicode=True, width=140)
    for f in fs:
        print(f"{f['miss']} {f['all']:6} {f['seconds']:5} s {f['with all above']:>5}  {f['name']}")
    for p, n in sorted(rest.items(), key=lambda x: -x[1])[:40]:
        print('  of no feature:', n, p)
    print(len(rest), 'files of no feature,', sum(rest.values()), 'lines;', d['sum'])


if __name__ == '__main__':
    main()
