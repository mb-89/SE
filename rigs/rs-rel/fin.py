from lib import *
import lib
Y='''project:
  name: proj
components:
  se:
    config:
      process:
        rule.chk-028.level: {value: "off", why: rig}
'''
lib.Y=Y
r=Rig('new','fin',yaml=Y); r.start()
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
RED='package m\n\nimport "testing"\n\nfunc TestB(t *testing.T) { t.Fatal("red") }\n'
def go(n,files,pre=None,yaml=Y,ig='.se/*\n!.se/releases/\n',after=None,args='release'):
    p=P(r,files,yaml=yaml,ig=ig)
    if pre: pre(p)
    o=rel(r,p,args=args); show(n,r,p,o); print('    left:',G(p,'git status --short; git worktree list; git branch --show-current').replace('\n',' | ')[:300]); 
    if after: after(p)
    return p
B={**MOD,'a_test.go':OK}
go('green',B)
go('1a cgo test green + exit 0 TestMain',{**B,'c_test.go':'//go:build cgo\n\npackage m\n\nimport "testing"\n\nfunc TestC(t *testing.T) {}\n'})
go('1b red cgo-tagged only',{**B,'c_test.go':'//go:build cgo\n\n'+RED})
go('1c TestMain exits 0',{**MOD,'a_test.go':'package m\n\nimport (\n\t"os"\n\t"testing"\n)\n\nfunc TestMain(m *testing.M) { m.Run(); os.Exit(0) }\n\nfunc TestA(t *testing.T) {}\n'})
go('1d TestMain exits 0 with red',{**MOD,'a_test.go':'package m\n\nimport (\n\t"os"\n\t"testing"\n)\n\nfunc TestMain(m *testing.M) { os.Exit(0) }\n\nfunc TestB(t *testing.T) { t.Fatal("red") }\n'})
NEED='package m\n\nimport (\n\t"os"\n\t"testing"\n)\n\nfunc TestB(t *testing.T) { if _, err := os.Stat("made.txt"); err != nil { t.Fatal("no made.txt") } }\n'
go('2a red without an untracked file',{**B,'b_test.go':NEED},pre=lambda p:put(p,{'made.txt':'x'}))
go('2b red without an ignored file',{**B,'b_test.go':NEED},pre=lambda p:put(p,{'made.txt':'x'}),ig='.se/*\n!.se/releases/\nmade.txt\n')
go('2c the same after se test --all in the folder',{**B,'b_test.go':NEED},pre=lambda p:(put(p,{'made.txt':'x'}),print(rel(r,p,args='test --all')[0][:120])),ig='.se/*\n!.se/releases/\nmade.txt\n')
go('2d release.copy off',{**B,'b_test.go':NEED},pre=lambda p:put(p,{'made.txt':'x'}),ig='.se/*\n!.se/releases/\nmade.txt\n',yaml=Y+'        release.copy: {value: "off", why: needs made.txt}\n')
C=lambda c:Y+'        tests.command: {value: "'+c+'", why: ours}\n'
go('3a tests.command red',B,yaml=C('sh check.sh')) if 0 else go('3a tests.command red',{**B,'check.sh':'echo no; exit 1\n'},yaml=C('sh check.sh'))
go('3b tests.command green',{**B,'check.sh':'pwd; exit 0\n'},yaml=C('sh check.sh'))
go('3c command red without the ignored file',{**B,'check.sh':'test -e made.txt\n'},yaml=C('sh check.sh'),pre=lambda p:put(p,{'made.txt':'x'}),ig='.se/*\n!.se/releases/\nmade.txt\n')
def again(p):
    G(p,'rm -rf .git/refs/tags.lock; rm .git/refs/tags; mkdir -p .git/refs/tags'); o=rel(r,p); show('4 second try',r,p,o)

print(G(r.d,'ls -d $TMPDIR/se-release-* /tmp/se-release-*')); r.stop()
