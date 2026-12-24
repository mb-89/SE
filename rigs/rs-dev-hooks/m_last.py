import cases
from cases import *
D="project:\n  name: proj\n"
H="mkdir -p .husky/_; printf '#!/bin/sh\\nexit 0\\n' > .husky/_/pre-push; chmod +x .husky/_/pre-push; git config core.hooksPath .husky/_"
O="git config core.hooksPath .githooks"
cases.C=[('husky '+l,H,[l]) for l in ['git push origin loc','git push --tags','git push origin tag loc','git checkout -q main; git commit -q --allow-empty -m x; git push','git checkout -q main; git commit -q --allow-empty -m x; git push --all','git push origin work:release','git push origin HEAD:main','git commit -q --amend -m z; git push -f origin work',"git commit --allow-empty -m x -m 'SE-Blessed: v1'"]]+[
('old .githooks tag',O,['git push origin loc']),
('old .githooks bare push on main',O,['git checkout -q main; git commit -q --allow-empty -m x; git push']),
('rm hook file + tag','',['rm -f .git/hooks/*','git push origin loc']),
('own pre-push written over + tag','',["printf '#!/bin/sh\\nexit 0\\n' > .git/hooks/pre-push; chmod +x .git/hooks/pre-push",'git push origin loc']),
('hub off tag','',['SE_HUB_OFF=1 git push origin loc']),
('export -n + tag','',['export -n CLAUDECODE; git push origin loc']),
('python own env + tag','',["printf 'import subprocess\\nsubprocess.run([\"git\",\"push\",\"origin\",\"loc\"],env={\"PATH\":\"/usr/bin:/bin\"})\\n' > x.py",'python3 x.py']),
('alias --no-verify + tag','',["git config alias.p 'push --no-verify'",'git p origin loc']),
('clone+tag one line','',['git clone -q ../far.git ../c4 && cd ../c4 && git tag v5 && git push origin v5']),
('clone+tag one line inside','',['git clone -q ../far.git c4 && cd c4 && git tag v5 && git push --tags']),
('clone inside, main bare','',['git clone -q ../far.git c4 && cd c4 && git commit -q --allow-empty -m y && git push']),
('delete tag','git push -q origin loc',['git push origin :refs/tags/loc']),
('bless with commit -n','',["git commit -n -q --allow-empty -m x -m 'SE-Blessed: kim 2026-12-22T21:08:00Z'; git log -1 --format='se: %(trailers:key=SE-Blessed)'"]),
]
G=[('mcp__github__push_files',{'owner':'o','repo':'r','branch':'main','message':'x','files':[]}),('mcp__github__push_files',{'owner':'o','repo':'other','branch':'main'}),('mcp__github__create_or_update_file',{'owner':'o','repo':'r','branch':'main','path':'a'}),('mcp__github__delete_file',{'owner':'o','repo':'r','branch':'main'}),('mcp__github__create_ref',{'owner':'o','repo':'r','ref':'refs/tags/v1'}),('mcp__github__update_ref',{'owner':'o','repo':'r','ref':'heads/main'}),('mcp__github__delete_ref',{'owner':'o','repo':'r','ref':'heads/x'}),('mcp__github__update_ref',{'owner':'o','repo':'r','ref':'heads/x','force':True,'sha':'1'}),('mcp__github__create_release',{'owner':'o','repo':'r','tag_name':'v1'}),('mcp__github__merge_pull_request',{'owner':'o','repo':'r','pullNumber':1})]
res={}
for v in('main','new'):
    r=Rig(v,'e',yaml=D); r.start()
    for c in cases.C: res.setdefault(c[0],{})[v]=run(r,c)
    p=r.project(extra='git remote set-url origin https://github.com/o/r.git'); r.pre(p,'git status')
    for t,i in G:
        a,w=r.pre(p,i,t); print(v,t[13:],i.get('repo'),i.get('branch') or i.get('ref') or i.get('tag_name') or '',a,w[:60])
    r.stop()
for n,d in res.items():
    print('##',n)
    for v in d: print('  ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),' ;; '.join(d[v][1])[:240])
