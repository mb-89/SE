#!/usr/bin/env python3
# traces: F22.g
"""Writes what the start of the tournament needs (tournament.md): one brief for each group and stage, the sweep of what is unfinished, and
the order with one line for each entry to press.

Usage: start.py --se <checkout at the start> --flow <the same of se-flow> --issues <file, as for debt.py> [--out briefs]
now.yaml beside it has what no program here can count: the minutes of a full run, with their commit.
seen.yaml beside it has, for each group, how many of the judge's made faults the tests of the start catch (judge.py made --numbers).
Run it again at the start: the numbers in the briefs are those of the two commits. It replaces the folder."""
import collections, os, shutil, subprocess, sys, yaml, json

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import count, debt, judge

ENTRIES = 'abc'
WAY = {1: {'a': 'Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.',
           'b': 'Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.',
           'c': 'Order first: decide what the callers may see, hide the rest, and take out what then has no use.'},
       2: {'a': 'Pure first: hand the content in, keep the doors at the edge, then make the tests small.',
           'b': 'Tests first: one table in place of many tests, one proof in place of three, then make pure what still needs a set-up.',
           'c': ''}}
BLANK = ('An empty page: what would the simplest design of {} be that passes these tests? Read the tests, the cases and the callers first, and the old code last. Write '
         'the design down in half a page, build it beside the old code, and take the old code away when the tests are green.')
A_WAVE = 5   # groups at once


