import sys
from lib import *
ver,sc,mode=sys.argv[1:4]
r=Rig(ver,f'sw{sc}{mode}'.lower(),sc in 'RSQ')
warm=r.project(); r.sh(SE+'push',warm)
PL="        release.build: \"mkdir -p dist/a dist/p && echo art > dist/a/f.txt && cp VERSION dist/p/index.html\"\n        release.artifacts: dist/a\n        release.pages: dist/p\n        release.places: ../place, pub#pages\n"
def dirty(p): put(p,{'a.txt':'mine\n','u.txt':'untracked\n'})
def pub(p): return r.sh('git init -q --bare -b x ../pub.git; git remote add pub "$(cd ..; pwd)/pub.git"',p)
def mk():
    if sc=='P': p=r.project(); dirty(p); return p
    if sc=='N': p=r.project(remote=False); dirty(p); return p
    if sc=='C': p=r.project(files={'.flow/flow.html':'x\n'},branch='work/12'); dirty(p); return p
    if sc=='D': p=r.project(); r.sh('git checkout -q main; echo z>z.txt; git add z.txt; git commit -qm "feat: z"',p); return p
    if sc in 'RQ': p=r.project(yaml=Y(PL)); pub(p); r.sh('git checkout -q main; git merge -q work; git push -q; git checkout -q work',p); return p
    if sc=='S': # a second release
        p=mk0(); return p
def mk0():
    p=r.project(yaml=Y(PL)); pub(p); r.sh('git checkout -q main; git merge -q work; git push -q; git checkout -q work',p)
    o=r.pt(SEP+'release',p); assert 'tagged v0.1.0' in o[0],o
    r.sh('git checkout -q main; echo 0.2.0>VERSION; echo n>n.txt; git add -A; git commit -qm "feat: n"; git push -q; git checkout -q work; git merge -q main',p); return p
CMD={'P':'push --bump patch','N':'push --bump minor','C':'push --bump patch','D':'push','R':'release','Q':'release','S':'release'}[sc]
def run(p,env={}): 
    if sc in 'RS': return r.pt(SEP+CMD,p,env=env)
    if sc=='Q': return r.pt(SEP+CMD,p,ans='n\n',env=env)
    return r.sh(SE+CMD,p,env=env)
def short(o): return norm('\n'.join(l for l in o.split('\n') if not re.match(r'chat settings|pushes to|high risks|tested on|steps not|project settings',l)))
def shp(l): # the call without its options
    l=re.sub(r' (-C|--git-dir=\S+) ?\S*|-c \S+ ?|:\(exclude\)\S+ ?|--format=\S+( <%ae>\S+)?','',l); return norm(l)
try:
  p=mk(); lg=p+'/../g.log'; print('PLAIN',short(run(p,{'GF_LOG':lg})[0])); print(r.snap(p)); L=open(lg).read().splitlines()
  print('CALLS',len(L)); [print('  ',l) for i,l in enumerate(L)]
  if mode!='plain':
    for n in range(1,len(L)+1):
      p=mk(); o=run(p,{'GF_LOG':p+'/../g.log','GF_N':L[n-1],'GF_DO':mode}); s=r.snap(p)
      print(f'##### {mode} at {L[n-1]} hit={os.path.exists(p+'/../g.log.hit')}\n1> [{o[1]}] {short(o[0])}\n{s}')
      o=run(p); print(f'2> [{o[1]}] {short(o[0])}\n{r.snap(p)}',flush=True)
      shutil.rmtree(os.path.dirname(p))
finally: r.stop(); r.rm()
