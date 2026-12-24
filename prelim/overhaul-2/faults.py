#!/usr/bin/env python3
# traces: F22.g
"""Finds real faults of the last weeks that can be put back: the referee's set for the contests (contests.md, "The faults put in").

Usage: faults.py <clean checkout with its history> [--days 21] [--prefix se/] > <file outside the repository>
It works in a worktree of its own beside the output, in the temp folder, and takes it away at the end. For each commit that repairs
something, it takes one piece of the change of the program back and leaves the tests as they are today. A fault counts here when that
piece still applies and its package still builds. Whole repairs rarely apply: the code moved on. Whether a test finds it is the judge's next step: se test on the packages named.
The list tells the entries what to look for. So it never goes into the repository, and no entry gets it.
"""
import os, re, subprocess, sys, tempfile

REPAIR = re.compile(r'\b(fix(es|ed)?|bug|wrong|repairs?|repaired|broken|no longer|lost|fault)\b', re.I)


def git(d, *a, **k):
    return subprocess.run(['git', '-C', d, *a], capture_output=True, text=True, errors='replace', **k)


def main(a):
    top = os.path.abspath(a[0])
    opt = lambda n, v: a[a.index(n) + 1] if n in a else v
    days, prefix = opt('--days', '21'), opt('--prefix', 'se/')
    work = os.path.join(tempfile.mkdtemp(prefix='faults-'), 'w')
    git(top, 'worktree', 'add', '-q', '--detach', work, 'HEAD', check=True)
    seen, usable, tried = 0, 0, {'does not apply': 0, 'does not build': 0}
    found = []
    try:
        for l in git(top, 'log', '--no-merges', f'--since={days} days ago', '--format=%H %s').stdout.splitlines():
            h, _, subject = l.partition(' ')
            if not REPAIR.search(subject):
                continue
            files = [f for f in git(top, 'diff-tree', '-r', '--no-commit-id', '--name-only', h).stdout.splitlines()
                     if f.startswith(prefix) and f.endswith('.go') and not re.search(r'_test\.go$|/testdata/|/testkit/|_gen\.go$', f)]
            if not files or len(files) > 5:   # a change of many files is no single fault
                continue
            seen += 1
            some = False
            for f in files:
                head, *hunks = re.split(r'(?m)^(?=@@ )', git(top, 'diff', f'{h}~1', h, '--', f).stdout)
                for n, hunk in enumerate(hunks, 1):
                    size = len(re.findall(r'(?m)^[-+](?!\s*(//.*)?$)', hunk))
                    if not size or git(work, 'apply', '-R', '-C1', '--recount', input=head + hunk).returncode:
                        tried['does not apply'] += bool(size)
                        continue
                    pkg = './' + os.path.dirname(f)[len('se/'):]
                    ok = subprocess.run(['go', 'build', pkg], cwd=os.path.join(work, 'se'), capture_output=True).returncode == 0
                    git(work, 'checkout', '-q', '--', '.')
                    git(work, 'clean', '-fdq')
                    if not ok:
                        tried['does not build'] += 1
                        continue
                    some = True
                    found.append((h[:9], f, n, size, subject[:100]))
            usable += some
    finally:
        git(top, 'worktree', 'remove', '--force', work)
    print(f'# {seen} repairs in {days} days; {tried}; {len(found)} pieces of {usable} repairs can be put back. Commit, file, piece, changed lines, subject.')
    for f in found:
        print('\t'.join(map(str, f)))


if __name__ == '__main__':
    main(sys.argv[1:])
