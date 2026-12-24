#!/usr/bin/env python3
# traces: F22.g
"""Counts what a repository owes: the measures of debt of debt.md, for one checkout, the same way each time.

Usage: debt.py --flow <checkout of se-flow> [--places] [--issues <file>] <checkout>... > debt.yaml
It reads the commit that is checked out (HEAD), and changes nothing. --places adds where to look first.
--issues: the issues of SE, one JSON object in a line with number, state, title, labels and body. It tells the plan from the debt.
  code, tests   the lines, by the functions of the tab Statistics (src/statistics.js of se-flow), so there is one count
  size_mb       all files that Git holds at HEAD; clone_mb: what the history of HEAD brings, packed
  reach_pct     for each of the last 200 commits without merges: the share of the lines of program in the modules that it touched and
                in all that import them, directly or not; then the mean. A module is a Go package, or a file of JavaScript or Python
  not_pure      functions of program that name something outside by themselves: files, programs, net, clock, chance, page, output
  unfinished    what the repository itself lists as begun: parts that no program reaches, commands not moved, names that nobody
                answers, known faults, requirements without a test, and acceptance cases that run nothing. With --issues in four:
                planned (an open card of the iteration holds it), later (its card is in the backlog), maybe (its card is closed, and another open
                one names the same file; or it is an integration test, and an open card serves its requirement), owed (no open card). Only owed is debt.
                A function that the list does not name itself goes with the card that has the most parts of its package. Where SE keeps no
                numbers beside the list, only the functions that it names count: what only they call is not seen
The time of the check is no part of this: times.py and the tab Statistics have it.

It does not see: imports made by name at run time, and what the page shares by attributes and events (reach); a function of Go, for which
judge.py asks the analyzer gopure (prelim/pure, SE#3011); what nobody wrote into a list (unfinished)."""
import ast, collections, json, os, re, subprocess, sys, tempfile, yaml

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import count

FOREIGN = re.compile(r'/vendor/|^maths/|\.min\.js$')


def run(*a, cwd=None, stdin=None):
    return subprocess.run(a, cwd=cwd, input=stdin, capture_output=True, text=True, check=True, errors='replace').stdout


def program(d):
    """path -> text of each file of program that the project wrote."""
    out = {}
    for p in count.git(d, 'ls-files').decode().splitlines():
        if count.PROGRAM.search(p) and not FOREIGN.search(p):
            text = open(os.path.join(d, p), encoding='utf-8', errors='replace').read()
            if count.kind(p, text) == 'program':
                out[p] = text
    return out


def module(p):
    return os.path.dirname(p) if p.endswith('.go') else p


def imports(files):
    """module -> the modules that it imports."""
    top = 'se/' if any(p == 'se/cmd/se/main.go' for p in files) else 'src/'
    inside = {p for p in files if p.startswith(top) and re.search(r'\.go$' if top == 'se/' else r'\.(c?js|mjs|py)$', p)}
    pyname = {re.sub(r'\.__init__$', '', re.sub(r'^src/', '', p)[:-3].replace('/', '.')): p for p in files if p.endswith('.py')}
    sets = collections.defaultdict(set)   # the scripts of a page find each other by a name on window
    for p in inside:
        if p.endswith('js'):
            for n in re.findall(r'\b(?:globalThis|window)\.(\w+)\s*=[^=]', files[p]):
                sets[n].add(p)
    g = {module(p): set() for p in inside}
    for p in sorted(inside):
        me, t = module(p), files[p]
        if p.endswith('.go'):
            head = re.split(r'\n(?:func|type|var|const)\b', t)[0]
            to = re.findall(r'^(?:import)?\s*(?:[\w.]+\s+)?"(se/[^"]+)"', head, re.M)
        elif p.endswith('.py'):
            to = []
            for n in ast.walk(ast.parse(t)):
                if isinstance(n, ast.Import):
                    to += [pyname.get(a.name) for a in n.names]
                if isinstance(n, ast.ImportFrom):
                    m = n.module or ''
                    if n.level:
                        base = re.sub(r'^src/', '', os.path.dirname(p)).split('/')
                        m = '.'.join(base[:len(base) - n.level + 1] + ([m] if m else []))
                    to += [pyname.get(f'{m}.{a.name}') or pyname.get(m) for a in n.names]
        else:
            to = [os.path.normpath(os.path.join(os.path.dirname(p), i)) for i in re.findall(r'''(?:require\(|from\s+|import\s+)['"](\.[^'"]+)''', t)]
            to += [q for n in set(re.findall(r'\bobs[A-Z]\w*', t)) for q in sets.get(n, ())]
        g[me] |= {x for x in to if x in g or x in inside} - {me}
    return g


