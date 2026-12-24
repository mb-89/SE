#!/usr/bin/env python3
# traces: F22.g
"""The rework of a contract: how much hangs on it, times how often it changed; and the blocks of the matrix. Contest 9 (contests.md).

Usage: matrix.py <checkout with its history> <uses.txt> [--weeks 3] [--save <file>] [--top 10] [--split 16] [--weak 24] [--circles] [--picture <svg>]
uses.txt is the output of uses.go.txt for the same checkout. The history is read once and kept in --save.

It is reach (fair.py), one step finer. Reach asks: a commit touched this package, how much of SE imports it? Here:
  rework   of each commit only the declarations whose contract changed count: the head of a function, the text of a type, a name that went or was
           renamed. From there it goes to each declaration that names it, and on where that one names it in its own contract. The lines of the
           declarations of other modules that are reached, as a share of the program, are the rework of this change. The mean over all commits is the
           number of the contest. A copy of a name in a third place does not help: the way goes through it.
  adds     a new declaration, and a type that only got more lines, cost its users nothing. They are counted apart.
  reach    the same commits, counted by packages. What a split of a package can win is the difference.
Blocks: the declarations of a package are the elements, who names whom is the matrix. Two blocks with no link between them can be two packages at
once. For a weak link the page says how many places hold it, and what the reach would be without it.
It does not see: a use by text, the order of two calls, and a change of behaviour behind an unchanged head."""
import collections, os, pickle, random, re, subprocess, sys
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import fair

PROGRAM = re.compile(r'^se/(?!internal/testkit/|tests/).*\.go$')
NOT = re.compile(r'_test\.go$|/testdata/|_gen\.go$')


def module(pkg):
    q = pkg.split('/')
    return '/'.join(q[:3]) if len(q) > 2 else pkg


class Uses:
    """The matrix of today: for each declaration its place, its lines, and who names it."""
    def __init__(self, path):
        self.at, self.lines, self.by, self.to = {}, collections.Counter(), collections.defaultdict(set), collections.defaultdict(set)
        rows = [l.rstrip('\n').split('\t') for l in open(path, encoding='utf-8')]
        for r in rows:
            if r[0] == '@' and PROGRAM.match(r[2]) and not NOT.search(r[2]):
                self.at[r[1]] = r[2]
                self.lines[r[1]] += int(r[3])
        for r in rows:
            if r[0] != '@' and r[0] in self.at:
                self.by[r[1]].add((r[0], r[2]))
                self.to[r[0]].add(r[1])
        self.member = collections.defaultdict(set)   # a type -> its fields and methods, as others name them
        for x in list(self.by) + list(self.at):
            head, _, last = x.rpartition('/')
            q = last.split('.')
            if len(q) > 2:
                self.member[(head + '/' if head else '') + '.'.join(q[:2])].add(x)
        self.pkg = lambda x: x.rpartition('/')[0] + '/' + x.rpartition('/')[2].split('.')[0]
        self.all = sum(self.lines.values())

    def rework(self, changed):
        """The declarations of other modules that a change of these contracts reaches."""
        out, todo, seen = set(), [], set()
        for x in changed:
            todo += [(x, module(self.pkg(x)))] + [(m, module(self.pkg(x))) for m in self.member.get(x, ())]
        while todo:
            x, own = todo.pop()
            if x in seen:
                continue
            seen.add(x)
            for y, kind in self.by.get(x, ()):
                if module(self.pkg(y)) != own:
                    out.add(y)
                if kind == 's':
                    todo.append((y, own))
        return out


