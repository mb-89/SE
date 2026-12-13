#!/usr/bin/env python3
"""6.3 Contracts between elements: check the wiring and derive each instance's contract tests.

Reads ch6/i2/contracts/{names,types,ports,wiring}.yaml, the stories' usage (stories/) and the 5.5 interfaces
(ch5/i2/elements/interfaces.md). Writes ch6/i2/contracts.md. Exit 1 on any error.

Checks: every port bound and every wire on a declared port; directions, ask types and answer types agree; one
writer per value, one responder per request; every value has its built-in value; every name used; every type
defined and used; each outside thing has one owning I/O module, and only its named readers besides; every command
(fences and prose) and every page action of the stories reaches a name; every reserved act of F64.a is an act."""
import os, re, sys, glob, collections
import yaml

H = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(H))
C = os.path.join(H, 'contracts')
class Strict(yaml.SafeLoader):
    """Refuses a key twice in one mapping: YAML would keep the last one silently (a wire bound twice)."""
def _mapping(loader, node, deep=False):
    keys = [loader.construct_object(k, deep=deep) for k, _ in node.value]
    dup = {k for k in keys if keys.count(k) > 1}
    if dup: raise yaml.constructor.ConstructorError(None, None, f'key twice: {sorted(dup)}', node.start_mark)
    return loader.construct_mapping(node, deep)
Strict.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _mapping)
L = lambda f: yaml.load(open(os.path.join(C, f)), Strict)
names, types, ports, wiring = L('names.yaml'), L('types.yaml'), L('ports.yaml'), L('wiring.yaml')
values, requests = names['values'], names['requests']
NAME = {**{k: ('value', v) for k, v in values.items()}, **{k: ('request', v) for k, v in requests.items()}}
err, warn = [], []

# F64.a reserved acts and their requests
ACTS = {'project setting': 'cfg/set', 'guard override': 'guard/override', 'backlog': 'work/backlog',
        'bless': 'work/bless', 'plan bless': 'plan/bless', 'gate verdict': 'gate/verdict',
        'release confirmation': 'release/confirm'}

# ports
P = {}
outside = ports.pop('outside')
for inst, d in ports.items():
    for port, spec in d['ports'].items():
        s = spec.split()
        if s[0] in ('out', 'in') and len(s) == 2: P[(inst, port)] = (s[0], s[1], None)
        elif s[0] in ('answer', 'call') and len(s) == 3: P[(inst, port)] = tuple(s)
        else: err.append(f'port {inst}.{port}: bad spec {spec!r}')
inst_elem = {i: d['element'] for i, d in ports.items()}
for i in wiring['instances']:
    if i not in ports: err.append(f'instance {i} has no ports')

# wires
bound = collections.defaultdict(list)    # name -> [(inst, port, dir)]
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
for ip in P:
    if ip not in seen: err.append(f'port {ip[0]}.{ip[1]} is not bound')

# one writer, one responder, at least one reader or caller
for n, (kind, spec) in NAME.items():
    b = bound.get(n, [])
    lead = [x for x in b if x[2] in ('out', 'answer')]
    rest = [x for x in b if x[2] in ('in', 'call')]
    if len(lead) != 1: err.append(f'{n}: {len(lead)} {"writers" if kind == "value" else "responders"} {lead}')
    if not rest: warn.append(f'{n}: no {"reader" if kind == "value" else "caller"}')

for n, s in values.items():
    if not s.get('default'): err.append(f'value {n} has no built-in value (default)')

# types
used = {s['type'] for s in values.values()} | {s['asks'] for s in requests.values()} | {s['answers'] for s in requests.values()}
for t in used - set(types): err.append(f'type {t} is not defined')
for t in set(types) - used: err.append(f'type {t} is defined but carried by no name')

# each outside thing has one I/O module
io = collections.defaultdict(list)
for i, d in ports.items():
    for entry in d.get('io', []):
        thing, _, ro = entry.partition(' ')
        if thing not in outside: err.append(f'{i}: unknown outside thing {thing!r}'); continue
        if ro == 'read-only':
            if i not in outside[thing].get('readers', []): err.append(f'{i} reads {thing}, which does not name it as a reader')
        else: io[thing].append(i)
for thing in outside:
    if len(io[thing]) != 1: err.append(f'outside thing {thing!r} has {len(io[thing])} owning I/O modules: {io[thing]}')

