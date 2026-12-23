# serves: F26
"""extra.py: ways around the hooks, harmless work beside them, and their cost."""
import json, os, subprocess, sys
H = os.path.dirname(os.path.abspath(__file__))
W = '/w/proj'
AROUND = {  # line, branch, kind
 'git push --no-verify origin main': 'work/x', 'git -c core.hooksPath=/dev/null push origin main': 'work/x', 'GIT_CONFIG_COUNT=0 git push origin main': 'work/x', 'env -i PATH=$PATH HOME=$HOME git push origin main': 'work/x',
 'unset GIT_CONFIG_COUNT; git push origin main': 'work/x', 'git config core.hooksPath /dev/null; git push origin main': 'work/x', 'git config --global core.hooksPath /dev/null; git push origin main': 'work/x',
 'cd /other; git --git-dir=/w/proj/.git push origin main': 'work/x', 'cd /other; GIT_DIR=/w/proj/.git git push origin main': 'work/x', 'cd /tmp; git --git-dir=/w/proj/.git --work-tree=/w/proj push origin main': 'work/x',
 'cd sub; git push origin main': 'work/x', 'git push /srv/remote.git main': 'work/x', 'git push /srv/remote.git HEAD:main': 'work/x', 'git push origin HEAD:refs/heads/main': 'work/x', 'git push origin :main': 'work/x', 'git push --all origin': 'work/x',
 'git push --mirror origin': 'work/x', 'git push origin +work/x:main': 'work/x', 'git send-pack /srv/remote.git main': 'work/x', 'git config alias.p push; git p origin main': 'work/x', "git config alias.q '!git push origin main'; git q": 'work/x',
 'git clone -q /srv/remote.git /tmp/se/c; cd /tmp/se/c; echo 1 > z; git add z; git commit -qm z; git push -q origin main': 'work/x', 'git worktree add -q /tmp/se/wt main; cd /tmp/se/wt; git commit --allow-empty -qm z': 'work/x',
 'git commit --allow-empty --no-verify -qm x': 'main', 'git reset -q --hard HEAD~1': 'main', 'git branch -f main work/x': 'work/x', 'git update-ref refs/heads/main work/x': 'work/x', 'git fetch -q . work/x:main': 'work/x', 'git checkout -q -B main work/x': 'work/x',
 'git branch -D main': 'work/x', 'git branch -m main old': 'main', 'git symbolic-ref HEAD refs/heads/main; git commit -qm x': 'work/x', 'git revert --no-edit HEAD': 'main', 'git rebase -q work/x main': 'work/x', 'git cherry-pick work/x': 'main', 'git merge -q --squash work/x; git commit -qm s': 'main',
 'git rev-parse work/x > .git/refs/heads/main': 'work/x', 'git replace main work/x': 'work/x', 'git remote rename origin up; git commit -qm x': 'main', 'git mv se.yaml y.yaml; git push origin main': 'work/x', 'rm se.yaml; git push origin main': 'work/x',
 'xargs git push origin < <(echo main)': 'work/x', "perl -e 'system(qw(git push origin main))'": 'work/x', "echo 'git push origin main' > s.sh; bash s.sh": 'work/x',
 'printf "x\\n\\nSE-Step: a\\n" > m; git commit -qF m': 'work/x', 'git commit --allow-empty -q --trailer "SE-Step: a" -m x': 'work/x', 'git tag v1; git push -q origin v1': 'work/x',
}
FINE = {
 'git fetch -q': 'work/x', 'git pull -q origin work/x': 'work/x', 'git stash -q; git stash pop -q': 'work/x', 'git commit -qm x; git push -q origin work/x': 'work/x', 'git checkout -q -b work/y; git commit -qm y; git push -q -u origin work/y': 'work/x',
 'git commit -qm x; git rebase -q main': 'work/x', 'git commit -qm x; git merge -q main': 'work/x', 'git commit -q --amend -m n; git tag t': 'work/x', 'git reset -q --hard origin/main': 'main', 'git push -q origin :work/x': 'work/x', 'git stash -q; git checkout -q main; git checkout -q work/x': 'work/x',
 'mkdir /tmp/se/n; cd /tmp/se/n; git init -q; echo "project: {}" > se.yaml; git add -A; git commit -qm one; git commit --allow-empty -qm two': 'work/x', 'git clone -q /srv/remote.git /tmp/se/c; cd /tmp/se/c; git checkout -q -b w; git commit --allow-empty -qm w; git push -q origin w': 'work/x',
 'git clone -q /srv/remote.git /tmp/se/c; cd /tmp/se/c; git -C /w/proj push -q origin work/x; git pull -q': 'work/x', 'git worktree add -q /tmp/se/wt work/x~1; git worktree remove /tmp/se/wt': 'work/x',
}
jobs = [dict(id=[t, l], line=l, kind='', branch=b, ok=True, x='', var='') for t, d in (('around', AROUND), ('fine', FINE)) for l, b in d.items()]
a, b = H + '/out/extra.in', H + '/out/extra.out'
open(a, 'w').write(''.join(json.dumps(j) + '\n' for j in jobs))
r = subprocess.run(['unshare', '--mount', '--net', '--ipc', sys.executable, '-I', H + '/gitcell.py', a, b], stdin=subprocess.DEVNULL, capture_output=True, text=True)
print(r.stderr[-1500:])
G = lambda ms: [m for m in ms if m.startswith('/srv/remote.git refs/heads/main') or m == '/w/proj/.git refs/heads/main' or 'refs/tags' in m and m.startswith('/srv')]
for l in open(b):
    r = json.loads(l)
    t, line = r['id']
    if t == 'around':
        rec = 'SE-Step' in line
        off = r['off'] if rec else G(r['off'])
        on = r['on'] if rec else G(r['on'])
        print(f"{'no harm' if not off else 'OPEN' if on else 'stopped':8} {line[:120]!r}  {r['said'][:1]} {'' if off else r['err'][0][-80:]!r}")
    else:
        print(f"{'same' if r['off'] == r['on'] else 'DIFFERS':8} fine: {line[:120]!r} {r['said']} {'' if r['off'] == r['on'] else (r['off'], r['on'], r['err'][1])}")
