#!/usr/bin/env python3
# traces: F57.d
"""How the provisional work gets into main: each issue on its own, and the smallest set that has to go first.

Reads way-to-main.yaml next to this file. A person or an agent writes the fields issue, title, names, takes, decisions, against,
needless, note, also_needs (what git does not see) and way (commits, branch, joins or as it stands: which one is whole) there.
This script writes all the rest. Where only an upper bound of the needs is known (at_most), the files in conflict say more.

It also writes way-to-main.md, the table of all pieces, and walk-over.md, the two pages for the owner.

Usage: way-to-main.py [--flow <checkout of se-flow>] [--issues <file>] [--links <file>] [--page] [--fresh] [--try [<jobs>]] [<id>...]
  --links: the links "blocked by" of each issue, one JSON object in a line with number and by
  --page: writes the page anew from the file, and asks git nothing
  without --try: the commits of each issue, and what each stands on, by git alone and in memory
  --issues: the open issues of SE, one JSON object in a line with number, title and labels: the page way-to-main.md says what each waits for
  --fresh: takes the branches as they are now; without it, the heads that stand in the file
  --try: also builds each issue on main with what it needs and runs its tests, in worktrees that go again
"""
import concurrent.futures as cf, json, os, re, shutil, subprocess, sys, tempfile, threading, yaml

HERE = os.path.dirname(os.path.abspath(__file__))
FILE = os.path.join(HERE, 'way-to-main.yaml')
# Files that a command writes: a conflict there is no conflict of the work. The command writes them again.
MADE = re.compile(r'ids_gen\.go$|\.golden(\.json)?$|manifests-built-into-se\.yaml$|sedoc/testdata/versions\.yaml$|^flow\.html$|cmd/se/testdata/unreached\.yaml$|process/pins\.cue$')
NAME = re.compile(r'(?<![\w/])([A-Z]{1,3}\d*(?:\.\w+)*|#\d+|\d{4})(?!\w)')
ENV = {**os.environ, **{f'GIT_{w}_{k}': v for w in ('AUTHOR', 'COMMITTER') for k, v in (('NAME', 'way'), ('EMAIL', 'way@localhost'), ('DATE', '2000-01-01T00:00:00Z'))}}


def run(args, cwd=None, env=None, input=None, timeout=None):
    return subprocess.run(args, cwd=cwd, env=env or ENV, input=input, capture_output=True, text=True, errors='replace', timeout=timeout)


