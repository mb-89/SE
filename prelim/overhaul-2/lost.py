#!/usr/bin/env python3
# traces: F22.g
"""What a change takes away from the trace: each sentence of a requirement, story or use case that loses a test, a case, a part of the program
or a page that says it serves it. The owner's lesson: "If we delete something, the system should tell us what we lose mechanically."

Usage: lost.py <checkout before> <checkout after>
A support is a place with "serves: <ID>" or "traces: <ID>" (for a Go test: the test below it, by its name, so a test that only moved is no loss), and a case or a
page with a `serves` list. LAST: nothing serves the sentence any more. It cannot see: a test that keeps its name and asks less."""
import collections, os, re, subprocess, sys

ID = r'(?:IF|IT|UC|[CFQS])\d+(?:\.\w+)*'
MARK = re.compile(r'\b(?:serves|traces):\s*\[?((?:' + ID + r'[\s,]*(?:\[[^\]]*\][\s,]*)?)+)')
LIST = re.compile(r'(?m)^\s*(?:- )?(?:id: (\S+)|(?:serves|refs):\s*$)')


def supports(d):
    out = collections.defaultdict(set)
    for p in subprocess.run(['git', '-C', d, 'ls-files'], capture_output=True, text=True, check=True).stdout.splitlines():
        if not p.endswith(('.go', '.yaml', '.md', '.py', '.cue', '.js')) or p.startswith(('prelim/', 'cuts/', 'cards/', 'board-export/')):
            continue
        ls = open(os.path.join(d, p), encoding='utf-8', errors='replace').read().split('\n')
        case = ''
        for i, l in enumerate(ls):
            if m := re.match(r'\s*- (?:\{)?id: ([\w.-]+)', l):
                case = m[1]
            if not (m := MARK.search(l)):
                continue
            who = p
            if p.endswith('.go'):
                below = next((x for x in (re.match(r'(?:func (?:\([^)]*\) )?|type )(\w+)', y) for y in ls[i:i + 40]) if x), None)
                who = 'test ' + below[1] if below and p.endswith('_test.go') else 'program ' + (below[1] if below and below.start() == 0 else os.path.basename(p))
            elif p.startswith('se/tests/cases'):
                who = 'case ' + case
            for x in re.findall(ID, m[1]):
                out[x].add(who)
    return out


def main(a):
    was, now = supports(a[0]), supports(a[1])
    lost = {k: v - now.get(k, set()) for k, v in was.items() if v - now.get(k, set())}
    for k in sorted(lost, key=lambda k: (bool(now.get(k)), k)):
        print(('LAST  ' if not now.get(k) else '      ') + f'{k}: ' + ', '.join(sorted(lost[k])) + (f'   (still {len(now[k])})' if now.get(k) else ''))
    print(f'{len(lost)} sentences lose a support, {sum(1 for k in lost if not now.get(k))} of them the last one; {len(was)} had one before, {len(now)} have one now')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
