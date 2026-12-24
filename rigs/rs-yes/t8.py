from lib import *
import t6x
A={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1','CLAUDE_CODE_CHILD_SESSION':'1'}
for v in('new',):
    r=Rig(v,'t8',yaml=D); r.start(); p=r.project(extra='mkdir -p tools; cp /tmp/claude-0/s/696064399085/scratchpad/r-dn/se/internal/toolfile/testdata/sample.html tools/greeter.html')
    t=open(p+'/tools/greeter.html').read(); a=t.index("if (cmd === 'end')")
    open(p+'/tools/greeter.html','w').write(t[:a]+"if (cmd === 'fail') return { ok: true, text: 'the tool sees: '+(process.env.CLAUDECODE ? 'an agent' : 'a person') };\n  "+t[a:])
    import hashlib; h=hashlib.sha256(open(p+'/tools/greeter.html','rb').read()).hexdigest(); open(p+'/se.yaml','a').write(f'components:\n  greeter: {{source: tools/greeter.html, version: 1.2.0, sha256: {h}}}\n')
    r.sh('git add -A; git commit -qm t',p,agent=False); print(r.sh(SE+'tool -h; '+SE+'tool greeter fail',p,agent=False)[0][-300:])
    q=subprocess.Popen([r.se,'mcp'],cwd=p,env=dict(r.env,**A),stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
    def ask(i,m,pa):
        q.stdin.write(json.dumps(dict(jsonrpc='2.0',id=i,method=m,params=pa))+'\n'); q.stdin.flush()
        while True:
            j=json.loads(q.stdout.readline())
            if j.get('id')==i: return j
    ask(0,'initialize',dict(protocolVersion='2025-06-18',capabilities={},clientInfo=dict(name='x',version='1')))
    ts=ask(1,'tools/list',{})['result']['tools']; print(v,[t['name'] for t in ts])
    for n in [t['name'] for t in ts if 'greet' in t['name']]+['se_greeter_fail','greeter_fail','se_tool_greeter_fail']:
        print('  ',n,json.dumps(ask(5,'tools/call',dict(name=n,arguments={})))[:300])
    q.stdin.close(); q.wait(10); print(r.sh(SE+'tool greeter fail',p,agent=False,env=A)[0][-200:]); r.stop()
