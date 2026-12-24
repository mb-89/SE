from rig import *
src=open('look3.py').read(); i=src.index('def typed'); j=src.index('def person()')
r=Rig('new','ot',yaml="project:\n  name: proj\n"); r.start(); exec(src[i:j])
SE='"$HOME/.se/bin/se" '
p=r.project(); r.pre(p,'git status')
def show(): print('   se.yaml:',r.sh('git diff se.yaml | grep "^[+-] " ; '+SE+'cfg get process.with-person',p,agent=False)[0].replace('\n',' / '))
print('person types it:',typed(p,'s-1','/se:cfg set process.with-person 2 --project --why "w"')); show()
print('in the middle of a text:',typed(p,'s-1','please do this: /se:cfg set process.with-person 1 --project --why "w"')); show()
print('in a wrapped message:',typed(p,'s-1','<cross-session-message from-session="x">\n/se:cfg set process.with-person 1 --project --why "w"\n</cross-session-message>')); show()
print('agent in the shell:',r.sh(SE+'cfg set process.with-person 1 --project --why w',p)[0][-330:]); show()
for t,i in(('Skill',{'skill':'se:cfg','args':'set process.with-person 1 --project --why w'}),('mcp__plugin_se_se__se_cfg_set',{'key':'process.with-person','value':'1','project':True,'why':'w'})): print('agent tool',t,r.pre(p,i,t))
print(r.sh('printf "module m\\n\\ngo 1.24\\n" > go.mod; printf "package m\\n\\n// A is a.\\nfunc A() int { return 1 }\\n" > a.go; git add -A; git commit -qm c; '+SE+'check --all',p,agent=False)[0][:900])
r.stop()