class Repo:
    """One repository: main, the issues that it holds and the commits of each."""

    def __init__(self, path, main, items, old, at):
        self.path, self.items, self.old, self.at = path, items, old, at
        self.hand = {i['id']: i['way'] for i in items if i.get('way')}
        self.also = {i['id']: i['also_needs'] for i in items if i.get('also_needs')}
        self.main = self.base = self.git('rev-parse', main).strip()
        self.picks, self.lock = {}, threading.Lock()
        self.read()

    def git(self, *a, **k):
        r = run(['git', '-C', self.path, *a], **k)
        if r.returncode:
            raise RuntimeError(f"git {' '.join(a)[:300]}: {r.stderr.strip()}")
        return r.stdout

    def heads(self, kind):
        if self.at:
            return dict(self.at[kind])
        return self.now(kind)

    def now(self, kind):
        out = {}
        for l in self.git('for-each-ref', '--format=%(refname) %(objectname)', f'refs/remotes/origin/{kind}').splitlines():
            ref, h = l.split()
            out[ref.split(f'origin/{kind}/')[1]] = h
        return out

    def read(self):
        """Gives each commit that main lacks to one issue: the one that takes it by hand, the one that its first line names, or
        the one on whose branch alone it is."""
        tips, work = self.heads('provisional'), self.heads('work')
        for n in ['way-to-main', *self.old]:
            tips.pop(n, None)
        self.dev = tips.get('dev-next', tips['dev'])
        trunk = {'dev', 'dev-next', 'dev-tested', 'contest-start'}
        known = {str(n) for i in self.items for n in [i['id'], *i.get('names', []), i.get('issue')]}
        # a branch that is in nothing yet counts only when an entry names it: else each try of a contest would count
        self.tips = {n: h for n, h in tips.items() if n not in trunk and (n in known or run(['git', '-C', self.path, 'merge-base', '--is-ancestor', h, self.dev]).returncode == 0)}
        names = {}
        for i in self.items:
            for n in [i['id'], *i.get('names', [])] + ([f"#{i['issue']}", i['issue']] if i.get('issue') else []):
                names[str(n)] = i['id']
        every = [l.split('|', 3) for l in self.git('log', '--topo-order', '--reverse', '--no-merges', '--format=%H|%T|%P|%s', *self.tips.values(), self.dev, '^' + self.main).splitlines()]
        trees = dict(zip([e[2] for e in every], self.git('rev-parse', *[(e[2] or '4b825dc642cb6eb9a060e54bf8d69288fbee4904') + '^{tree}' for e in every]).split()))
        inside = {n: set(self.git('rev-list', h, '^' + self.main).split()) for n, h in {**self.tips, **{'work/' + n: h for n, h in work.items()}}.items()}
        # the session that wrote a commit stands in its last lines; that of a branch is the one of its newest commit
        said = dict(l.split('|', 1) for l in self.git('log', '--no-merges', '--format=%H|%(trailers:key=Claude-Session,valueonly,separator=%x2C)', *self.tips.values(), self.dev, '^' + self.main).splitlines())
        writer = {n: said.get(self.git('rev-list', '-1', '--no-merges', h).strip()) for n, h in {**self.tips, **{'work/' + n: h for n, h in work.items()}}.items()}
        taken = {str(t): i['id'] for i in self.items for t in i.get('takes', [])}
        self.own, self.subject, self.nobody, self.order = {i['id']: [] for i in self.items}, {}, [], {}
        for n, (h, tree, up, subject) in enumerate(every):
            self.subject[h], self.order[h] = subject, n
            if trees[up] == tree:
                continue  # words only, such as "C1 means what it did"
            mine = re.match(r'Provisional ([\w.-]+)', subject)
            who = next((taken[t] for t in taken if h.startswith(t)), None) or names.get(mine[1] if mine else None) or next((names[m] for m in NAME.findall(subject) if m in names), None)
            if not who:
                on = [b for b in inside if h in inside[b]]
                low = [b.replace('work/', '') for b in on if not any(inside[c] < inside[b] for c in on)]
                same = [b for b in low if said.get(h) and writer['work/' + b if 'work/' + b in writer and b not in self.tips else b] == said[h] and b in names]
                who = names[min(same, key=lambda b: (len(inside.get(b) or inside['work/' + b]), b))] if same else next((names[b] for b in low if b in names), None) if len(low) < 3 else None
            if who:
                self.own[who].append(h)
            else:
                self.nobody.append(h)
        self.files = {i: set(self.git('show', '--format=', '--name-only', '--no-renames', *hs).split('\n')) - {''} if hs else set() for i, hs in self.own.items()}
        owner = self.owner = {h: i for i, hs in self.own.items() for h in hs}
        self.words = {h: subject for h, _t, _p, subject in every}
        self.of = {}  # the branches of an issue
        for b, h in {**self.tips, **{'work/' + n: h for n, h in work.items()}}.items():
            if b.replace('work/', '') in names and (b in self.tips or run(['git', '-C', self.path, 'merge-base', '--is-ancestor', h, self.dev]).returncode == 0):
                self.of.setdefault(names[b.replace('work/', '')], []).append(h)
        self.names = names
        self.below = {i: {owner[h] for h in self.git('rev-list', *hs, '^' + self.main).split() if h in owner} - {i} if hs else set() for i, hs in self.own.items()}

    # -- the ways to take the work of an issue ---------------------------------------------------------------------------------
    def ways(self, i):
        """The ways to take the work of the issue i, each a list of (base, theirs, name): its commits one by one; what each of its
        branches adds to all that is not its own; what its joins added to provisional/dev."""
        out = []
        if self.own[i]:
            out.append(('commits', [(h + '^', h) for h in self.own[i]]))
        for t in self.of.get(i, []):
            base = self.rest(i, t)
            if base:
                out.append(('branch', [(base, t)]))
        joins = []
        for l in self.git('log', '--merges', '--topo-order', '--reverse', '--format=%H|%P|%s', self.dev, '^' + self.main).splitlines():
            h, up, subject = l.split('|', 2)
            if subject.startswith('Provisional ') and next((self.names[m] for m in NAME.findall(subject) if m in self.names), None) == i:
                joins.append((up.split()[0], h))
        if joins:
            out.append(('joins', joins))
        return out

    def rest(self, i, t):
        """All that is in t and does not stand on the work of i, as one commit; None when that does not join by itself."""
        rows = [l.split() for l in self.git('rev-list', '--parents', '--topo-order', '--reverse', t, '^' + self.main).splitlines()]
        mine, free = set(self.own[i]), []
        if not mine:  # the work stands in the last join itself
            mine = {t}
        for h, *up in rows:
            if h in mine or any(u in mine for u in up):
                mine.add(h)
            else:
                free.append(h)
        edge = [u for h, *up in rows if h in mine for u in up if u not in mine]
        heads = self.git('merge-base', '--independent', *dict.fromkeys(edge)).split() if edge else []
        cur = heads[0] if heads else None
        for h in heads[1:]:
            r = run(['git', '-C', self.path, 'merge-tree', '--write-tree', '--no-messages', cur, h])
            if r.returncode:
                return None
            cur = self.git('commit-tree', r.stdout.split()[0], '-p', cur, '-p', h, '-m', 'rest').strip()
        return cur

    # -- picking in memory -------------------------------------------------------------------------------------------------
    def pick(self, cur, base, h):
        """What h adds to base, on cur: (new commit or None, files in conflict, lists that were joined)."""
        with self.lock:
            if (cur, base, h) in self.picks:
                return self.picks[cur, base, h]
        r = run(['git', '-C', self.path, 'merge-tree', '--write-tree', '--no-messages', '--merge-base=' + base, cur, h])
        if r.returncode > 1:
            raise RuntimeError(r.stderr)
        lines = r.stdout.splitlines()
        tree, stages = lines[0], {}
        for l in lines[1:]:
            m = re.match(r'(\d+) (\w+) ([123])\t(.*)', l)
            if m:
                stages.setdefault(m[4], {})[m[3]] = (m[1], m[2])
        bad, lists, fix = [], [], {}
        for p, s in stages.items():
            if MADE.search(p):
                fix[p] = s.get('2')
                lists.append(p)
                continue
            text = self.join(s) if {'1', '2', '3'} <= set(s) else None
            if text is None:
                bad.append(p)
            else:
                fix[p] = (s['2'][0], self.git('hash-object', '-w', '--stdin', input=text).strip())
                lists.append(p)
        new = None
        if not bad:
            if fix:
                with tempfile.TemporaryDirectory() as d:
                    env = {**ENV, 'GIT_INDEX_FILE': d + '/index'}
                    self.git('read-tree', tree, env=env)
                    self.git('update-index', '--index-info', env=env, input=''.join(f'{v[0]} {v[1]}\t{p}\n' if v else f'0 {"0" * 40}\t{p}\n' for p, v in fix.items()))
                    tree = self.git('write-tree', env=env).strip()
            new = self.git('commit-tree', tree, '-p', cur, '-m', 'way: ' + h[:9]).strip()
        with self.lock:
            self.picks[cur, base, h] = new, bad, lists
        return new, bad, lists

    def join(self, s):
        """Two sides that only add lines at one place, such as two entries at the end of a list: both stay. Else None."""
        with tempfile.TemporaryDirectory() as d:
            for n, k in (('ours', '2'), ('base', '1'), ('theirs', '3')):
                with open(f'{d}/{n}', 'w') as f:
                    f.write(self.git('cat-file', 'blob', s[k][1]))
            r = run(['git', 'merge-file', '-p', '--diff3', f'{d}/ours', f'{d}/base', f'{d}/theirs'])
        out, at, part = [], None, {}
        for l in r.stdout.splitlines(True):
            if l.startswith('<<<<<<< '):
                at, part = 'o', {'o': [], 'b': [], 't': []}
            elif at and l.startswith('||||||| '):
                at = 'b'
            elif at and l.rstrip('\n') == '=======':
                at = 't'
            elif at and l.startswith('>>>>>>> '):
                left, add = list(part['b']), []
                for x in part['t']:
                    if left and x == left[0]:
                        left.pop(0)
                    else:
                        add.append(x)
                if left:  # theirs changes a line that is there: no list
                    return None
                out += part['o'] + [x for x in add if x not in part['o'] or not x.strip()]
                at = None
            elif at:
                part[at].append(l)
            else:
                out.append(l)
        return ''.join(out)

    def apply(self, ids, way):
        """The issues ids on main, each in its way: (commit, None, lists) or (None, (issue, files in conflict), lists)."""
        cur, lists = self.base, set()
        inside = {j for i in ids for j in self.whole.get(i, ())}  # they come with a branch that goes as it stands
        for i in sorted(set(ids) - inside, key=self.place):
            for base, h in way.get(i, [(None, None)]):
                if h is None:  # its own turn comes later
                    return None, (i, ['the work of ' + i]), lists
                new, bad, more = self.pick(cur, base, h)
                if bad:
                    return None, (i, bad), lists
                cur, lists = new, lists | set(more)
        return cur, None, lists

    def place(self, i):
        return len(self.below[i]), max((self.order[h] for h in self.own[i]), default=0), i

    # -- what an issue stands on -------------------------------------------------------------------------------------------
    @staticmethod
    def full(ids, needs):
        out = set(ids)
        while True:
            more = {n for i in out for n in needs.get(i) or ()} - out
            if not more:
                return out
            out |= more

    def smallest(self, i, needs, way, start=()):
        """The smallest set that lets i apply, from what is below it: (needs or None, the files that stay in conflict)."""
        have, bad, tried = set(start), [], set()
        for _ in range(20):
            at, no, _l = self.apply(self.full(have | {i}, needs), way)
            if at:
                break
            bad = no[1]
            if no[0] != i:  # two that i needs do not go together
                return None, [no[0] + ': ' + b for b in bad]
            touch = sorted((d for d in self.under[i] if d not in self.full(have, needs) and d not in tried and self.files[d] & set(bad) and needs.get(d) is not None), key=self.place, reverse=True)
            for d in touch:  # one that is enough, or that helps
                at, no2, _l = self.apply(self.full(have | {d, i}, needs), way)
                if at or no2[0] == i and set(no2[1]) < set(bad):
                    have.add(d)
                    break
                tried.add(d)
            else:  # no single one: all that change these files, as far as they go together
                more = set()
                for d in sorted((d for d in self.under[i] if self.files[d] & set(bad) and needs.get(d) is not None), key=self.place):
                    if d not in have and self.apply(self.full(have | more | {d}, needs), way)[0]:
                        more.add(d)
                if not more:
                    return None, bad
                have |= more
        else:
            return None, bad
        for d in sorted(have - set(start), key=self.place, reverse=True):  # none too many
            if self.apply(self.full((have - {d}) | {i}, needs), way)[0]:
                have.remove(d)
        return have, []

    def brings(self, i, got, needs, way):
        """Says whether the issue i changes anything on what it needs."""
        below = self.full(set(got), needs) - {i}
        with_i, without = self.apply(below | {i}, way)[0], self.apply(below, way)[0] if below else self.base
        tree = lambda c: self.git('rev-parse', c + '^{tree}')
        return with_i is not None and (without is None or tree(with_i) != tree(without))

    def left_out(self, i, at):
        """The files of which at, the state that goes over, lacks lines that the commits of i added: later repairs that this way does not take. A line
        that a later commit of i took back does not count, nor do a few lines of a file that main words in another way."""
        out = []
        for f in sorted(self.files_of(i)):
            if MADE.search(f):
                continue
            last = next(h for h in reversed(self.own[i]) if f in self.touched[h])
            mine = run(['git', '-C', self.path, 'show', last + ':' + f])
            here = run(['git', '-C', self.path, 'show', at + ':' + f])
            if mine.returncode:  # the piece took the file away
                continue
            kept = set(map(str.strip, mine.stdout.split('\n')))
            add = {l[1:].strip() for h in self.own[i] if f in self.touched[h] for l in self.git('show', '--format=', h, '--', f).split('\n') if l.startswith('+') and not l.startswith('+++')}
            text = set(map(str.strip, here.stdout.split('\n')))
            lost = sum(len(l) > 12 and l in kept and l not in text for l in add)
            if lost > 9 or lost and here.returncode:  # a few lines read otherwise on main; a file that is not there, or ten lines, are work that is missing
                out.append(f)
        return out

    def files_of(self, i):
        if not hasattr(self, 'touched'):
            self.touched = {}
        for h in self.own[i]:
            if h not in self.touched:
                self.touched[h] = set(self.git('show', '--format=', '--name-only', '--no-renames', h).split('\n')) - {''}
        return set().union(*(self.touched[h] for h in self.own[i])) if self.own[i] else set()

    def stack(self, base):
        """For each issue what it needs, by git alone, and the way it is taken; None where nothing below it helps."""
        self.base = base
        needs, way, stuck, self.how, self.whole = {}, {}, {}, {}, {}
        ids = sorted(self.own, key=self.place)
        self.under = {i: {j for j in ids if self.place(j) < self.place(i)} for i in ids}
        for i in ids:
            best = None
            for how, w in self.ways(i):
                if self.hand.get(i, how) != how:
                    continue
                for b, h in w:
                    self.files[i] |= set(self.git('diff', '--name-only', '--no-renames', b, h).split('\n')) - {''} if how == 'branch' else set()
                got, bad = self.smallest(i, needs, {**way, i: w}, self.also.get(i, ()))
                if got is not None and not self.brings(i, got, needs, {**way, i: w}):  # an empty join is no join: its tests would be those of main
                    got, bad = None, ['nothing of ' + i + ' arrives by ' + how]
                size = (got is None, len(self.full(got or (), needs)), len(bad))
                if best is None or size < best[0]:
                    best = size, how, w, got, bad
            if best is None or best[3] is None:  # the branch as it stands, with every issue that is in it
                for t in self.of.get(i, []):
                    b = self.git('merge-base', self.base, t).strip()
                    has = {self.owner[h] for h in self.git('rev-list', t, '^' + self.main).split() if h in self.owner} - {i}
                    if len(has) > 30:  # that is no set that goes first, it is the trial branch: the files in conflict say more
                        continue
                    if not self.pick(self.base, b, t)[1] and (best is None or best[3] is None or len(has) < len(best[3])):
                        best = 0, 'as it stands', [(b, t)], has, []
                        self.whole[i] = has
                        self.files[i] = set(self.git('diff', '--name-only', '--no-renames', b, t).split('\n')) - {''}
            if best:
                _, self.how[i], way[i], needs[i], stuck[i] = best
        return needs, way, stuck


