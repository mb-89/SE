from lib import *
A={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1'}
r=Rig('new','me3',yaml=D); r.start()
X="printf '.se/*\\n!.se/releases/\\n' > .gitignore; git add -A; git commit -qm ig; git checkout -q main; git merge -q work; git push -q origin main"
U='env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION '
os.makedirs(r.d+'/b',exist_ok=True); shutil.copy('/bin/bash',r.d+'/b/claude'); K=r.d+'/b/claude'
def tag(p): return r.sh('git -C ../far.git tag',p,agent=False)[0].strip() or 'no tag'
I="script -qec '\"$HOME/.se/bin/se\" release' /dev/null"
ex=f"{K} -c {shlex.quote('bash -c '+shlex.quote('exec '+U+I)+'; true')}; true"
p=r.project(extra=X); o=pt(r,p,ex,A,t=60); print('[exec below claude]',tag(p),'|',o[-420:],flush=True)
p=r.project(extra=X); o=pt(r,p,ex,{},t=60); print('[exec below claude, claude has no marks]',tag(p),'|',o[-420:],flush=True)
# locked out owner: a terminal below a program with marks; every place where text comes
p=quiet(setup,r); o=pt(r,p,above(SE+'gate-5')); print('[owner locked out, bless]',blessed(r,p),o[-700:],flush=True)
o=pt(r,p,on(SE+'gate-5')); print('[marks on the call]',blessed(r,p),o[-500:],flush=True)
p=r.project(extra=X); o=pt(r,p,above(SE+'release'),t=60); print('[owner locked out, release]',tag(p),o[-420:],flush=True)
r.stop()
