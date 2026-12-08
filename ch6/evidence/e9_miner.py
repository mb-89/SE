"""E9 design evidence: the repeated-sequence miner (K8.9, F23: SE proposes a tool for repeated work).
Cheap medium: a Python sketch over a real harness transcript (this session). Not the product.
Iteration 1: n-grams of raw tool names. Iteration 2: tool name plus a normalized argument (marked v2).
Iteration 3 (Gate 6 review, finding 7; marked v3): the input is kept, and shell variable assignments are dropped
before the verb, as the design says.
Usage: e9_miner.py TRANSCRIPT.jsonl -> writes e9_calls.json (tool name and the first words of each shell command,
       paths masked; no other content), then mines it.   e9_miner.py e9_calls.json -> mines the kept input."""
import json, sys, re, os, collections
path = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(__file__), 'e9_calls.json')
MASK = lambda x: re.sub(r'(?<![\w])[~./][^\s;&|]*|https?://\S+', '<path>', x)
if path.endswith('.jsonl'):                                    # v3: keep the input, without the content
    calls = []
    for line in open(path):
        try: e = json.loads(line)
        except ValueError: continue
        m = e.get('message') or {}
        if e.get('type') != 'assistant' or not isinstance(m.get('content'), list): continue
        for b in m['content']:
            if b.get('type') == 'tool_use':
                cmd = (b.get('input') or {}).get('command', '') if b['name'] == 'Bash' else ''
                calls.append([b['name'], MASK(' '.join(cmd.split()[:6]))])
    json.dump(calls, open(os.path.join(os.path.dirname(__file__), 'e9_calls.json'), 'w'))
calls = [(n, {'command': c}) for n, c in json.load(open(os.path.join(os.path.dirname(__file__), 'e9_calls.json')))]

def norm1(name, inp): return name
def norm2(name, inp):                      # v2: keep the verb, drop the specifics
    if name == 'Bash':
        cmd = inp.get('command', '').strip()
        cmd = re.sub(r'^cd \S+ && ', '', cmd)
        w = cmd.split()
        while w and re.fullmatch(r'[A-Za-z_]\w*=\S*', w[0]): w = w[1:]   # v3: drop shell variable assignments
        head = ' '.join(w[:2]) if w and w[0] in ('python3', 'git', 'cat', 'sed') else (w[0] if w else '')
        return 'Bash:' + re.sub(r'/\S+', '<path>', head)
    if name.startswith('mcp__'): return name.split('__')[-1]
    return name

def mine(norm, n_min=3, n_max=5, min_count=3):
    seq = [norm(*c) for c in calls]
    found = {}
    for n in range(n_max, n_min - 1, -1):
        grams = collections.Counter(tuple(seq[i:i + n]) for i in range(len(seq) - n + 1))
        for g, k in grams.items():
            if k >= min_count and len(set(g)) > 1 and not any(set(g) <= set(f) and k <= found[f] for f in found):
                found[g] = k
    return sorted(found.items(), key=lambda x: (-x[1] * len(x[0]), x[0]))[:6]

print(f'{len(calls)} tool calls')
for label, norm in (('iteration 1 (tool names)', norm1), ('iteration 3 (verb-level, assignments dropped)', norm2)):
    print(label)
    for g, k in mine(norm): print(f'  {k}x  ' + ' -> '.join(g))
