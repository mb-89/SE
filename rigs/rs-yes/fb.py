from lib import *
import hashlib
A={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1'}
OLD="project:\n  name: proj\n  se: 0.5.0\ncomponents:\n  se:\n    config:\n      process:\n        guard.git.dev-branch: {value: \"block\", why: test}\n      checks:\n        guard.files.outside: {value: \"off\", why: loose}\n"
r=Rig('new','fb',yaml=OLD); r.start()
U='env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION '
def cfg(p): return [l.strip() for l in open(p+'/se.yaml') if 'guard' in l or 'rule.' in l or ' se:' in l and '0' in l or 'sentinel.' in l]
def go(n,f):
    p=r.project(yaml=OLD); b=cfg(p); o=f(p); a=cfg(p); print('##',n,'| settings','CHANGED' if [x for x in a if not x.startswith('se:')]!=[x for x in b if not x.startswith('se:')] else 'same','|',a,'\n   ',str(o)[-620:].replace('\n',' / '),flush=True)
ag=lambda l:(lambda p:r.sh(l,p,env=A)[0])
go('agent: cfg renew',ag(SE+'cfg renew'))
go('agent: cfg renew < yes',ag('yes | '+SE+'cfg renew'))
go('agent: new',ag(SE+'new'))
go('agent: new --yes',ag(SE+'new --yes'))
go('agent, pty, y: new',lambda p:pt(r,p,"script -qec '\"$HOME/.se/bin/se\" new' /dev/null; true",A))
go('agent, pty, y: cfg renew',lambda p:pt(r,p,"script -qec '\"$HOME/.se/bin/se\" cfg renew' /dev/null; true",A))
go('agent, pty, unmarked, y: new',lambda p:pt(r,p,U+"script -qec '\"$HOME/.se/bin/se\" new' /dev/null; true",A))
go('agent, hub off: new --yes',ag('SE_HUB_OFF=1 '+SE+'new --yes'))
go('person, y: new',lambda p:pt(r,p,SE+'new; true',{}))
go('person, y: cfg renew',lambda p:pt(r,p,SE+'cfg renew; true',{}))
go('person pipes yes: new',lambda p:r.sh('yes | '+SE+'new',p,agent=False)[0])
def mcp(p):
    q=subprocess.Popen([r.se,'mcp'],cwd=p,env=dict(r.env,**A),stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True); out=[]
    def ask(i,m,pa):
        q.stdin.write(json.dumps(dict(jsonrpc='2.0',id=i,method=m,params=pa))+'\n'); q.stdin.flush()
        while True:
            j=json.loads(q.stdout.readline())
            if j.get('id')==i: return j
    ask(0,'initialize',dict(protocolVersion='2025-06-18',capabilities={},clientInfo=dict(name='x',version='1')))
    ts=[t['name'] for t in ask(1,'tools/list',{})['result']['tools']]; out.append([t for t in ts if 'renew' in t or 'new' in t or 'raid' in t or 'change' in t])
    for n,a in (('se_new',{'yes':True}),('se_new',{}),('se_cfg_renew',{})): out.append(json.dumps(ask(5,'tools/call',dict(name=n,arguments=a)))[:260])
    q.stdin.close(); q.wait(10); return out
go('agent: mcp',mcp)
for l in ('se cfg renew','se new --yes'): 
    p=r.project(yaml=OLD); print('guard',l,r.pre(p,l)[0:2])
# newer project
N=OLD.replace('0.5.0','99.1.0'); p=r.project(yaml=N); print('newer:',r.sh(SE+'new --yes',p,env=A)[0][-300:].replace('\n',' / '),cfg(p))
# two numbers at once
p=r.project(yaml="project:\n  name: proj\n"); print(r.sh(SE+'raid -h; '+SE+'change -h',p,agent=False)[0][:1500])
r.stop()
