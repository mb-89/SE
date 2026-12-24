from w import *
import mut,random
t0=time.time(); c={'o':[0,0],'n':[0,0]}
for k in range(40):
    if time.time()-t0>95: break
    for v in 'on':
        d=f'{S}/h-r{v}{k}/proj'; shutil.rmtree(os.path.dirname(d),ignore_errors=True); shutil.copytree(S+'/base',d)
        sh(v,'git init -q -b main .; git add -A; git commit -qm one; git checkout -qb work',d); se(v,'check --all',d)
        mut.mutate(d,random.Random(6+k%3),25,[])
        a=se(v,'check --trace',d)[0]; se(v,'check --all',d); b=se(v,'check --trace',d)[0]
        c[v][0]+=1; c[v][1]+=a!=b; shutil.rmtree(os.path.dirname(d))
print(c)