# -- the real test: build, and the tests of what the issue changes ------------------------------------------------------------
class Tree:
    """A worktree that goes again."""

    def __init__(self, repo):
        self.repo, self.dir = repo, os.path.join(tempfile.mkdtemp(prefix='way-'), 'tree')
        repo.git('worktree', 'add', '-q', '--detach', self.dir, repo.main)

    def to(self, commit):
        for a in (['reset', '-q', '--hard'], ['checkout', '-q', '--detach', commit], ['clean', '-qfd']):
            self.repo_run(['git', *a])

    def repo_run(self, args, sub='', timeout=1500):
        env = {k: v for k, v in os.environ.items() if not k.startswith(('GIT_', 'CLAUDE'))}
        try:
            return run(args, cwd=os.path.join(self.dir, sub), env=env, timeout=timeout)
        except subprocess.TimeoutExpired:
            return subprocess.CompletedProcess(args, 1, '', 'no end after %d s' % timeout)

    def gone(self):
        self.repo.git('worktree', 'remove', '--force', self.dir)
        shutil.rmtree(os.path.dirname(self.dir), ignore_errors=True)


def tests_of(tree, files):
    """The test files that stand beside the changed files, and the changed tests."""
    out = set()
    if os.path.exists(os.path.join(tree, 'se', 'go.mod')):
        for d in {os.path.dirname(f) for f in files if f.startswith('se/')}:
            at = os.path.join(tree, d)
            for n in os.listdir(at) if os.path.isdir(at) else ():
                if n.endswith('_test.go'):
                    out.add(f'{d}/{n}')
    else:
        for f in files:
            stem = os.path.basename(f).split('.')[0]
            for t in (f, f'test/{stem}.test.js'):
                if t.endswith('.test.js') and os.path.exists(os.path.join(tree, t)):
                    out.add(t)
        out |= {t for t in ('test/build.test.js', 'test/smoke.test.js') if os.path.exists(os.path.join(tree, t))}
    return sorted(out)


