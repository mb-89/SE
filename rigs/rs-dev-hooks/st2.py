import cases
from cases import *
import re
SE='"$HOME/.se/bin/se" '
r=Rig('new','s2'); r.start()
x=run(r,('strict','',['git checkout -q main; git commit --allow-empty -m x'])); print('strict old key, commit on main:',x[0],x[1][0][:260])
p=r.project(); r.pre(p,'git status'); time.sleep(1); print(open(p+'/se.yaml').read())
for c in ('status','status errors','findings --open','push','check --all'): print('---',c); print(r.sh(SE+c,p,agent=False)[0][:900])
o=r.sh(SE+'status errors; '+SE+'findings --open; '+SE+'check --all',p,agent=False)[0]
L=sorted(set(re.findall(r'/?se:?\s?cfg set \S+ \S+ --project --why "[^"]*"',o))); print('LINES',L)
try:
    from lev import typed
except Exception as e: typed=None; print('no typed',e)
for l in L:
    if '<why>' in l: l=l.replace('<why>','stricter')
    k=l.split('cfg set ')[1]; print('CLI:',r.sh(SE+'cfg set '+k,p,agent=False)[0][:300])
print(open(p+'/se.yaml').read()); time.sleep(1)
print('after repair, commit on main as agent:',r.pre(p,'git checkout -q main; git commit --allow-empty -m x'))
print(r.sh(SE+'status errors',p,agent=False)[0][:400])
r.stop()