def heads(text):
    """declaration -> (its contract, its whole text). The contract of a function is its head, of a type its text with no comment."""
    out, ls = {}, text.split('\n')
    for k, s, e in fair.declarations(text):
        body = [l for l in ls[s:e + 1] if not l.lstrip().startswith('//')]
        whole = '\n'.join(body)
        if body and body[0].startswith('func'):
            head = whole.split(' {\n')[0] if ' {\n' in whole else body[0].split(' { ')[0]
        elif body and re.match(r'(var|const)?\s*\w+( [\w.\[\]*]+)? =', body[0].strip()):
            head = body[0].split('=')[0]
        else:
            head = '\n'.join(re.sub(r'\s*//.*$', '', l) for l in body)
        # each field of a struct is an element of its own, as each method of a port is (fair.declarations): who names another field reworks nothing
        if len(body) > 1 and re.search(r'\bstruct \{$', body[0]):
            deep = 0
            for l in body[1:-1]:
                q = re.sub(r'\s*//.*$', '', l)
                if not deep and (m := re.match(r'\t((?:\w+, )*\w+)\b(.*)', q)):
                    for f in m[1].split(', '):
                        out[f'{k}#{f}'] = (' '.join(m[2].split()), q)
                deep += len(re.findall(r'[{(]', q)) - len(re.findall(r'[})]', q))
            head = body[0]
        out[k] = (' '.join(head.split()), whole)
    return out


def history(d, weeks):
    """[(commit, {(file, declaration): 'changed' | 'gone' | 'new' | 'wider' | 'inside'}, {(file, declaration): its text})] of each different change."""
    git = lambda *a: subprocess.run(['git', '-C', d, *a], capture_output=True, check=True).stdout.decode('utf-8', 'replace')
    raw = git('log', '--no-merges', f'--since={weeks} weeks ago', '--raw', '--no-abbrev', '--no-renames', '--format=%x01%H', '--', 'se')
    cat, blobs = subprocess.Popen(['git', '-C', d, 'cat-file', '--batch'], stdin=subprocess.PIPE, stdout=subprocess.PIPE), {}

    def blob(h):
        if h.strip('0') == '':
            return {}
        if h not in blobs:
            cat.stdin.write((h + '\n').encode())
            cat.stdin.flush()
            n = int(cat.stdout.readline().split()[2])
            blobs[h] = heads(cat.stdout.read(n).decode('utf-8', 'replace'))
            cat.stdout.read(1)
        return blobs[h]
    out, met = [], set()
    for c in raw.split('\x01')[1:]:
        ls = c.split('\n')
        what, texts, sign = {}, {}, []
        for l in ls[1:]:
            if not l.startswith(':'):
                continue
            meta, p = l.split('\t', 1)
            if not PROGRAM.match(p) or NOT.search(p):
                continue
            _, _, a, b, _ = meta.split(' ')
            sign.append((a, b, p))
            was, now = blob(a), blob(b)
            for k in was.keys() | now.keys():
                x, y = was.get(k), now.get(k)
                if x == y:
                    continue
                kind = 'new' if not x else 'gone' if not y else 'inside' if x[0] == y[0] else 'changed'
                if kind == 'changed' and not x[1].startswith('func') and '{' in x[0] and not re.search(r'\binterface\b', x[0]):
                    old = [' '.join(q.split()) for q in x[1].split('\n') if q.strip()]
                    new = {' '.join(q.split()) for q in y[1].split('\n')}
                    if all(q in new for q in old):
                        kind = 'wider'
                what[p, k], texts[p, k] = kind, (x or y)[1]
        # a declaration that went in one file and came in another only moved: its users change an import, no more
        gone = collections.defaultdict(list)
        for (p, k), v in what.items():
            if v == 'gone':
                gone[k].append(p)
        for (p, k), v in list(what.items()):
            if v == 'new' and gone.get(k):
                q = gone[k].pop()
                what[p, k] = what[q, k] = 'moved'
        s = tuple(sorted(sign))
        if what and s not in met:   # the same change on two branches counts once
            met.add(s)
            out.append((ls[0], what, texts))
    return out