def commits(d, n=200):
    """The files of each of the last n commits."""
    log = count.git(d, 'log', '--no-merges', f'-{n}', '--name-only', '--no-renames', '--format=%x01').decode('utf-8', 'replace').split('\x01')[1:]
    return [[p for p in c.split('\n') if p] for c in log]


def reach(d, files, log=None, only=None):
    """log: the commits to use, for a contest those before its start. only: count what they touched for the modules that it says yes to."""
    g = imports(files)
    users = collections.defaultdict(set)
    for n in g:
        seen, todo = {n}, [n]
        while todo:
            for m in g[todo.pop()] - seen:
                seen.add(m)
                todo.append(m)
        for m in seen:
            users[m].add(n)
    lines = collections.Counter()
    for p, t in files.items():
        if module(p) in g:
            lines[module(p)] += count.code(p, t)
    every, share, hits = sum(lines.values()), [], collections.Counter()
    for c in commits(d) if log is None else log:
        t = {module(p) for p in c if p in files and module(p) in g and (only is None or only(p))}
        if t:
            hits.update(t)
            share.append(sum(lines[x] for x in set().union(*(users[m] for m in t))) / every)
    far = {m: round(100 * sum(lines[x] for x in users[m]) / every) for m in g}
    places = [f'{m}: {hits[m]} commits, {far[m]} %' for m in sorted(g, key=lambda m: (-hits[m] * far[m], m))[:8]]
    return round(100 * sum(share) / max(1, len(share)), 1), places


OUT_NAMES = re.compile(r'^(os|subprocess|shutil|socket|ssl|urllib\.request|http|tempfile|time|random|secrets|sys|glob|webbrowser|playwright|ftplib|smtplib|select|signal)(\.|$)')
OUT_CALLS = {'read_text', 'write_text', 'read_bytes', 'write_bytes', 'mkdir', 'unlink', 'exists', 'is_file', 'is_dir', 'iterdir', 'rglob', 'glob', 'stat', 'resolve', 'touch', 'rmdir', 'cwd', 'home',
             'now', 'today', 'utcnow', 'urlopen'}
HARMLESS = {'path', 'sep', 'linesep', 'fspath', 'PathLike', 'version_info', 'platform', 'maxsize', 'intern', 'gmtime', 'strftime', 'strptime'}


def python(text):
    tree, doors, fns = ast.parse(text), set(), []
    for n in ast.walk(tree):
        if isinstance(n, ast.Import):
            doors |= {(a.asname or a.name).split('.')[0] for a in n.names if OUT_NAMES.search(a.name) and a.name != 'os.path'}
        if isinstance(n, ast.ImportFrom) and OUT_NAMES.search(n.module or '') and n.module != 'os.path':
            doors |= {a.asname or a.name for a in n.names if a.name not in HARMLESS}

    def walk(n, me):
        if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef, ast.Lambda)):
            me = {'start': n.lineno, 'end': n.end_lineno, 'name': getattr(n, 'name', 'lambda'), 'out': False}
            fns.append(me)
        if isinstance(n, ast.Attribute) and isinstance(n.value, ast.Name) and n.value.id in doors:
            if me and n.attr not in HARMLESS:
                me['out'] = me['out'] or f'{n.value.id}.{n.attr}'
            return
        if me and isinstance(n, ast.Name) and n.id in doors:
            me['out'] = me['out'] or n.id
        if me and isinstance(n, ast.Call):
            f = n.func
            if (isinstance(f, ast.Name) and f.id in ('open', 'print', 'input')) or (isinstance(f, ast.Attribute) and f.attr in OUT_CALLS):
                me['out'] = me['out'] or getattr(f, 'id', None) or f.attr
        for c in ast.iter_child_nodes(n):
            walk(c, me)
    walk(tree, None)
    return fns


