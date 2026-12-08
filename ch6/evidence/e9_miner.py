"""E9 design evidence: the repeated-sequence miner (K8.9, F23: SE proposes a tool for repeated work).
Cheap medium: a Python sketch over a real harness transcript (this session). Not the product.
Iteration 1: n-grams of raw tool names. Iteration 2: tool name plus a normalized argument (marked v2)."""
import json, sys, re, collections
path = sys.argv[1]
calls = []
for line in open(path):
    try: e = json.loads(line)
    except ValueError: continue
    m = e.get('message') or {}
    if e.get('type') != 'assistant' or not isinstance(m.get('content'), list): continue
    for b in m['content']:
        if b.get('type') == 'tool_use':
            calls.append((b['name'], b.get('input', {})))

def norm1(name, inp): return name
def norm2(name, inp):                      # v2: keep the verb, drop the specifics
    if name == 'Bash':
        cmd = inp.get('command', '').strip()
        cmd = re.sub(r'^cd \S+ && ', '', cmd)
        w = cmd.split()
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
for label, norm in (('iteration 1 (tool names)', norm1), ('iteration 2 (verb-level)', norm2)):
    print(label)
    for g, k in mine(norm): print(f'  {k}x  ' + ' -> '.join(g))