class Homes:
    """Where a declaration of an old commit stands today: 'package.name', or None."""
    def __init__(self, uses):
        self.uses, self.kept, self.named = uses, {}, collections.defaultdict(list)
        for x in uses.at:
            self.named[x.rpartition('/')[2].split('.', 1)[1]].append(x)

    def find(self, p, k, root):
        if (p, k) not in self.kept:
            k0, _, part = k.partition('#')
            was = os.path.dirname(p)
            c = self.named.get(k0, ())   # a method that is gone has no place: its type did not change
            own = [x for x in c if os.path.dirname(self.uses.at[x]) == was]
            near = [x for x in c if os.path.dirname(self.uses.at[x]).split('/')[:3] == was.split('/')[:3]]
            self.kept[p, k] = own[0] if own else near[0] if len(near) == 1 else c[0] if len(c) == 1 and len(k0) > 6 and '.' not in k0 else None
            if part and self.kept[p, k]:   # the field or the method; None when it is gone
                x = f'{self.kept[p, k]}.{part}'
                self.kept[p, k] = x if x in self.uses.member.get(self.kept[p, k], ()) else None
        return self.kept[p, k]


def closure(lines, imports):
    """block -> the lines of all that hang on it, itself included."""
    back = collections.defaultdict(set)
    for a, bs in imports.items():
        for b in bs:
            back[b].add(a)
    out = {}
    for b in lines:
        seen, todo = {b}, [b]
        while todo:
            for a in back[todo.pop()]:
                if a not in seen:
                    seen.add(a)
                    todo.append(a)
        out[b] = seen
    return out


def reach(uses, commits, block):
    """The mean share of the program that hangs on the blocks that a commit touched; block says where a declaration stands."""
    lines, imports = collections.Counter(), collections.defaultdict(set)
    where = {x: block(x) for x in uses.at}
    for x, n in uses.lines.items():
        lines[where[x]] += n
    for x, ys in uses.to.items():
        for y in ys:
            y = where.get(y) or where.get('.'.join(y.split('.')[:-1]))
            if y and y != where[x]:
                imports[where[x]].add(y)
    far = closure(lines, imports)
    total = 0
    for c in commits:
        hit = set().union(*(far[where[x]] for x in c)) if c else set()
        total += sum(lines[b] for b in hit) / uses.all
    return 100 * total / max(1, len(commits)), far, imports, lines


def parts(uses, pkg):
    """The blocks of a package with no link between them, the biggest first: sets of declarations. A method goes with its type."""
    mine = [x for x in uses.at if uses.pkg(x) == pkg]
    top = lambda x: '.'.join(x.rpartition('/')[2].split('.')[:2])
    boss = {}

    def find(a):
        while boss.setdefault(a, a) != a:
            a = boss[a]
        return a
    for x in mine:
        find(top(x))
        for y in uses.to.get(x, ()):
            if uses.pkg(y) == pkg:
                boss[find(top(x))] = find(top(y))
    out = collections.defaultdict(set)
    for x in mine:
        out[find(top(x))].add(x)
    return sorted(out.values(), key=lambda s: -sum(uses.lines[x] for x in s))


def weak(uses, commits, pkg, far):
    """One declaration that holds a package together: out of it, into a block of its own, the rest falls apart. The best few: [(points won, declaration,
    its links, the blocks)]. A block that needs it and that it needs still moves with it, so a circle wins nothing."""
    top = lambda x: uses.pkg(x) + '.' + x.rpartition('/')[2].split('.')[1]
    mine = {x for x in uses.at if uses.pkg(x) == pkg}
    near = collections.defaultdict(set)
    for x in mine:
        for y in uses.to.get(x, ()):
            if uses.pkg(y) == pkg and top(y) != top(x):
                near[top(x)].add(top(y))
                near[top(y)].add(top(x))
    size = collections.Counter()
    for x in mine:
        size[top(x)] += uses.lines[x]
    out = []
    for v in sorted(near, key=lambda v: -len(near[v]))[:40]:
        seen, blocks = {v}, []
        for s in size:
            if s in seen:
                continue
            b, todo = {s}, [s]
            seen.add(s)
            while todo:
                for y in near[todo.pop()]:
                    if y not in seen:
                        seen.add(y)
                        b.add(y)
                        todo.append(y)
            blocks.append(b)
        if len(blocks) < 2:
            continue
        number = {x: i for i, b in enumerate(blocks) for x in b}
        r = reach(uses, commits, lambda x: f'{pkg}#{number.get(top(x), "v")}' if x in mine else uses.pkg(x))[0]
        out.append((far - r, v, len(near[v]), sorted(blocks, key=lambda b: -sum(size[x] for x in b)), size))
    return sorted(out, key=lambda x: -x[0])[:3]


