#!/usr/bin/env python3
# traces: F22.g
"""The time of the tests: reads the logs of the jobs of one GitHub run of the workflow check, and gives the time of each package
and test, and what runs in two jobs.

Usage: times.py <folder with one log for each job, <job>.txt> <cores> > times.yaml
Get a log with: gh api repos/<owner>/<name>/actions/jobs/<id>/logs
"""
import collections, os, re, sys, yaml

PKG = re.compile(r'(?:ok  |FAIL)\s+(\S+)\s+([\d.]+)s')
TEST = re.compile(r'^\S+Z\s+--- (PASS|FAIL|SKIP): (Test\w+) \(([\d.]+)s\)')


def read(path):
    pk, tests, wait = {}, {}, []
    for l in open(path, encoding='utf-8', errors='replace'):
        m = TEST.search(l)
        if m:
            wait.append((m[2], m[1], float(m[3])))
        m = PKG.search(l)
        if m:
            p = m[1].replace('se/', '', 1)
            pk[p] = float(m[2])
            for t, r, s in wait:
                tests[p + '::' + t] = (r, s)
            wait = []
    return pk, tests


def main(folder, cores):
    jobs = {f[:-4]: read(os.path.join(folder, f)) for f in sorted(os.listdir(folder)) if f.endswith('.txt')}
    out = {'cores': cores, 'jobs': {}, 'packages': {}}
    for j, (pk, tests) in jobs.items():
        real = sum(s for t, (r, s) in tests.items() if t.split('::Test')[1].startswith('Real'))
        out['jobs'][j] = {'packages': len(pk), 'seconds of all packages': round(sum(pk.values())), 'over 60 s': sum(v > 60 for v in pk.values()),
                          'share of the ten slowest': f'{100 * sum(sorted(pk.values())[-10:]) / sum(pk.values()):.0f} %'}
        if tests:
            out['jobs'][j].update({'tests with a time': len(tests), 'seconds of tests with a real program': round(real),
                                   'seconds of tests that need none': round(sum(s for _, s in tests.values()) - real)})
            out['jobs'][j]['slowest tests'] = {t: s for t, (r, s) in sorted(tests.items(), key=lambda x: -x[1][1])[:25]}
    names = sorted({p for pk, _ in jobs.values() for p in pk}, key=lambda p: -sum(pk.get(p, 0) for pk, _ in jobs.values()))
    out['packages'] = {p: {j: pk[p] for j, (pk, _) in jobs.items() if p in pk} for p in names}
    print('# Where the time of the tests goes at the start of the overhaul. times.py writes this file from the logs of one run on GitHub.')
    yaml.safe_dump(out, sys.stdout, sort_keys=False, width=140, default_flow_style=None)


if __name__ == '__main__':
    main(sys.argv[1], int(sys.argv[2]))