def waves(groups, links):
    """Groups that lean on each other much do not play at the same time: the biggest first, each into the wave where it is linked least."""
    set_ = yaml.safe_load(open(os.path.join(HERE, 'groups.yaml'), encoding='utf-8')).get('waves')
    if set_:   # set by hand
        return [[g for g in w if g in groups] for w in set_ if any(g in groups for g in w)]
    n = -(-len(groups) // A_WAVE)
    out = [[] for _ in range(n)]
    for g in sorted(groups, key=lambda g: (-groups[g], g)):
        free = [w for w in out if len(w) < A_WAVE]
        min(free, key=lambda w: (sum(links[g, x] + links[x, g] for x in w), len(w))).append(g)
    return out


def facts(dirs, flow):
    """name -> the numbers of each group, and (group, group) -> how many modules of the first import one of the second."""
    rows, links, gs = {}, collections.Counter(), judge.groups()
    for repo, d in dirs.items():
        files, log = debt.program(d), debt.commits(d)
        each = json.loads(debt.run('node', os.path.join(HERE, 'debt.js'), 'lines', flow, d, 'each'))
        pure = None
        if repo == 'SE':
            pure = [f for f in judge.go_functions(d) if f[3] and not f[2]]
        else:
            fns = [(p, f) for p, f in debt.not_pure(d, files)[2] if f['out']]
        mine = {n: g for n, g in gs.items() if g['repo'] == repo}
        for n, g in mine.items():
            lines = lambda k: sum(v for p, (x, v) in each.items() if x == k and judge.inside(g, p))
            np = sum(1 for f in pure if judge.inside(g, f[0])) if pure else sum(1 for p, _ in fns if judge.inside(g, p))
            rows[n] = {'code': lines('code'), 'tests': lines('tests'), 'not_pure': np, 'reach': debt.reach(d, files, log, lambda p: judge.inside(g, p))[0] if 1 in g['stages'] else 0}
        who = lambda p: next((n for n, g in mine.items() if judge.inside(g, p)), None)
        for a, to in debt.imports(files).items():
            for b in to:
                if who(a) and who(b) and who(a) != who(b):
                    links[who(a), who(b)] += 1
    return rows, links


STAYS = """**What nobody may touch**

- The requirements and the words of the user stories: `requirements/`, `stories/`, `use-cases/`. No requirement loses its last test.
- The walks: `se/tests/stories`, and each test whose name begins with `TestReal`. They may get faster, and they show the same.
- The faults that a test finds today: yours find them too. The judge has a secret list and puts them into your branch.
- What a person, an agent or a later developer can do today, with the same words. The list "Never cut these" in `play.md` has the rest.
"""


def proof(n, stage):
    """How the judge proves the winner of a group, in its order."""
    seen = os.path.join(HERE, 'seen.yaml')
    s = (yaml.safe_load(open(seen, encoding='utf-8')) or {}).get(n) if os.path.exists(seen) else None
    today = f" At the start the tests catch {s['caught']} of {s['tried']} here." if s and s['tried'] else ''
    return f"""**How the judge proves the winner**

1. The table above, measured again by the judge with the same command. A number of your own does not count.
2. **The same made faults, in the start and in your branch.**{today} A smaller share caught: out. {'A set of tests that is smaller or faster must catch as many.' if stage == 2 else 'The judge puts them into new code by hand where yours is written anew.'}
3. The tests of the start run on your branch: each red one is a loss until you show where its case went.
4. `se test --all` is green at your last commit. The judge alone runs `se/cmd/se/costs_real_test.go` with real programs: no more starts and reads than before.
5. One reader who took no part goes through your changes against `cuts/`. What is not named there counts as hidden.
"""


def brief(n, g, r, stage, base, wave):
    half = lambda x: round(x / 2)
    goals = judge.goals({'reach_pct': r['reach'], 'not_pure': r['not_pure']}, g, stage)
    where = ', '.join(f'`{f}`' for f in g['folders']) + (' without ' + ', '.join(f'`{f}`' for f in g['but']) if g.get('but') else '')
    if stage == 1:
        table = f"| Lines of code | {r['code']:,} | {half(r['code']):,} |" + (f"\n| Reach: share of the code that a change here can break | {r['reach']} % | {half(r['reach'])} % |" if 'reach_pct' in goals else '')
        title = 'half the code, half the reach' if 'reach_pct' in goals else 'half the code'
    else:
        table = (f"| Functions that are not pure | {r['not_pure']} | {half(r['not_pure'])} |\n" if 'not_pure' in goals else '') + f"| Lines of tests | {r['tests']:,} | {half(r['tests']):,} |"
        title = 'half the functions that are not pure, half the tests' if 'not_pure' in goals else 'half the tests'
    hints = ''.join(f'\n- {h}' for h in g.get('hints', []))
    first = stage == 1 and wave == 1
    start = f'`{base[:9]}`' if first else f'the head of `provisional/contest-wins` when you begin. The numbers below are of {base[:9]}' if stage == 1 else f"the commit that the keeper names for this group; it holds the winner of stage 1. The numbers below are of {base[:9]}, before stage 1"
    return f"""# {n}, stage {stage}: {title}

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/{g['repo']}. **Start at:** {start}. Name the commit in your last commit.
- **Your folders:** {where}. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-{n}-{stage}-<your letter>`. **Wave:** {wave}. **Time:** {'two hours' if len(letters(r, stage)) == 3 else 'one hour'}.

| Number | At the start | Goal |
|---|---|---|
{table}

**Measured with** `python3 prelim/overhaul-2/judge.py measure <checkout of the start> <your checkout> --flow <checkout of mb-89/se-flow> --group {n} --stage {stage}`,
in a clone of `provisional/overhaul-2` of mb-89/SE. It also says when another measure got worse. Commit first: it reads the last commit.

{STAYS}
**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.
""" + ''.join(f'\n- **{l}:** {BLANK.format(g["blank"]) if l == "b" and stage == 1 and g.get("blank") else WAY[stage][l]}' for l in letters(r, stage)) + (f"\n\n**Seen by others, checked by nobody:**\n{hints}\n" if hints else '\n\n') + '\n' + proof(n, stage)


# What runs beside the waves. Their rules are the parts of contests.md with the same name.
BESIDE = {
    'time': ('Half the time of the check', 'SE', '6. Half the time of the check', 'until the end of the first day',
             {'a': 'The workflow on GitHub: what runs side by side, what is built once, what runs only when its door changed.',
              'b': 'The run itself, here and there: the longest tests first, one start in place of many, memory in place of a program.'},
             'Change how tests run, not what they test: the groups change that at the same time.'),
    'size': ('Half the size of the files', 'SE', '7. Half the size', 'three hours',
             {'a': 'Pictures and old records first. Keep each file that a text or a test names, or change the text.'},
             'The biggest: `.flow/flow.html` 1.5 MB, which the flow tool writes and which stays; `ch4/i2/box/box.png` 1.3 MB, which goes; the folders `ch4` to `ch7`. The table in that part of `contests.md` says what goes and what comes first. That brings 1.7 MB: the rest is yours to find.'),
    'look': ('A new look', 'SE', '8. A new look', 'until the end of the first day',
             {'a': "Today's look, repaired: the same colours and forms, one set of values, all faults gone.",
              'b': 'Paper: nearly no colour and no frames, order comes from letters and space alone.',
              'c': 'Instrument: dense and quiet, made for a glance, the state of each thing at the same place.',
              'd': 'Conversation: one question at a time, big and calm, the rest folded away.'},
             'Hand in pages to look at, no change of the program.'),
}


def table(n, size):
    """The numbers of today and the proof, for a page beside the waves."""
    if n == 'look':
        return ''
    at = os.path.join(HERE, 'now.yaml')
    now = (yaml.safe_load(open(at, encoding='utf-8')) or {}) if os.path.exists(at) else {}
    if n == 'size':
        return f"""
| Number | Today | Goal |
|---|---|---|
| All files that Git holds at the last commit | {size} MB | {size / 2:.1f} MB |

**Measured with** `python3 prelim/overhaul-2/debt.py <your checkout> --flow <checkout of mb-89/se-flow>`, the line `size_mb`, in a clone of `provisional/overhaul-2`.
The history (`clone_mb`) may not grow by more than your commits.

{STAYS}
**How the judge proves the winner**

1. `debt.py` again on your last commit.
2. Each file that went: no text, test or program names it any more, with and without its ending. The judge searches for each.
3. `se test --all` and `se check` are green, and a new clone starts a session without the network.
4. Each kind of file went in one commit that can be taken back alone.
"""
    row = lambda what, k: f"| {what} | {now[k]} min | {now[k] / 2:.0f} min |" if now.get(k) else f"| {what} | not measured yet: the judge does it before the start | half |"
    return f"""
| Number | Today, at `{now.get('commit', '')[:9]}` | Goal |
|---|---|---|
{row('The check on GitHub, from its start to its last job', 'github')}
{row('One full run on 4 cores with nothing kept, and nothing else running', 'here')}

**Measured with** `gh api repos/mb-89/SE/actions/runs/<run>/jobs` (the first start, the last end; the median of three runs), and with `time se test --all` in a new clone with an empty
folder `.se/results`. The requirement Q11.a asks for 2 minutes, so half is a first step.

{STAYS}
**How the judge proves the winner**

1. **The same made faults, in the start and in your branch, in all groups.** A faster set of tests must catch as many. A group that catches a smaller share: out.
2. The list of the tests that ran, before and after: none is switched off, left out or skipped with a new reason. A test that is gone needs its line in `cuts/`.
3. Ten runs in a row are green. One that is red by chance: out.
4. Whatever is kept within a run has a check that it follows each of its inputs. The judge changes each input once.
5. No longer time limit, no bigger machine, no result of an earlier run.
"""


def beside(n, base, size):
    title, repo, part, time, ways, more = BESIDE[n]
    return f"""# {n}: {title.lower()}

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: `play.md` in this folder's parent, then the part "{part}" of `contests.md` beside it. Then work, and ask nobody.

- **Repository:** mb-89/{repo}. **Start at:** `{base[:9]}`.
- **Your branch:** `provisional/ovh-{n}-<your letter>`. **Time:** {time}.
- {more}
{table(n, size)}
**Ways:** each entry takes its own.
""" + ''.join(f'\n- **{l}:** {w}' for l, w in ways.items()) + '\n'


def letters(r, stage):
    return ENTRIES[:3] if stage == 1 and r['code'] > 6000 else ENTRIES[:2]


def owed(d, issues):
    """The groups with what no open card holds: [(what, why)], by the group that has its folder; the cases by their file."""
    y = yaml.safe_load(open(os.path.join(d, 'se/cmd/se/testdata/unreached.yaml'), encoding='utf-8'))
    gs, out = judge.groups(), collections.defaultdict(list)
    for w in y['waiting']:
        if debt.owner(w['card'], issues) == 'owed':
            for q in w.get('parts') or []:
                p = 'se/' + q
                g = next((n for n, g in gs.items() if g['repo'] == 'SE' and any(p == f or p.startswith((f + '/', f + '.')) for f in g['folders']) and not any(p == f or p.startswith((f + '/', f + '.')) for f in g.get('but', []))), 'no group')
                out[g].append((q, w['card']))
    for w in y['names']:
        if debt.owner(w['card'], issues) == 'owed':
            out['words'] += [(f'the name {n} of the hub, which nobody answers', w['card']) for n in w['names']]
    cases = collections.Counter()
    for p, cs in debt.tables(d).items():
        cases[p] += sum(map(debt.empty, cs))
    cases = +cases   # the tables with none fall out
    return out, cases


def sweep(parts, cases, base, owes):
    """The text of the sweep, the names of the lines that can start, and those that wait with the reason."""
    ls = yaml.safe_load(open(os.path.join(HERE, 'groups.yaml'), encoding='utf-8'))['sweep']
    left, files = [x for g in sorted(parts) for x in parts[g]], dict(cases)
    now, later, text = [], [], []
    for n, l in ls.items():
        mine = [(q, c) for q, c in left if any(c.startswith(t) or q.startswith(t) for t in l.get('take', []))]
        left = [x for x in left if x not in mine]
        own = {p: files.pop(p) for p in sorted(files) if any(os.path.basename(p).startswith(t) for t in l.get('cases', []))}
        if not mine and not own and not l.get('lists'):
            continue
        why = l.get('wait') or (', '.join(f'`{b}`' for b in l['after']) + ' joined' if l.get('after') else '')
        (later if why else now).append((n, why))
        text += ['', f'## {n}' + (f' (waits for: {why})' if why else ''), ''] + ([l['what'][0].upper() + l['what'][1:] + '.', ''] if l.get('what') else [])
        text += [f'- `{p}`: {k} cases that run nothing' for p, k in own.items()]
        text += [f'- {c}: ' + ', '.join(q if ' ' in q else f'`{q}`' for q, d in mine if d == c) for c in sorted({c for _, c in mine})]
    if left or files:
        sys.exit(f'groups.yaml: no line of the sweep takes {[q for q, _ in left][:5] + sorted(files)[:5]}; remedy: add it to a line there')
    head = f"""# The sweep of what is unfinished

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: the part "The sweep" in `play.md`. It is no contest, and it finishes work: one worker for each line, and each entry gets its answer.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/contest-start`. The entries below are those of {base[:9]}.
- **Branch:** `provisional/ovh-unfinished-<name of your line>`.
- **Measured with** `python3 prelim/overhaul-2/debt.py <your checkout> --flow <checkout of mb-89/se-flow> --issues <file>`, the part `unfinished: owed`. Today: {owes}. Goal: none is left without one of the three answers.
- **Nobody may touch** the words of a user story, a requirement, or the lines of others in the lists.
- **The judge proves it** so: the count again; each entry that went, with its answer; for a case that works now, the fault that turns it red; a green `se test --all`.
- **Read first** `unfinished.md` in this folder's parent: it has a proposed answer for each entry, read and not tried. Three decisions there wait for the owner: leave their entries.
- A few cases belong to an open card. Look for the line of the story in the open issues first, and leave those.
"""
    return head + '\n'.join(text), now, later


def main(a):
    opt = lambda n, v=None: a[a.index(n) + 1] if n in a else v
    dirs = {'SE': os.path.abspath(opt('--se')), 'se-flow': os.path.abspath(opt('--flow'))}
    issues = {o['number']: o for o in map(json.loads, open(opt('--issues'), encoding='utf-8'))}
    base = {r: count.git(d, 'rev-parse', 'HEAD').decode().strip() for r, d in dirs.items()}
    out = os.path.join(HERE, opt('--out', 'briefs'))
    os.makedirs(out, exist_ok=True)
    for f in os.listdir(out):
        if f != 'takeover.md':   # written by hand: what a new session needs
            os.remove(os.path.join(out, f))
    put = lambda name, text: open(os.path.join(out, name), 'w', encoding='utf-8').write(text.rstrip() + '\n')
    rows, links = facts(dirs, dirs['se-flow'])
    gs = judge.groups()
    rows = {n: r for n, r in rows.items() if gs[n]['repo'] == 'SE'}   # the flow tool is only read here
    ws = waves({n: rows[n]['code'] for n in rows if 1 in gs[n]['stages']}, links)
    press, total = [], 0
    lead = lambda n, s: f'Read prelim/overhaul-2/session.md, play.md beside it, and briefs/{n}-{s}.md on origin/provisional/overhaul-2 of mb-89/SE. You lead this one contest. Work to the end and ask nobody.'
    say = lambda n, s, l: f'Read prelim/overhaul-2/play.md and prelim/overhaul-2/briefs/{n}-{s}.md on origin/provisional/overhaul-2 of mb-89/SE. You are entry {l}. Work to the end and ask nobody.'
    for i, w in enumerate(ws, 1):
        press.append(f'\n## Wave {i}: {", ".join(w)}\n')
        for stage in (1, 2):
            press.append(f'\n**Stage {stage}**' + (', each group as soon as the keeper has joined its stage 1:\n' if stage == 2 else ', all at once:\n'))
            for n in w:
                put(f'{n}-{stage}.md', brief(n, gs[n], rows[n], stage, base[gs[n]['repo']], i))
                total += len(letters(rows[n], stage))
                press.append(f'- `{n}-{stage}` ({len(letters(rows[n], stage))} entries): {lead(n, stage)}')
    side = ['\n## Beside the waves, from the start\n']
    for n, x in BESIDE.items():
        put(f'{n}.md', beside(n, base[x[1]], debt.size(dirs[x[1]])[0]))
        side += [f'- `{n}-{l}`: {say(n, "", l)}'.replace(f'{n}-.md', f'{n}.md') for l in x[4]]
    tell = lambda n: f'Read the part "The sweep" of prelim/overhaul-2/play.md, and what it names, and prelim/overhaul-2/briefs/unfinished.md on origin/provisional/overhaul-2 of mb-89/SE. Your line is {n}. Work to the end and ask nobody.'
    late = [n for n in rows if gs[n]['stages'] == (2,)]
    press.append(f'\n## After the last wave: {", ".join(late)}\n')
    for n in late:
        put(f'{n}-2.md', brief(n, gs[n], rows[n], 2, base[gs[n]['repo']], 'after the last'))
        total += len(letters(rows[n], 2))
        press.append(f'- `{n}-2` ({len(letters(rows[n], 2))} entries): {lead(n, 2)}')
    parts, cases = owed(dirs['SE'], issues)
    owes = debt.unfinished(dirs['SE'], issues)[0]['owed']['all']
    put('unfinished.md', sweep(parts, cases, base['SE'], owes)[0])
    lines, later = sweep(parts, cases, base['SE'], owes)[1:]
    put('start.md', f"""# To press, in this order

Who leads the contests reads `takeover.md` beside this file first.

`start.py` writes this file. {total} entries in {len(ws)} waves; `tournament.md` says when. SE starts at `{base['SE']}`, the flow tool at `{base['se-flow']}`.
Each line is the whole prompt of one session.

## First: what is unfinished

Each line is one session, and they can start before the overhaul: they finish work.

{chr(10).join(f"- `{n}`: {tell(n)}" for n, _ in lines)}

These wait:

{chr(10).join(f"- `{n}`, for {w}: {tell(n)}" for n, w in later)}
""" + '\n'.join(side + press))
    print(f'{total} entries, {len(ws)} waves: ' + ' | '.join(' '.join(w) for w in ws))


if __name__ == '__main__':
    main(sys.argv[1:])
