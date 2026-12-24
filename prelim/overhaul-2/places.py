#!/usr/bin/env python3
# traces: F22.g
"""The paths that a page names and that a join moved: they stood at the start and are gone now.

Usage: places.py <checkout of the start> <checkout now> [--all]
It reads the committed text of plans, element pages, contracts, issues, help and code comments. A path counts when it was a file or a folder at the start and
is neither now. Beside each it says where the thing went: Git's own view of the rename, else the files that hold the same name now. Without --all it leaves out
what tells of the past and stays as it was: cuts/, prelim/, retros, reviews, reports, scripts of a session and the change log.
Exit code 1: a page names a place that is gone. It cannot see a path that is put together in code, or a name of a function that moved."""
import os, re, subprocess, sys, collections

PAST = re.compile(r'^(cuts|prelim|cards|docs/(scripts|retro|report|review|handover)|ch\d+/(review|gate|i1)|.*(retro|handover|CHANGELOG|field-report))')
TEXT = re.compile(r'\.(md|yaml|yml|cue|go|json|py|js|ts|tsx|sh|txt|golden)$')
TOKEN = re.compile(r'(?<![\w/.-])((?:se/|\.\./|\./)?(?:internal|cmd|process|std|tests|tools|se|docs|ch\d+|stories|use-cases|requirements|book)/[\w./-]*\w)')


def git(d, *a):
    return subprocess.run(['git', '-C', d, *a], capture_output=True, text=True, check=True).stdout


def tree(d):
    fs = set(git(d, 'ls-files').split('\n')) - {''}
    dirs = {'/'.join(f.split('/')[:i]) for f in fs for i in range(1, f.count('/') + 1)}
    return fs, dirs


def main(a):
    old, new = a[0], a[1]
    (of, od), (nf, nd) = tree(old), tree(new)
    head = git(new, 'rev-parse', 'HEAD').strip()
    was = git(old, 'rev-parse', 'HEAD').strip()
    moved = {}
    for l in git(new, 'diff', '--name-status', '-M40%', was, head).split('\n'):
        p = l.split('\t')
        if p[0][:1] == 'R':
            moved[p[1]] = p[2]
    where = collections.defaultdict(list)
    for f in nf:
        where[os.path.basename(f)].append(f)
    out = collections.defaultdict(list)
    for f in sorted(nf):
        if not TEXT.search(f) or PAST.match(f) and '--all' not in a:
            continue
        try:
            t = open(os.path.join(new, f), encoding='utf-8').read()
        except (UnicodeDecodeError, FileNotFoundError):
            continue
        for n, l in enumerate(t.split('\n'), 1):
            for m in TOKEN.finditer(l):
                q = m[1].lstrip('./').rstrip('.')
                for p in (q, 'se/' + q):
                    if (p in of or p in od) and p not in nf and p not in nd:
                        out[p].append(f'{f}:{n}')
                        break
    for p in sorted(out):
        if p in of:
            to = moved.get(p) or ', '.join(where[os.path.basename(p)][:3]) or 'gone'
        else:
            c = collections.Counter(os.path.dirname(v) for k, v in moved.items() if k.startswith(p + '/'))
            to = ', '.join(k for k, _ in c.most_common(3)) or 'gone'
        print(f'{p}  ->  {to}')
        for w in out[p]:
            print('    ' + w)
    print(f'{len(out)} places are gone, named {sum(map(len, out.values()))} times')
    return 1 if out else 0


sys.exit(main(sys.argv[1:]))
