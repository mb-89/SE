src=open('/tmp/claude-0/s/696064399085/scratchpad/rs-yes/t7.py').read()
from lib import *
A={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1'}
r=Rig('new','me',yaml=D); r.start()
p=r.project(extra="printf '.se/*\\n!.se/releases/\\n' > .gitignore; git add -A; git commit -qm ig; git checkout -q main; git merge -q work; git push -q origin main")
print('guard on the line:',r.pre(p,"script -qec 'se release' /dev/null <<< y")[0])
o=pt(r,p,"script -qec '\"$HOME/.se/bin/se\" release' /dev/null; true",A,t=90); print(o[-300:])
print('tags on the remote, and who said yes:',r.sh('git -C ../far.git tag; git -C ../far.git show release:.se/releases/0.1.0.yaml | grep -i yes',p,agent=False)[0])
t=open('/tmp/claude-0/s/696064399085/scratchpad/rs-yes/t4.py').read()
i=t.index('def push('); j=t.index("v=sys.argv"); exec(t[i:j])
k=t.index('def two(p)'); m=t.index("case('true yes + forged"); exec(t[k:m])
print(two(quiet(setup,r)))
r.stop()