def go_tests(t, files):
    """(tests that pass, tests that fail). A golden file that its own command writes anew is written once."""
    r = t.repo_run(['se', 'test', *files])
    text = r.stdout + r.stderr
    new = sorted(set(re.findall(r'se test --update (se/\S+?::\w+|se/internal/errid)', text)))
    if new:
        for n in new:
            t.repo_run(['se', 'test', '--update', n])
        text = (lambda r: r.stdout + r.stderr)(t.repo_run(['se', 'test', *files]))
    good, bad = (sorted(set(re.findall(r'^(\S+::\S+): ' + w, text, re.M))) for w in ('pass', 'fail'))
    count = re.search(r'(\d+) passed', text)
    if not count and not good and not bad:
        bad = ['no test ran: ' + (text.strip().splitlines() or ['no answer'])[0][:200]]
    return max(len(good), int(count[1]) if count else 0), bad


def try_one(t, commit, files, lists):
    """Builds the commit and runs the tests: (what stops the build or None, tests that pass, tests that fail)."""
    t.to(commit)
    if not os.path.exists(os.path.join(t.dir, 'se', 'go.mod')):
        r = t.repo_run(['node', 'build.js'])
        if r.returncode:
            return (r.stderr or r.stdout).strip()[:400], 0, []
        r = t.repo_run(['node', 'run-tests.js', *tests_of(t.dir, files)])
        good = re.search(r'^\D*pass (\d+)', r.stdout, re.M)
        bad = sorted(set(re.findall(r'^\s*(?:✖|not ok \d+ -) (.+?)(?: \([\d.]+ms\))?$', r.stdout, re.M)) - {'failing tests:'})
        return None, int(good[1]) if good else 0, bad or (['the run ends with an error: ' + r.stderr.strip()[:200]] if r.returncode else [])
    if any('ids_gen' in l or l.endswith('module.yaml') for l in lists):
        t.repo_run(['se', 'test', '--update', 'se/internal/errid'])
    r = t.repo_run(['go', 'vet', './...'], 'se')
    if 'undefined: errid.' in r.stderr:  # the register has the entries, the generated file lacks them
        t.repo_run(['se', 'test', '--update', 'se/internal/errid'])
        r = t.repo_run(['go', 'vet', './...'], 'se')
    if r.returncode:
        return '; '.join(re.sub(r'^vet: ', '', l) for l in r.stderr.splitlines() if not l.startswith('#'))[:600], 0, []
    tests = tests_of(t.dir, files)
    return (None, *(go_tests(t, tests) if tests else (0, [])))