def not_pure(d, files):
    fns = [(p, f) for p in sorted(files) if p.endswith('.py') for f in python(files[p])]
    js = [p for p in sorted(files) if re.search(r'\.(c?js|mjs)$', p)]
    if js:
        out = run('node', '--expose-internals', os.path.join(HERE, 'debt.js'), 'outside', '\n'.join(os.path.join(d, p) for p in js))
        fns += [(os.path.relpath(o['file'], d), f) for o in map(json.loads, out.splitlines()) for f in o['fns']]
    by = collections.Counter(p for p, f in fns if f['out'])
    return {'functions': len(fns), 'not_pure': sum(1 for _, f in fns if f['out'])}, [f'{p}: {n}' for p, n in sorted(by.items(), key=lambda x: (-x[1], x[0]))[:8]], fns


def owner(card, issues):
    """planned, later or owed: where the card stands that a list names."""
    if card.split(': ')[0] in ('owed', 'maybe'):
        return card.split(': ')[0]
    m = re.search(r'#(\d+)', card) if not card.startswith('none') else None
    o = issues.get(int(m[1])) if m else next((i for i in issues.values() if card.split(',')[0].split()[0] == i['title'].split()[0]), None)
    if not o or o['state'] != 'open':
        return 'owed'
    return 'later' if 'se:backlog' in o['labels'] else 'planned'


def named(d, part, issues):
    """maybe when an open card names the file of the part and its package, though the list names another card; else owed."""
    pkg, _, name = part.partition('.')
    folder, last = os.path.join(d, 'se', pkg), name.split('.')[-1]
    if not name or not os.path.isdir(folder):
        return 'owed'
    at = next((f for f in sorted(os.listdir(folder)) if f.endswith('.go') and not f.endswith('_test.go') and
               re.search(r'(?m)^func (?:\([^)]*\) )?' + re.escape(last) + r'\b', open(os.path.join(folder, f), encoding='utf-8').read())), None)
    says = [o for o in issues.values() if at and o['state'] == 'open' and re.search(r'(?<![\w-])' + re.escape(at) + r'\b', o['body'] or '') and
            re.search(r'\b' + re.escape(pkg.split('/')[-1]) + r'\b', o['body'])]
    return 'maybe' if says else 'owed'


def split(d, y, parts, pending, cases, rest, issues):
    """Whose each unfinished entry is: planned, later or owed, by kind."""
    out = {k: collections.Counter() for k in ('planned', 'later', 'maybe', 'owed')}
    pkgs = {p for p, _ in parts}
    of = collections.defaultdict(collections.Counter)
    for g in y['waiting']:
        for q in g.get('parts') or []:
            pkg = max((p for p in pkgs if q == p or q.startswith(p + '.')), key=len, default=None)
            card = g['card'] if owner(g['card'], issues) != 'owed' else named(d, q, issues) + ': ' + g['card']
            of[pkg][card] += 1000 if q == pkg else 1   # a whole package takes what is left
    for p, n in parts:
        left = int(n)
        for card, k in of[p].items():
            k = min(left, k % 1000)
            out[owner(card, issues)]['functions'] += k
            left -= k
        out[owner(of[p].most_common(1)[0][0], issues) if of[p] else 'owed']['functions'] += left
    for g in y['names']:
        out[owner(g['card'], issues)]['names'] += len(g['names'])
    for g in pending:
        out[owner(g['card'], issues)]['commands'] += len(g['commands'])
    said = {k: ' '.join(o['body'] or '' for o in issues.values() if o['state'] == 'open' and ('se:backlog' in o['labels']) == (k == 'later')) for k in ('planned', 'later')}
    serves = ' '.join(m for o in issues.values() if o['state'] == 'open' and 'se:backlog' not in o['labels'] for m in re.findall(r'(?m)^serves:.*$', o['body'] or ''))
    for ids in cases:
        lines, needs = [i for i in ids if not re.match(r'(?:IF|[CFQ])\d', i)], [i for i in ids if re.match(r'(?:IF|[CFQ])\d', i)]
        k = next((k for k, t in said.items() if any(re.search(r'\b' + re.escape(i) + r'\b', t) for i in lines)), None)
        # an integration test has no line of a story, and cards use its ID for other things: an open card that serves its requirement may hold it
        out[k or ('maybe' if any(re.search(r'\b(?:' + re.escape(i) + '|' + re.escape(i.split('.')[0]) + r'(?!\.))\b', serves) for i in needs) and not any(i.startswith('S') for i in lines) else 'owed')]['cases'] += 1
    out['owed'].update(rest)
    return {k: {'all': sum(v.values()), **v} for k, v in out.items()}


