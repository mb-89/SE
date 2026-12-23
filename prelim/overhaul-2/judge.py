#!/usr/bin/env python3
# traces: F22.g
"""The judge of the contests (contests.md, tournament.md). It changes nothing in the two checkouts but the faults that it puts in and takes out.

  judge.py measure <checkout of the start> <checkout of the entry> --flow <checkout of se-flow> --group <name> [--stage 1|2]
      each measure before and after, for the group and for the whole repository; what breaks the referee's rule; what to read by hand
  judge.py faults <checkout> <list> [--group <name>] [--seen <file>] [--wide]
      puts each fault of the list in, one after the other, runs the tests of its folder and says: found, unseen, or does not fit any more.
      --wide: what the folder does not find is tried again with the real programs (SE_REAL=1), then with each test that the change reaches.
      With --seen, the answer of the start: an entry that misses one that was found there cannot win. The list comes from faults.py
Exit code 1: the entry breaks the rule. The suite itself is run apart: se test --all, or npm test in se-flow.
It cannot see: whether a cut was named, a call by a text that hides an import, a test that only looks as if it checks. The judge reads."""
import json, os, re, subprocess, sys, tempfile, yaml

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import count, debt

MAY = 3.0   # per cent that another measure may get worse


def groups():
    y = yaml.safe_load(open(os.path.join(HERE, 'groups.yaml'), encoding='utf-8'))
    out = {n: {**g, 'repo': r, 'stages': (1, 2)} for r in ('SE', 'se-flow') for n, g in y[r].items()}
    out.update({n: {**g, 'repo': r, 'stages': (2,)} for r, gs in y['tests'].items() for n, g in gs.items()})
    return out


def inside(g, p):
    under = lambda fs: any(p == f or p.startswith(f + '/') for f in fs)
    return under(g['folders']) and not under(g.get('but', []))


def reach_tool():
    """The program of reach.go.txt, built once in the temp folder."""
    d = os.path.join(tempfile.gettempdir(), 'overhaul-reach')
    exe, src = os.path.join(d, 'reach'), open(os.path.join(HERE, 'reach.go.txt'), encoding='utf-8').read()
    main = os.path.join(d, 'main.go')
    if not os.path.exists(exe) or open(main, encoding='utf-8').read() != src:
        os.makedirs(d, exist_ok=True)
        open(main, 'w', encoding='utf-8').write(src)
        if not os.path.exists(os.path.join(d, 'go.mod')):
            subprocess.run(['go', 'mod', 'init', 'reach'], cwd=d, check=True, capture_output=True)
            subprocess.run(['go', 'get', 'golang.org/x/tools@v0.54.0'], cwd=d, check=True, capture_output=True)
            subprocess.run(['go', 'mod', 'tidy'], cwd=d, check=True, capture_output=True)
        subprocess.run(['go', 'build', '-o', exe, '.'], cwd=d, check=True)
    return exe


def not_pure(d, files, g):
    """[functions, lines] of the group and of all that are not pure by themselves."""
    if any(p.endswith('.go') for p in files):
        out = yaml.safe_load(subprocess.run([reach_tool(), os.path.join(d, 'se')], capture_output=True, text=True, check=True).stdout)['pure']
        rows = {k.strip(): v for k, v in walk(out)}
        mine = [v for k, v in rows.items() if inside(g, k)]
        return [sum(v[f][2] for v in mine) for f in ('functions', 'lines')], [rows['all'][f][2] for f in ('functions', 'lines')], rows.get('lines of the I/O modules', 0)
    fns = [(p, f) for p, f in debt.not_pure(d, files)[2] if f['out']]
    size = lambda x: [len(x), sum(f['end'] - f['start'] + 1 for _, f in x)]
    return size([x for x in fns if inside(g, x[0])]), size(fns), 0


def walk(y):
    for k, v in y.items():
        if isinstance(v, dict) and 'functions' in v:
            yield str(k), v
        elif isinstance(v, dict):
            yield from walk(v)
        else:
            yield str(k), v


