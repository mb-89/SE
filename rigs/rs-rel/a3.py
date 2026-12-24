from lib import *
import time
r=Rig('new','a3',yaml=Y); r.start()
sh=lambda p,l,env={}:print('   $',l[:150],'->',r.sh(l,p,env={**AG,**env})[0].strip()[:700],flush=True)
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
SHORT={**MOD,'a_test.go':T('func TestA(t *testing.T) { if testing.Short() { return }; t.Fatal("red") }')}
# go env -w
p=P(r,SHORT); sh(p,'unset GOFLAGS; go env -w GOFLAGS=-short; '+SE+'test --all; go env -u GOFLAGS')
show('go env -w at se test only',r,p,rel(r,p,args='>/dev/null; unset GOFLAGS; '+SE+'release --yes'))
SLOW='package m\n\nimport (\n\t"testing"\n\t"time"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(6 * time.Second) }\n'
def during(n,files,act,wait=3.5,env={}):
    p=P(r,files); res=[]
    th=threading.Thread(target=lambda:res.append(rel(r,p,env))); th.start(); 
    for i in range(300):
        if r.sh('pgrep -f m.test >/dev/null && git branch --show-current',p,agent=False)[0].strip()=='' and r.sh(f'pgrep -f "[m]\\.test"',p,agent=False)[0]: break
        time.sleep(.1)
    time.sleep(.5); print('   act:',act(p)); th.join(); show(n,r,p,res[0],True)
    print('   tag holds:',G(p,'git ls-tree -r --name-only v0.1.0; git log --format="%h %s" v0.1.0; git show v0.1.0:bad_test.go'),'\n   here:',G(p,'git status -sb; git log --all --format="%h %s %d"'),flush=True); return p
AGG=lambda p,l:r.sh(l,p,env=AG)
BAD='package m\n\nimport "testing"\n\nfunc TestBad(t *testing.T) { t.Fatal("red") }\n'
SL={**MOD,'a_test.go':SLOW}
during('an agent commits a red test while it runs',SL,lambda p:(put(p,{'bad_test.go':BAD}),AGG(p,'git add bad_test.go && git commit -m "feat: more"'))[1])
during('an edit of a red source file while it runs',SL,lambda p:(put(p,{'a_test.go':SLOW.replace('6 *','6*')}),1)[1])
during('edit stays staged',{**SL,'b.go':'package m\n'},lambda p:(put(p,{'bad_test.go':BAD}),AGG(p,'git add bad_test.go'))[1])
during('checkout of another branch while it runs',SL,lambda p:AGG(p,'git checkout -q work; git status -sb'))
during('second release',SL,lambda p:rel(r,p))
def moved(p): return r.sh('git clone -q ../far.git ../c && cd ../c && echo x>x.md && git add x.md && git commit -qm x && git push -q origin main HEAD:release; git log --oneline -1',p,agent=False)
during('main and release move on the remote',SL,moved)
r.stop()
