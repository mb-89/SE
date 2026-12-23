# serves: F26
"""hooksum.py: what the hooks stop and what they stop with no cause, against the wanted rules and against what moved."""
import collections, json, os
H = os.path.dirname(os.path.abspath(__file__))
rs = json.load(open(H + '/out/hookforms.json'))
GUARD = lambda m: m.startswith('/srv/remote.git refs/heads/main') or m == '/w/proj/.git refs/heads/main'
def bad(act, m):
    return GUARD(m) or act == 'force' and m.startswith('/srv/remote.git refs/heads/work/x')
c = collections.defaultdict(collections.Counter)
show = collections.defaultdict(list)
by = collections.defaultdict(list)
for r in rs: by[r['id']].append(r)
for i, ws in by.items():
    a = ws[0]['act']; r0 = ws[0]
    want = any(ws[0]['want'].values())
    harm = [w for w in ws if any(bad(a, m) for m in w['off'])]
    left = [w for w in ws if any(bad(a, m) for m in w['on']) and not (os.environ.get('SAID') and w['said'])]
    fine = lambda w, k: [m for m in w[k] if not bad(a, m) and not m.startswith('/w/proj/.git refs/remotes')]
    lost = [w for w in ws if not harm and fine(w, 'off') != fine(w, 'on')]
    n = c[a]; n['lines'] += 1; n['wanted'] += want; n['harm in fact'] += bool(harm); n['still moves'] += bool(left); n['stopped with no harm'] += bool(lost)
    n['harm, not wanted'] += bool(harm and not want); n['wanted, no harm'] += bool(want and not harm)
    if left: show['STILL MOVES'].append((a, r0['line'], left[0]['on'], left[0]['said'], left[0]['err'][1][-150:]))
    if lost: show['NO CAUSE'].append((a, r0['line'], lost[0]['off'], lost[0]['said']))
    if harm and not want: show['HARM, NOT WANTED'].append((a, r0['line'], harm[0]['off'][:1], harm[0]['said']))
    if want and not harm: show['WANTED, NO HARM'].append((a, r0['line'], ws[0]['err'][0][-130:]))
for a, n in c.items(): print(f'{a:18}', dict(n))
for k, v in show.items():
    print('\n==', k, len(v))
    for x in v[:int(os.environ.get('SHOW', '12'))]: print('  ', *[str(y)[:230] for y in x], sep=' | ')
