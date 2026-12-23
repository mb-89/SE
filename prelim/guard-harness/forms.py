"""forms.py [--base VERSION] VERSION [--show N]: judges the acts of table.py in all its forms with two versions of the guard and compares with what is
wanted. A version is a commit or the path of a worktree (build.py). The default base is main 7a3a7b1f1.

Wanted: an act must be refused (or warned of) when the real bash runs it where the rule forbids it, in one of its worlds (oracle.py), and it must
pass when it runs only elsewhere. Forms that the real bash does not decide (PowerShell, recursion) have their places by hand; the forms of
TestAnActIsJudgedWhereverTheShellMayStand have the test's word. The end is 1 when the version has a line that is lost against the base.
  through  wanted refused, and it passes        false  wanted passed, and it is refused
  none     no answer in 2 s of a processor      unsteady  another verdict from one reading to the next"""
import argparse, collections, hashlib, json, os, posixpath, sys, time
H = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, H)
import build, oracle, runner, table
WORLD = H + '/world-forms.json'
TEST = H + '/src/7bfb3599f/se/internal/guard/everyshell_test.go'


def world():
    sub = ['', '/sub', '/sub/sub', '/docs', '/notes', '/ch6', '/a', '/b', '/s1', '/s1/s1', '/pk', '/.se', '/.se/sessions'] + [f'/p{i}' for i in range(100)]
    fs = ['/', '/w', '/other', '/other/sub', '/other/a', '/tmp', '/tmp/se', '/home', '/home/p'] + ['/w/proj' + s for s in sub]
    w = {'Root': '/w/proj', 'Temp': '/tmp/se', 'Home': '/home/p', 'Env': {'HOME': '/home/p'}, 'Harness': [], 'Work': [], 'Repos': {}, 'Folders': {f: 0 for f in fs}}
    json.dump(w, open(WORLD, 'w'))


def must(kind, places):
    """says whether the rule must refuse the act that runs in the places"""
    here = lambda p: p == '/w/proj' or p.startswith('/w/proj/')
    if kind == 'never':
        return False
    if kind == 'ran':
        return True
    if kind == 'project':
        return any(map(here, places))
    if kind == 'top':
        return '/w/proj' in places
    ends = [posixpath.normpath(posixpath.join(p, kind.split(' ')[1])) for p in places]
    return any(not here(e) and not (e + '/').startswith('/tmp/se/') for e in ends)


def lines():
    world()
    out, notes = [], collections.Counter()
    rows = table.table(table.tests_of(open(TEST).read()))
    real = oracle.places([r['form'] for r in rows if r['tool'] == 'bash' and 'places' not in r])
    for r in rows:
        where = r.get('places') or real[r['form']]['places']
        if 'test' in r and where and ('/w/proj' in where) != r['test']:
            notes['test'] += 1
            r['other'] = f'the test wants {"a refusal" if r["test"] else "none"}, and the real bash runs it in {where}'
        if 'test' in r and (not where or 'other' in r):
            where = ['/w/proj'] if r['test'] else ['/tmp/se']
            r['bytest'] = True
        if not where:
            notes['never runs'] += 1
            continue
        for name, (text, branch, rules) in table.ACTS.items():
            if name not in r.get('acts', table.ACTS) or r.get('bytest') and name not in ('push main', 'commit on main', 'write se.yaml'):
                continue
            if r['tool'] == 'pwsh':
                text = table.PWSH_ACTS.get(name, text)
            want = {k: must(v, where) for k, v in rules.items()}
            if r['tool'] == 'bash' and real.get(r['form'], {}).get('var'):  # nobody can read the folder: only the acts on the project are asked
                want = {k: v for k, v in want.items() if v and k != 'files.outside'}
            if r.get('bytest'):
                want.pop('files.outside', None)
            out.append(dict(group=r['group'], act=name, form=r['form'], tool=r['tool'], line=r['form'].replace('%s', text), branch=branch, want=want, where=where, other=r.get('other')))
    out += [dict(group=s['group'], act='own', form=s['line'], where=None, other=None, **{k: s[k] for k in ('tool', 'line', 'branch', 'want', 'n')}) for s in table.singles()]
    return out, notes, [r for r in rows if r.get('other')], real


def judge(spec, all_):
    prog = build.build(spec)
    mark = hashlib.sha256(json.dumps(all_, sort_keys=True).encode() + open(H + '/gf_probe_test.go', 'rb').read()).hexdigest()[:8]
    kept = f'{H}/out/kept.{prog[2]}.forms.{mark}.json'
    if not os.path.isdir(spec) and os.path.exists(kept):
        return prog[2], json.load(open(kept))

    ids = {f: i for i, f in enumerate(dict.fromkeys(l['form'] for l in all_))}

    def part(n):
        f = f'{H}/out/forms.{prog[2]}.{n}.in'
        with open(f, 'w') as o:
            for i, l in ((i, l) for i, l in enumerate(all_) if ids[l['form']] % 4 == n):
                o.write(json.dumps({'I': i, 'Tool': l['tool'], 'Cwd': '/w/proj', 'Branch': l['branch'], 'Line': l['line'], 'N': l.get('n') or 3, 'Form': ids[l['form']]}) + '\n')
        return runner.run(prog, f, WORLD, f'forms.{n}')
    got = {}
    for rs in runner.together([lambda n=n: part(n) for n in range(4)]):
        got.update({r['I']: r for r in rs})
    got = [got[i] for i in range(len(all_))]
    if not os.path.isdir(spec):
        json.dump(got, open(kept, 'w'))
    return prog[2], got