def split(uses, commits, pkg, far, steps=3):
    """Which part of a package to take out, below the rest: what one user module needs of it, or one element, each with all that it needs itself. The rest may
    import it, so there is no circle. Greedy, the best few steps: [(points won so far, what, its lines, the modules that then need only taken parts)]."""
    top = lambda x: uses.pkg(x) + '.' + x.rpartition('/')[2].split('.')[1]
    mine = {x for x in uses.at if uses.pkg(x) == pkg}
    size, need, asked = collections.Counter(), collections.defaultdict(set), collections.defaultdict(set)
    for x in mine:
        size[top(x)] += uses.lines[x]
        need[top(x)] |= {top(y) for y in uses.to.get(x, ()) if uses.pkg(y) == pkg}
    for x in uses.at:
        if uses.pkg(x) != pkg:
            asked[uses.pkg(x)] |= {top(y) for y in uses.to.get(x, ()) if uses.pkg(y) == pkg}

    def closed(s):
        seen, todo = set(s), list(s)
        while todo:
            for y in need[todo.pop()]:
                if y not in seen:
                    seen.add(y)
                    todo.append(y)
        return frozenset(seen & set(size))
    names = {}
    for u, s in asked.items():
        if s:
            names.setdefault(closed(s), f'what {u.replace("se/internal/", "")} needs')
            for y in s:
                names[closed({y})] = y.rpartition('.')[2]
    all_ = sum(size.values())
    taken, out = [], []
    for _ in range(steps):
        best = None
        for s, n in names.items():
            new = s - frozenset().union(*taken) if taken else s
            if not new or sum(size[y] for y in new) > .7 * all_:
                continue
            tier = {y: i for i, b in enumerate(taken + [new]) for y in b}
            far2 = reach(uses, commits, lambda x: f'{pkg}#{tier.get(top(x), "rest")}' if x in mine else uses.pkg(x))[0]
            if best is None or far2 < best[0]:
                best = (far2, n, new)
        if best is None or (out[-1][0] if out else 0) + .15 > far - best[0]:
            break
        taken.append(best[2])
        have = frozenset().union(*taken)
        out.append((far - best[0], best[1], sum(size[y] for y in best[2]), sum(1 for u, s in asked.items() if s and s <= have), sum(1 for s in asked.values() if s)))
    return out


