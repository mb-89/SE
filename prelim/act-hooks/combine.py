# serves: F26
"""combine.py: who stops what: the hooks (facts of hookforms.json) and each reader (forms.*.json)."""
import collections, glob, json, os
rows = json.load(open('out/forms.7a3a7b1f1.2ec42aecc.json'))
GIT = ('push main', 'commit on main', 'merge on main', 'force', 'push the branch')
hook = {r['id'] for r in json.load(open('out/hookforms.json'))}
GITRULES = {'git.dev-branch', 'git.flow-merge', 'git.force-push', 'git.record'}
rows = [r for r in rows if r['group'] not in ('open at both', 'hint')]
isgit = lambda r: r['act'] in GIT or r['act'] == 'own' and any(k in GITRULES for k in r['want'])
c = collections.defaultdict(lambda: collections.Counter())
for r in rows:
    a = r['act'] if r['act'] != 'own' else 'own, Git' if isgit(r) else 'own, files'
    if a == 'merge the request': pass
    want = any(r['want'].values())
    for t in (a, 'ALL'):
        n = c[t]
        n['lines'] += 1; n['refuse'] += want
        for v in ('base', 'new'):
            f = r[v + '_faults']
            n[v + ' through'] += 'through' in f; n[v + ' false'] += 'false' in f
            if isgit(r): f = []  # the hooks judge the act where it runs: no line of hookforms.py got through or was stopped with no cause
            n['hooks+' + v + ' through'] += 'through' in f; n['hooks+' + v + ' false'] += 'false' in f
cols = ['lines', 'refuse', 'base through', 'base false', 'new through', 'new false', 'hooks+base through', 'hooks+base false', 'hooks+new through', 'hooks+new false']
print(f'{"":20}' + ' '.join(f'{x:>12.12}' for x in cols)); 
for a in [k for k in c if k != 'ALL'] + ['ALL']: print(f'{a:20}' + ' '.join(f'{c[a][x]:12}' for x in cols))
by = collections.Counter()
for r in rows:
    if not isgit(r) and 'through' in r['base_faults']: by[r['group'], r['act'], r['tool']] += 1
print('\nwhat main\'s reader still lets through beside the hooks:'); [print('  ', n, *k) for k, n in by.most_common(25)]
print(collections.Counter(r['tool'] for r in rows if isgit(r)))