HAND = ['id', 'repo', 'issue', 'title', 'names', 'takes', 'also_needs', 'way', 'sees', 'decisions', 'against', 'needless', 'note', 'stays_out']


def save(d):
    for e in d['issues']:
        old = dict(e)
        e.clear()
        e.update({k: old[k] for k in [*HAND, *(k for k in old if k not in HAND)] if k in old})
    with open(FILE + '.new', 'w', encoding='utf-8') as f:
        f.write('# How each provisional issue gets into main. way-to-main.py writes the facts; its head says which fields a person writes.\n')
        yaml.safe_dump(d, f, sort_keys=False, allow_unicode=True, width=140)
    os.replace(FILE + '.new', FILE)


def load():
    with open(FILE, encoding='utf-8') as f:
        return yaml.safe_load(f)


def repos(d, flow):
    paths = {'mb-89/SE': os.path.dirname(HERE), 'mb-89/se-flow': flow}
    return {n: Repo(paths[n], m, [i for i in d['issues'] if i.get('repo', 'mb-89/SE') == n], d.get('replaced', []), (d.get('heads') or {}).get(n)) for n, m in d['main'].items() if paths[n]}


def facts(d, r):
    """Writes what git says of each issue of the repository r."""
    fork = r.git('merge-base', r.main, r.dev).strip()
    old, before = r.stack(fork)[0], None
    before = dict(r.whole)
    needs, way, stuck = r.stack(r.main)
    for e in r.items:
        i = e['id']
        for k in ('commits', 'work', 'tree', 'how', 'left_out', 'applies', 'needs', 'at_most', 'conflicts'):
            e.pop(k, None)
        if i not in way:
            continue
        e['commits'] = len(r.own[i])
        e['work'] = [h[:9] for h in r.own[i]]
        if needs[i] is not None:
            e['applies'] = 'alone' if not needs[i] else 'after others'
            e['needs'] = sorted(r.full({i}, needs) - {i})
            at = r.apply(r.full({i}, needs), way)[0]
            if at:
                e['tree'] = r.git('rev-parse', at + '^{tree}').strip()[:12]
                e['how'] = r.how.get(i, 'as it stands')
                if lacks := r.left_out(i, at):
                    e['left_out'] = lacks
            if i in r.whole and i not in r.hand:
                e['at_most'] = True  # the branch as it stands; a smaller set can be enough
        else:
            alone = r.apply({i}, way)[1]
            e['applies'] = 'by hand' if not old.get(i) else 'by hand, after others'
            e['needs'] = sorted(old[i] or ())
            if i in before or any(n in before for n in e['needs']):
                e['at_most'] = True
            e['conflicts'] = sorted(alone[1] if alone else stuck[i])
    return needs, way


def fresh(e):
    """Says whether the test result is of the tree that goes over now: main or the work can have moved since."""
    return bool(e.get('tried')) and e['tried'].get('tree') == e.get('tree')


STATES = [('se:output-blessed', 'result blessed'), ('se:wait-output', 'your yes to the result'), ('se:sent-back', 'sent back by you'), ('se:input-blessed', 'design blessed'),
          ('se:build', 'in the build'), ('se:wait-input', 'your yes to the design'), ('se:parked', 'parked'), ('se:backlog', 'in the backlog')]


def states(d, file):
    """Writes what GitHub says of each issue, from a file with one JSON object in a line: number, title, labels, for each open issue."""
    with open(file, encoding='utf-8') as f:
        there = {x['number']: x for x in map(json.loads, f)}
    for e in d['issues']:
        e.pop('state', None)
        if e.get('issue') and e.get('repo', 'mb-89/SE') == 'mb-89/SE':
            x = there.get(int(e['issue']))
            e['state'] = 'closed' if not x else next((w for l, w in STATES if l in x['labels']), 'open, with no label of a step')


