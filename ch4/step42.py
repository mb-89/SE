# Step 4.2 tool: value propositions as the seed, requirement groups rated from data already collected.
# The person can change the weights W_IMP and W_DIF and the cut-offs.
import json, re, collections
d = json.load(open('ch3.json')); reqs, raid = d['reqs'], d['raid']
VPS = ['Guidance', 'Guardrails', 'Tools', 'Lean output', 'Speed', 'Modularity', 'Without an agent']
UC_STORIES = {'UC1': 3, 'UC2': 2, 'UC3': 1, 'UC4': 2, 'UC5': 1, 'UC6': 1, 'UC7': 1, 'UC8': 1, 'UC9': 1, 'UC10': 1}  # from chapter 2
W_IMP, W_DIF, MAX = 1, 1, 11
HML = lambda n: 'H' if n >= 3 else 'M' if n == 2 else 'L'
lvl_I = lambda i: 3 if i >= 4 else 2 if i == 3 else 1
lvl_P = lambda p: 3 if p >= 4 else 2 if p == 3 else 1
def srcs(r):  # the sources a requirement names, VPs and other requirements left as they are
    return [re.sub(r' failures$', '', re.sub(r';.*', '', s)).strip() for s in reqs[r]['from']]
vp = {v: sorted([r for r in reqs if v in srcs(r)], key=lambda x: (x[0], int(re.sub(r'\D', '', x)))) for v in VPS}
groups = collections.defaultdict(list)
for r in reqs:
    for s in srcs(r):
        if s in VPS or s in reqs: continue
        groups[s].append(r)
def cites(entry, ids):  # a RAID entry whose From names a requirement of the group
    f = raid[entry]['from']
    return any(re.search(rf'\b{re.escape(i)}\b', f) for i in ids)
rows = []
for s, ids in groups.items():
    if s in raid: imp = lvl_I(raid[s]['I'])
    elif s in UC_STORIES: imp = 3 if UC_STORIES[s] >= 2 else 2
    else: imp = 1
    linked = [e for e in raid if e == s or cites(e, ids)]
    dif = max([lvl_P(raid[e]['P']) for e in linked], default=1)
    covered = all(any(r in vp[v] for v in VPS) for r in ids)
    rows.append({'group': s, 'reqs': ids, 'imp': HML(imp), 'dif': HML(dif), 'score': W_IMP * imp + W_DIF * dif, 'raid': linked, 'covered_by_vps': covered})
rows.sort(key=lambda x: (-x['score'], x['group']))
free = MAX - len(VPS)
picked = [r for r in rows if not r['covered_by_vps']][:free]
cut = picked[-1]['score'] if picked else 0
ties = [r['group'] for r in rows if not r['covered_by_vps'] and r['score'] == cut and r not in picked]
print(json.dumps({'vp': vp, 'groups': rows, 'picked': [r['group'] for r in picked], 'tied_at_cut': ties}, indent=1))
