from w import *
import mut,random
s=int(sys.argv[1]); v='x'; d=f'{S}/h-{v}{s}/proj'
shutil.rmtree(f'{S}/h-{v}{s}',ignore_errors=True); shutil.copytree(S+'/base',d)
E={'GIT_AUTHOR_DATE':'2026-01-01T00:00:00Z','GIT_COMMITTER_DATE':'2026-01-01T00:00:00Z'}
sh(v,'git init -q --bare ../far.git; git init -q -b main .; git add -A; git commit -qm one; git remote add origin ../far.git; git push -q -u origin main; git remote set-head origin main; git checkout -qb work',d,**E)
L=S+'/mod.log'
print(se(v,'check --all',d)[0][:70])
for r in range(10):
    log=[]; mut.mutate(d,random.Random(s*1000+r),6,log)
    if r%4==1: sh(v,'git add -A; git commit -qm x --no-verify',d,**E)
    n=os.path.getsize(L); t=time.time()
    o=se(v,'check --all',d)[0]; print(r,round(time.time()-t,1),o[:80].replace('\n','/'),flush=True)
    if os.path.getsize(L)>n: print('  LOG',open(L).read()[n:][:3000],log,flush=True)