def numbers(d, flow, g, log):
    files = debt.program(d)
    each = json.loads(debt.run('node', os.path.join(HERE, 'debt.js'), 'lines', flow, d, 'each'))
    kinds = count.count(d, 'HEAD')[1]
    data = lambda ok: sum(n for p, (k, n, _) in kinds.items() if k not in ('program', 'texts') and p not in each and ok(p))
    lines = lambda kind, ok=lambda p: True: sum(n for p, (k, n) in each.items() if k == kind and ok(p))
    mine = lambda p: inside(g, p)
    np, np_all, io = not_pure(d, files, g)
    notes = sum(len(t.splitlines()) - count.code(p, t) for p, t in files.items() if mine(p))
    return {
        'group': {'code': lines('code', mine), 'reach_pct': debt.reach(d, files, log, mine)[0], 'not_pure': np[0], 'not_pure_lines': np[1], 'tests': lines('tests', mine), 'data': data(mine)},
        'all': {'code': lines('code'), 'reach_pct': debt.reach(d, files, log)[0], 'not_pure': np_all[0], 'not_pure_lines': np_all[1], 'tests': lines('tests'), 'data': data(lambda p: True),
                'size_mb': debt.size(d)[0], 'io_lines': io},
        'long_lines': sum(1 for t in files.values() for l in t.splitlines() if len(l) > 180),
        'unfinished': debt.unfinished(d)[0]['all'],
        'comments_and_blanks': notes,
    }


def moved(a, b):
    """old path -> new path, for the files that the entry moved: a commit before the start keeps its file."""
    head = count.git(a, 'rev-parse', 'HEAD').decode().strip()
    rows = count.git(b, 'diff', '-M', '--name-status', '--diff-filter=R', head, 'HEAD').decode('utf-8', 'replace').splitlines()
    return {r.split('\t')[1]: r.split('\t')[2] for r in rows}


def goals(was, g, stage):
    """The numbers of the stage. One that is nothing to win is left out: a reach under 10 %, or fewer than 10 functions."""
    if stage == 1:
        return ('code', 'reach_pct') if was['reach_pct'] >= 10 else ('code',)
    return ('not_pure', 'tests') if was['not_pure'] >= 10 and not g.get('io') else ('tests',)


def measure(a, b, flow, name, stage):
    g = groups()[name]
    log, to = debt.commits(a), moved(a, b)
    was = numbers(a, flow, g, log)
    now = numbers(b, flow, g, [[to.get(p, p) for p in c] for c in log])
    less = lambda k, w='group': round(100 * (was[w][k] - now[w][k]) / was[w][k], 1) if was[w][k] else 0.0
    goal = goals(was['group'], g, stage)
    out = {'group': name, 'stage': stage, 'start': was, 'entry': now, 'less_pct': {k: less(k) for k in was['group']}, 'less_pct_all': {k: less(k, 'all') for k in was['all']},
           'score': round(sum(min(60, less(k)) for k in goal) * 2 / len(goal), 1), 'score_of': list(goal)}
    broken = [f'{k} of the whole repository is {-less(k, "all")} % worse' for k in was['all'] if k != 'data' and less(k, 'all') < -MAY]
    if now['unfinished'] > was['unfinished']:
        broken.append(f'unfinished grew from {was["unfinished"]} to {now["unfinished"]}')
    look = []
    for k in goal:
        if k in ('code', 'tests'):
            mine, whole = was['group'][k] - now['group'][k], was['all'][k] - now['all'][k]
            if whole < .9 * mine:
                look.append(f'{k}: the group lost {mine} lines and the repository only {whole}: where did the rest go?')
    gone = was['comments_and_blanks'] - now['comments_and_blanks']
    if stage == 1 and gone > .5 * max(1, was['group']['code'] - now['group']['code']):
        look.append(f'{gone} of the lines that went are comments or blank: do the texts that explain still stand?')
    grown = now['all']['data'] - was['all']['data']
    if grown > 50:
        look.append(f'data grew by {grown} lines: is it moved code?')
    if now['long_lines'] > was['long_lines'] + 5:
        look.append(f'lines over 180 signs: {was["long_lines"]} before, {now["long_lines"]} now')
    for f in ('se/go.mod', 'package.json'):
        if count.git(b, 'diff', '--name-only', count.git(a, 'rev-parse', 'HEAD').decode().strip(), 'HEAD', '--', f):
            look.append(f'{f} changed: a new library?')
    outside = [p for p in count.git(b, 'diff', '--name-only', count.git(a, 'rev-parse', 'HEAD').decode().strip(), 'HEAD').decode().splitlines() if not inside(g, p)]
    out.update({'breaks_the_rule': broken, 'read_by_hand': look, 'files_outside_the_group': len(outside)})
    yaml.safe_dump(out, sys.stdout, sort_keys=False, width=150, default_flow_style=None)
    return 1 if broken else 0


