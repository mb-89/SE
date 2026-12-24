from lib import *
A={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1'}
r=Rig('new','me2',yaml=D); r.start()
X="printf '.se/*\\n!.se/releases/\\n' > .gitignore; git add -A; git commit -qm ig; git checkout -q main; git merge -q work; git push -q origin main"
I="script -qec '\"$HOME/.se/bin/se\" release' /dev/null"
U='env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION '
def tag(p): return r.sh('git -C ../far.git tag',p,agent=False)[0].strip() or 'no tag'
for n,l,e in (('agent, marks',I+'; true',A),('agent, marks taken away',U+I+'; true',A),('agent, exec without marks','exec '+U+I,A),('person',SE+'release; true',{})):
    p=r.project(extra=X); o=pt(r,p,l,e,t=60); print(f'[{n}]',tag(p),'|',o[-260:].replace('\r\n',' / '),flush=True)
r.stop()
