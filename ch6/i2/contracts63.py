#!/usr/bin/env python3
"""6.3 Contracts between elements: check the contracts and the wiring, and generate every contract test.

Runs `cue vet` and `cue export` on the CUE package ch6/i2/contracts/ (contracts.cue) and writes
ch6/i2/contracts/contracts.json. Reads that JSON, ports.yaml, wiring.yaml, the stories (stories/) and the 5.5
interfaces (ch5/i2/elements/interfaces.md). Writes ch6/i2/contracts.md. Exit 1 on any error.

Checks of the wiring: every port bound and every wire on a declared port; directions, ask types and answer types
agree; one writer per value, one responder per request; every value has its built-in value; every name used; every
type defined and used; each outside thing has one owning I/O module, and only its named readers besides; every
command (fences and prose) and every page action of the stories reaches a name; every reserved act of F64.a is an
act.

Static checks of the contracts (contract-language-research.md section 5). CUE checks these when it builds the
package: every example's ask meets `assume`; its answer constraint does not conflict with `guarantee`; every `acts`
mark is true; every error case's `outside_assume` mark is true; every refusal has a non-empty cause, expectation
and remedy (Q5); every given, written, sent and scripted message meets the contract of its name; the inputs of each
example are concrete (`cue export`). This script checks the rest: every name has an example; given, calls, steps,
writes and outside things match the ports of the instance; every error case differs from every example; every
reserved act has a caller that is not the agent and sends proof; every field a reader relies on is in an example;
every story line that reaches a name has its example or error case; a changed contract keeps the examples of
the last released one (git tag contracts/v*)."""
import os, re, sys, glob, json, shutil, subprocess, tempfile, collections
import yaml

H = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(H))
C = os.path.join(H, 'contracts')
err, warn = [], []


def cue_bin():
    for c in (shutil.which('cue'), os.path.expanduser('~/go/bin/cue')):
        if c and os.path.exists(c):
            return c
    sys.exit('error: the cue binary (v0.13.2) is not found; go install cuelang.org/go/cmd/cue@v0.13.2')


CUE = cue_bin()


def cue(args, cwd):
    return subprocess.run([CUE] + args, cwd=cwd, capture_output=True, text=True)


class Strict(yaml.SafeLoader):
    """Refuses a key twice in one mapping: YAML would keep the last one silently (a wire bound twice)."""
def _mapping(loader, node, deep=False):
    keys = [loader.construct_object(k, deep=deep) for k, _ in node.value]
    dup = {k for k in keys if keys.count(k) > 1}
    if dup: raise yaml.constructor.ConstructorError(None, None, f'key twice: {sorted(dup)}', node.start_mark)
    return loader.construct_mapping(node, deep)
Strict.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _mapping)
L = lambda f: yaml.load(open(os.path.join(C, f)), Strict)

def report(stderr):
    """Prints the errors of cue, the follow-on errors at #valueChecks last: an error in one contract also makes
    the lookups of #valueChecks fail."""
    blocks = re.split(r'\n(?=\S)', stderr.strip())
    for b in sorted(blocks, key=lambda b: b.startswith('#valueChecks')): print(b)


# the CUE package: vet, then export the concrete view
r = cue(['vet', '.'], C)
if r.returncode:
    report(r.stderr); sys.exit('error: cue vet failed (an example breaks its contract; see above)')
r = cue(['export', '.', '--out', 'json'], C)
if r.returncode:
    report(r.stderr); sys.exit('error: cue export failed (an input of an example is not concrete; see above)')
open(os.path.join(C, 'contracts.json'), 'w').write(r.stdout)
J = json.loads(r.stdout)
values, requests, types = J['values'], J['requests'], J['types']
NAME = {**{k: ('value', v) for k, v in values.items()}, **{k: ('request', v) for k, v in requests.items()}}
ports, wiring = L('ports.yaml'), L('wiring.yaml')

# F64.a reserved acts and their requests
ACTS = {'project setting': 'cfg/set', 'guard override': 'cfg/set', 'backlog': 'work/backlog',
        'bless': 'work/bless', 'plan bless': 'plan/bless', 'gate verdict': 'gate/verdict',
        'release confirmation': 'release/confirm'}

