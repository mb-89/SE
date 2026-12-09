"""7.3 Waves (tool): puts every case in one wave; the waves are the build order, and each wave ends green before the next.
Wave 0: the assumptions (ch7/wave0.md; run against the real tools before the build).
Wave 1: the walking skeleton: per element its first ready case (a thin path through every element), plus the uses of the
        settings (C04, C33), the operation log (C06), the guard (C29) and the answer form (C43).
Wave 2: the other cases of the contracts that three or more elements use (what unblocks the most).
Wave 3: the other contract cases.
Wave 4: the element behaviours.
Wave 5: the use-case paths, end to end; each path is one piece of work, so a worker finishes it and frees its slot.
        Judged tests and the cases not written yet (todo) also go here.
Checks: every case has one wave; wave 1 crosses every element; no case needs a later wave: an element is built in
the first wave that holds one of its own cases (a case of a behaviour of the element, or of a contract the element
owns), and a case that needs an element built in a later wave, or in no wave, is a finding.
Only ready cases with no todo, and judged tests, take part (units.counts).
Usage: python3 ch7/waves.py              -> writes "wave" into se/tests/cases/*.json, ch7/waves.md, and prints the check
       python3 ch7/waves.py --check      -> checks the waves as the case files hold them; writes nothing
       python3 ch7/waves.py --selftest   -> shows on a made-up plan that the "later wave" check fires; writes nothing"""
import json, glob, os, sys
from collections import Counter, defaultdict
from units import counts


def later_wave(allc, owner):
    """The cases that need an element built in a later wave, or in no wave. owner(case) is the element whose own
    case it is, or None."""
    built = {}
    for x in allc:
        if counts(x) and (e := owner(x)):
            built[e] = min(built.get(e, 99), x['wave'])
    out = []
    for x in allc:
        if not counts(x):
            continue
        for e in x['needs']:
            if e not in built:
                out.append(f"{x['id']} (wave {x['wave']}) needs {e}, which no wave builds (no case of its own)")
            elif built[e] > x['wave']:
                out.append(f"{x['id']} (wave {x['wave']}) needs {e}, first built in wave {built[e]}")
    return out


if '--selftest' in sys.argv:
    plan = [dict(id='C01.u1', wave=1, needs=['E1'], status='ready'), dict(id='E2.b1', wave=2, needs=['E2'], status='ready'),
            dict(id='C02.u1', wave=1, needs=['E1', 'E2'], status='ready'), dict(id='C03.u1', wave=1, needs=['E3'], status='ready'),
            dict(id='E4.b1', wave=1, needs=['E4'], status='ready', todo='not written')]
    own = {'C01': 'E1', 'C02': 'E1', 'C03': 'E1'}
    got = later_wave(plan, lambda x: own.get(x['id'].split('.')[0]) or (x['id'].split('.')[0] if x['id'][0] == 'E' else None))
    want = ['C02.u1 (wave 1) needs E2, first built in wave 2', 'C03.u1 (wave 1) needs E3, which no wave builds (no case of its own)']
    print('selftest:', 'fires as it should' if got == want else f'WRONG: {got}')
    sys.exit(0 if got == want else 1)

C = json.load(open('ch6/contracts.json'))['contracts']
D = json.load(open('ch6/designs.json'))['designs']
SKELETON = {'C04', 'C33', 'C06', 'C29', 'C43'}   # C43: the answer form every element uses (CR-4)
fan = Counter()
for cn, c in C.items():
    fan[cn] = len({u.split()[0] for u in c['users'] if u.startswith('E')} | {e.split()[0] for e, d in D.items() if cn in d['uses']})
files = sorted(glob.glob('se/tests/cases/*.json'))
cases = {f: json.load(open(f)) for f in files}
allc = [x for f in files for x in cases[f]]
src = lambda x: x['id'].split('.')[0]
OWNER = {cn: c['owner'].split()[0] for cn, c in C.items()}
first = {}
for x in allc:   # per element: its first ready cli or api case of a contract it owns (it crosses an interface)
    if counts(x) and x['status'] == 'ready' and x['level'] == 'contract' and x['kind'] in ('cli', 'api', 'prompt', 'hook'):
        if (e := OWNER.get(src(x))): first.setdefault(e, x['id'])
for x in allc:   # else its first ready behaviour case
    if counts(x) and x['status'] == 'ready' and x['level'] == 'element':
        first.setdefault(src(x), x['id'])
skeleton_ids = set(first.values())
CHECK = '--check' in sys.argv
for x in ([] if CHECK else allc):
    s = src(x)
    if not counts(x) or x['status'] == 'judged' or x['level'] == 'system': w = 5
    elif x['id'] in skeleton_ids or (s in SKELETON and '.u' in x['id']): w = 1
    elif x['level'] == 'contract': w = 2 if fan[s] >= 3 else 3
    else: w = 4
    x['wave'] = w
if CHECK:
    for x in allc: x['wave'] = x['wave'] if x.get('wave') is not None else 5   # a case with no wave yet: the last
else:
    for f in files: json.dump(cases[f], open(f, 'w'), indent=1, ensure_ascii=False)

report, have = [], defaultdict(set)
for x in allc:
    if counts(x) and x['status'] == 'ready':
        for e in x['needs']: have[x['wave']].add(e)
els = {e.split()[0] for e in D}
if missing := els - have[1]: report.append(f'wave 1 does not cross {", ".join(sorted(missing))}')
for x in allc:
    if counts(x) and (miss := set(x['needs']) - els):
        report.append(f"{x['id']}: needs {', '.join(sorted(miss))}, which is no element")
report += later_wave(allc, lambda x: OWNER.get(src(x)) if src(x) in OWNER else (src(x) if src(x) in els else None))

per = Counter((x['wave'], 'todo' if x.get('todo') else x['status']) for x in allc)
L = ['# Waves (7.3; generated by `ch7/waves.py`)', '', 'Wave 0 is in [wave0.md](wave0.md).', '',
     '| Wave | What | Ready | Todo (not written yet) | Judged | Elements |', '|---|---|---|---|---|---|']
WHAT = {1: 'walking skeleton: one case per element; settings, op log, guard', 2: 'contracts that three or more elements use',
        3: 'the other contract cases', 4: 'element behaviours', 5: 'use-case paths end to end; judged tests; todo cases'}
for w in range(1, 6):
    L.append(f"| {w} | {WHAT[w]} | {per[(w, 'ready')]} | {per[(w, 'todo')]} | {per[(w, 'judged')]} | {', '.join(sorted(have[w]))} |")
L += ['', '## Wave 1 cases', ''] + [f"- `{x['id']}` {x['text'][:110]}" for x in allc if x['wave'] == 1]
L += ['', '## Check', ''] + ([f'- {r}' for r in report] or ['- no findings'])
if not CHECK: open('ch7/waves.md', 'w').write('\n'.join(L) + '\n')
print(f"{len(allc)} cases; " + '; '.join(f"wave {w}: {sum(1 for x in allc if x['wave'] == w)}" for w in range(1, 6)) + f"; findings {len(report)}")
for r in report: print(' ', r)
sys.exit(1 if report else 0)
