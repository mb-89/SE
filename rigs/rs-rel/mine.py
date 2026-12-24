from lib import *
import time
r=Rig('new','mi',yaml=Y); r.start()
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
BAD='package m\n\nimport "testing"\n\nfunc TestBad(t *testing.T) { t.Fatal("red") }\n'
SLOW='package m\n\nimport (\n\t"testing"\n\t"time"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(6 * time.Second) }\n'
def go(n,files,act=None,env={}):
    p=P(r,files); res=[]
    th=threading.Thread(target=lambda:res.append(rel(r,p,env))); th.start()
    if act:
        for i in range(300):
            if r.sh('pgrep -f "[m]\\.test"',p,agent=False)[0]: break
            time.sleep(.1)
        time.sleep(.5); act(p)
    th.join(); print('##',n,'| tag:',G(p,'git tag'),'|',str(res[0])[-420:]); return p
p=go('commit of a red test while it runs',{**MOD,'a_test.go':SLOW},lambda p:(put(p,{'bad_test.go':BAD}),r.sh('git add bad_test.go && git commit -m "feat: more"',p,env=AG)))
print(G(p,'git show v0.1.0:bad_test.go | tail -1; git log --format="%h %s" v0.1.0 | head -3'))
print(r.sh('grep -n "test-command\\|command:" -r /dev/null',p,agent=False)[0])
r.stop()