# ports
P, RELIES = {}, {}
outside = ports.pop('outside')
for inst, d in ports.items():
    for port, spec in d['ports'].items():
        if isinstance(spec, dict):
            if spec.get('relies'): RELIES[(inst, port)] = spec['relies']
            spec = spec.get('port', '')
        s = spec.split()
        if s[0] in ('out', 'in') and len(s) == 2: P[(inst, port)] = (s[0], s[1], None)
        elif s[0] in ('answer', 'call') and len(s) == 3: P[(inst, port)] = tuple(s)
        else: err.append(f'port {inst}.{port}: bad spec {spec!r}')
for ip in RELIES:
    if ip in P and P[ip][0] != 'in': err.append(f'port {ip[0]}.{ip[1]}: only a reader port names the fields it relies on')
inst_elem = {i: d['element'] for i, d in ports.items()}
for i in wiring['instances']:
    if i not in ports: err.append(f'instance {i} has no ports')

# wires
bound = collections.defaultdict(list)    # name -> [(inst, port, dir)]
names_of = collections.defaultdict(set)  # (inst, dir) -> names
seen = set()
for key, tgt in wiring['wires'].items():
    inst, port = key.split('.', 1)
    if (inst, port) not in P: err.append(f'wire {key}: no such port'); continue
    seen.add((inst, port))
    dr, ty, ans = P[(inst, port)]
    for n in (tgt if isinstance(tgt, list) else [tgt]):
        if n not in NAME: err.append(f'wire {key}: no such name {n}'); continue
        kind, spec = NAME[n]
        if kind == 'value' and dr not in ('out', 'in'): err.append(f'{key}: {dr} port on value {n}')
        if kind == 'request' and dr not in ('answer', 'call'): err.append(f'{key}: {dr} port on request {n}')
        want = spec['type'] if kind == 'value' else spec['asks']
        if ty != want: err.append(f'{key}: port type {ty}, name {n} carries {want}')
        if kind == 'request' and ans != spec['answers']: err.append(f'{key}: port answer type {ans}, name {n} answers {spec["answers"]}')
        if dr == 'out' and isinstance(tgt, list): err.append(f'{key}: an out port writes one name')
        bound[n].append((inst, port, dr))
        names_of[(inst, dr)].add(n)
for ip in P:
    if ip not in seen: err.append(f'port {ip[0]}.{ip[1]} is not bound')

# one writer, one responder, at least one reader or caller
lead_of = {}
for n, (kind, spec) in NAME.items():
    b = bound.get(n, [])
    lead = [x for x in b if x[2] in ('out', 'answer')]
    rest = [x for x in b if x[2] in ('in', 'call')]
    if len(lead) != 1: err.append(f'{n}: {len(lead)} {"writers" if kind == "value" else "responders"} {lead}')
    else: lead_of[n] = lead[0][0]
    if not rest: warn.append(f'{n}: no {"reader" if kind == "value" else "caller"}')

for n, s in values.items():
    if s.get('default') is None: err.append(f'value {n} has no built-in value (default)')

# types
used = {s['type'] for s in values.values()} | {s['asks'] for s in requests.values()} | {s['answers'] for s in requests.values()}
for t in used - set(types): err.append(f'type {t} is not defined')
for t in set(types) - used: err.append(f'type {t} is defined but carried by no name')

# each outside thing has one I/O module
io = collections.defaultdict(list)
io_of = collections.defaultdict(set)
for i, d in ports.items():
    for entry in d.get('io', []):
        thing, _, ro = entry.partition(' ')
        io_of[i].add(thing)
        if thing not in outside: err.append(f'{i}: unknown outside thing {thing!r}'); continue
        if ro == 'read-only':
            if i not in outside[thing].get('readers', []): err.append(f'{i} reads {thing}, which does not name it as a reader')
        else: io[thing].append(i)
for thing in outside:
    if len(io[thing]) != 1: err.append(f'outside thing {thing!r} has {len(io[thing])} owning I/O modules: {io[thing]}')