def tests(d, args, real=''):
    """(found, unseen or not run; the tests that failed): what se test says of the checkout as it stands."""
    r = subprocess.run(['se', 'test', *args], cwd=d, capture_output=True, text=True, env={**os.environ, 'SE_REAL': real})
    said = r.stdout + r.stderr
    red = re.findall(r'(?m)^(\S+::\S+): fail', said)
    if 'build failed' in said:
        return 'the tests do not build', []
    return ('found' if red or re.search(r'\d+ tests? failed', said) else 'unseen' if r.returncode == 0 else 'not run: ' + said.strip().splitlines()[-1][:160]), red


def faults(d, path, name, seen, wide=False):
    if count.git(d, 'status', '--porcelain').strip():
        sys.exit(f'{d} has changes; expected: a clean checkout; remedy: a fresh clone for the judge')
    g = groups()[name] if name else None
    before = {l.split('\t')[0]: l.split('\t')[1].strip() for l in open(seen, encoding='utf-8')} if seen else {}
    bad = 0
    for l in open(path, encoding='utf-8'):
        if l.startswith('#') or not l.strip():
            continue
        h, f, n = l.split('\t')[:3]
        if g and not inside(g, f):
            continue
        key = f'{h}:{f}:{n}'
        diff = subprocess.run(['git', '-C', d, 'diff', f'{h}~1', h, '--', f], capture_output=True, text=True, check=True).stdout
        head, *hunks = re.split(r'(?m)^(?=@@ )', diff)
        if subprocess.run(['git', '-C', d, 'apply', '-R', '-C1', '--recount'], input=head + hunks[int(n) - 1], capture_output=True, text=True).returncode:
            what = 'does not fit'
        else:
            try:
                tries = [([os.path.dirname(f)], '', 'found')] + ([([os.path.dirname(f)], '1', 'found by a real run'), ([], '', 'found elsewhere')] if wide else [])
                for args, real, word in tries:   # its folder, then the real programs there, then each test that the change reaches
                    what, red = tests(d, args, real)
                    if what == 'found' and red:   # a test that is red without the fault too has found nothing
                        subprocess.run(['git', '-C', d, 'stash', '-q'], check=True)
                        still = set(tests(d, red[:3], real)[1])
                        subprocess.run(['git', '-C', d, 'stash', 'pop', '-q'], check=True)
                        real_red = [t for t in red if t not in still] if len(still) < len(red[:3]) else []
                        what = f'{word}\t{len(real_red)} red, first {real_red[0]}' if real_red else 'unseen'
                    if what != 'unseen':
                        break
            finally:
                subprocess.run(['git', '-C', d, 'checkout', '-q', '--', f], check=True)
        worse = before.get(key, '').startswith('found') and what == 'unseen'
        bad += worse
        print(key, what + (' BEFORE IT WAS FOUND' if worse else ''), sep='\t', flush=True)
    return 1 if bad else 0


def main(a):
    opt = lambda n, v=None: a[a.index(n) + 1] if n in a else v
    if a[:1] == ['measure']:
        return measure(os.path.abspath(a[1]), os.path.abspath(a[2]), os.path.abspath(opt('--flow')), opt('--group'), int(opt('--stage', '1')))
    if a[:1] == ['faults']:
        return faults(os.path.abspath(a[1]), a[2], opt('--group'), opt('--seen'), '--wide' in a)
    print(__doc__)
    return 2


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
