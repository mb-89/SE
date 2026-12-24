import json,subprocess,time
def mcp(r,p,env):
    q=subprocess.Popen([r.se,'mcp'],cwd=p,env=dict(r.env,**env),stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
    def say(m): q.stdin.write(json.dumps(dict(jsonrpc='2.0',**m))+'\n'); q.stdin.flush()
    def get(i):
        while True:
            j=json.loads(q.stdout.readline())
            if j.get('id')==i: return j
    say(dict(id=0,method='initialize',params=dict(protocolVersion='2025-06-18',capabilities={},clientInfo=dict(name='x',version='1')))); get(0); say(dict(method='notifications/initialized'))
    say(dict(id=1,method='tools/list')); ts=[t for t in get(1)['result']['tools'] if 'greeter' in t['name'] or 'tool' in t['name']]
    out=[t['name'] for t in ts]
    for t in ts:
        pr=t['inputSchema'].get('properties',{}); out.append(str(list(pr)))
        for a in ({'command':'fail'},{'args':'fail'},{'args':['fail']},{}):
            if set(a)<=set(pr) or not a: say(dict(id=2,method='tools/call',params=dict(name=t['name'],arguments=a))); out.append(json.dumps(get(2).get('result'))[:200])
    q.stdin.close(); q.wait(10); return out