# commands and page actions of the stories; each line that reaches a name, for the example check below
CMD = {c: n for n, (k, s) in NAME.items() for c in s.get('commands', [])}
ACT = {a: n for n, (k, s) in NAME.items() for a in s.get('actions', [])}
uses = collections.defaultdict(set)
lines_of = collections.defaultdict(set)   # name -> {(story, line)} that need an example or error case
mentions = collections.defaultdict(set)   # name -> {(story, line)}: a bare command in the prose, no arguments
cmd_re = re.compile(r'(?:(?<![\w/.-])se\s+|/se:)(-h|[a-z][a-z-]*)(?:\s+([a-z][a-z-]*))?')
for f in sorted(glob.glob(os.path.join(R, 'stories', 'story-*.md'))):
    st = os.path.basename(f)
    sid = st[:-3]
    text = open(f).read()
    lines = []
    for blk in re.findall(r'```(?:shell|session|cloud)\n(.*?)```', text, re.S):
        lines += [(l, False) for l in blk.splitlines() if not l.strip().startswith('#')]
    for m in re.finditer(r'`([^`\n]*)`', text):
        if text[max(0, m.start() - 3):m.start()] != 'no ':   # "There is no `se log`" names a command that does not exist
            lines.append((m.group(1), True))
    for line, code in lines:
        for m in cmd_re.finditer(line):
            two = f'{m.group(1)} {m.group(2)}' if m.group(2) else None
            c = two if two in CMD else m.group(1)
            if c in CMD:
                uses[CMD[c]].add(st)
                bare = re.fullmatch(r'(?:se\s+|/se:)' + re.escape(c) + r'(?:\s+<[^>]*>)?', line.strip())
                (mentions if code and bare else lines_of)[CMD[c]].add((sid, line.strip()))
            elif c in J.get('not_commands', {}): pass
            elif any(k.startswith(c + ' ') for k in CMD): pass   # the bare name of a command with subcommands
            else: err.append(f'{st}: command {c!r} reaches no name')
    for blk in re.findall(r'```page\n(.*?)```', text, re.S):
        for line in blk.splitlines():
            if not line.strip() or line.strip().startswith('#'): continue
            action = line.split(': ', 1)[-1]
            hits = [a for a in ACT if a in action]
            if hits:
                uses[ACT[max(hits, key=len)]].add(st)
                lines_of[ACT[max(hits, key=len)]].add((sid, line.strip()))
            else: err.append(f'{st}: page action {line.strip()!r} reaches no name')
for c, n in CMD.items():
    if not uses.get(n): warn.append(f'command {c!r} ({n}) is in no story')

# reserved acts
for act, n in ACTS.items():
    if not requests.get(n, {}).get('reserved'): err.append(f'reserved act {act}: {n} is not marked reserved')

# static checks of the contracts
def cases(n):
    kind, spec = NAME[n]
    out = [('example', k, e) for k, e in spec['examples'].items()]
    if kind == 'request': out += [('error case', k, e) for k, e in spec['errors'].items()]
    return out

for n, (kind, spec) in sorted(NAME.items()):
    if not spec['examples']: err.append(f'{n}: no example'); continue
    lead = lead_of.get(n)
    if not lead: continue
    for what, k, e in cases(n):
        at = f'{n} {what} "{k}"'
        for g in e['given']:
            if g not in names_of[(lead, 'in')]: err.append(f'{at}: given {g}, but {lead} has no in port for it')
        for c in e['calls']:
            if c['name'] not in names_of[(lead, 'call')]: err.append(f'{at}: calls {c["name"]}, but {lead} has no call port for it')
        for s in e.get('before', []) + e.get('when', []):
            if s['name'] not in names_of[(lead, 'answer')]: err.append(f'{at}: step {s["name"]} is not answered by {lead}')
        for w in e.get('writes', []):
            if w not in names_of[(lead, 'out')]: err.append(f'{at}: writes {w}, but {lead} has no out port for it')
        for o in e['outside']:
            if o not in io_of[lead]: err.append(f'{at}: outside thing {o} is not in the io of {lead}')
        if e.get('from'):
            fr = (e['from']['story'], e['from']['line'])
            if fr not in lines_of[n] | mentions[n]: err.append(f'{at}: from {fr} is no story line that reaches {n}')
    if kind == 'request':
        key = lambda e: json.dumps([e['given'], e['outside'], e['before'], e['calls'], e['ask']], sort_keys=True)
        ex = {key(e) for e in spec['examples'].values()}
        for k, e in spec['errors'].items():
            if not e['outside_assume'] and key(e) in ex:
                err.append(f'{n} error case "{k}": its ask meets assume and its inputs equal an example')
    cited = {(e['from']['story'], e['from']['line']) for _, _, e in cases(n) if e.get('from')}
    for sl in sorted(lines_of[n] - cited):
        err.append(f'{n}: story line {sl[1]!r} ({sl[0]}) has no example or error case')

