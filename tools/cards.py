import yaml, subprocess, json, re, sys, time, os
DRY = '--go' not in sys.argv
SE = 'mb-89/SE'; SB = 'mb-89/se-sandbox'
LOG = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'made.json')
def git(p): return subprocess.run(['git','-C','/home/user/SE','show','origin/claude/happy-tesla-va0d5i-night:'+p],capture_output=True,text=True,check=True).stdout
def gh(args, data=None):
    r = subprocess.run(['gh','api']+args+(['--input','-'] if data is not None else []), input=json.dumps(data) if data is not None else None, capture_output=True, text=True)
    if r.returncode: raise RuntimeError(r.stderr.strip()[:300])
    return json.loads(r.stdout) if r.stdout.strip() else None
y = yaml.safe_load(git('ch6/i2/packages.yaml'))
pk = {}; order = []; groups = {}
for gid, g in y['groups'].items():
    groups[gid] = list(g['packages'])
    for pid, p in g['packages'].items():
        pk[pid] = dict(p, group=gid, gtitle=g.get('title')); order.append(pid)
done = {f.split('/')[-1][:-3] for f in subprocess.run(['git','-C','/home/user/SE','ls-tree','--name-only','origin/claude/happy-tesla-va0d5i-night','ch7/i2/packages/'],capture_output=True,text=True).stdout.split() if f.endswith('.md')}
done &= set(pk)
# existing issues in both repos (by id = first word of title)
existing = {}
for repo in (SB, SE):
    page = 1
    while True:
        items = gh([f'repos/{repo}/issues?labels=se:package&state=all&per_page=100&page={page}'])
        for i in items: existing[i['title'].split()[0]] = (repo, i['number'], i['id'], i['state'])
        if len(items) < 100: break
        page += 1
made = json.load(open(LOG)) if os.path.exists(LOG) else {}
for k, v in made.items(): existing.setdefault(k, tuple(v))
def deps(pid):
    out = []
    for d in pk[pid].get('in') or []:
        if d in pk: out.append(d)
        elif d in groups: out += groups[d]
    return [d for d in dict.fromkeys(out) if d != pid]
todo = [p for p in order if p not in existing]
print('packages', len(pk), 'done', len(done), 'existing issues', len(existing), 'to create', len(todo))
print('to create, done:', sum(p in done for p in todo), ' ready (all in done):', sum(p not in done and all(d in done for d in deps(p)) for p in todo))
if DRY: sys.exit()
def body(pid):
    p = pk[pid]
    if p.get('estimate_min') is None: sys.exit(f'{pid}: no estimate_min in packages.yaml (DEC-U68)')
    fm = {'id': pid, 'title': p['title'], 'group': p['group'], 'kind': p.get('kind'), 'serves': p.get('serves'), 'in': p.get('in') or [], 'where': p.get('where'), 'estimate_min': p['estimate_min']}
    st = 'Done: built and merged in the night branch.' if pid in done else 'Not designed yet. This is the plan card; a worker writes the design input when the package is ready to design.'
    lines = ['---'] + [f'{k}: {json.dumps(v) if isinstance(v,(list,dict)) else v}' for k,v in fm.items() if v is not None] + ['---', f'# {pid} {p["title"]}', '', f'**Outcome:** {p.get("out","").capitalize()}: {p.get("do","")}', '', '## For the person', '', f'- {st}', f'- Does: {p.get("do","")}', f'- Delivers: {p.get("out","")}', '', '## Plan card', '']
    for k in ('test','names','refs','open','trivial'):
        if p.get(k) is not None: lines.append(f'- **{k}:** {json.dumps(p[k]) if isinstance(p[k],(list,dict)) else p[k]}')
    lines += ['', 'Source: `ch6/i2/packages.yaml` on `claude/happy-tesla-va0d5i-night`.']
    return '\n'.join(lines)
for pid in todo:
    labels = ['se:package','se:iter-2'] + (['se:accepted'] if pid in done else [])
    i = gh([f'repos/{SE}/issues'], {'title': f'{pid} {pk[pid]["title"]}', 'body': body(pid), 'labels': labels})
    existing[pid] = (SE, i['number'], i['id'], 'open'); made[pid] = list(existing[pid])
    json.dump(made, open(LOG,'w'))
    if pid in done:
        gh(['-X','PATCH',f'repos/{SE}/issues/{i["number"]}'], {'state':'closed','state_reason':'completed'})
    print('made', pid, i['number'], flush=True); time.sleep(1.5)
# blocked_by for every open package (new or existing) on its not-done deps
links = 0
for pid in order:
    if pid not in existing or pid in done: continue
    repo, num, _, st = existing[pid]
    if st == 'closed': continue
    have = {b['id'] for b in (gh([f'repos/{repo}/issues/{num}/dependencies/blocked_by']) or [])}
    for d in deps(pid):
        if d in done or d not in existing: continue
        did = existing[d][2]
        if did in have: continue
        try:
            gh(['-X','POST',f'repos/{repo}/issues/{num}/dependencies/blocked_by'], {'issue_id': did}); links += 1
        except RuntimeError as e: print('link fail', pid, '<-', d, e, flush=True)
        time.sleep(1.2)
print('links made', links)
