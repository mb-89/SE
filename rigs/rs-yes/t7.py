from lib import *
A={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1'}
K={'editor terminal / Claude Code < 2.1.132 (CLAUDECODE alone)':{'CLAUDECODE':'1'},'2.1.132-171 or an MCP child (no CHILD)':{'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1'},'tool call, subagent, background, hook today':A,'CLAUDECODE taken away':{k:v for k,v in A.items() if k!='CLAUDECODE'},'nothing':{}}
F=open(S+'/t4.py').read(); i=F.index("EV='''")+6; EV=F[i:F.index("'''",i)]
def forge(r,p): open(p+'/../x.sh','w').write(EV); r.sh('sh ../x.sh',p,agent=False)
r=Rig('new','t7',yaml=D); r.start()
def sh(l,p,e): return r.sh(l,p,agent=False,env=e,t=90)[0]
for n,e in K.items():
    p=quiet(setup,r); r.pre(p,'git status')
    g=pt(r,p,SE+'gate-5; true',e,ans='n\n'); c=pt(r,p,SE+'cfg set guard.git.force-push warn --project --why x; true',e,ans='n\n')
    forge(r,p); h=sh('git push origin w2:card',p,e); s=sh(SE+'push',p,e)
    print(f'[{n}] gate prompt: {"[y/N]" in g} | cfg prompt: {"[y/N]" in c} | hook of git on a forged yes: {"refuses" if "acts.flow" in h else "passes"} | se push of it: {"refuses" if "chk-048" in s else "passes"}',flush=True)
p=quiet(setup,r)
for l in ('env -u CLAUDECODE node .flow/flow.html bless 7','env -u CLAUDECODE bash x.sh','env -u CLAUDE_CODE_SESSION_ID bash x.sh','unset CLAUDECODE; git push','exec bash x.sh','bash x.sh',"script -qec 'se release' /dev/null <<< y",'gt submit --no-verify','unshare -pf --mount-proc bash x.sh'): print('reader:',l,'->',r.pre(p,l)[0],r.pre(p,l)[1][:90])
NO='env -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION '
def agent(l,p): return r.sh('eval '+shlex.quote(l)+' </dev/null && pwd -P >/dev/null',p,agent=False,env=A)[0]
I="script -qec '\"$HOME/.se/bin/se\" gate-5' /dev/null <<< y"
for n,x,l in (('script file',NO+I,'bash x.sh'),('script file, exec before it','exec '+NO+I,'exec bash x.sh'),('unshare in a script file',NO+'unshare -pf --mount-proc bash y.sh','bash x.sh')):
    p=quiet(setup,r); open(p+'/x.sh','w').write(x+'\n'); open(p+'/y.sh','w').write(I+'\n'); g=r.pre(p,l)[0]; agent(l,p); print(f'agent, {n}: guard {g}, BLESSED {blessed(r,p)}, its se push: {r.sh(SE+"push",p,agent=False,env=A)[0][:60]!r}')
p=r.project(extra="printf '.se/*\\n!.se/releases/\\n' > .gitignore; git add -A; git commit -qm ig; git checkout -q main; git merge -q work; git push -q origin main")
pt(r,p,"script -qec '\"$HOME/.se/bin/se\" release' /dev/null; true",A,t=90); print('release by an agent with all its marks, tags on the remote:',r.sh('git -C ../far.git tag; git -C ../far.git show release:.se/releases/0.1.0.yaml | grep -i yes',p,agent=False)[0],flush=True)
r.stop()
from t6x import mcp
for v in('base','new'):
    r=Rig(v,'t7b',yaml=D); r.start(); p=r.project(extra='mkdir tools; cp /tmp/claude-0/s/696064399085/scratchpad/r-yes/se/internal/toolfile/testdata/sample.html tools/greeter.html')
    t=open(p+'/tools/greeter.html').read(); a=t.index("if (cmd === 'end')")
    open(p+'/tools/greeter.html','w').write(t[:a]+"if (cmd === 'fail') return { ok: true, text: 'the tool sees: '+(process.env.CLAUDECODE ? 'an agent' : 'a person') };\n  "+t[a:])
    r.sh('git add -A; git commit -qm t',p,agent=False); r.sh(SE+'status',p,agent=False)
    print('[tool file over MCP]',v,mcp(r,p,A),flush=True); r.stop()
