#!/usr/bin/env python3
# traces: F22.g
"""The judge of the contests (contests.md, tournament.md). It changes nothing in the two checkouts but the faults that it puts in and takes out.

  judge.py measure <checkout of the start> <checkout of the entry> --flow <checkout of se-flow> --group <name> [--stage 1|2]
      each measure before and after, for the group and for the whole repository; what breaks the referee's rule; what to read by hand
  judge.py faults <checkout> <list> [--group <name>] [--seen <file>] [--wide]
      puts each fault of the list in, one after the other, runs the tests of its folder and says: found, unseen, or does not fit any more.
      --wide: what the folder does not find is tried again with the real programs (SE_REAL=1), then with each test that the change reaches.
      With --seen, the answer of the start: an entry that misses one that was found there cannot win. The list comes from faults.py
  judge.py draw <checkout> [--each 12] > <file outside the repository>
      draws functions of SE by chance, so many in each group, for made. The list is the judge's secret: no entry, no brief and no commit has it
  judge.py made <checkout> <list of functions> [--group <name>] [--seen <file>]
      small faults made in each function of the list, one <path>::<name> in a line (se test --mutate): how many of them a test catches, by group.
      With --seen, the answer of the start: a group that catches a smaller share, or that was not tried to the end, cannot win. A function that the
      entry took away is named: the judge draws another one there and asks both checkouts for it. Print it once with --numbers: without the names
Exit code 1: the entry breaks the rule. The suite itself is run apart: se test --all, or npm test in se-flow.
It cannot see: whether a piece of an old repair is a fault at all (read each once), whether a cut was named, a call by a text that hides an import, a test that only looks as if it checks. The judge reads."""
import json, os, random, re, shutil, subprocess, sys, tempfile, yaml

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


def analyzer():
    """gopure, the analyzer of prelim/pure on provisional/pure (SE#3011), built once in the temp folder."""
    d = os.path.join(tempfile.gettempdir(), 'overhaul-gopure')
    exe, at = os.path.join(d, 'gopure'), 'prelim/pure/spike/go/gopure'
    if not os.path.exists(exe):
        ref = next((r for r in ('HEAD', 'origin/provisional/pure') if subprocess.run(['git', '-C', HERE, 'cat-file', '-e', f'{r}:{at}'], capture_output=True).returncode == 0), None)
        if not ref:
            sys.exit(f'{at} is not there; expected: the branch provisional/pure; remedy: git fetch origin provisional/pure:refs/remotes/origin/provisional/pure')
        os.makedirs(d, exist_ok=True)
        for f in ('go.mod', 'go.sum', 'main.go', 'std.go'):
            open(os.path.join(d, f), 'wb').write(count.git(HERE, 'show', f'{ref}:{at}/{f}'))
        subprocess.run(['go', 'build', '-o', exe, '.'], cwd=d, check=True, env={**os.environ, 'GOFLAGS': '-mod=mod'})
    return exe


def go_functions(d):
    """Each function of SE's program: path, lines, whether it is in a door, whether it touches the outside by itself, whether it calls a function that it was given."""
    said = subprocess.run([analyzer(), '-dir', os.path.join(d, 'se'), '-doors', 'se/internal/io,se/internal/io/port', '-json', '.', './internal/...', './cmd/...'], capture_output=True, text=True, check=True).stdout
    out = []
    for f in json.loads(said):
        own = set(f['Own'].split('+'))
        if not f['Package'].startswith('se/internal/testkit'):
            out.append(('se/' + f['Place'].split(':')[0], f['Lines'], f['Package'].startswith('se/internal/io'), bool(own & {'io', 'time', 'random'}), 'function-value' in own))
    return out


def not_pure(d, files, g):
    """Of the group and of all: the functions that touch the outside by themselves and stand in no door, and their lines. Then the lines of the doors, and
    how many functions call one that was handed in."""
    if any(p.endswith('.go') for p in files):
        fs = go_functions(d)
        hit = [f for f in fs if f[3] and not f[2]]
        size = lambda x: [len(x), sum(f[1] for f in x)]
        return size([f for f in hit if inside(g, f[0])]), size(hit), sum(f[1] for f in fs if f[2]), sum(f[4] for f in fs)
    fns = [(p, f) for p, f in debt.not_pure(d, files)[2] if f['out']]
    size = lambda x: [len(x), sum(f['end'] - f['start'] + 1 for _, f in x)]
    return size([x for x in fns if inside(g, x[0])]), size(fns), 0, 0


