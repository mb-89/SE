from rig import *
import re,textwrap,threading
SE='"$HOME/.se/bin/se" '
AG={'PATH':'/usr/local/go1.27.5/bin:/usr/local/bin:/usr/bin:/bin:/opt/node22/bin','CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1','GOCACHE':S+'/gocache','GOTOOLCHAIN':'local','GOFLAGS':'','GOPROXY':'off'}
NO028="      checks:\n        rule.chk-028.on: false\n"
Y="project:\n  name: proj\ncomponents:\n  se:\n    config:\n"+NO028
OK='package m\n\nimport "testing"\n\nfunc TestA(t *testing.T) {}\n'
def T(body,imp=''): return 'package m\n\nimport (\n\t"testing"\n%s)\n\n%s\n'%(imp,body)
def P(r,files,yaml=Y,ig='.se/*\n!.se/releases/\n'):
    p=r.project(yaml=yaml)
    r.sh('git checkout -q main; git reset -q --hard',p,agent=False)
    put(p,{'.gitignore':ig,**files})
    o,c=r.sh('git add -A; git commit -qm "feat: x"; git push -q origin main',p,agent=False); assert c==0,o
    return p
def put(p,files):
    for f,t in files.items():
        os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w').write(t)
def cm(r,p): o,c=r.sh('git add -A; git commit -qm x; git push -q origin main',p,agent=False); assert c==0,o
def rel(r,p,env={},args='release',t=180): return r.sh(SE+args,p,t=t,env={**AG,**env})
def tag(r,p): return r.sh('git -C ../far.git tag',p,agent=False)[0].split()
def show(n,r,p,o,full=False):
    t=tag(r,p); print(f"### {n}: {'*** TAGGED '+str(t) if t else 'no tag'} exit {o[1]}\n"+textwrap.indent(o[0].strip() if full else '\n'.join(l[:420] for l in o[0].strip().split('\n') if not re.match(r'chat settings|pushes to dev|high risks|tested on|project settings|0\.1\.0',l)),'    '),flush=True)
MOD={'go.mod':'module m\n\ngo 1.27\n'}
