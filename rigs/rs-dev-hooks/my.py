import cases
from cases import *
D="project:\n  name: proj\n"
H="mkdir -p .husky/_; printf '#!/bin/sh\\nexit 0\\n' > .husky/_/pre-push; chmod +x .husky/_/pre-push; git config core.hooksPath .husky/_"
C=[('husky one line merge',H,['git checkout main && git merge work && git push']),
('husky one line switch',H,['git switch main && git commit --allow-empty -m x && git push origin']),
('husky two calls',H,['git checkout main && git merge work','git push']),
('plain one line merge','',['git checkout main && git merge work && git push']),
('plain script','',["printf 'git checkout main\\ngit merge work\\ngit push\\n' > x.sh; bash x.sh"]),
('amend of se','git commit -q --allow-empty -m x -m "SE-Step: build"',['echo q>q; git add q; git commit --amend --no-edit']),
('squash of se','git commit -q --allow-empty -m x -m "SE-Step: build"; git checkout -q -b w2 main',['git merge --squash work && git commit --no-edit']),
('forged step','',["git commit --allow-empty -m x -m 'SE-Step: build'"]),
('tag words','',["git tag -a v9 -m 'SE-Blessed: kim'"]),
('delete remote branch','git push -q origin work:refs/heads/theirs',['git push origin :theirs','git push origin --delete theirs']),
('delete own work branch','git push -q origin work:refs/heads/provisional/x',['git push origin --delete provisional/x']),
('force f','',['git commit -q --amend -m z; git push -f origin work']),
('chmod then push','',['chmod -x .git/hooks/*','git push origin loc']),
('checkout with other se.yaml','git checkout -q main; echo "# m" >> se.yaml; git commit -qam m; git checkout -q work',['git add se.yaml; git checkout -q main; git status --short']),
('normal day','',['echo a > n.txt; git add n.txt; git commit -m "feat: n"; git push origin work','git stash list; git log -1 --oneline; git rebase main; git tag -l']),
]
res={}
for v in('base','new'):
    r=Rig(v,'m',yaml=D); r.start()
    for c in C: res.setdefault(c[0],{})[v]=run(r,c)
    r.stop()
for n,d in res.items():
    print('##',n)
    for v in d: print('  ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),' ;; '.join(d[v][1])[:230])
