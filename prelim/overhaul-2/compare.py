#!/usr/bin/env python3
# traces: F22.g
"""Says the reach of a change before and after a cut, over the same commits.

Usage: compare.py <checkout before> <checkout after>
Both are clones or work trees of one repository. The commits are those before the cut, and a file that the cut moved keeps its commits.
Without this the commits of the cut itself, and the files that it moved, change the number.
"""
import os, subprocess, sys
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import debt


def main(before, after):
    def git(d, *a):
        return subprocess.run(['git', '-C', d, *a], capture_output=True, text=True, check=True).stdout
    commits = list(debt.commits(before))
    heads = [git(d, 'rev-parse', 'HEAD').strip() for d in (before, after)]
    moved = {r.split('\t')[1]: r.split('\t')[2] for r in git(after, 'diff', '-M50%', '--diff-filter=R', '--name-status', *heads).splitlines()}
    for d, log in (before, commits), (after, [[moved.get(p, p) for p in c] for c in commits]):
        number, places = debt.reach(d, debt.program(d), log)
        print(f'{number} {d}', *places, sep='\n  ')


if __name__ == '__main__':
    main(*sys.argv[1:])
