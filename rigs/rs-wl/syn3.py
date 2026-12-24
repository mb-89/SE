from syn import *
from base import B
import time
E=dict(env,SE_HUB_OFF='1',XDG_CONFIG_HOME=S+'/home/cfg',XDG_STATE_HOME=S+'/home/state',XDG_CACHE_HOME=S+'/home/cache',XDG_DATA_HOME=S+'/home/data')
for k in list(E):
    if k.startswith('CLAUDE') or k in('SE_NOTES_ARTIFACT',): E.pop(k)
def se(d,*a,inp=None,t=120):
    at=time.time()
    try: r=subprocess.run([S+'/bin/se',*a],cwd=d,input=inp,capture_output=True,text=True,env=E,timeout=t)
    except subprocess.TimeoutExpired as x: return f'TIMEOUT {t}s'
    return f'[{r.returncode} {time.time()-at:.1f}s] '+(r.stdout+r.stderr).strip()[:1800]
def hook(d,b,to='HEAD',branch='main',far=None): return se(d,'pre-push','origin','--refs','-',inp=f'refs/heads/x {git(d,"rev-parse",to)} refs/heads/{branch} {far or b}\n')
if __name__=='__main__':
    gone={'src/save/save.go':None,'src/save/s_test.go':None}
    d,b=world('r-part',B,[(gone,'Tidy')]); print('hook main:',hook(d,b)); print('hook work:',hook(d,b,branch='work'));print('first push of work:',hook(d,b,branch='work',far='0'*40));print('far unknown:',hook(d,b,far='1234'*10))
    # no remote
    git(d,'remote','remove','origin'); git(d,'update-ref','-d','refs/remotes/origin/main'); git(d,'symbolic-ref','-d','refs/remotes/origin/HEAD',ok=1); print('no remote hook:',se(d,'pre-push')); print('check --trace:',se(d,'check','--trace'))
    # se push from branch named after the part
    for br in ('work/tidy','work/G1.1'):
        shutil.rmtree(S+'/p/far.git',ignore_errors=True)
        d,b=world('r-push',{**B,'.gitignore':'.se/\n'},[]); git(d,'config','user.name','t');git(d,'config','user.email','t@example.com')
        git(S,'init','-q','--bare','-b','main',S+'/p/far.git'); git(d,'remote','set-url','origin',S+'/p/far.git'); git(d,'push','-q','origin','main')
        git(d,'checkout','-qb',br); write(d,gone); git(d,'add','-A'); git(d,'commit','-qm','Less to read')
        print('se push of',br,':',se(d,'push')); print(git(d,'log','--oneline','-3','origin/main'))
