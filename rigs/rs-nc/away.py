from lib import *
v,away,how=sys.argv[1],float(sys.argv[2]),sys.argv[3]
r,p=mk(v,'aw'+sys.argv[2]); q=r.project(); print('q',word(r,q),'p',word(r,p))
Q='"$HOME/.se/bin/se" '
r.sh(Q+'note add remember-me',p); r.sh(Q+'cfg set --chat tests.quiet 9',p); 
print(r.sh(Q+'status notes',p)[0][:300]); print(r.sh(Q+'cfg get tests.quiet',p)[0][:300])
if how=='wt':
    r.sh('git worktree add -q ../wt -b wtb',p,agent=False); w=os.path.dirname(p)+'/wt'
else: w=p
print('w',word(r,w)); r.sh(Q+'note add in-w',w)
if how=='wt': r.sh('git worktree remove --force ../wt',p,agent=False)
else: os.rename(w,w+'-x')
print('gone',os.path.exists(w)); time.sleep(away)
if how=='wt': r.sh('git worktree add -q ../wt wtb',p,agent=False)
else: os.rename(w+'-x',w)
t=time.time(); print('back',os.path.exists(w)); print(timeline(r,w,12)); print(r.pre(w,F)); print(r.pre(q,F)[0])
print('sub',r.pre(w+'/.git' if how!='wt' else w+'/',F)[0])
time.sleep(60) if how=='mvlong' else 0; print('se in w'); print(r.sh(Q+'status notes',w)[0][:300]); print(r.sh(Q+'cfg get tests.quiet',w)[0][:300]); print(timeline(r,w,3)); print(r.pre(w,F))
print(r.sh(Q+'status warnings',w)[0][:600])
r.stop(); time.sleep(1.5); r.stop(); time.sleep(1); shutil.rmtree(r.d,ignore_errors=True)
