# Scans the se runs of stage 2 for SE findings. Usage: python3 sescan.py <folder>
import json, glob, re, os, collections, sys
D = sys.argv[1]
out = collections.defaultdict(list)
kinds = collections.Counter()
for f in sorted(glob.glob(f'{D}/transcripts/*-se-r*.jsonl')):
    n = os.path.basename(f)[:-6]; i = 0
    pend = {}
    for l in open(f):
        i += 1
        try: e = json.loads(l)
        except Exception: continue
        if e.get('type') == 'assistant':
            for c in e['message']['content']:
                if c.get('type') == 'tool_use':
                    pend[c['id']] = (i, json.dumps(c.get('input'))[:300])
        if e.get('type') == 'user' and isinstance(e['message']['content'], list):
            for c in e['message']['content']:
                if c.get('type') != 'tool_result': continue
                s = c['content'] if isinstance(c['content'], str) else json.dumps(c['content'])
                for m in re.finditer(r'(?:^|\n|se: )(refused|critical): ([^\n]{0,160})', s):
                    kinds[re.sub(r'[0-9a-f]{6,}|step \S+', '…', m.group(2))[:110]] += 1
                    out['refusals'].append((n, i, m.group(2)[:160]))
                    if '.gitignore is outside the owned paths' in m.group(2): out['gitignore'].append((n, i))
                cmd = pend.get(c.get('tool_use_id'), (0, ''))[1]
                if re.search(r'git add[^"]*(se\.toml|\.gitignore)', cmd): out['plain_git_se_files'].append((n, pend[c['tool_use_id']][0]))
for k in ('gitignore', 'plain_git_se_files'):
    runs = sorted({x[0] for x in out[k]})
    print(k, len(runs), 'runs:', runs)
print('refusal kinds:'); [print(' ', v, k) for k, v in kinds.most_common(12)]
for f in sorted(glob.glob(f'{D}/logs/*-docker.log')):
    d = [l.strip() for l in open(f) if l.strip().endswith('false')]
    if d: print('docker denied', os.path.basename(f), d[:3])
