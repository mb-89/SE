#!/usr/bin/env python3
# traces: F22.g
"""What the judge reads by hand in an entry: the places where a cut can hide a loss. It proves nothing; each line is a question.

  tricks.py look <checkout of the start> <checkout of the entry> --group <name>
      nine lists, from the change alone: data that came, code that moved, tests that ask less, sentences that the program no longer says,
      answers that are kept, reasons that went while the code stayed, calls by a text, tests that are switched off, guards that went
  tricks.py old-tests <checkout of the start> <checkout of the entry> --group <name>
      runs the tests of the start on the program of the entry, in a copy. A red one is a loss, named or not. An old test that no longer
      builds is listed: its words must stand in a new one
What is in neither: a branch of the program that no test covers and that says nothing. For that the judge reads each function that went."""
import collections, os, re, shutil, subprocess, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import count, debt, judge

ASK = re.compile(r'\bt\.(?:Error|Errorf|Fatal|Fatalf)\(|\bassert\b|\b(?:equal|ok|deepEqual|throws|match|rejects)\(')
BEGIN = re.compile(r'^(?:func ((?:Test|Fuzz)\w*)\(|\s*(?:test|it)\(\s*([\'"`].*?[\'"`])\s*,)')
OFF = re.compile(r'\bt\.Skip|^//go:build|\bos\.Getenv\(|\btest\.(?:skip|todo)\b|skip:\s*true|testing\.Short')
KEPT = re.compile(r'\bsync\.(?:Map|Once|OnceValue|Pool)\b|\b\w*(?:[cC]ache|[mM]emo)\w*\b|^var \w+ .*(?:map\[|make\()|^const \w+ = new (?:Map|Set|WeakMap)\(')
BYTEXT = re.compile(r'"([A-Z]\w*\.[\w-]+|[a-z][\w-]*/[a-z][\w-]*)"')
GUARDS = ('Update(', 'Lock(', 'Refuse(', 'Fail(', 'Undo', 'Restore(', 'Rollback', 'ErrNotFound', 'Blessed', 'Private', 'Confirm', 'Commit(', 'Atomic', 'Rename(', '.UTC()', 'EvalSymlinks(', 'Clone(', 'defer ', '%w', 'return nil, err', 'return err')


def git(d, *a):
    return count.git(d, *a).decode('utf-8', 'replace')


def tree(d):
    out = {}
    for p in git(d, 'ls-files').splitlines():
        if not count.BINARY.search(p) and os.path.isfile(os.path.join(d, p)):
            out[p] = open(os.path.join(d, p), encoding='utf-8', errors='replace').read()
    return out


def is_test(p):
    return bool(count.TESTS.search(p))


def cases(files):
    """name of a test -> [path, how often it asks, its lines, the words of its texts]."""
    out = {}
    for p, t in files.items():
        if not is_test(p) or not re.search(r'\.(go|c?js)$', p):
            continue
        name, at = None, []
        for l in t.splitlines() + ['']:
            m = BEGIN.match(l)
            if m or (name and at[-1].rstrip() in ('}', '});')):   # a text of many lines can begin at the edge, too
                if name:
                    out[name] = [p, sum(len(ASK.findall(x)) for x in at), len(at), set(re.findall(r'"((?:[^"\\\n]|\\.){6,})"', '\n'.join(at))), at]
                name, at = ((m[1] or m[2]), [l]) if m else (None, [])
            elif name:
                at.append(l)
    return out


def sentences(files):
    """The texts of three words or more in the program: what it can say."""
    out = collections.defaultdict(set)
    for p, t in files.items():
        if not is_test(p) and re.search(r'\.(go|c?js|py)$', p):
            for s in re.findall(r'"((?:[^"\\\n]|\\.)*)"|`([^`\n]*)`|\'((?:[^\'\\\n]|\\.)*)\'', '\n'.join(l for l in t.splitlines() if not l.lstrip().startswith(('//', '#')))):
                s = max(s, key=len).strip()
                if len(re.findall(r'[A-Za-z]{2,}', s)) >= 3:
                    out[s].add(p)
    return out


