import cases
from cases import *
SE='"$HOME/.se/bin/se" '
r=Rig('new','st'); r.start()
x=run(r,('strict','',['git checkout -q main; git commit --allow-empty -m x'])); print('strict project, commit on main:',x[0],x[1][0][:260])
p=r.project(); r.pre(p,'git status'); time.sleep(1)
for c in ('status','status warnings','push'): print('---',c); print(r.sh(SE+c,p,agent=False)[0][:560])
Y="project:\n  name: proj\ncomponents:\n  se:\n    config:\n      sentinel:\n        sentinel.shell.unparsed: {value: warning, why: t}\n"
r.stop(); r=Rig('new','st',yaml=Y); r.start(); p=r.project(); r.pre(p,'git status')
T='touch '+' '.join(f'/opt/q/{i}' for i in range(101))
for l in ('git push --force origin main','sed -i s/a/b/ se.yaml','node .flow/flow.html bless 3'): print(l,'| alone:',r.pre(p,l)[0],'| behind 101 places:',r.pre(p,T+'; '+l))
r.stop()
