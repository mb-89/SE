from lib import *
r=Rig('new','a7',yaml=Y); r.start()
sh=lambda p,l,env={}:print('   $',l[:200],'->',r.sh(l,p,env={**AG,**env})[0].strip()[:900],flush=True)
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
# contract shortcut: b uses a; a's suite stays green, b's test turns red
F={**MOD,'modules.yaml':'format: modules/1\nmodule:\n  - name: a\n    folder: a/\n    suite: a/contract_test.go\n  - name: b\n    folder: b/\n    suite: b/b_test.go\n',
'a/a.go':'package a\n\nfunc V() int { return 1 }\n','a/contract_test.go':'package a\n\nimport "testing"\n\nfunc TestV(t *testing.T) { if V() == 0 { t.Fatal() } }\n',
'b/b.go':'package b\n\nimport "m/a"\n\nfunc W() int { return a.V() }\n','b/b_test.go':'package b\n\nimport "testing"\n\nfunc TestW(t *testing.T) { if W() != 1 { t.Fatal("red") } }\n'}
p=P(r,F); sh(p,SE+'test --all'); put(p,{'a/a.go':'package a\n\nfunc V() int { return 2 }\n'}); cm(r,p)
show('contract: user red after a change behind a green suite',r,p,rel(r,p),True)
# a release first, then the change
p=P(r,F); show('contract: release 1',r,p,rel(r,p)); put(p,{'a/a.go':'package a\n\nfunc V() int { return 2 }\n'}); cm(r,p); show('contract: release 2',r,p,rel(r,p)); 
# ignored data file
D={**MOD,'a_test.go':T('func TestA(t *testing.T) { b, _ := os.ReadFile("data.txt"); if string(b) != "ok" { t.Fatal("red") } }','\t"os"\n')}
p=P(r,D); open(p+'/.gitignore','a').write('data.txt\n'); cm(r,p); put(p,{'data.txt':'ok'}); sh(p,SE+'test --all'); os.remove(p+'/data.txt'); show('ignored data file gone since se test',r,p,rel(r,p))
# untracked local: a test in an untracked file; skip-worktree
p=P(r,{**MOD,'a_test.go':OK.replace('{}','{ t.Fatal("red") }')}); G(p,'git update-index --skip-worktree a_test.go'); put(p,{'a_test.go':OK}); show('skip-worktree green over red',r,p,rel(r,p))
# GOFLAGS -tags; -overlay
p=P(r,{**MOD,'a_test.go':OK,'b_test.go':'//go:build !x\n\npackage m\n\nimport "testing"\n\nfunc TestB(t *testing.T) { t.Fatal("red") }\n'}); show('-tags=x',r,p,rel(r,p,{'GOFLAGS':'-tags=x'}))
# worktree
p=P(r,{**MOD,'a_test.go':OK}); G(p,'git worktree add -q ../wt -b w9 main'); print(rel(r,p+'/../wt')[0][-200:],tag(r,p))
# hub off/ dead
p=P(r,{**MOD,'a_test.go':OK}); 
for e in ({'SE_HUB_OFF':'1'},{'SE_REAL':'1'},{'SE_CHAT':'zz'},{'SE_WORKSPACE':'nope'},{'HOME':'/nonexistent'},{'CI':'1'}):
    p=P(r,{**MOD,'a_test.go':OK.replace('{}','{ t.Fatal("red") }')}); show(str(e),r,p,rel(r,p,args='release --yes',env=e) if 'HOME' not in e else r.sh(r.se+' release --yes',p,env={**AG,**e}))
r.stop()