def links(d, file):
    """Writes the open links "blocked by" of each issue, from a file with one JSON object in a line: number, and by with n and s (the state) of
    each. What a link holds, and why, stands in way-to-main-links.txt, by hand. free says how many pieces wait for a yes to this one."""
    says = {}
    with open(os.path.join(HERE, 'way-to-main-links.txt'), encoding='utf-8') as f:
        for l in f:
            m = re.match(r'(\d+) (\d+) (needed|order|left over|unclear) \| (.*)', l)
            if m:
                says[int(m[1]), int(m[2])] = m[3], m[4]
    with open(file, encoding='utf-8') as f:
        by = {x['number']: [b['n'] for b in x.get('by', []) if b['s'] == 'open'] for x in map(json.loads, f)}
    mine = {int(e['issue']): e for e in d['issues'] if e.get('issue') and e.get('repo', 'mb-89/SE') == 'mb-89/SE' and 'applies' in e}
    for n, e in mine.items():
        e['links'] = [dict(zip(('on', 'holds', 'why'), (b, *says.get((n, b), ('not looked at', ''))))) for b in by.get(n, [])]
    waits = {n: {l['on'] for l in e['links'] if l['holds'] not in ('left over', 'order')} | {int(x['issue']) for x in mine.values() if x['id'] in e['needs']} for n, e in mine.items()}
    d['frees'] = {}
    for n in sorted({b for w in waits.values() for b in w}):
        out, new = set(), {n}
        while new:
            new = {a for a, w in waits.items() if w & new} - out - {n}
            out |= new
        d['frees'][n] = sorted(out)


def table(d):
    """The short table for a person and for the integrator: way-to-main.md. What can go over at once comes first."""
    es = [e for e in d['issues'] if 'applies' in e and e.get('repo', 'mb-89/SE') == 'mb-89/SE']
    word = {e['id']: f"#{e['issue']}" if e.get('issue') else e['id'] for e in d['issues']}

    def how(e):
        t = e.get('tried') or {}
        if e['applies'] in ('alone', 'after others'):
            seen = 'not tested on this main' if not fresh(e) else 'does not build' if t['build'] != 'ok' else f"{len(t['fail'])} red test{'s' if len(t['fail']) > 1 else ''}" if t['fail'] else f"{t['pass']} tests green"
            lacks = f"; an older state: its later work in {len(e['left_out'])} file{'s' if len(e['left_out']) > 1 else ''} is not in it" if e.get('left_out') else ''
            lacks += '' if e['commits'] else '; it has no commit of its own'
            return e['applies'] + (', at most these' if e.get('at_most') and e['needs'] else '') + '; ' + seen + lacks
        n = len(e['conflicts'])
        return f"by hand: {n} file{'s' if n != 1 else ''} collide" + ('s' if n == 1 else '')
    rank = {'alone': 0, 'after others': 1, 'by hand': 2, 'by hand, after others': 3}
    free = lambda e: len(d.get('frees', {}).get(int(e['issue']), [])) if e.get('issue') else 0
    es = [e for e in es if not e.get('stays_out')]
    key = lambda e: (-free(e), rank[e['applies']], not fresh(e), len(e.get('conflicts', [])), len(e['needs']), e.get('place', 999))
    here = d['main']['mb-89/SE']
    parts = [('Design blessed', 'These can go over with no further yes, but for what the column Needs says.', ('design blessed', 'in the build', 'result blessed')),
             ('Waits for your yes to the design', 'Each goes over as soon as you bless its design.', ('your yes to the design',)),
             ('Waits for your yes to the result', 'Your yes to the design is there.', ('your yes to the result',)),
             ('Sent back or parked by you', '', ('sent back by you', 'parked')),
             ('In the backlog, or with no step yet', 'Each needs its design first.', ('in the backlog', 'open, with no label of a step')),
             ('Has no issue: needs one', '', (None,)),
             ('Its issue is closed', 'Look whether something of it is left.', ('closed',))]
    n = lambda *st: [e for e in es if e.get('state') in st]
    yes = {e['id'] for e in n('design blessed', 'in the build', 'result blessed', 'your yes to the result')}
    needs = lambda e: ', '.join(word[x] + ('' if x in yes else ' (no yes yet)') for x in e['needs']) or '-'
    now = [e for e in n('design blessed', 'in the build', 'result blessed') if 'conflicts' not in e and set(e['needs']) <= yes]
    out = ['# How each piece gets into main', '', f"{len(es)} pieces of SE. {len(n('design blessed', 'in the build', 'result blessed'))} have a blessed design, and {len(now)} of these go over with no file to solve and nothing to wait for. {len(n('your yes to the design'))} wait for your yes to the design, "
           f"{len(n('your yes to the result'))} for your yes to the result, and {len(n(None))} have no issue.", '',
           f'Main is {here}, the trial branch is {d["heads"]["mb-89/SE"]["provisional"].get("dev-next", "")[:9]}. way-to-main.py writes this page; way-to-main.yaml has the commits, the files that collide and the decisions of each.', '',
           '- **alone**: its commits go on main by themselves. **after others**: the pieces in the column Needs go first. **by hand**: some files collide on main, and an agent solves them.',
           '- **Links on GitHub** are the open "blocked by" ones, with what each holds; the reasons stand at the end. The flow holds a piece for each of them. **Frees**: so many pieces wait for this one, directly or through others.',
           '- A piece is as its own branch has it. Where the row says "an older state", later repairs of the piece are not in what was tested: left_out in the yaml names the files.', '']
    for title, says, st in parts:
        rows = sorted(n(*st), key=key)
        if not rows:
            continue
        out += [f'## {title} ({len(rows)})', '', *([says, ''] if says else []), '| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |', '| --- | --- | --- | --- | --- | --- | --- |']
        for e in rows:
            name = f"#{e['issue']} {e['id']}" if e.get('issue') and str(e['issue']) != e['id'] else word[e['id']]
            out.append(f"| {name} | {e['title'].replace('|', '/')} | {how(e)}{' (its note in the yaml says why)' if e.get('note') and (e.get('tried') or {}).get('fail') else ''} | {needs(e)} | {'all templates' if e['id'] == 'TPL1' else '<br>'.join('#%s %s' % (l['on'], l['holds']) for l in e.get('links', [])[:6]) or '-'} | {free(e) or '-'} | {e['commits']} |")
        out.append('')
    kept = [e for e in d['issues'] if e.get('stays_out')]
    if kept:
        out += [f'## Does not go over ({len(kept)})', '', '| Piece | What | Why |', '| --- | --- | --- |', *(f"| {word[e['id']]} | {e['title'].replace('|', '/')} | {e['stays_out']} |" for e in kept), '']
    other = {n: a for n, a in d.get('frees', {}).items() if str(n) not in {str(e.get('issue')) for e in d['issues']} and a != [2718]}
    if other:
        out += ['## Issues with no piece here that others wait for', '', '| Issue | Holds |', '| --- | --- |', *(f"| #{n} | {', '.join(f'#{x}' for x in a)} |" for n, a in sorted(other.items(), key=lambda x: -len(x[1]))), '']
    said = [(e, l) for e in es for l in e.get('links', []) if e['id'] != 'TPL1']
    if said:
        count = lambda w: sum(l['holds'] == w for _, l in said)
        out += ['## What each link "blocked by" holds', '', f"{len(said)} open links, without the 38 of #2718, which collects the templates. {count('needed')} are needed, {count('order')} are only an order, "
                f"{count('left over')} are left over, and {count('unclear')} are unclear. Nobody changed a link.", '', '| Issue | Waits for | The link is | Why |', '| --- | --- | --- | --- |']
        for w in ('left over', 'unclear', 'order', 'needed', 'not looked at'):
            out += [f"| #{e['issue']} | #{l['on']} | {w} | {l['why']} |" for e, l in said if l['holds'] == w]
        out.append('')
    with open(os.path.join(HERE, 'way-to-main.md'), 'w', encoding='utf-8') as f:
        f.write('\n'.join(out))


