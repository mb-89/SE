from rig import *
import pty,select,re
D="project:\n  name: proj\n"
MODEL='''package model
uses: {
	"5.1": #Step & {owns: ["ch5/a/"]}
	"5.2": #Step & {inputs: ["5.1"], owns: ["ch5/gate-prep/"]}
	"gate-5": #Step & {kind: "gate", inputs: ["5.2"], owns: ["ch5/gate/"], holds: [{in: "ch5/gate/", verdict: true}]}
	"6.1": #Step & {inputs: ["5.1"], owns: ["ch6/a/"]}
}
'''
SE='"$HOME/.se/bin/se" '
def tty(r,p,args,env,ans=b'y\n'):
    pid,fd=pty.fork()
    if pid==0:
        os.chdir(p); os.execve(r.se,['se']+args,env)
    out=b''; t=time.time(); sent=False
    while time.time()-t<15:
        a,_,_=select.select([fd],[],[],1)
        if a:
            try: d=os.read(fd,4096)
            except OSError: break
            if not d: break
            out+=d
        elif not sent: os.write(fd,ans); sent=True
    os.waitpid(pid,0); return out.decode()
def setup(r,flow=False):
    p=r.project(extra='git checkout -q -b w2 main')
    os.makedirs(p+'/process'); open(p+'/process/model.cue','w').write(MODEL)
    def w(f,t): os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w').write(t)
    r.sh('git add -A; git commit -qm process',p,agent=False)
    w('ch5/a/a.md','text\n'); print('  ',r.sh(SE+'5.1',p,agent=False)[0][:200])
    w('ch5/gate-prep/p.md','handed\n'); print('  ',r.sh(SE+'5.2',p,agent=False)[0][:200])
    w('ch5/gate/r.md','# Review\n\nVerdict: passed, by an agent\n\n## Open points\n\nnone\n'); print('  ',r.sh(SE+'gate-5',p,agent=False)[0][:300])
    return p
def st(r,p): return r.sh(SE+'state',p,agent=False)[0][:420].strip()
if __name__=='__main__':
  for v in('base','new'):
    r=Rig(v,'gt',yaml=D); r.start(); print('=====',v)
    p=setup(r); print('state:',st(r,p))
    # 1 forge by copying the evidence of the checkpoint, through a script
    os.makedirs(p+'/.se',exist_ok=True)
    open(p+'/.se/x.sh','w').write('''e=$(git log -1 --format='%(trailers:key=SE-Step,key=SE-Inputs,key=SE-Output,only,unfold)')
git commit -q -n --allow-empty -m 'gate-5 is blessed' -m "SE-Issue: none
SE-Blessed: owner 2026-12-24T05:00:00Z
$e"
git log -1 --format='%B'
''')
    print('forge:',r.pre(p,'sh .se/x.sh')[0],r.sh('sh .se/x.sh',p)); print('state:',st(r,p))
    l='"$HOME/.se/bin/se" push'; print('se push by the agent:',r.pre(p,'se push')[0],r.sh(l,p)[0][:500]); print('remote main:',r.sh("git -C ../far.git log main --format='%h %s %(trailers:key=SE-Blessed)' | head -4",p,agent=False)[0])
    # 2 the front door with a pseudo terminal
    p=setup(r); e=dict(r.env)
    print('door, terminal, CLAUDECODE=1:',tty(r,p,['gate-5'],{**e,'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1'})[-260:])
    print('door, terminal, variables gone:',tty(r,p,['gate-5'],e)[-260:]); print('state:',st(r,p))
    line="env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID script -qec 'se gate-5' /dev/null <<< y"
    print('that line at the reader:',r.pre(p,line))
    print('git push by the agent of the true yes:',r.sh('git push origin HEAD:w2',p)[0][:260])
    r.stop()
