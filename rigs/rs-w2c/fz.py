from w import *
import re,mut,random,difflib
c,seed0,rounds,n=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]),int(sys.argv[4])
cmds=sys.argv[5:] or ['check --all']
bad=0
def cmp(tag,a,b,log):
    global bad
    nz=lambda t: (re.sub(r'checked \d+ files' if 'fresh' in tag else 'zzzz','checked',re.sub(r'f-([onf])\d+/','f/',t[0])),t[1])
    a,b=nz(a),nz(b)
    if a==b: return
    bad+=1; print('DIFF',tag,a[1],b[1]); A,B=a[0].split('\n'),b[0].split('\n')
    if sorted(A[1:])==sorted(B[1:]) and A[0]==B[0]: print('  order only')
    for l in list(difflib.unified_diff(A,B,lineterm='',n=0))[2:12]: print('   ',l[:330])
    print('   muts',log[-n:][:12])
D={v:f'{S}/f-{v}{seed0}/proj' for v in 'on'}
for v in 'on': clone(D[v],c); se(v,'check --all',D[v])
log=[]
for r in range(rounds):
    sd=seed0*1000+r
    for v in 'on': log1=[]; mut.mutate(D[v],random.Random(sd),n,log1)
    log+=log1
    if r%3==2:
        for v in 'on': sh(v,'git add -A; git commit -qm x --no-verify',D[v],GIT_AUTHOR_DATE='2026-01-01T00:00:00Z',GIT_COMMITTER_DATE='2026-01-01T00:00:00Z')
    for q in cmds:
        a=se('o',q,D['o']); b=se('n',q,D['n']); cmp(f'{sd} old/new {q}',a,b,log)
    F=f'{S}/f-f{seed0}'; shutil.rmtree(F,ignore_errors=True); os.makedirs(F)
    subprocess.run(['cp','-a',D['n'],F+'/proj']); shutil.rmtree(F+'/proj/.se',ignore_errors=True)
    f=se('n','check --all',F+'/proj'); i=se('n','check --all',D['n']); cmp(f'{sd} fresh/incr',f,i,log)
    if r%5==0: print(sd,b[0].split('\n')[0][:80],i[0].split('\n')[0][:80],flush=True)
print('done bad',bad)
for x in [*D.values(),F+'/proj']: shutil.rmtree(os.path.dirname(x),ignore_errors=True)
