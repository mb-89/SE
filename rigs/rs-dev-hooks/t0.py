from rig import *
for v in('base','new'):
    r=Rig(v); p=r.start(); print(v,r.refs(p)); print(os.listdir(p+'/.git/hooks')[-3:])
    for l in ['git status','git push origin main','git commit -m x','git push origin work']: print(l,r.pre(p,l))
    r.stop()