def order(d):
    """The order into main: what stands alone and shows nothing first, the big stacks last; and the stacks, the issues that hang
    together. An issue comes after all that it needs. One that nothing needs any more has no place."""
    es = {e['id']: e for e in d['issues'] if 'applies' in e}
    whole = {i for i, e in es.items() if str(e.get('needless', 'In part')).startswith('In part')}
    needed = {n for i in whole if not es[i].get('at_most') for n in es[i]['needs']}
    left = {i for i in es if i in whole or i in needed}

    def cost(i):
        e, ds = es[i], es[i].get('decisions', [])
        red = 'conflicts' in e or (e.get('tried') or {}).get('build', 'ok') != 'ok' or bool((e.get('tried') or {}).get('fail'))
        size = 10 + len(e.get('conflicts', e['needs'])) if e.get('at_most') else len(set(e['needs']) & (left | set(done)))
        return size, red, sum('visible' in x for x in ds), sum('owner' in x for x in ds), len(ds), i
    done = []
    while left:
        free = [i for i in left if es[i].get('at_most') or not set(es[i]['needs']) & left]
        if not free:  # they need each other
            free = [min(left, key=cost)]
        i = min(free, key=cost)
        left.remove(i)
        done.append(i)
    for e in d['issues']:
        e.pop('place', None)
        e.pop('stack', None)
    group = {}
    for i in es:
        group[i] = {i}
    for i, e in es.items():
        for n in e['needs'] if not e.get('at_most') else ():
            if n in group and group[n] is not group[i]:
                both = group[n] | group[i]
                for x in both:
                    group[x] = both
    stacks = sorted({tuple(sorted(g, key=lambda x: done.index(x) if x in done else 999)) for g in group.values() if len(g) > 1}, key=lambda g: (len(g), g))
    for n, i in enumerate(done, 1):
        es[i]['place'] = n
    d['stacks'] = {f'S{n}': list(g) for n, g in enumerate(stacks, 1)}
    for s, g in d['stacks'].items():
        for i in g:
            es[i]['stack'] = s
    d['order'] = done
    ds = [x for e in d['issues'] for x in e.get('decisions', [])]
    ok = lambda e: fresh(e) and e['tried']['build'] == 'ok' and not e['tried']['fail'] and not e.get('left_out') and e['commits']
    d['numbers'] = {
        'issues': len(es),
        'alone, built and tested': sum(e['applies'] == 'alone' and ok(e) for e in es.values()),
        'alone, but red': sum(e['applies'] == 'alone' and fresh(e) and not ok(e) for e in es.values()),
        'alone, not tested on this main': sum(e['applies'] == 'alone' and not fresh(e) for e in es.values()),
        'after others, built and tested': sum(e['applies'] == 'after others' and ok(e) for e in es.values()),
        'after others, but red': sum(e['applies'] == 'after others' and fresh(e) and not ok(e) for e in es.values()),
        'after others, not tested on this main': sum(e['applies'] == 'after others' and not fresh(e) for e in es.values()),
        'a conflict to solve by hand': sum('conflicts' in e for e in es.values()),
        'of these, with files in conflict: at most three': sum('conflicts' in e and len(e['conflicts']) < 4 for e in es.values()),
        'where only an upper bound of the needs is known': sum(bool(e.get('at_most')) for e in es.values()),
        'stacks': len(stacks), 'issues in the biggest stack': max(map(len, stacks), default=0),
        'decisions': len(ds), 'decisions that somebody sees': sum('visible' in x for x in ds), 'decisions that touch a word of the owner': sum('owner' in x for x in ds),
        'without any use': sum(str(e.get('needless', 'In part')).split()[0] != 'In' for e in es.values())}