# commands and page actions of the stories
CMD = {c: n for n, (k, s) in NAME.items() for c in s.get('commands', [])}
ACT = {a: n for n, (k, s) in NAME.items() for a in s.get('actions', [])}
uses = collections.defaultdict(set)
cmd_re = re.compile(r'(?:(?<![\w/.-])se\s+|/se:)(-h|[a-z][a-z-]*)(?:\s+([a-z][a-z-]*))?')
for f in sorted(glob.glob(os.path.join(R, 'stories', 'story-*.md'))):
    st = os.path.basename(f)
    text = open(f).read()
    lines = []
    for blk in re.findall(r'```(?:shell|session|cloud)\n(.*?)```', text, re.S):
        lines += [l for l in blk.splitlines() if not l.strip().startswith('#')]
    for m in re.finditer(r'`([^`\n]*)`', text):
        if text[max(0, m.start() - 3):m.start()] != 'no ':   # "There is no `se log`" names a command that does not exist
            lines.append(m.group(1))
    for line in lines:
        for m in cmd_re.finditer(line):
            two = f'{m.group(1)} {m.group(2)}' if m.group(2) else None
            c = two if two in CMD else m.group(1)
            if c in CMD: uses[CMD[c]].add(st)
            elif c in names.get('not_commands', {}): pass
            elif any(k.startswith(c + ' ') for k in CMD): pass   # the bare name of a command with subcommands
            else: err.append(f'{st}: command {c!r} reaches no name')
    for blk in re.findall(r'```page\n(.*?)```', text, re.S):
        for line in blk.splitlines():
            if not line.strip() or line.strip().startswith('#'): continue
            action = line.split(': ', 1)[-1]
            hits = [a for a in ACT if a in action]
            if hits: uses[ACT[max(hits, key=len)]].add(st)
            else: err.append(f'{st}: page action {line.strip()!r} reaches no name')
for c, n in CMD.items():
    if not uses.get(n): warn.append(f'command {c!r} ({n}) is in no story')

# reserved acts
for act, n in ACTS.items():
    if not requests.get(n, {}).get('act'): err.append(f'reserved act {act}: {n} is not marked act')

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
old = set()
for line in open(os.path.join(R, 'ch5', 'i2', 'elements', 'interfaces.md')):
    m = re.match(r'\| ([A-Z][a-z ]+) \| ([A-Z][a-z ]+) \| [a-z, ]+ \|$', line.strip())
    if m: old.add((m.group(1), m.group(2).replace('Explain', 'Help')))
oldn = {(a.replace('Explain', 'Help'), z) for a, z in old}

# per-instance tests
TEST = {'out': 'Sends', 'in': 'Expects', 'answer': 'Answers', 'call': 'Calls'}
tests = collections.defaultdict(list)
for n, b in sorted(bound.items()):
    kind, spec = NAME[n]
    for inst, port, dr in b:
        line = f'{TEST[dr]} `{n}` on port `{port}`'
        if dr == 'answer':
            line += f": {spec['responder_does']}"
            for e in spec.get('errors', []): line += f'; error: {e}'
            if spec.get('act') is True: line += '; refuses an agent and tells the person (F64)'
            if spec.get('act') == 'per scope': line += '; refuses an agent for the project scope and tells the person (F64)'
        tests[inst].append(line)

md = ['# 6.3 Contracts between elements', '',
      'Generated by `contracts63.py` from `contracts/names.yaml`, `types.yaml`, `ports.yaml` and `wiring.yaml`. '
      'A value has one writer and any number of readers; a request has any number of callers and one responder. '
      'Every message crosses the hub; no element names another. Each contract test runs in the element\'s own suite '
      'with the kit of MSG1 (`Sends`, `Expects`, and for requests `Answers`, `Calls`), against the CUE schema and the '
      'fixtures of its type.', '',
      f'Check: {len(err)} errors, {len(warn)} warnings. {len(values)} values, {len(requests)} requests, '
      f'{len(types)} types, {len(ports)} instances, {len(outside)} outside things.', '']
if err or warn:
    md += ['## Check', ''] + [f'- error: {e}' for e in err] + [f'- warning: {w}' for w in warn] + ['']
md += ['## Names', '', '| Name | Kind | Type | Writer or responder | Readers or callers |', '|---|---|---|---|---|']
for n in sorted(NAME):
    kind, spec = NAME[n]
    b = bound.get(n, [])
    lead = ', '.join(x[0] for x in b if x[2] in ('out', 'answer'))
    rest = ', '.join(sorted({x[0] for x in b if x[2] in ('in', 'call')}))
    ty = spec['type'] if kind == 'value' else f"{spec['asks']} → {spec['answers']}"
    md.append(f"| `{n}` | {kind}{' (act)' if spec.get('act') is True else ''} | {ty} | {lead} | {rest} |")
md += ['', '## Contract tests per instance', '']
for inst in wiring['instances']:
    md += [f"### {inst} ({inst_elem[inst]})", ''] + [f'- {t}' for t in tests[inst]] + ['']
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
print(f'{len(err)} errors, {len(warn)} warnings; {len(pairs)} element pairs ({len(new)} new, {len(gone)} dropped against 5.5)')
sys.exit(1 if err else 0)