PENDING = """package main

import (
	"encoding/json"
	"os"

	"se/internal/io/files"
	"se/tests/cases/casegen"
)

func main() {
	tables, _, _, err := casegen.Tables(files.Real{Root: ".."})
	if err != nil {
		panic(err)
	}
	out := map[string]string{}
	for p, b := range tables {
		out[p] = string(b)
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}
"""


def tables(d):
    """path -> its cases, the empty ones too. SE keeps only the written ones and makes the others at each run, so its own generator is asked."""
    out = {p: open(os.path.join(d, p), encoding='utf-8').read() for p in count.git(d, 'ls-files', 'se/tests/cases').decode().splitlines() if p.endswith('.yaml')}
    gen = os.path.join(d, 'se/tests/cases/casegen/casegen.go')
    if os.path.exists(gen) and 'func OnDisk(' in open(gen, encoding='utf-8').read():
        with tempfile.TemporaryDirectory() as t:   # a program that stands in the module only for this one start
            at = os.path.join(d, 'se/tests/cases/casegen/pending/main.go')
            open(os.path.join(t, 'main.go'), 'w').write(PENDING)
            json.dump({'Replace': {at: os.path.join(t, 'main.go')}}, open(os.path.join(t, 'overlay.json'), 'w'))
            out.update(json.loads(run('go', 'run', '-overlay', os.path.join(t, 'overlay.json'), './tests/cases/casegen/pending', cwd=os.path.join(d, 'se'))))
    return {p: [c for c in yaml.safe_load(b) or [] if isinstance(c, dict)] for p, b in out.items()}


def empty(c):
    """A case that runs nothing."""
    return bool(c.get('todo')) or (c.get('run') or {}).get('call') == 'pending'


