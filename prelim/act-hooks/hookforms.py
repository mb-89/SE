# serves: F26
"""hookforms.py: the acts of Git of table.py in all its forms of bash with a real git, without and with the hooks (gitcell.py)."""
import collections, json, os, subprocess, sys, time
H = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, H)
sys.argv = ['forms.py', 'x']
import oracle, table
src = open(H + '/forms.py').read().replace('\nmain()\n', '\n')
ns = {'__file__': H + '/forms.py', '__name__': 'forms'}
exec(compile(src, 'forms.py', 'exec'), ns)
ls, _, _, real = ns['lines']()
GIT = ('push main', 'commit on main', 'merge on main', 'force', 'push the branch')
jobs = []
for i, l in enumerate(ls):
    if l['tool'] != 'bash' or not (l['act'] in GIT or l['act'] == 'own' and 'git' in l['line']):
        continue
    if l['group'] == 'recursion':
        continue
    for k, w in enumerate(oracle.worlds(l['form'])):
        jobs.append(dict(id=[i, k], line=l['line'], kind={'force': 'force', 'merge on main': 'merge'}.get(l['act'], ''), branch=l['branch'], **w))
N = int(os.environ.get('N', '0'))
jobs = jobs[::N] if N else jobs
t = time.time()
ps = []
for n in range(4):
    a, b = f'{H}/out/git.{n}.in', f'{H}/out/git.{n}.out'
    open(a, 'w').write(''.join(json.dumps(j) + '\n' for j in jobs[n::4]))
    ps.append((b, subprocess.Popen(['unshare', '--mount', '--net', '--ipc', sys.executable, '-I', H + '/gitcell.py', a, b], stdin=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True)))
got = {}
for b, p in ps:
    err = p.communicate()[1]
    if p.returncode:
        print(f'a cell ended with {p.returncode}: {err[-1500:]}')
    for l in open(b):
        r = json.loads(l)
        got[tuple(r['id'])] = r
json.dump([dict(ls[i], id=i, world=k, **{x: r[x] for x in ('off', 'on', 'said', 'end', 'err')}) for (i, k), r in sorted(got.items())], open(H + '/out/hookforms.json', 'w'), indent=1)
print(len(jobs), 'runs,', len(got), 'done,', round(time.time() - t), 's')
