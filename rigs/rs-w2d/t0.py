from lib import *
for v in ('old','new'):
    r=Rig(v,'t0')
    p=r.project()
    t=time.time(); print(v,*r.sh(SE+'push',p),time.time()-t); print(r.snap(p))
    lg=p+'/../g.log'
    put(p,{'c.txt':'c\n'}); r.sh('git add -A; git commit -qm "feat: c"',p)
    t=time.time(); print(v,*r.sh(SE+'push',p,env={'GF_LOG':lg}),time.time()-t); print(r.sh('cat '+lg,p)[0])
    t=time.time(); print(v,*r.pt(SE+'release',p),time.time()-t); print(r.snap(p))
    r.stop()