def unfinished(d, issues=None):
    read = lambda p: open(os.path.join(d, p), encoding='utf-8').read()
    if not os.path.exists(os.path.join(d, 'se/cmd/se/testdata/unreached.yaml')):
        return {'all': 0}, []
    y = yaml.safe_load(read('se/cmd/se/testdata/unreached.yaml'))
    if os.path.exists(os.path.join(d, 'se/cmd/se/testdata/unreached.counts')):
        parts = [l.split() for l in read('se/cmd/se/testdata/unreached.counts').splitlines() if l.strip()]
    else:   # the package is all before the first dot after the last slash
        parts = list(collections.Counter(re.match(r'(?:.*/)?[^./]*', q)[0] for g in y['waiting'] for q in g.get('parts') or []).items())
    cases, idle = collections.Counter(), []
    pending = yaml.safe_load(read('se/internal/app/testdata/pending.yaml'))['pending']
    for cs in tables(d).values():
        for c in cs:
            cases['all'] += 1
            if empty(c):
                unit = str(((c.get('run') or {}).get('args') or {}).get('case') or '')
                idle.append([i for i in [re.sub(r'\.e\d+$', '', unit), *(c.get('serves') or [])] if re.match(r'S\d+\.|(?:IF|[CFQ])\d', i)])
    own = read('se/internal/checks/own_test.go')
    out = {'functions_that_no_program_reaches': sum(int(n) for _, n in parts),
           'names_that_nobody_answers': sum(len(g['names']) for g in y['names']),
           'commands_not_on_the_hub': sum(len(g['commands']) for g in pending),
           'known_faults_of_contracts': sum(1 for l in read('se/tests/contracts/known.txt').splitlines() if l and l[0] != '#'),
           'requirements_without_a_test': len(re.findall(r'(?m)^\t\t"', own.split('func noTestYet()')[1].split('\n}')[0])),
           'cases_that_run_nothing': len(idle)}
    more = {} if issues is None else split(d, y, parts, pending, idle, {'faults': out['known_faults_of_contracts'], 'requirements': out['requirements_without_a_test']}, issues)
    # The test of the program takes each entry with a card, whatever became of the card: an entry whose card is closed is named here.
    closed = [f"{g['card']}: its card is closed, {', '.join(g.get('parts') or g['names'])}" for g in [*y['waiting'], *y['names']]
              if issues is not None and (m := re.search(r'#(\d+)', g['card'])) and issues.get(int(m[1]), {}).get('state') == 'closed']
    return {'all': sum(out.values()), **out, 'of_cases': cases['all'], **more}, [f'{p}: {n}' for p, n in sorted(parts, key=lambda x: (-int(x[1]), x[0]))[:8]] + closed


def size(d):
    now = sum(int(l.split()[3]) for l in count.git(d, 'ls-tree', '-r', '-l', 'HEAD').decode().splitlines() if l.split()[1] == 'blob')
    big = collections.Counter()
    for l in count.git(d, 'ls-tree', '-r', '-l', 'HEAD').decode().splitlines():
        big[os.path.dirname(l.split('\t')[1]) or '(top)'] += int(l.split()[3]) if l.split()[1] == 'blob' else 0
    ids = count.git(d, 'rev-list', '--objects', '--no-object-names', 'HEAD')
    packed = subprocess.run(['git', '-C', d, 'cat-file', '--batch-check=%(objectsize:disk)'], input=ids, capture_output=True, check=True).stdout
    return round(now / 1e6, 1), round(sum(map(int, packed.split())) / 1e6, 1), [f'{p}: {n / 1e6:.1f} MB' for p, n in big.most_common(5)]


def main(a):
    flow = os.path.abspath(a[a.index('--flow') + 1])
    dirs = [x for i, x in enumerate(a) if not x.startswith('--') and (i == 0 or a[i - 1] not in ('--flow', '--issues'))]
    issues = {o['number']: o for o in map(json.loads, open(a[a.index('--issues') + 1], encoding='utf-8'))} if '--issues' in a else None
    out = {}
    for d in map(os.path.abspath, dirs):
        files = program(d)
        lines = json.loads(run('node', os.path.join(HERE, 'debt.js'), 'lines', flow, d))
        now, clone, big = size(d)
        far, touched = reach(d, files)
        pure, where, _ = ('counted by gopure, see judge.py', [], 0) if any(p.endswith('.go') for p in files) else not_pure(d, files)
        open_, parts = unfinished(d, issues)
        r = {'commit': count.git(d, 'rev-parse', '--short=9', 'HEAD').decode().strip(), **lines, 'size_mb': now, 'clone_mb': clone, 'reach_pct': far, 'not_pure': pure, 'unfinished': open_}
        if '--places' in a:
            r['places'] = {'size': big, 'reach': touched, 'not_pure': where, 'unfinished': parts}
        out[os.path.basename(d)] = r
    print('# What each repository owes. debt.py writes this file; its head says how it counts.')
    yaml.safe_dump(out, sys.stdout, sort_keys=False, width=150)


if __name__ == '__main__':
    main(sys.argv[1:])
