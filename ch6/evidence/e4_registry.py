"""E4 design evidence: one component registry generates the CLI, the task targets, the skill index and the MCP tool list
(K4.12, K4.11, F33, F34, Q17), and a step target reruns only when its inputs change.
Cheap medium: a Python sketch. Not the product. Iteration 2 changes are marked v2."""
import hashlib, json, os, tempfile
REGISTRY = [  # what a component declares; nothing else is written by hand
    {'name': 'iface-list', 'kind': 'tool', 'group': 'design', 'help': 'list crossing flows and stores', 'inputs': ['ch4/functions.json', 'ch5/measure.json'], 'outputs': ['ch6/iface-list.json']},
    {'name': 'iface-check', 'kind': 'tool', 'group': 'design', 'help': 'check contracts against flows', 'inputs': ['ch6/contracts.json'], 'outputs': []},
    {'name': '6.1', 'kind': 'step', 'group': 'design', 'help': 'interfaces', 'needs': ['iface-list'], 'inputs': ['ch6/iface-list.json'], 'outputs': ['ch6/contracts.json']},
]
def gen(reg):
    cli = '\n'.join(f"se {c['name']:12} {c['help']}" for c in reg)
    just = '\n'.join(f"{c['name']}: {' '.join(c.get('needs', []))}\n    se run {c['name']}" for c in reg)
    skills = {}
    for c in reg: skills.setdefault(c['group'], []).append(c['name'])            # one skill per tool group
    mcp = [{'name': c['name'], 'description': c['help']} for c in reg if c['kind'] == 'tool']
    return cli, just, skills, mcp
cli, just, skills, mcp = gen(REGISTRY)
print('CLI\n' + cli); print('task targets\n' + just); print('skills', skills); print('mcp', [m['name'] for m in mcp])

# up-to-date check by input hash (build target semantics, K4.11)
root = tempfile.mkdtemp(); stamp = {}
def h(paths): return hashlib.sha256(b''.join(open(os.path.join(root, p), 'rb').read() for p in paths if os.path.exists(os.path.join(root, p)))).hexdigest()
def run(c):
    k = h(c['inputs'])
    if stamp.get(c['name']) == k: return 'up to date'
    stamp[c['name']] = k; return 'ran'
os.makedirs(os.path.join(root, 'ch6')); open(os.path.join(root, 'ch6/iface-list.json'), 'w').write('{}')
step = REGISTRY[2]
print('6.1 first:', run(step), '| again:', run(step))
open(os.path.join(root, 'ch6/iface-list.json'), 'w').write('{"x":1}')
print('6.1 after input change:', run(step))
# v2: iteration 1 hashed only file contents, so a renamed input did not rerun; hash the names too
def h(paths): return hashlib.sha256(json.dumps(sorted(paths)).encode() + b''.join(open(os.path.join(root, p), 'rb').read() for p in paths if os.path.exists(os.path.join(root, p)))).hexdigest()
step2 = dict(step, inputs=['ch6/iface-list.json', 'ch6/extra.json'])
print('6.1 with a new input name (v2):', run(step2))
# removal: drop a component, regenerate; the others are unchanged (Q17)
cli2, *_ = gen([c for c in REGISTRY if c['name'] != 'iface-check'])
print('remove iface-check -> other CLI lines unchanged:', all(l in cli.splitlines() for l in cli2.splitlines()))
