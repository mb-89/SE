#!/usr/bin/env python3
# traces: F22.g
"""Says what a cut would do to the reach of a change, before anybody makes it.

Usage: cut.py <checkout of SE> <names.txt> [<cuts.yaml>]
names.txt is the output of names.go.txt for the same checkout. With no file of cuts it lists the imports whose end brings most, each
with the names that the import is there for. The count is that of debt.py. A name that moves takes no import of its own with it:
look at that before you believe the number.
"""
import collections, os, sys
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import count, debt, yaml

I = 'se/internal/'


class Tree:
    def __init__(self, d, names):
        self.files = debt.program(d)
        self.imports = debt.imports(self.files)
        self.lines = {p: count.code(p, t) for p, t in self.files.items() if debt.module(p) in self.imports}
        self.uses = [(a, b, n.split()) for a, b, n in (l.rstrip('\n').split('\t') for l in open(names)) if a in self.lines and b in self.lines]
        self.commits = [c for c in ([p for p in c if p in self.lines] for c in debt.commits(d)) if c]
        seen = {(debt.module(a), debt.module(b)) for a, b, _ in self.uses}
        self.bare = [(a, b) for a in self.imports for b in self.imports[a] if (a, b) not in seen]
        self.file_to, self.name_to, self.drop = {}, {}, set()

    def home(self, p, name=None):
        q = debt.module(p)
        if name and (q, name) in self.name_to:
            return self.name_to[q, name]
        return self.file_to.get(p, q)

    def reach(self):
        g, lines = collections.defaultdict(set), collections.Counter()
        for p, k in self.lines.items():
            lines[self.home(p)] += k
            g[self.home(p)]
        for a, b, names in self.uses:
            a, fields = self.home(a), all(n[0] == '.' for n in names)
            for n in names:
                to = self.home(b, n)
                if (n[0] != '.' or fields) and to != a and (a, to) not in self.drop:   # a field goes with its type
                    g[a].add(to)
                    g[to]
        for a, b in self.bare:
            if (a, b) not in self.drop:
                g[a].add(b)
        users = collections.defaultdict(set)
        for n in g:
            seen, todo = {n}, [n]
            while todo:
                for m in g[todo.pop()] - seen:
                    seen.add(m)
                    todo.append(m)
            for m in seen:
                users[m].add(n)
        share = [sum(lines[x] for x in set().union(*(users[m] for m in {self.home(p) for p in c}))) for c in self.commits]
        return 100 * sum(share) / sum(lines.values()) / len(share)

    def cut(self, c):
        for p in {debt.module(q) for q in self.lines} if 'module_names' in c else ():
            self.name_to[p, 'ModuleName'] = p + '/' + c['module_names']
        for p, (to, names) in (c.get('names') or {}).items():
            self.name_to.update({(I + p, n): I + to for n in names.split()})
        self.file_to.update({I + p: I + to for p, to in (c.get('files') or {}).items()})
        self.drop |= {(I + a, I + b) for a, bs in (c.get('drop') or {}).items() for b in bs}


def main(a):
    t = Tree(a[0], a[1])
    now = t.reach()
    print(f'today {now:.1f}')
    if len(a) > 2:
        for c in yaml.safe_load(open(a[2], encoding='utf-8')):
            t.cut(c)
            was, now = now, t.reach()
            print(f'{now:.1f} ({was - now:.1f}) after {c["cut"]}')
        return
    names = collections.defaultdict(set)
    for x, y, ns in t.uses:
        names[debt.module(x), debt.module(y)] |= {n for n in ns if n[0] != '.'}
    found = []
    for x in t.imports:
        for y in t.imports[x]:
            t.drop = {(x, y)}
            found.append((now - t.reach(), x, y))
    for d, x, y in sorted(found, reverse=True)[:40]:
        print(f'{d:.2f} {x} -> {y}: {" ".join(sorted(names[x, y])[:12])}')


if __name__ == '__main__':
    main(sys.argv[1:])
