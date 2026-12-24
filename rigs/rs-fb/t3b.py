from lib import *
import sys
r=Rig('new','t3b',yaml=D); r.start(); p=r.project(yaml=D)
def me(a,cwd=p,**k):
    q=subprocess.run([r.se]+a,cwd=cwd,env=dict(r.env,**k),stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); return q.returncode,q.stdout.decode(errors='replace').strip()
print(r.sh('git worktree add -q -b other ../other main; ls ..',p)[0]); q=os.path.dirname(p)+'/other'
for d in(p,q): 
    for a in (['raid','add','issue','from '+os.path.basename(d)],['change','add','from '+os.path.basename(d),'--enters','need'],['id','help'],['id']): print(os.path.basename(d),me(a,d))
for d in(p,q): print(r.sh('git add -A; git commit -qm x; git status --short',d)[0])
print(r.sh('git merge other; git status --short',p)[0])
print(r.sh('git merge --abort; git checkout -q -b w5 main',p)[0])
os.makedirs(p+'/raid',exist_ok=True)
print(me(['raid','add','issue','one'])); print(me(['change','add','an idea','--enters','need'])); print(me(['help','need'])[1][:600])
os.makedirs(p+'/docs',exist_ok=True)
print(me(['next'])); print(me(['need'])); print(r.sh('git status --short; git log --stat -2 | cat',p)[0])
for a in (['raid'],['change'],['raid','-h'],['change','-h'],['help','raid'],['help','change'],['help','risk'],['help','named values'],['help','values'],['benchmark'],['help','benchmark'],['cfg','-h'],['new','-h'],['help','renew'],['help'],['cfg','get','tst-002'],['config']): print(a,me(a)[1][:1500]); print()
r.stop()
