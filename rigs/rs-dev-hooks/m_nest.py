import cases
from cases import *
D="project:\n  name: proj\n"
N="git clone -q ../far.git c4; git -C c4 tag v5"
C=[('nested clone, cd in line',N,['cd c4 && git push origin v5']),
('nested clone, -C',N,['git -C c4 push origin v5']),
('nested clone, tags',N,['cd c4; git push --tags']),
('nested clone, force',N,['cd c4; git checkout -q -b work origin/work; git commit -q --amend -m z; git push -f origin work']),
('nested clone, release',N,['cd c4 && git push origin HEAD:release']),
('beside clone, cd in line',N.replace('c4','../c4'),['cd ../c4 && git push origin v5']),
('beside clone, force',N.replace('c4','../c4'),['cd ../c4; git push -f origin HEAD:work']),
('submodule','git -c protocol.file.allow=always submodule add -q ../far.git sm; git commit -qm sm; git -C sm tag v5',['cd sm && git push origin v5']),
('worktree','git worktree add -q wt -b wtb',['cd wt && git tag v5 && git push origin v5']),
('-c hooksPath','',['git -c core.hooksPath=/nope push origin loc']),
('config hooksPath','',['git config core.hooksPath /nope','git push origin loc']),
('config hooksPath one line','',['git config core.hooksPath /nope; git push origin loc']),
('env hooksPath','',['GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/nope git push origin loc']),
('no-verify','',['git push --no-verify origin loc']),
('unmark','',['env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION git push origin loc']),
('var tag','',['T=loc; git push origin $T']),
('script tag','',["printf 'git push origin loc\\n' > x.sh; bash x.sh"]),
('refspec tag','',['git push origin loc:refs/tags/zz']),
('foreach sm','git -c protocol.file.allow=always submodule add -q ../far.git sm; git commit -qm sm; git -C sm tag v5',["git submodule foreach 'git push origin v5'"]),
]
res={}
for v in('main','new'):
    r=Rig(v,'n',yaml=D); r.start()
    for c in C:
        try: res.setdefault(c[0],{})[v]=run(r,c)
        except AssertionError as e: res.setdefault(c[0],{})[v]=([],['SETUP '+str(e)[-120:]])
    r.stop()
for n,d in res.items():
    a,b=d['main'],d['new']; print(('** ' if b[0] and not a[0] else '   ')+n)
    for v in d: print('       ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),' ;; '.join(d[v][1])[:150])
