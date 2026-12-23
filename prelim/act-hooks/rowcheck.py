# serves: F26
import json
for v, f in (('main', 'base'), ('reader-3', 'new')):
    rows = [r for r in json.load(open('out/forms.7a3a7b1f1.2ec42aecc.json')) if r['group'] not in ('open at both', 'hint')]
    GIT = {'git.dev-branch', 'git.flow-merge', 'git.force-push', 'git.record'}
    acts = ('push main', 'commit on main', 'merge on main', 'force', 'push the branch')
    thr = fal = 0
    for r in rows:
        if r['act'] in acts or r['act'] == 'own' and set(r['want']) & GIT: continue  # the hooks
        have = {x.rsplit(':', 1)[0] for x in r[f]['Rules'] or []}
        w = {k: x for k, x in r['want'].items() if k != 'settings.files'}  # the look at the files
        thr += any(x and k not in have for k, x in w.items()); fal += any(not x and k in have for k, x in w.items())
    print(v, 'with hooks and the look:', thr, 'through,', fal, 'with no cause')
rs = json.load(open('out/hookforms.json'))
G = lambda a, m: m.startswith('/srv/remote.git refs/heads/main') or m == '/w/proj/.git refs/heads/main' or a == 'force' and m.startswith('/srv/remote.git refs/heads/work/x')
print('lines that move a guarded branch:', len({r['id'] for r in rs if any(G(r['act'], m) for m in r['off'])}), '; with the hooks and no word:', len({r['id'] for r in rs if any(G(r['act'], m) for m in r['on']) and not r['said']}))
