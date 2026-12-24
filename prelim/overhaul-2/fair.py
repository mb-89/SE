#!/usr/bin/env python3
# traces: F22.g
"""The reach of a change, counted in the same way before and after a contest: each old change goes to the file that holds the changed
declaration now. debt.py forgets the old changes of a file that was split or taken away, so an entry that parts a file looks too good.

Usage: fair.py <checkout of the start> <checkout> [<checkout>...] [--group <name>]
For each checkout: the count of debt.py and judge.py, then the fair one, for the whole of SE (and for a group, if one is named).
A declaration is found by its name: first in its own file, then in its folder and below, then anywhere if at least half of its words are the
same. A method that is gone goes where its type stands. What nobody finds stays with the folder where it was. So take the number as about."""
import collections, difflib, functools, os, re, sys
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import count, debt, judge

ONLY_ON = re.compile(r'=\s*\w+\.\w+\s*$')   # a name that only hands on a name of another package


def declarations(text):
    """[(name, first line, last line)]: functions, types, and each name of a group of values. A comment belongs to what stands below it."""
    ls, out, doc, i = text.split('\n'), [], None, 0

    def end(i):
        if re.search(r'[({]\s*(//.*)?$', ls[i]):
            return next((j for j in range(i + 1, len(ls)) if re.match(r'[)}]', ls[j])), len(ls) - 1)
        if ls[i].count('`') % 2:
            return next((j for j in range(i + 1, len(ls)) if '`' in ls[j]), len(ls) - 1)
        return i
    while i < len(ls):
        l = ls[i]
        if l.startswith('//'):
            doc, i = i if doc is None else doc, i + 1
            continue
        s = i if doc is None else doc
        if m := re.match(r'func (?:\((?:\w+ )?\*?(\w+)[^)]*\) )?(\w+)', l):
            out.append(((m[1] + '.' if m[1] else '') + m[2], s, end(i)))
        elif (m := re.match(r'(?:type|var|const) (\w+)', l)):
            e = end(i)
            out.append((m[1], s, e))
            if re.search(r'interface \{$', l):   # each method of a port is a part of its own
                out.pop()
                out.append((m[1], s, i))
                for j in range(i + 1, e):
                    if k := re.match(r'\t(\w+)', ls[j]):
                        out.append((m[1] + '#' + k[1], j, j))
        elif re.match(r'(?:var|const|type) \($', l):
            for j in range(i + 1, end(i)):
                if k := re.match(r'\t(\w+)', ls[j]):
                    out.append((k[1], j, j))
        i, doc = (end(i) if l.strip() and not l.startswith(('package', '}', ')')) else i) + 1, None
    return out


@functools.lru_cache(None)
def text_at(d, c, p):
    try:
        return count.git(d, 'show', f'{c}:{p}').decode('utf-8', 'replace')
    except Exception:
        return ''


@functools.lru_cache(None)
def changed(d, c, p):
    """The declarations of p that the commit c changed: name -> its text there."""
    a, b, out = text_at(d, c + '^', p), text_at(d, c, p), {}
    A, B, da, db = a.split('\n'), b.split('\n'), declarations(a), declarations(b)
    for tag, i, j, x, y in difflib.SequenceMatcher(None, A, B, autojunk=False).get_opcodes():
        if tag != 'equal':
            for ds, ls, r in ((da, A, range(i, j)), (db, B, range(x, y))):
                for n in r:
                    for k, s, e in ds:
                        if s <= n <= e and ls[n].strip():
                            out[k] = '\n'.join(ls[s:e + 1])
    return out


def alike(a, b):
    return difflib.SequenceMatcher(None, a.split(), b.split(), autojunk=False).ratio()


class Tree:
    def __init__(self, start, d):
        self.d, self.files = d, debt.program(d)
        self.moved = judge.moved(start, d) if d != start else {}
        self.at, self.kept = collections.defaultdict(list), {}
        for p, t in self.files.items():
            if p.endswith('.go'):
                ls = t.split('\n')
                for k, s, e in declarations(t):
                    if not ONLY_ON.search(b := '\n'.join(ls[s:e + 1])):
                        self.at[k].append((p, b))

    def home(self, p, k, b):
        if (p, k, b) in self.kept:
            return self.kept[p, k, b]
        q, was = self.moved.get(p, p), os.path.dirname(p)
        near = lambda x: x == q or os.path.dirname(x) in (was, os.path.dirname(q)) or x.startswith(was + '/')
        found = None
        for name in (k, re.split(r'[.#]', k)[0]):
            c = [(alike(b, t) + (.2 if x == q else .1 if near(x) else 0), x) for x, t in self.at.get(name, ()) if near(x) or name == k]
            c = [x for x in c if near(x[1]) or x[0] >= .5]
            if c:
                found = max(c)[1]
                break
        self.kept[p, k, b] = found
        return found


def fair(start, tree, first):
    out, lost = [], 0
    ids = count.git(start, 'log', '--no-merges', '-200', '--format=%H').decode().split()
    for c, files in zip(ids, debt.commits(start)):
        to = set()
        for p in files:
            if not (p.startswith('se/') and p.endswith('.go') and p in first.files):   # as in debt.py: what was gone before the start counts for nobody
                to.add(tree.moved.get(p, p))
                continue
            homes = {tree.home(p, k, b) for k, b in changed(start, c, p).items()}
            lost += None in homes
            homes.discard(None)
            q = tree.moved.get(p, p)
            to |= homes or ({q} if q in tree.files else {x for x in tree.files if os.path.dirname(x) == os.path.dirname(q)})
        out.append(sorted(to))
    return out, lost


def main(a):
    group = judge.groups()[a[a.index('--group') + 1]] if '--group' in a else None
    dirs = [os.path.abspath(x) for i, x in enumerate(a) if x != '--group' and (i == 0 or a[i - 1] != '--group')]
    log, first = debt.commits(dirs[0]), Tree(dirs[0], dirs[0])
    for d in dirs:
        t = Tree(dirs[0], d)
        logs = {'as judge.py': [[t.moved.get(p, p) for p in c] for c in log]}
        logs['fair'], lost = fair(dirs[0], t, first)
        for n, l in logs.items():
            said = f'all of SE {debt.reach(d, t.files, l)[0]:5}'
            if group:
                said += f'   group {debt.reach(d, t.files, l, lambda p: judge.inside(group, p))[0]:5}'
            print(f'{os.path.basename(d):12} {n:12} {said}' + (f'   ({lost} old files with a declaration that nobody finds)' if n == 'fair' else ''), flush=True)


if __name__ == '__main__':
    main(sys.argv[1:])
