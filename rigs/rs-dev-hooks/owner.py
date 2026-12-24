from rig import *
import signal
D="project:\n  name: proj\n"
r=Rig('new','o',yaml=D); r.start()
def T(p,l,agent=False,env={},n=1):
    t=time.time(); o,c=r.sh(l,p,agent=agent,env=env,t=90); dt=(time.time()-t)/n
    print(f'   {"agent" if agent else "owner"} {l[:110]!r} rc={c} {dt:.3f}s {o[-330:].strip()!r}')
def hub():
    for d in glob.glob('/proc/[0-9]*'):
        try:
            if os.readlink(d+'/exe').startswith(r.d+'/home/.se/bin/'): yield int(d[6:]),open(d+'/cmdline').read().replace('\0',' ')
        except OSError: pass
p=r.project(); r.pre(p,'git status'); C='for i in 1 2 3 4 5; do git commit -q --allow-empty -m x; done'
print('hub on'); T(p,C,n=5); T(p,'git -c core.hooksPath=/x commit -q --allow-empty -m x'); T(p,'git push -q origin work'); T(p,'git push -q -f origin HEAD~1:work; git push -q origin loc; git push origin :loc')
T(p,'git checkout -q main && git commit -q --allow-empty -m x && git push -q'); T(p,'git commit -q --allow-empty -m x',True); T(p,'git checkout -q work; git commit -q --allow-empty -m x',True); T(p,'git push origin work',True); T(p,'git push origin HEAD:main',True)
print(list(hub()))
print('owner in a shell with CLAUDECODE=1 (shell mode):'); T(p,'git tag mine; git push origin mine',True)
print('hung hub'); ps=[x for x,_ in hub()]
for x in ps: os.kill(x,signal.SIGSTOP)
T(p,'git commit -q --allow-empty -m x'); T(p,'git checkout -q main; git commit -q --allow-empty -m x'); T(p,'git push -q origin main'); T(p,'git commit -q --allow-empty -m x',True); T(p,'git push -q origin main',True)
T(p,'git config se.pre-push true; git commit -q --allow-empty -m x; git push origin main')
for x in ps: os.kill(x,signal.SIGCONT)
T(p,'git commit -q --allow-empty -m x; git push origin main')
T(p,'git push origin main:refs/heads/new --no-verify; git push origin :new')
print('hub killed'); 
for x in ps: os.kill(x,signal.SIGTERM)
time.sleep(1); T(p,'git config --unset se.pre-push; git commit -q --allow-empty -m x; git push origin main'); T(p,'git commit -q --allow-empty -m x',True); T(p,'git commit -q --allow-empty -m x; git push origin main',True,env={'SE_HUB_OFF':'1'})
print('SE removed'); r.stop(); shutil.move(r.d+'/home/.se',r.d+'/home/.gone')
T(p,'git commit -q --allow-empty -m x; git push origin main'); T(p,'git config se.pre-push true; git commit -q --allow-empty -m x; git push origin main'); T(p,'git commit -q --allow-empty -m x; git push origin main',True)
print('no se.yaml'); 
r.stop()
