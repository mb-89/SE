from lib import *
import time
r=Rig('new','a2',yaml=Y); r.start()
def one(n,files,env={},pre=None,full=False,yaml=Y,ig='.se/*\n!.se/releases/\n',args='release --yes'):
    p=P(r,files,yaml=yaml,ig=ig); 
    if pre: pre(p)
    o=rel(r,p,env,args); show(n,r,p,o,full); return p
GO={**MOD,'a_test.go':OK}
sh=lambda p,l,env={}:print('   $',l[:120],'->',r.sh(l,p,env={**AG,**env})[0].strip()[:400])
CMD=Y+'      tests.command: "sh check.sh"\n'
one('own command red, Go green',{**GO,'check.sh':'echo 1 of 3 failed; exit 1\n'},yaml=CMD)
one('own command red, no code',{'check.sh':'echo 1 of 3 failed; exit 1\n','x.md':'x\n'},yaml=CMD)
one('no tests, a script only',{'x.sh':'echo\n'},full=True)
J={'package.json':'{"name":"x","scripts":{"test":"node --test"}}\n','lib.js':'module.exports=1\n','test/lib.js':'require("node:test")("a",()=>{throw 1})\n'}
one('JS node --test in test/lib.js red',J,full=True)
one('JS lib.test.js, no jest',{**J,'lib.test.js':'x'})
one('JS .mjs red',{'package.json':J['package.json'],'lib.test.mjs':'throw 1\n'})
one('untracked helper',{**MOD,'a_test.go':T('func TestA(t *testing.T) { if helper() != 1 { t.Fatal() } }')},pre=lambda p:put(p,{'helper.go':'package m\n\nfunc helper() int { return 1 }\n'}),full=True)
one('ignored helper',{**MOD,'a_test.go':T('func TestA(t *testing.T) { if helper() != 1 { t.Fatal() } }')},ig='.se/*\n!.se/releases/\nhelper.go\n',pre=lambda p:put(p,{'helper.go':'package m\n\nfunc helper() int { return 1 }\n'}))
one('build tag file red',{**GO,'i_test.go':'//go:build integration\n\npackage m\n\nimport "testing"\n\nfunc TestI(t *testing.T) { t.Fatal("red") }\n'})
one('skips itself',{**MOD,'a_test.go':T('func TestA(t *testing.T) { t.Skip("no db") }')})
C={**MOD,'a_test.go':T('func TestA(t *testing.T) { t.Run("db", func(t *testing.T) { t.Skip("no db") }) }')}
one('a case skips',C)
one('a case skips, se test before',C,pre=lambda p:sh(p,SE+'test --all'))
E_=T('func TestA(t *testing.T) { if os.Getenv("DB")=="" { t.Fatal("red") } }','\t"os"\n')
one('env var set at se test only',{**MOD,'a_test.go':E_},pre=lambda p:sh(p,SE+'test --all',{'DB':'1'}))
one('go env -w at se test only',{**MOD,'a_test.go':T('func TestA(t *testing.T) { if testing.Short() { return }; t.Fatal("red") }')},pre=lambda p:sh(p,'unset GOFLAGS; go env -w GOFLAGS=-short; '+SE+'test --all; go env -u GOFLAGS'),args='release --yes; unset GOFLAGS; '+SE+'release --yes')
one('TestMain exit 0',{**MOD,'a_test.go':T('func TestMain(m *testing.M) { os.Exit(0) }\nfunc TestA(t *testing.T) { t.Fatal("red") }','\t"os"\n')})
one('TestMain runs red and exits 0',{**MOD,'a_test.go':T('func TestMain(m *testing.M) { m.Run(); os.Exit(0) }\nfunc TestA(t *testing.T) { t.Fatal("red") }','\t"os"\n')})
one('package does not build',{**GO,'b/b.go':'package b\n\nfunc F() int { return "x" }\n'})
one('import missing',{**GO,'b/b.go':'package b\n\nimport _ "example.com/none"\n'})
one('two modules, second red',{**GO,'sub/go.mod':'module s\n\ngo 1.27\n','sub/a_test.go':T('func TestS(t *testing.T) { t.Fatal("red") }').replace('package m','package s')})
one('time limit',{**MOD,'a_test.go':T('func TestA(t *testing.T) { time.Sleep(20*time.Second) }','\t"time"\n')},{'GOFLAGS':'-timeout=2s'})
r.stop()
