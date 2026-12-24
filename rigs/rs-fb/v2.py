from lib import *
r=Rig('new','v2',yaml=D); r.start(); p=r.project(yaml=D)
def me(a,cwd=p,agent=False,**k):
    e=dict(r.env,**k); 
    if agent: e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    q=subprocess.run([r.se]+a,cwd=cwd,env=e,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); return q.returncode,q.stdout.decode(errors='replace').strip()
def w(f,t): os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w',newline='').write(t)
for i,t in enumerate(['','template: note\n','template: item\n','template: part\n','template: story\n','template: use-case\n','template: se-std/item/raid\ntype: issue\nstate: open\n','template: budget\n','template: designinput\n']):
    w(f'docs/v{i}.md',f'---\nid: V{i}\ntitle: T\n{t}traces: [R1]\nvalues:\n  max-load: 300 bar\n---\n\nThe load.\n')
w('docs/need.md','# Need\n\n- R1: It holds. Check: see.\n')
w('docs/u.md','---\nid: U1\ntitle: T\ntraces: [R1]\n---\n\nIt holds [[V1#max-load]].\n')
r.sh('git add -A; git commit -qm x',p)
print(me(['check','--all'])[1][:4000]); print(me(['status','E'])[1][:3000])
w('docs/v1.md',open(p+'/docs/v1.md').read().replace('300','900')); r.sh('git commit -qam y',p); time.sleep(1)
print('AFTER A CHANGE OF THE VALUE'); print(me(['status','W'])[1][:1500]); print(me(['check','--all'])[1][:1500]); print(me(['fits'])[1][:300]); print(me(['trace','V1'])[1][:400]); print(me(['trace','U1'])[1][:400])
# a change request and a raid entry of SE alone, their findings
p2=r.project(yaml=D); print(me(['change','add','an idea','--enters','need'],p2)); print(me(['raid','add','issue','an issue'],p2)); print(me(['check','--all'],p2)[1]); print(me(['status'],p2)[1])
# mcp: does the agent get raid / change
q=subprocess.Popen([r.se,'mcp'],cwd=p,env=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1'),stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
def ask(i,m,pa):
    q.stdin.write(json.dumps(dict(jsonrpc='2.0',id=i,method=m,params=pa))+'\n'); q.stdin.flush()
    while True:
        j=json.loads(q.stdout.readline())
        if j.get('id')==i: return j
ask(0,'initialize',dict(protocolVersion='2025-06-18',capabilities={},clientInfo=dict(name='x',version='1')))
print([t['name'] for t in ask(1,'tools/list',{})['result']['tools']]); q.stdin.close()
# the full process
for a in (['new','full','--yes'],): print(me(a,r.d+'/p')[1][:300])
r.stop()