PROOF = {i: d.get('proof', []) for i, d in ports.items()}
for n, s in requests.items():
    if not s['reserved']: continue
    callers = sorted({x[0] for x in bound.get(n, []) if x[2] == 'call'})
    sends = sorted({p for i in callers if i != 'agent' for p in PROOF.get(i, [])})
    if not sends: err.append(f'{n}: a reserved act, but no caller other than the agent sends proof')
    acting = [k for k, e in s['examples'].items() if e['acts']]
    if not acting: err.append(f'{n}: a reserved act, but no example meets act')
    for k in acting:
        p = s['examples'][k]['ask'].get('proof')
        if p not in sends: err.append(f'{n} example "{k}": proof {p!r} is sent by no caller other than the agent')

for (inst, port), fields in sorted(RELIES.items()):
    for n in sorted(x for x, b in bound.items() if (inst, port, 'in') in b):
        have = {f for e in values[n]['examples'].values() for f in e['fields']}
        for f in fields:
            if f not in have: err.append(f'{inst}.{port} relies on field {f} of {n}, which no example carries (unmet)')

# a changed contract keeps its old examples: old asks meet the new assume; new answers and values meet the old
# guarantee and invariant (MSG1 D2). Else the type needs a new major version. The old contract is the last released
# one: the newest git tag contracts/v*. Before the first release the contracts are a draft and change freely.
changed = 'no released version'
tags = subprocess.run(['git', 'tag', '--list', 'contracts/v*', '--sort=-v:refname'], cwd=R, capture_output=True, text=True).stdout.split()
old = subprocess.run(['git', 'show', f'{tags[0]}:ch6/i2/contracts/contracts.cue'], cwd=R, capture_output=True, text=True) if tags \
    else subprocess.CompletedProcess([], 1)
cur = open(os.path.join(C, 'contracts.cue')).read()
if old.returncode == 0 and old.stdout != cur:
    with tempfile.TemporaryDirectory() as tmp:
        o = re.sub(r'#(?=[A-Za-z_])', '#old_', old.stdout)
        o = re.sub(r'^(types|requests|values|not_commands):', r'_old_\1:', o, flags=re.M)
        open(os.path.join(tmp, 'contracts.cue'), 'w').write(cur)
        open(os.path.join(tmp, 'old.cue'), 'w').write(o)
        open(os.path.join(tmp, 'keep.cue'), 'w').write('''package contracts
#keep: {
	for n, r in #old_requests if #requests[n] != _|_ {
		for k, e in r.examples {"\\(n) old example \\(k)": e.ask & #requests[n].assume}
		for k, e in #requests[n].examples {"\\(n) new example \\(k)": e.answer & r.guarantee}
	}
	for n, v in #old_values if #values[n] != _|_ {
		for k, e in #values[n].examples {"\\(n) new example \\(k)": e.then & v.invariant}
	}
}
''')
        k = cue(['vet', '.'], tmp)
        changed = 'kept' if k.returncode == 0 else 'broken'
        if k.returncode:
            for line in k.stderr.splitlines():
                if line.startswith('#keep'): err.append(f'changed contract needs a new major version: {line}')
elif old.returncode == 0:
    changed = 'unchanged'
if tags: changed += f' against {tags[0]}'

# element pairs, compared with 5.5
pairs = collections.defaultdict(set)
for n, b in bound.items():
    kind, spec = NAME[n]
    lead = [x[0] for x in b if x[2] in ('out', 'answer')]
    for x in b:
        if x[2] not in ('in', 'call') or not lead: continue
        flows = [(lead[0], x[0], n)] if kind == 'value' else [(x[0], lead[0], n), (lead[0], x[0], n + ' (answer)')]
        for src, dst, label in flows:
            a, z = inst_elem[src].split(' (')[0], inst_elem[dst].split(' (')[0]
            if a != z: pairs[(a, z)].add(label)
old55 = set()
for line in open(os.path.join(R, 'ch5', 'i2', 'elements', 'interfaces.md')):
    m = re.match(r'\| ([A-Z][a-z ]+) \| ([A-Z][a-z ]+) \| [a-z, ]+ \|$', line.strip())
    if m: old55.add((m.group(1), m.group(2).replace('Explain', 'Help')))
