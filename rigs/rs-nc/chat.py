from lib import *
v=sys.argv[1]; r,p=mk(v,'ch'); w=p; Q='"$HOME/.se/bin/se" '
e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
def mcp(name,args):
    m=subprocess.Popen([r.se,'mcp'],cwd=w,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL)
    ms=[{'jsonrpc':'2.0','id':1,'method':'initialize','params':{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'x','version':'1'}}},{'jsonrpc':'2.0','method':'notifications/initialized'},{'jsonrpc':'2.0','id':2,'method':'tools/call','params':{'name':name,'arguments':args}}]
    m.stdin.write(('\n'.join(map(json.dumps,ms))+'\n').encode()); m.stdin.flush(); m.stdout.readline(); o=m.stdout.readline().decode(); m.stdin.close(); m.wait(20); return o[:500]
r.post(p,'SessionStart','',{})

def post(d):
    q=urllib.request.Request(f'http://127.0.0.1:{r.port}/hook/claude',json.dumps({'session_id':'s-1','cwd':p,**d}).encode(),{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json'}); return urllib.request.urlopen(q,timeout=30).read().decode()[:500]
C='/se:cfg set tests.quiet 9 --why "x y"'
print('exp',post({'hook_event_name':'UserPromptExpansion','command_name':'se:cfg','expansion_type':'slash_command','command_source':'plugin','command_args':'set tests.quiet 9 --why "x y"','prompt':C})); print('sub',post({'hook_event_name':'UserPromptSubmit','prompt':C}));
print(mcp('se_cfg_set',{'key':'tests.quiet','value':'9','why':'x y'}))
print('claim',r.sh(Q+'id R',p,agent=False)[0][:200]);
G='cfg get tests.quiet'
print('before',r.sh(Q+G,p)); print(mcp('se_cfg_get',{'query':'tests.quiet'}))
os.rename(w,w+'-x'); time.sleep(float(sys.argv[2])); os.rename(w+'-x',w); time.sleep(3)
print('after',r.sh(Q+G,p)); print(mcp('se_cfg_get',{'query':'tests.quiet'})); print('claim',r.sh(Q+'id R',p,agent=False)[0][:200])
r.stop(); time.sleep(2); r.stop(); shutil.rmtree(r.d,ignore_errors=True)