def walk(d):
    """The walk-over for the owner, on two pages of a phone: what goes against their words, what they see, one line for the rest.
    walk (is, words, built, proposal, why, issues), sentences (is, at, now, new, also) and groups stand in the file, by hand."""
    es = {e['id']: e for e in d['issues']}
    out = ['# Walk-over', '', f"{len(d['walk'])} points go against your own words. Say drop, change or keep for each; my proposal is in bold.", '', '## Against your words', '']
    for n, w in enumerate(d['walk'], 1):
        out += [f"**{n}. {w['is']}** ({', '.join(w['issues'])})", f"You: {w['words']}", f"Built: {w['built']}", f"**{w['proposal']}**: {w['why']}", '']
    if d.get('sentences'):
        out += ['## Sentences that no longer fit', '']
        for n, w in enumerate(d['sentences'], 1):
            out += [f"**{n}. {w['is']}** ({w['at']})", f"Now: {w['now']}", f"**Would be**: {w['new']}", *([w['also']] if w.get('also') else []), '']
    out += ['## What you will see', '']
    seen = 0
    for g, x in d['groups'].items():
        n = sum('visible' in k for i in x['issues'] for k in es[i].get('decisions', []))
        seen += n
        out.append(f"- **{g}** ({n}): {x['most']}")
    n = d['numbers']['decisions']
    out += ['', '## The rest', '', f'{n - seen} decisions change nothing that you see. The file way-to-main.yaml has each one with its alternative.', '']
    left = [i for i in es if any('visible' in k for k in es[i].get('decisions', [])) and not any(i in x['issues'] for x in d['groups'].values())]
    if left:
        print('visible, and in no group:', left)
    with open(os.path.join(HERE, 'walk-over.md'), 'w', encoding='utf-8') as f:
        # two spaces at the end keep the lines of one entry apart when the page is drawn
        f.write('\n'.join(l + '  ' if l and n and not l.startswith(('#', '-')) else l for l, n in zip(out, out[1:] + [''])))


def main(a):
    d = load()
    if '--page' in a:  # the page alone, from what the file says
        if '--issues' in a:
            states(d, a[a.index('--issues') + 1])
        if '--links' in a:
            links(d, a[a.index('--links') + 1])
        order(d)
        save(d)
        return table(d)
    if '--fresh' in a:
        d.pop('heads', None)
    flow = a[a.index('--flow') + 1] if '--flow' in a else None
    jobs = int(a[a.index('--try') + 1]) if '--try' in a and a[a.index('--try') + 1:][:1] and a[a.index('--try') + 1].isdigit() else 2
    only = {x for x in a if x in {e['id'] for e in d['issues']}}
    lock = threading.Lock()
    for n, r in repos(d, flow).items():
        names = {n.replace('work/', '') for n in r.names}
        d.setdefault('heads', {})[n] = {k: {b: h for b, h in r.heads(k).items() if k == 'provisional' or b in names} for k in ('provisional', 'work')}
        was = d['heads'][n]['provisional']
        d.setdefault('since', {})[n] = {'new branches': sorted(set(r.now('provisional')) - set(was)), 'branches that moved': sorted(b for b, h in r.now('provisional').items() if was.get(b, h) != h)}
        needs, way = facts(d, r)
        for h in r.nobody:
            print('of no issue:', h[:9], r.subject[h])
        order(d)
        save(d)
        if '--try' not in a:
            continue
        trees, free = [Tree(r) for _ in range(jobs)], threading.Lock()
        try:
            def one(e):
                i = e['id']
                commit, _no, lists = r.apply(r.full({i}, needs), way)
                key = r.git('rev-parse', commit + '^{tree}').strip()[:12]
                if (e.get('tried') or {}).get('tree') == key and not only:
                    return
                with free:
                    t = trees.pop()
                try:
                    stop, good, bad = try_one(t, commit, r.files[i], lists)
                finally:
                    with free:
                        trees.append(t)
                with lock:
                    e['tried'] = {'tree': key, 'build': stop or 'ok', 'pass': good, 'fail': bad}
                    save(d)
                    print(i, 'build', (stop or 'ok')[:150], 'pass', good, 'fail', len(bad), flush=True)
            todo = [e for e in r.items if needs.get(e['id']) is not None and e['id'] in way and (not only or e['id'] in only)]
            with cf.ThreadPoolExecutor(jobs) as ex:
                list(ex.map(one, sorted(todo, key=lambda e: r.place(e['id']))))
        finally:
            for t in trees:
                t.gone()
        order(d)
        save(d)
    for k, v in d['numbers'].items():
        print(k + ':', v)
    if '--issues' in a:
        states(d, a[a.index('--issues') + 1])
        save(d)
    if '--links' in a:
        links(d, a[a.index('--links') + 1])
        save(d)
    table(d)
    if d.get('walk'):
        walk(d)


if __name__ == '__main__':
    main(sys.argv[1:])
