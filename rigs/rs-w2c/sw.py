from w import *
import mut,random
os.symlink('bo',S+'/bs') if not os.path.islink(S+'/bs') else None
def use(x):
    # stop the programs of env-s only
    for d in glob.glob('/proc/[0-9]*'):
        try: e=open(d+'/environ','rb').read(); x0=os.readlink(d+'/exe')
        except OSError: continue
        if b'HOME='+S.encode()+b'/env-s/' in e and x0.startswith(S+'/b'): os.kill(int(d[6:]),15)
    time.sleep(3); os.remove(S+'/bs'); os.symlink(x,S+'/bs')
use('bo'); shutil.rmtree(S+'/env-s',ignore_errors=True)
d=S+'/h-s0/proj'; shutil.rmtree(S+'/h-s0',ignore_errors=True); shutil.copytree(S+'/base',d)
sh('s','git init -q -b main .; git add -A; git commit -qm one; git checkout -qb work',d)
cm=['check --all','findings','status','check --trace','trace UC2','cfg get checks.languages']
def run(tag):
    r=[se('s',q,d) for q in cm]; r[1]=(sorted(r[1][0].split('\n')),r[1][1]); print(tag,[str(x)[:90] for x in r],flush=True); return r
se('s','check --all',d); mut.mutate(d,random.Random(9),10,[]); se('s','fits UC2 --why "same words"',d); se('s','cfg set rule.chk-009.level error --project --why x',d)
a=run('old')
use('bn'); b=run('new on old state')
for i,(x,y) in enumerate(zip(a,b)):
    if x!=y: print('DIFF',cm[i],str(x)[:600],'\n   ',str(y)[:600])
use('bo'); c=run('old again')
for i,(x,y) in enumerate(zip(a,c)):
    if x!=y: print('DIFF back',cm[i],str(x)[:600],'\n   ',str(y)[:600])
use('bo')
