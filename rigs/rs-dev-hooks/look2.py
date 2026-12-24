from rig import *
src=open('look.py').read(); 
r=Rig('new','l2',yaml="project:\n  name: proj\n"); r.start()
exec(src[src.index('def cat'):src.index("print('1 person")])
def show(p,m): print('  ',m,r.sh('for f in $(find .se/sessions .se/refused -type f 2>/dev/null); do echo "$f: $(tr "\\n" " " < $f)"; done; git diff se.yaml | grep "^[+-]"',p,agent=False)[0].replace('\n','\n   '))
SE='"$HOME/.se/bin/se" '
def scr(p): os.makedirs(p+'/.se/scratch',exist_ok=True); open(p+'/.se/scratch/x.py','w').write('print(1)\n')
print('A another chat sets a setting while a script of .se/scratch runs')
p=r.project(); r.pre(p,'git status'); scr(p)
def person():
    print('  person:',r.sh(SE+'--chat s-2 cfg set process.with-person 2; '+SE+'--chat s-2 cfg get process.with-person',p,agent=False)[0]); show(p,'then')
call(p,'python3 -I .se/scratch/x.py',person); show(p,'end'); print('  ',r.sh(SE+'--chat s-2 cfg get process.with-person',p,agent=False)[0])
print('B it was set before, and is changed')
r.sh(SE+'--chat s-2 cfg set process.with-person 1',p,agent=False); show(p,'start')
call(p,'python3 -I .se/scratch/x.py',person); show(p,'end')
print('C the project setting by the person, with a line that names se.yaml')
def pr(): print('  person:',r.sh(SE+'cfg set process.with-person 2 --project --why w',p,agent=False)[0]); show(p,'then')
call(p,'npx prettier --check se.yaml',pr,run=False); show(p,'end')
print('D background: post comes at once'); 
print('E a line denied after? failure event absent: leak of old before')
p=r.project(); r.pre(p,'python3 set.py se.yaml')  # interrupted, no post
open(p+'/se.yaml','a').write('# person after interrupted call\n')
print('  ',r.post(p,'PostToolUse','Bash',{'command':'python3 set.py se.yaml'})[:120]); show(p,'end')
r.stop()