def picture(uses, commits, path):
    """The modules by the modules as an SVG: a row names what a module uses of the column. Dark: many declarations. The number: commits that changed both."""
    short = lambda m: m.replace('se/internal/', '').replace('se/', '')
    cell, both, size = collections.Counter(), collections.Counter(), collections.Counter()
    for x in uses.at:
        size[module(uses.pkg(x))] += uses.lines[x]
        for y in uses.to.get(x, ()):
            a, b = module(uses.pkg(x)), module(uses.pkg(y))
            if a != b:
                cell[a, b] += 1
    for c in commits:
        ms = {module(uses.pkg(x)) for x in c}
        for a in ms:
            for b in ms:
                both[a, b] += a != b
    left, order = {m for m in size if size[m] >= 150}, []   # who uses nothing that is left comes first, so the marks lie below the line
    while left:
        m = min(left, key=lambda m: (sum(cell[m, x] for x in left), m))
        order.append(m)
        left.remove(m)
    w, o, n = 17, 120, len(order)
    grid = ''.join(f'M{o + i * w} {o}v{n * w}M{o} {o + i * w}h{n * w}' for i in range(n + 1))
    s = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {o + n * w + 10} {o + n * w + 10}" font-family="sans-serif" font-size="9">', '<rect width="100%" height="100%" fill="#fff"/>', f'<path d="{grid}" stroke="#ddd" stroke-width=".4"/>']
    for i, a in enumerate(order):
        y = o + i * w
        s.append(f'<text x="{o - 4}" y="{y + 12}" text-anchor="end">{short(a)}</text><text transform="translate({y + 12},{o - 4}) rotate(-90)">{short(a)}</text>')
        for j, b in enumerate(order):
            v = cell[a, b]
            if not v and i != j:
                continue
            shade = '#ddd' if i == j else '#fff' if not v else f'rgb({max(20, 225 - 2 * v)},{max(70, 235 - v)},{max(120, 250 - v // 2)})'
            s.append(f'<rect x="{o + j * w}" y="{y}" width="{w}" height="{w}" fill="{shade}" stroke="#ccc" stroke-width=".4"/>')
            if v and both[a, b] >= 5:
                s.append(f'<text x="{o + j * w + w / 2}" y="{y + 12}" text-anchor="middle" font-size="7.5" fill="{"#fff" if v > 90 else "#000"}">{both[a, b]}</text>')
    open(path, 'w', encoding='utf-8').write('\n'.join(s + ['</svg>']) + '\n')


def circles(uses):
    """Modules that need each other in a circle cannot be changed, built or tested alone. The fewest uses that open each circle, by trying orders."""
    g, names = collections.defaultdict(collections.Counter), collections.defaultdict(set)
    size = collections.Counter()
    for x in uses.at:
        a = module(uses.pkg(x))
        size[a] += uses.lines[x]
        for y in uses.to.get(x, ()):
            b = module(uses.pkg(y))
            if a != b:
                g[a][b] += 1
                names[a, b].add(y.rpartition('/')[2])

    def far(a):
        seen, todo = {a}, [a]
        while todo:
            for b in g[todo.pop()]:
                if b in size and b not in seen:
                    seen.add(b)
                    todo.append(b)
        return seen
    all_ = {a: far(a) for a in size}
    random.seed(1)
    for c in sorted({frozenset(b for b in all_[a] if a in all_[b]) for a in size}, key=len, reverse=True):
        if len(c) < 2:
            continue
        cost = lambda o: sum(g[x][y] for i, x in enumerate(o) for y in o[i + 1:])
        best = None
        for _ in range(60):
            o = sorted(c)
            random.shuffle(o)
            v, more = cost(o), True
            while more:
                more = False
                for i in range(len(o)):
                    for j in range(len(o)):
                        q = o[:]
                        q.insert(j, q.pop(i))
                        if (k := cost(q)) < v:
                            o, v, more = q, k, True
            if best is None or v < best[0]:
                best = v, o
        v, o = best
        short = lambda m: m.replace('se/internal/', '')
        cut = [(x, y) for i, x in enumerate(o) for y in o[i + 1:] if g[x][y]]
        print(f'\na circle of {len(c)} modules with {100 * sum(size[x] for x in c) / uses.all:.0f} % of the program; {v} uses over {len(cut)} links hold it. The order then: {" ".join(map(short, o))}')
        for x, y in cut:
            print(f'  {short(x)} -> {short(y)}: {g[x][y]} ({", ".join(sorted(names[x, y]))[:200]})')