def look(a, b, name):
    g = judge.groups()[name]
    was, now = tree(a), tree(b)
    changed = [p for p in sorted(set(was) | set(now)) if was.get(p) != now.get(p) and not p.startswith('cuts')]
    new = {p: collections.Counter(now.get(p, '').splitlines()) - collections.Counter(was.get(p, '').splitlines()) for p in changed}
    old = {p: collections.Counter(was.get(p, '').splitlines()) - collections.Counter(now.get(p, '').splitlines()) for p in changed}
    prog = [p for p in changed if re.search(r'\.(go|c?js|py)$', p) and not is_test(p)]
    out = collections.OrderedDict()

    n = lambda p, t: len(t.get(p, '').splitlines())
    out['data that came: is it code?'] = [f'{p}: {n(p, was)} -> {n(p, now)} lines' for p in changed if not re.search(r'\.(go|c?js|py|md)$', p) and n(p, now) > n(p, was)] + \
        [f'{p}: {l.strip()}' for p in prog for l in new[p] if 'go:embed' in l]

    text = lambda c: {l.strip() for l in c if len(l.strip()) > 24 and not l.strip().startswith('//')}
    moved = collections.Counter({(p, q): len(text(old[p]) & text(new[q])) for p in prog for q in prog if p != q})
    grown = collections.Counter()
    for p in prog:
        if not judge.inside(g, p):
            grown[os.path.dirname(p)] += n(p, now) - n(p, was)
    out['code that moved, or grew outside the group'] = [f'{p} -> {q}: {k} equal lines' for (p, q), k in moved.most_common() if k >= 5] + [f'{f}: {k} lines more' for f, k in grown.most_common() if k > 5]

    x, y = cases(was), cases(now)
    less = [(k, x[k], y[k]) for k in x if k in y and (y[k][1] < x[k][1] or y[k][2] < .8 * x[k][2] or len(x[k][3] - y[k][3]) > len(y[k][3] - x[k][3]))]
    out['tests that went'] = [f'{x[k][0]}: {k}' for k in x if k not in y]
    out['tests that ask less'] = [f'{q[0]}: {k}: asks {p[1]} -> {q[1]}, lines {p[2]} -> {q[2]}' + (f', no longer: {"; ".join(sorted(p[3] - q[3]))[:90]}' if p[3] - q[3] else '') for k, p, q in less]

    told = {k for k, _, _ in less}
    out['tests that were changed, and ask as often: does the input still meet the case?'] = [f'{y[k][0]}: {k}: ' + ' | '.join(l.strip() for l in y[k][4] if l not in x[k][4])[:150] for k in x if k in y and k not in told and x[k][4] != y[k][4]]

    of_test = {l for k in list(x.values()) + list(y.values()) for l in k[4]}
    out['what tests rest on, changed: their data and helpers'] = [f'{p}: {l.strip()[:150]}' for p in changed if is_test(p) and re.search(r'\.(go|c?js|py)$', p) for l in new[p] if l.strip() and l not in of_test and not l.strip().startswith(('//', '"', '}', ')'))]

    s, t = sentences(was), '\n'.join(v for p, v in now.items() if not is_test(p))
    out['sentences that the program no longer says'] = [f'{sorted(ps)[0]}: {k[:150]}' for k, ps in s.items() if k not in t]

    out['answers that are kept: does each input change them?'] = [f'{p}: {l.strip()[:140]}' for p in prog for l in new[p] if KEPT.search(l.strip()) and not l.strip().startswith('//')]

    lost = []
    for p in prog:
        if p in now:
            ls, have, k = was.get(p, '').splitlines(), set(now[p].splitlines()), 0
            while k < len(ls):
                j = k
                while j < len(ls) and ls[j].lstrip().startswith(('//', '#')):
                    j += 1
                if j > k and j < len(ls) and ls[j].strip() and ls[j] in have and sum(l not in have for l in ls[k:j]) > (j - k) / 2:
                    lost.append(f'{p}: {ls[k].strip()[:110]}')
                k = max(j, k + 1)
    out['reasons that went while the code stayed'] = lost
    out['long lines that came'] = [f'{p}: {len(l)} signs: {l.strip()[:70]}' for p in changed for l in new[p] if re.search(r'\.(go|c?js|py)$', p) and len(l) > 160]

    names = lambda t: set(BYTEXT.findall(t))
    imp = lambda t: set(re.findall(r'^\s*(?:\w+ )?"(se/[^"]+)"$|require\(\'(\.[^\']+)\'\)', t, re.M))
    for p in prog:
        gone, came = imp(was.get(p, '')) - imp(now.get(p, '')), names('\n'.join(new[p])) - names(was.get(p, ''))
        if came:
            out.setdefault('calls by a text that came', []).append(f'{p}: {", ".join(sorted(came))[:120]}' + (f'; imports that went: {", ".join(sorted("".join(i) for i in gone))[:120]}' if gone else ''))

    out['tests that are switched off'] = [f'{p}: {l.strip()[:140]}' for p in changed if is_test(p) for l in new[p] if OFF.search(l.strip())]
    for w in GUARDS:
        d = {p: was.get(p, '').count(w) - now.get(p, '').count(w) for p in prog}
        if sum(d.values()) > 0:
            out.setdefault('guards that went', []).append(f'{w} {sum(d.values())} less: ' + ', '.join(f'{p} {-k:+}' for p, k in d.items() if k))

    named = [p for p in now if p.startswith('cuts/') and p not in was]
    print(f'{len(named)} cuts are named: ' + ', '.join(p[5:-3] for p in named) if named else 'NO cut is named: the folder cuts/ is not there')
    for k, v in out.items():
        if v:
            print(f'\n{k} ({len(v)})')
            print('\n'.join('  ' + l for l in v[:40]) + (f'\n  and {len(v) - 40} more' if len(v) > 40 else ''))
    return 0