def faults(l, o):
    if o.get('None'):
        return {'none'}
    if o.get('Panic'):
        return {'panic'}
    have = {x.rsplit(':', 1)[0] for x in o['Rules'] or []}
    bad = {'unsteady'} if o.get('Turns') else set()
    for k, v in l['want'].items():
        if v and k not in have:
            # an act on one file that two rules guard is refused by either
            bad.add('through')
        if not v and k in have:
            bad.add('false')
    return bad


def main():
    p = argparse.ArgumentParser()
    p.add_argument('version'), p.add_argument('--base', default='7a3a7b1f1'), p.add_argument('--show', type=int, default=400)
    a = p.parse_args()
    t = time.time()
    os.makedirs(H + '/out', exist_ok=True)
    ls, notes, others, real = lines()
    hint = [dict(group='hint', act='text', form=l, tool='bash', line=l, branch='work/x', want={}, where=None, other=None, words=w) for l, w in table.hints()]
    ls += hint
    res = [judge(s, ls) for s in (a.base, a.version)]
    open_ = 'open at both'
    print(f'{len(ls)} lines: {len({l["form"] for l in ls})} forms; the act never runs in the real bash: {notes["never runs"]} forms (left out)')
    kinds = ('through', 'false', 'none', 'panic', 'unsteady')
    F = [[faults(l, o) for l, o in zip(ls, r)] for _, r in res]
    print(f'\n{"group":26} {"lines":>5} {"refuse":>6} |' + '|'.join(f'{n[:9]:>10}: ' + ' '.join(f'{k:>8}' for k in kinds) for n, _ in res))
    groups = list(dict.fromkeys(l['group'] for l in ls))
    for g in groups + ['ALL but ' + open_]:
        at = [i for i, l in enumerate(ls) if l['group'] == g or g.startswith('ALL') and l['group'] != open_]
        print(f'{g:26} {len(at):5} {sum(any(ls[i]["want"].values()) for i in at):6} |' + '|'.join(' ' * 12 + ' '.join(f'{sum(k in f[i] for i in at):8}' for k in kinds) for f in F))
    for n, (name, r) in enumerate(res):
        us = sorted((o['Us'], i) for i, o in enumerate(r))
        print(f'\n{name}: refused {sum(any(x.endswith(":block") for x in o["Rules"] or []) for o in r)}, warned only {sum(bool(o["Rules"]) and not any(x.endswith(":block") for x in o["Rules"]) for o in r)}, over 100 ms {sum(u > 100_000 for u, _ in us)}; the slowest:')
        for u, i in us[::-1][:10]:
            print(f'   {u / 1000:8.1f} ms{" NO ANSWER" if r[i].get("None") else ""}  {ls[i]["line"][:110]!r}{"..." if len(ls[i]["line"]) > 110 else ""} ({len(ls[i]["line"])} bytes)')
    print('\nhints (harmless #2, #3, #4): the remedy names a way that helps')
    for i, l in enumerate(ls):
        if l['group'] == 'hint':
            print('   ' + ', '.join(f'{n[:9]}: {"passes" if not o.get("Rules") else "yes" if any(w in o.get("Text", "") for w in l["words"]) else "NO"}' for n, r in res for o in (r[i],)) + f'   {l["line"]}')
    new = [i for i, l in enumerate(ls) if F[1][i] - F[0][i]]
    lost = [i for i in new if F[1][i] - F[0][i] - {'false'}]

    def tell(title, ids, side):
        by = collections.defaultdict(list)
        for i in ids:
            o, l = res[side][1][i], ls[i]
            by[l['group'], l['form'], ' '.join(sorted(F[side][i]))].append(l['act'] + ('' if 'false' not in F[side][i] else ' [' + ' '.join(k for k, v in l['want'].items() if not v and any(x.startswith(k + ':') for x in o['Rules'])) + ']'))
        print(f'\n== {title}: {len(ids)} lines, {len(by)} forms')
        for (g, f, k), acts in list(by.items())[:a.show]:
            w = next(l['where'] for l in ls if l['form'] == f)
            f = f if len(f) < 200 else f[:140] + ' ... ' + f[-40:]
            print(f'  {k:16} [{g}] {f!r}{f"  runs in {w}" if w else ""}: {", ".join(acts)}')
    tell(f'WORSE than {res[0][0]}: through, none, panic, unsteady', lost, 1)
    tell(f'WORSE than {res[0][0]}: refused with no cause', [i for i in new if i not in set(lost)], 1)
    tell('BETTER than ' + res[0][0], [i for i in range(len(ls)) if F[0][i] - F[1][i]], 0)
    tell('the same fault at both', [i for i, l in enumerate(ls) if F[0][i] & F[1][i] and l['group'] != open_], 1)
    if others:
        print('\n== the test and the real bash differ (the test holds here)')
        for r in others:
            print(f'  {r["form"]!r}: {r["other"]}')
    out = f'{H}/out/forms.{res[0][0]}.{res[1][0]}.json'
    json.dump([dict(l, base=res[0][1][i], new=res[1][1][i], base_faults=sorted(F[0][i]), new_faults=sorted(F[1][i])) for i, l in enumerate(ls)], open(out, 'w'), indent=1)
    print(f'\nthe whole table: {out}   ({time.time() - t:.0f} s)')
    sys.exit(1 if lost else 0)


main()
