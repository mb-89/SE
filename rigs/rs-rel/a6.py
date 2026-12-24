from lib import *
import pty,select,time,sys
sys.argv.append('new'); V=sys.argv[1]
exec(open('a5.py').read().split('def pt(')[0].split("r=Rig(")[0])
r=Rig(V,'a6'+V,yaml=Y); r.start()
src=open('a5.py').read(); exec('def pt('+src.split('def pt(')[1].split('def one(')[0])
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
def person(n,files,env={},yaml=Y,act=None):
    p=P(r,files,yaml=yaml); res=[]
    th=threading.Thread(target=lambda:res.append(pt(r,p,SE+'release',env=env))); th.start()
    if act:
        while not r.sh('pgrep -f "[m]\\.test"',p,agent=False)[0]: time.sleep(.1)
        time.sleep(.5); act(p)
    th.join(); print(f'[{V}, person] {n}:',tag(r,p) or 'no tag','|',res[0][-330:].replace('\n',' / '),flush=True); return p
SUB=T('func TestA(t *testing.T) {\n t.Run("one", func(t *testing.T){})\n t.Run("two", func(t *testing.T){ t.Fatal("red") })\n}')
SLOW='package m\n\nimport (\n\t"testing"\n\t"time"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(6 * time.Second) }\n'
BAD='package m\n\nimport "testing"\n\nfunc TestBad(t *testing.T) { t.Fatal("red") }\n'
person('GOFLAGS -skip case',{**MOD,'a_test.go':SUB},{'GOFLAGS':'-skip=TestA/two'})
person('own command red',{**MOD,'a_test.go':OK,'check.sh':'exit 1\n'},yaml=Y+'      tests.command: "sh check.sh"\n')
person('JS node --test red',{'lib.js':'x\n','test/lib.js':'throw 1\n'})
person('PYTEST -k',{'tests/test_a.py':'def test_ok():\n    pass\n\ndef test_red():\n    assert 0\n'},{'PYTEST_ADDOPTS':'-k ok'})
p=person('commit while it runs',{**MOD,'a_test.go':SLOW},act=lambda p:(put(p,{'bad_test.go':BAD}),r.sh('git add bad_test.go && git commit -qm more',p,env=AG)))
print(G(p,'git log --oneline v0.1.0'))
if V=='new':
    sh=lambda p,l,env={}:print('   $',l[:200],'->',r.sh(l,p,env={**AG,**env})[0].strip()[:900],flush=True)
    ITEM="---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n"; TW={**MOD,'a_test.go':OK,'a.md':ITEM,'b.md':ITEM}
    p=P(r,TW); sh(p,SE+'--chat s-1 config set rule.chk-025.level info; '+SE+'--chat s-1 config set rule.chk-025.on false; '+SE+'--chat s-1 cfg get rule.chk-025.level')
    show('chat lowered',r,p,rel(r,p,args='--chat s-1 release --yes'))
    p=P(r,{**MOD,'a_test.go':OK}); print(tag(r,p))
    # the tool: mcp
    sh(p,SE+'-h | grep -i mcp; '+SE+'release -h')
    J=lambda i,m,q:json.dumps({'jsonrpc':'2.0','id':i,'method':m,'params':q})
    msgs=[J(1,'initialize',{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'t','version':'1'}}),json.dumps({'jsonrpc':'2.0','method':'notifications/initialized'}),J(2,'tools/list',{}),J(3,'tools/call',{'name':'se_release','arguments':{'yes':True}})]
    open(p+'/../m.txt','w').write('\n'.join(msgs)+'\n')
    o=r.sh('(cat ../m.txt; sleep 15) | '+SE+'mcp',p,env=AG,t=60)[0]
    for l in o.split('\n'):
        if '"id":2' in l: print([t for t in json.loads(l)['result']['tools'] if 'release' in t['name']])
        elif l: print(l[-700:])
    print(tag(r,p))
r.stop()