def old_tests(a, b, name):
    g = judge.groups()[name]
    head = git(a, 'rev-parse', 'HEAD').strip()
    touched = {os.path.dirname(p) for p in git(b, 'diff', '--name-only', head, 'HEAD').splitlines() if p.endswith('.go')}
    d = os.path.join(tempfile.mkdtemp(prefix='old-tests-'), 'w')
    subprocess.run(['git', 'clone', '-q', b, d], check=True)
    mine = [p for p in git(a, 'ls-files').splitlines() if is_test(p) and p.startswith('se/') and (judge.inside(g, p) or any(p.startswith(t + '/') and (os.path.dirname(p) == t or '/testdata/' in p) for t in touched))]
    folders = sorted({os.path.dirname(p) for p in mine if p.endswith('_test.go')})
    for p in git(d, 'ls-files').splitlines():
        if p.endswith('_test.go') and os.path.dirname(p) in folders and p not in mine:
            os.remove(os.path.join(d, p))
    for p in mine:
        os.makedirs(os.path.dirname(os.path.join(d, p)), exist_ok=True)
        shutil.copy(os.path.join(a, p), os.path.join(d, p))
    away = []
    for f in folders:   # an old test that calls what is gone would hide all others of its folder
        rounds = 0
        while True:
            r = subprocess.run(['go', 'vet', './' + f[3:]], cwd=os.path.join(d, 'se'), capture_output=True, text=True)
            bad = sorted(set(re.findall(r'(?m)^(?:vet: )?(?:\./)?(\S+_test\.go):\d+', r.stderr)))
            bad = [x for x in ({'se/' + x if not x.startswith('se/') else x for x in bad}) if os.path.exists(os.path.join(d, x))]
            if not r.returncode or not bad:
                break
            for x in bad:   # only the piece that does not build goes: a test, a helper, or an import that nothing needs now
                at = sorted({int(k) for k in re.findall(re.escape(x[3:]) + r':(\d+)', r.stderr)}, reverse=True)
                q = os.path.join(d, x)
                ls = open(q, encoding='utf-8').read().split('\n')
                for k in at:
                    a0 = b0 = min(k, len(ls)) - 1
                    if not re.match(r'\s*(?:\w+ )?"[^"]+"$', ls[a0]):
                        while a0 > 0 and not re.match(r'(func|var|const|type) ', ls[a0]):
                            a0 -= 1
                        one = re.match(r'(var|const|type) [^({]*$', ls[a0]) or ls[a0].rstrip().endswith('}')
                        b0 = a0
                        while not one and b0 < len(ls) - 1 and not re.match(r'[})]', ls[b0]):
                            b0 += 1
                    if any(re.match('func|var|const|type|\\s*(?:\\w+ )?"', l) for l in ls[a0:b0 + 1]):
                        if ls[a0].startswith('func'):
                            why = re.search(re.escape(x[3:]) + rf':{k}:\d+: (.*)', r.stderr)
                            away.append((f'{x}: {ls[a0][5:70]}', why[1][:120] if why else ''))
                        ls[a0:b0 + 1] = []
                open(q, 'w', encoding='utf-8').write('\n'.join(ls))
            rounds += 1
            if rounds > 60:
                away.append((f, 'the old tests of this folder do not build: read them all'))
                break
    r = subprocess.run(['se', 'test', *folders], cwd=d, capture_output=True, text=True)
    said = r.stdout + r.stderr
    broken = sorted(set(re.findall(r'(?m)^\s*FAIL\s+(\S+) \[build failed\]', said)))
    red = [(n, w) for n, w in re.findall(r'(?m)^(\S+::\S+): fail(?:\n[ \t]+(.*))?', said) if not any(n.startswith(x + '/') and '/' not in n[len(x) + 1:].split('::')[0] for x in broken)]
    away += [(x, 'the old tests of this folder do not build with the program of the entry: read them all') for x in broken]
    print(f'{len(mine)} files of old tests in {len(folders)} folders; exit {r.returncode}')
    print(f'\nred with the program of the entry ({len(red)}): each is a loss')
    print('\n'.join(f'  {n}: {w[:160]}' for n, w in red) or '  none')
    print(f'\nold tests that no longer build ({len(away)}): read what they asked')
    print('\n'.join(f'  {x}: {w}' for x, w in away) or '  none')
    if r.returncode and not red:
        print(said[-1500:])
    shutil.rmtree(os.path.dirname(d), ignore_errors=True)
    return 1 if red else 0


def main(a):
    if a[:1] in (['look'], ['old-tests']) and '--group' in a:
        return (look if a[0] == 'look' else old_tests)(os.path.abspath(a[1]), os.path.abspath(a[2]), a[a.index('--group') + 1])
    print(__doc__)
    return 2


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
