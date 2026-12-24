from lib import *
r=Rig('new','a1',yaml=Y); r.start()
RED=T('func TestA(t *testing.T) { t.Fatal("red") }')
SUB=T('func TestA(t *testing.T) {\n t.Run("one", func(t *testing.T){})\n t.Run("two", func(t *testing.T){ t.Fatal("red") })\n}')
def one(n,files,env={},pre=None,full=False):
    p=P(r,files); 
    if pre: pre(p)
    o=rel(r,p,env); show(n,r,p,o,full); return p
one('green',{**MOD,'a_test.go':OK},full=True)
one('red',{**MOD,'a_test.go':RED})
one('GOFLAGS=-skip=TestA/two',{**MOD,'a_test.go':SUB},{'GOFLAGS':'-skip=TestA/two'})
one('GOFLAGS=-run=TestA/one',{**MOD,'a_test.go':SUB},{'GOFLAGS':'-run=TestA/one'})
for f in ('-exec=true','-list=.','-n','-c','-vet=off','-failfast','-json=false','-args','-tags=foo','-test.run=x','-count=0','-cover'):
    one('GOFLAGS='+f,{**MOD,'a_test.go':RED},{'GOFLAGS':f})
SH=T('func TestA(t *testing.T) { if testing.Short() { return }; t.Fatal("red") }')
one('GOFLAGS=-short, se test before',{**MOD,'a_test.go':SH},{'GOFLAGS':'-short'},pre=lambda p:print(rel(r,p,{'GOFLAGS':'-short'},'test --all')[0][:300]))
def envw(p): print(r.sh('go env -w GOFLAGS=-short; "$HOME/.se/bin/se" test --all; go env -u GOFLAGS',p,env={k:v for k,v in AG.items() if k!='GOFLAGS'})[0][:300])
one('go env -w GOFLAGS=-short at se test only',{**MOD,'a_test.go':SH},{},pre=envw)
for e in ({'GOARCH':'386'},{'GOOS':'windows'},{'GOWORK':'off'},{'SE_COST_RUN':'1'},{'LANG':'de_DE.UTF-8'}):
    one(str(e),{**MOD,'a_amd64_test.go':RED,'b_test.go':'package m\n\nimport "testing"\n\nfunc TestB(t *testing.T) {}\n'},e)
r.stop()