def numbers(d, flow, g, log):
    files = debt.program(d)
    each = json.loads(debt.run('node', os.path.join(HERE, 'debt.js'), 'lines', flow, d, 'each'))
    kinds = count.count(d, 'HEAD')[1]
    data = lambda ok: sum(n for p, (k, n, _) in kinds.items() if k not in ('program', 'texts') and p not in each and ok(p))
    lines = lambda kind, ok=lambda p: True: sum(n for p, (k, n) in each.items() if k == kind and ok(p))
    mine = lambda p: inside(g, p)
    np, np_all, io, handed = not_pure(d, files, g)
    notes = sum(len(t.splitlines()) - count.code(p, t) for p, t in files.items() if mine(p))
    return {
        'group': {'code': lines('code', mine), 'reach_pct': debt.reach(d, files, log, mine)[0], 'not_pure': np[0], 'not_pure_lines': np[1], 'tests': lines('tests', mine), 'data': data(mine)},
        'all': {'code': lines('code'), 'reach_pct': debt.reach(d, files, log)[0], 'not_pure': np_all[0], 'not_pure_lines': np_all[1], 'tests': lines('tests'), 'data': data(lambda p: True),
                'size_mb': debt.size(d)[0], 'io_lines': io},
        'long_lines': sum(1 for t in files.values() for l in t.splitlines() if len(l) > 180),
        'unfinished': debt.unfinished(d)[0]['all'],
        'comments_and_blanks': notes,
        'handed_in': handed,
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
    import fair   # each old change counts where the changed part stands now: a file that was split does not drop out
    first = fair.Tree(a, a)
    was = numbers(a, flow, g, fair.fair(a, first, first)[0])
    now = numbers(b, flow, g, fair.fair(a, fair.Tree(a, b), first)[0])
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
    if now['handed_in'] > was['handed_in'] + 2:
        look.append(f'{now["handed_in"] - was["handed_in"]} more functions call one that was handed in: is a read only passed along?')
    if now['all']['io_lines'] > was['all']['io_lines']:
        look.append(f'the doors grew by {now["all"]["io_lines"] - was["all"]["io_lines"]} lines: is each new one a door, or is it logic?')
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
                        again = set(tests(d, red[:3], real)[1])   # and one that is red only now and then has found nothing either
                        real_red = [t for t in red if t not in still and (t in again or t not in red[:3])] if again - still else []
                        what = f'{word}\t{len(real_red)} red, first {real_red[0]}' if real_red else 'unseen'
                    if what != 'unseen':
                        break
            finally:
                subprocess.run(['git', '-C', d, 'checkout', '-q', '--', f], check=True)
        worse = before.get(key, '').startswith('found') and what == 'unseen'
        bad += worse
        print(key, what + (' BEFORE IT WAS FOUND' if worse else ''), sep='\t', flush=True)
    return 1 if bad else 0


ROOM = 10 * 2**30   # free bytes: a group needs a few GB for its programs, and a full disk stops every session of the machine


def draw(d, each):
    """The functions with 8 to 60 lines, no door for tests and none of another system."""
    out = []
    for n, g in groups().items():
        mine = []
        for p in count.git(d, 'ls-files', 'se').decode().splitlines() if g['repo'] == 'SE' else ():
            if not p.endswith('.go') or not inside(g, p) or re.search(r'_test\.go$|fake|testkit|testdata|_gen|real\.go|_windows|_darwin|/part/', p):
                continue
            ls = open(os.path.join(d, p), encoding='utf-8').read().split('\n')
            for i, l in enumerate(ls):
                m = re.match(r'func (?:\((?:\w+ )?\*?(\w+)(?:\[[^\]]*\])?\) )?(\w+)', l)
                if m and not l.rstrip().endswith('}') and 8 <= ls.index('}', i) - i <= 60:
                    mine.append(f'{p}::' + (m[1] + '.' if m[1] else '') + m[2])
        out += random.SystemRandom().sample(mine, min(each, len(mine)))
    print('\n'.join(out))
    return 0


def made(d, path, only, seen, bare):
    if count.git(d, 'status', '--porcelain').strip():
        sys.exit(f'{d} has changes; expected: a clean checkout; remedy: a fresh clone for the judge')
    before = yaml.safe_load(open(seen, encoding='utf-8')) if seen else {}
    all_, out, bad = [l.strip() for l in open(path, encoding='utf-8') if l.strip() and l[0] != '#'], {}, 0
    for n, g in groups().items():
        mine = [f for f in all_ if g['repo'] == 'SE' and inside(g, f.split('::')[0]) and (not only or n == only)]
        if not mine:
            continue
        there = []
        for f in mine:
            p, name = f.split('::')
            at = os.path.join(d, p)
            kind, _, fn = name.rpartition('.')
            if os.path.exists(at) and re.search(r'(?m)^func ' + (r'\((?:\w+ )?\*?' + kind + r'(?:\[[^\]]*\])?\) ' if kind else '') + fn + r'[\[(]', open(at, encoding='utf-8').read()):
                there.append(f)
        said = ''
        if shutil.disk_usage(tempfile.gettempdir()).free < ROOM:
            sys.exit(f'less than {ROOM >> 30} GB are free, and {n} is not tried; expected: room for the programs with a fault; remedy: free some, or take another machine. What stands above is whole')
        cache = tempfile.mkdtemp(prefix='overhaul-made-')   # each fault builds a program: 51 GB lay in the shared cache after one night
        for _ in range(12) if there else ():   # a call ends after five minutes, and the next one goes on
            r = subprocess.run(['se', 'test', '--mutate', *there], cwd=d, capture_output=True, text=True, env={**os.environ, 'GOCACHE': cache})
            said, was = r.stdout + r.stderr, said
            left = re.search(r'(\d+) not tried', said)
            if not left or left[1] == '0' or left[0] == (re.search(r'\d+ not tried', was) or [''])[0]:
                break
        shutil.rmtree(cache, ignore_errors=True)
        m = re.search(r'(\d+) breaks in .*?(\d+) caught, (\d+) survived(?:, (\d+) not tried)?', said)
        x = {'functions': len(there), 'tried': int(m[2]) + int(m[3]) if m else 0, 'caught': int(m[2]) if m else 0, 'not_tried': int(m[4] or 0) if m else 0}
        if not bare:
            x.update({'gone': [f for f in mine if f not in there], 'unseen': re.findall(r'(?m)^\S+\.go:\d+ .*', said) or ([] if m else [said[-300:]])})
        w = before.get(n)
        # A fault that no test caught, and that one slow test did not answer for in time, is "not tried". So the share is of all faults, on both sides.
        every = lambda y: y['tried'] + y['not_tried']
        if w and w['tried'] and (x['caught'] * every(w) < w['caught'] * every(x) or there and not x['tried']):
            x['breaks_the_rule'] = f"at the start {w['caught']} of {every(w)}"
            bad = 1
        out[n] = x
        print(yaml.safe_dump({n: x}, sort_keys=False, width=200, allow_unicode=True), end='', flush=True)
    return bad


def main(a):
    opt = lambda n, v=None: a[a.index(n) + 1] if n in a else v
    if a[:1] == ['measure']:
        return measure(os.path.abspath(a[1]), os.path.abspath(a[2]), os.path.abspath(opt('--flow')), opt('--group'), int(opt('--stage', '1')))
    if a[:1] == ['faults']:
        return faults(os.path.abspath(a[1]), a[2], opt('--group'), opt('--seen'), '--wide' in a)
    if a[:1] == ['draw']:
        return draw(os.path.abspath(a[1]), int(opt('--each', '12')))
    if a[:1] == ['made']:
        return made(os.path.abspath(a[1]), a[2], opt('--group'), opt('--seen'), '--numbers' in a)
    print(__doc__)
    return 2


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
