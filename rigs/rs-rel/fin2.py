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
NEED='package m\n\nimport (\n\t"os"\n\t"testing"\n)\n\nfunc TestB(t *testing.T) { if _, err := os.Stat("made.txt"); err != nil { t.Fatal("no made.txt") } }\n'
go('2d release.copy off',{**B,'b_test.go':NEED},pre=lambda p:put(p,{'made.txt':'x'}),ig='.se/*\n!.se/releases/\nmade.txt\n',yaml=Y+'      sentinel:\n        release.copy: {value: "off", why: needs made.txt}\n')
C=lambda c:Y+'      sentinel:\n        tests.command: {value: "'+c+'", why: ours}\n'
go('3a tests.command red',B,yaml=C('sh check.sh')) if 0 else go('3a tests.command red',{**B,'check.sh':'echo no; exit 1\n'},yaml=C('sh check.sh'))
go('3b tests.command green',{**B,'check.sh':'pwd; exit 0\n'},yaml=C('sh check.sh'))
go('3c command red without the ignored file',{**B,'check.sh':'test -e made.txt\n'},yaml=C('sh check.sh'),pre=lambda p:put(p,{'made.txt':'x'}),ig='.se/*\n!.se/releases/\nmade.txt\n')
go('5a cgo test green, with go test ./... as the command',{**B,'c_test.go':'//go:build cgo\n\npackage m\n\nimport "testing"\n\nfunc TestC(t *testing.T) {}\n'},yaml=C('go test ./...'))
go('5b cgo test red, with the command',{**B,'c_test.go':'//go:build cgo\n\n'+RED},yaml=C('go test ./...'))
go('5c command that leaves a file in the copy',{**B,'check.sh':'echo x > made.txt; echo y >> a_test.go; exit 0\n'},yaml=C('sh check.sh'))
SLOW='package m\n\nimport (\n\t"testing"\n\t"time"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(6 * time.Second) }\n'
def during(n,act):
    p=P(r,{**MOD,'a_test.go':SLOW},yaml=Y); res=[]
    th=threading.Thread(target=lambda:res.append(rel(r,p))); th.start(); time.sleep(4); act(p); th.join(); show(n,r,p,res[0]); print('    left:',G(p,'git status --short; git worktree list; git log --oneline -3').replace('\n',' | ')[:300])
during('6a a commit while it runs',lambda p:(put(p,{'bad_test.go':RED}),G(p,'git add bad_test.go && git commit -qm more')))
during('6b an edit while it runs',lambda p:put(p,{'a_test.go':'x'}))
during('6c an untracked file while it runs',lambda p:put(p,{'new.txt':'x'}))
def kill(p): 
    for d in glob.glob('/proc/[0-9]*'):
        try: c=open(d+'/cmdline').read().split('\0'); x=os.readlink(d+'/exe'); w=os.readlink(d+'/cwd')
        except OSError: continue
        if x.startswith(r.d+'/home') and 'release' in c: os.kill(int(d[6:]),9)
during('7 killed while it runs',kill)
p=glob.glob(r.d+'/p/*/proj'); p=sorted(p)[-1]; o=rel(r,p); show('7b again',r,p,o); print(G(p,'git worktree list'))
print(G(r.d,'ls -d $TMPDIR/se-release-*')); r.stop()
