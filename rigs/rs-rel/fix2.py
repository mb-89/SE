t=open('fin.py').read()
import re
t=t.replace("yaml=Y+'        release.copy","yaml=Y+'      sentinel:\\n        release.copy").replace("Y+'        tests.command","Y+'      sentinel:\\n        tests.command")
head,rest=t.split("go('green',B)",1)
keep=[l for l in rest.split('\n') if re.match(r"go\('(2d|3)|NEED|C=|print|def",l)]
open('fin2.py','w').write(head+'\n'.join(keep[:0])+"\n".join(l for l in rest.split('\n') if re.match(r"NEED|C=|go\('(2d|3)",l))+"""
go('5a cgo test green, with go test ./... as the command',{**B,'c_test.go':'//go:build cgo\\n\\npackage m\\n\\nimport "testing"\\n\\nfunc TestC(t *testing.T) {}\\n'},yaml=C('go test ./...'))
go('5b cgo test red, with the command',{**B,'c_test.go':'//go:build cgo\\n\\n'+RED},yaml=C('go test ./...'))
go('5c command that leaves a file in the copy',{**B,'check.sh':'echo x > made.txt; echo y >> a_test.go; exit 0\\n'},yaml=C('sh check.sh'))
SLOW='package m\\n\\nimport (\\n\\t"testing"\\n\\t"time"\\n)\\n\\nfunc TestA(t *testing.T) { time.Sleep(6 * time.Second) }\\n'
def during(n,act):
    p=P(r,{**MOD,'a_test.go':SLOW},yaml=Y); res=[]
    th=threading.Thread(target=lambda:res.append(rel(r,p))); th.start(); time.sleep(4); act(p); th.join(); show(n,r,p,res[0]); print('    left:',G(p,'git status --short; git worktree list; git log --oneline -3').replace('\\n',' | ')[:300])
during('6a a commit while it runs',lambda p:(put(p,{'bad_test.go':RED}),G(p,'git add bad_test.go && git commit -qm more')))
during('6b an edit while it runs',lambda p:put(p,{'a_test.go':'x'}))
during('6c an untracked file while it runs',lambda p:put(p,{'new.txt':'x'}))
def kill(p): 
    for d in glob.glob('/proc/[0-9]*'):
        try: c=open(d+'/cmdline').read().split('\\0'); x=os.readlink(d+'/exe'); w=os.readlink(d+'/cwd')
        except OSError: continue
        if x.startswith(r.d+'/home') and 'release' in c: os.kill(int(d[6:]),9)
during('7 killed while it runs',kill)
p=glob.glob(r.d+'/p/*/proj'); p=sorted(p)[-1]; o=rel(r,p); show('7b again',r,p,o); print(G(p,'git worktree list'))
print(G(r.d,'ls -d $TMPDIR/se-release-*')); r.stop()
""")