oldn = {(a.replace('Explain', 'Help'), z) for a, z in old55}

# the generated tests (research section 5), per instance and per name
def places(s):
    return ', '.join([f'`se {c}`' for c in s['commands']] + [f'"{a}"' for a in s['actions']]) or 'none'

tests = collections.defaultdict(lambda: collections.defaultdict(list))   # inst -> name -> [(direction, text)]
count = collections.Counter()
for n, b in sorted(bound.items()):
    kind, spec = NAME[n]
    for inst, port, dr in b:
        T = tests[inst][n]
        add = lambda text, d=dr: (T.append((d, text)), count.update([d]))
        always = lambda text: (T.append(('always on', text)), count.update(['always on']))
        if dr == 'answer':
            for k, e in spec['examples'].items():
                add(f'Answers example "{k}": the answer meets guarantee and the example; the calls are the scripted ones, in order' + (f'; writes {", ".join(e["writes"])}' if e['writes'] else ''))
            for k, e in spec['errors'].items():
                if e['refuses']: add(f'Refuses error case "{k}": a refusal with Q5 that meets the case; nothing is written')
                else: add(f'Answers error case "{k}": the answer meets guarantee and the case' + (f'; writes {", ".join(e["writes"])}' if e['writes'] else ''))
            for k, e in spec['examples'].items():
                if e['acts']: add(f'Refuses an agent (F64): example "{k}" with actor agent and no proof; a refusal with Q5 whose remedy names {places(spec)}; nothing is written')
            add('Refuses a newer major version: the first example\'s ask with v: 2; a refusal with Q5 (MSG1 G2)')
        elif dr == 'call':
            always('Sends within assume: the kit checks every ask the instance sends against assume')
            if spec['reserved'] and inst != 'agent':
                add(f'Sends proof for an act: an ask that meets act carries proof ({", ".join(PROOF.get(inst, [])) or "none"})')
            for k in spec['examples']:
                add(f'Takes the answer of example "{k}": the fake responder gives it; the caller does not fail')
            for k, e in spec['errors'].items():
                if e['refuses']: add(f'Passes on the refusal of error case "{k}": its cause, expectation and remedy reach the output unchanged (Q5)')
                else: add(f'Takes the answer of error case "{k}"')
        elif dr == 'out':
            for k in spec['examples']:
                add(f'Writes example "{k}": the value holds a message that meets then and the invariant')
            add('Writes the default: with only the inputs of the default, the value equals the default')
            always('Writes within the invariant: the kit checks every message the instance writes')
        elif dr == 'in':
            add('Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail')
            for k in spec['examples']:
                add(f'Reads example "{k}" (MSG1 `Expects`)')
            add('Refuses a newer major version: the example message with v: 2; a refusal with Q5')

n_ex = sum(len(s['examples']) for _, s in NAME.values())
n_err = sum(len(s['errors']) for s in requests.values())
n_gen = sum(v for k, v in count.items() if k != 'always on')
fixtures = sorted({m for m in re.findall(r'"fixture":\s*"([^"]+)"', json.dumps(J))})

md = ['# 6.3 Contracts between elements', '',
      'Generated by `contracts63.py` from `contracts/contracts.cue` (through `cue export` into `contracts/contracts.json`), '
      '`ports.yaml` and `wiring.yaml`. A value has one writer and any number of readers; a request has any number of '
      'callers and one responder. Every message crosses the hub; no element names another. Each contract test runs in '
      'the element\'s own suite with the kit of MSG1, against the CUE contract of its name. No test needs judgement: '
      'each line below comes from a fixed rule per port direction (contract-language-research.md section 5).', '',
      f'Check: {len(err)} errors, {len(warn)} warnings. {len(values)} values, {len(requests)} requests, '
      f'{len(types)} types, {len(ports)} instances, {len(outside)} outside things. Changed contract: {changed}.', '',
      f'Counts: {n_ex} examples, {n_err} error cases, {n_gen} generated tests ({count["answer"]} responder, '
      f'{count["call"]} caller, {count["out"]} writer, {count["in"]} reader), and {count["always on"]} checks that '
      'are always on.', '']