def main(a):
    opt = lambda n, v=None: a[a.index(n) + 1] if n in a else v
    d, uses = os.path.abspath(a[0]), Uses(a[1])
    save, top = opt('--save'), int(opt('--top', '10'))
    if save and os.path.exists(save):
        hist = pickle.load(open(save, 'rb'))
    else:
        hist = history(d, int(opt('--weeks', '3')))
        if save:
            pickle.dump(hist, open(save, 'wb'))
    homes = Homes(uses)
    fact, facts = collections.Counter(), collections.defaultdict(set)
    per, kinds, users, commits = collections.defaultdict(float), collections.defaultdict(collections.Counter), collections.defaultdict(set), []
    total, lost, alone = 0.0, 0, collections.defaultdict(collections.Counter)
    for c, what, texts in hist:
        # what this commit really changed in other modules because of a contract: a declaration there whose old text names what broke here
        broke = {(p, k) for (p, k), v in what.items() if v in ('changed', 'gone') and re.search(r'(?:^|[.#])[A-Z]\w*$', k)}
        words = {(p, k): set(re.findall(r'\.([A-Z]\w+)', s)) for (p, k), s in texts.items() if what[p, k] in ('changed', 'inside', 'gone')}
        for p, k in broke:
            last, home = re.split(r'[.#]', k)[-1], os.path.dirname(p)
            for (q, j), w in words.items():
                if last in w and module(os.path.dirname(q)) != module(home) and (home, last, q, j) not in facts[c]:
                    facts[c].add((home, last, q, j))
                    fact[home] += 1
        breaks, touched = set(), set()
        for (p, k), v in what.items():
            x = homes.find(p, k, d)
            if not x:
                lost += v in ('changed', 'gone')
                continue
            touched.add(x if x in uses.at else x.rpartition('.')[0])
            if v in ('changed', 'gone'):
                breaks.add(x)
            kinds[uses.pkg(x)][v] += 1
        commits.append(touched)
        hit = uses.rework(breaks)
        total += sum(uses.lines[y] for y in hit) / uses.all
        for pkg in {uses.pkg(x) for x in breaks}:
            mine = {x for x in breaks if uses.pkg(x) == pkg}
            h = uses.rework(mine)
            per[pkg] += sum(uses.lines[y] for y in h) / uses.all
            users[pkg] |= {module(uses.pkg(y)) for y in h}
            for x in mine:
                n = sum(uses.lines[y] for y in uses.rework({x}))
                if n:
                    alone[pkg][x] += n
    n = len(hist)
    far = reach(uses, commits, uses.pkg)[0]
    print(f'{n} different commits; rework {100 * total / n:.2f} % of the program for each change; reach by packages {far:.1f} %; {lost} changed contracts have no place today')
    print('\ncontract; share of all rework; changes that break / only add / inside; modules that it reaches; places in other modules that were reworked in fact; what costs most')
    every = sum(per.values())
    for pkg, v in sorted(per.items(), key=lambda x: -x[1])[:top]:
        k = kinds[pkg]
        big = ', '.join(f'{x.rpartition("/")[2].split(".", 1)[1]} {100 * m / max(1, sum(alone[pkg].values())):.0f} %' for x, m in alone[pkg].most_common(4))
        print(f'{pkg}; {100 * v / every:.1f} %; {k["changed"] + k["gone"]} / {k["new"] + k["wider"]} / {k["inside"]}; {len(users[pkg])}; {fact[pkg]}; {big}')
    print('\nreworked in fact, the most: ' + ', '.join(f'{k} {v}' for k, v in fact.most_common(14)))
    # what hangs on each package when a commit touches it, by packages, and what of it hangs on the declarations that were touched
    fine = reach(uses, commits, lambda x: x)
    wide = reach(uses, commits, uses.pkg)
    loss, often = collections.Counter(), collections.Counter()
    for c in commits:
        for pkg in {uses.pkg(x) for x in c}:
            mine = [x for x in c if uses.pkg(x) == pkg]
            loss[pkg] += sum(wide[3][b] for b in wide[1][pkg]) - sum(uses.lines[y] for y in set().union(*(fine[1][x] for x in mine)))
            often[pkg] += 1
    print(f'\nreach by packages {wide[0]:.1f} %, by declarations {fine[0]:.1f} %: between the two lies what parting packages can win at most. Where it lies:')
    for pkg, v in loss.most_common(top):
        print(f'  {100 * v / uses.all / n:.1f} points: {pkg}, touched by {often[pkg]} commits, {100 * sum(wide[3][b] for b in wide[1][pkg]) / uses.all:.0f} % of SE hangs on it')
    print('\nblocks with no link between them (100 lines and more), and the reach if each stood alone')
    rows = []
    for pkg in {uses.pkg(x) for x in uses.at}:
        ps = parts(uses, pkg)
        big = [s for s in ps if sum(uses.lines[x] for x in s) >= 100]
        if len(big) < 2:
            continue
        number = {x: i for i, s in enumerate(ps) for x in s}
        r = reach(uses, commits, lambda x: f'{pkg}#{number[x]}' if x in number else uses.pkg(x))[0]
        rows.append((far - r, pkg, ps, big))
    for win, pkg, ps, big in sorted(rows, key=lambda x: -x[0])[:top]:
        said = '; '.join(f'{sum(uses.lines[x] for x in s)} lines around {max(s, key=lambda x: uses.lines[x]).rpartition("/")[2].split(".", 1)[1]}' for s in big[:5])
        print(f'  {win:.2f} points: {pkg} into {len(ps)}: {said}')
    print(f'  {sum(1 for _ in rows)} packages have two such blocks')
    together, each = collections.Counter(), collections.Counter()
    for c in commits:
        ps = sorted({uses.pkg(x) for x in c})
        if len(ps) > 12:   # a sweep over all of SE says nothing on two packages
            continue
        each.update(ps)
        together.update((x, y) for i, x in enumerate(ps) for y in ps[i + 1:])
    print('\npackages that change together in most of their commits (6 commits and more)')
    for (x, y), k in sorted(together.items(), key=lambda z: -z[1] / min(each[z[0][0]], each[z[0][1]])):
        if k >= 6 and k / min(each[x], each[y]) >= .6:
            print(f'  {k} of {min(each[x], each[y])} commits of the smaller: {x} with {y}, {"linked" if any(uses.pkg(q) in (x, y) and uses.pkg(q) != uses.pkg(z) for z in uses.at if uses.pkg(z) in (x, y) for q in uses.to.get(z, ())) else "no link"}')
    if '--circles' in a:
        circles(uses)
    if '--picture' in a:
        picture(uses, commits, opt('--picture'))
    if '--split' in a:
        print('\nwhat to take out of a package, and the reach that it wins (one after the other)')
        for pkg, _ in loss.most_common(int(opt('--split'))):
            for won, n, size, free, of in split(uses, commits, pkg, far):
                print(f'  {won:.2f} points: {pkg}: {n} ({size} lines); then {free} of {of} packages need the rest no more')
    if '--weak' in a:
        print('\none declaration that holds blocks together; the reach if it stood alone')
        rows = []
        for pkg, _ in sorted(per.items(), key=lambda x: -x[1])[:int(opt('--weak'))]:
            rows += [(w, pkg, v, n, bs, size) for w, v, n, bs, size in weak(uses, commits, pkg, far)[:2] if w > .05]
        for w, pkg, v, n, bs, size in sorted(rows, key=lambda x: -x[0])[:top]:
            print(f'  {w:.2f} points: {pkg}: {v.rpartition(".")[2]} ({size[v]} lines, {n} links) out leaves {len(bs)} blocks: ' + '; '.join(f'{sum(size[x] for x in b)} lines around {max(b, key=lambda x: size[x]).rpartition(".")[2]}' for b in bs[:5]))
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