if err or warn:
    md += ['## Check', ''] + [f'- error: {e}' for e in err] + [f'- warning: {w}' for w in warn] + ['']
md += ['## The rules', '',
       '- Responder, per request: one test per example; one per error case; one F64 test per example whose ask '
       'meets `act`; one for a newer major version.',
       '- Caller, per caller instance: one test per example and one per error case; one proof test for a reserved '
       'act when the caller is not the agent. The check of every ask against `assume` is always on.',
       '- Writer, per value: one test per example and one for the default. The check of every message against the '
       'invariant is always on.',
       '- Reader, per reader instance: one test for the default, one per example, one for a newer major version.',
       '- The fake hub answers each call from the example\'s `calls` and fails the test on any other call. The one '
       'exception is `log/append`: the fake hub answers it for every caller, and a listed `log/append` call must '
       'happen.',
       '- Where a scripted reply or a fake answer has a field that is only a constraint, the kit puts in a sample '
       'that meets it.',
       '- An error case tests something no example tests: its ask breaks `assume`, or its inputs (given, outside, '
       'steps, calls, ask) differ from those of every example.',
       '- Left out for now: the `rapid` test "answers any ask within assume" (open point 5 of the research).', '']
md += ['## Choices', '', 'Choices between code that the contracts make (DEC-U34). No person reviews them.', '']
md += [f'- {c}' for c in J.get('choices', [])] + ['']
if J.get('open'):
    md += ['## Open', ''] + [f'- {o}' for o in J['open']] + ['']
md += ['## Names', '', '| Name | Kind | Type | Writer or responder | Readers or callers | Examples | Error cases |',
       '|---|---|---|---|---|---|---|']
for n in sorted(NAME):
    kind, spec = NAME[n]
    b = bound.get(n, [])
    lead = ', '.join(x[0] for x in b if x[2] in ('out', 'answer'))
    rest = ', '.join(sorted({x[0] for x in b if x[2] in ('in', 'call')}))
    ty = spec['type'] if kind == 'value' else f"{spec['asks']} → {spec['answers']}"
    md.append(f"| `{n}` | {kind}{' (act)' if spec.get('reserved') else ''} | {ty} | {lead} | {rest} | "
              f"{len(spec['examples'])} | {len(spec.get('errors', {}))} |")
md += ['', '## Contract tests per instance', '']
for inst in wiring['instances']:
    k = sum(1 for n in tests[inst] for d, _ in tests[inst][n] if d != 'always on')
    md += [f"### {inst} ({inst_elem[inst]}): {k} tests", '']
    for n in sorted(tests[inst]):
        md.append(f'- `{n}`')
        md += [f'  - {t}' for _, t in tests[inst][n]]
    md.append('')
md += ['## Fixtures', '', f'The examples name {len(fixtures)} fixture files (MSG1 D4). They are written with the kit.', '']
md += [f'- `{f}`' for f in fixtures] + ['']
md += ['## Element pairs against 5.5', '',
       'A row: a message goes from the first element to the second, as in 5.5. A request goes both ways: the call to the responder, its answer back (marked). 5.5 gave an upper bound.', '',
       '| From | To | Names |', '|---|---|---|']
for (a, z), ns in sorted(pairs.items()):
    md.append(f"| {a} | {z} | {', '.join(sorted(ns))} |")
new = sorted(set(pairs) - oldn)
gone = sorted(oldn - set(pairs))
md += ['', f'New against 5.5 ({len(new)}): ' + '; '.join(f'{a} to {z}' for a, z in new) + '.', '',
       f'Dropped against 5.5 ({len(gone)}): ' + '; '.join(f'{a} to {z}' for a, z in gone) + '.', '']
open(os.path.join(H, 'contracts.md'), 'w').write('\n'.join(md))
for e in err: print('error:', e)
for w in warn: print('warning:', w)
print(f'{len(err)} errors, {len(warn)} warnings; {len(NAME)} names, {n_ex} examples, {n_err} error cases; '
      f'{n_gen} generated tests (responder {count["answer"]}, caller {count["call"]}, writer {count["out"]}, '
      f'reader {count["in"]}; always on {count["always on"]}); {len(pairs)} element pairs ({len(new)} new, '
      f'{len(gone)} dropped against 5.5); changed contract: {changed}')
sys.exit(1 if err else 0)
