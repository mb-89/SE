"""An open session outlasts an update of SE: its MCP server goes on with the new build, says that the tools changed, and gives them.

python3 -I walk-update.py <folder of build A> <folder of build B>   each has the programs se and se-hook, and the lists of tools differ
It ends with 1 where a line says BROKEN.
"""
import subprocess,json,os,shutil,tempfile,time,select,sys
broken=[]
def must(what,ok):
    print(what+':','ok' if ok else 'BROKEN')
    if not ok: broken.append(what)
W=tempfile.mkdtemp(prefix='se-walk-')
for d in ('home','hub','inst'): os.makedirs(W+'/'+d)
A,B=sys.argv[1:3]
env=dict(os.environ,HOME=W+'/home',SE_HUB_DIR=W+'/hub',SE_HUB_IDLE='20s',XDG_STATE_HOME=W+'/home/.state')
for k in list(env):
    if k.startswith('CLAUDE') : del env[k]
def put(src):
    for n in ('se','se-hook'):
        shutil.copy(f'{src}/{n}',W+'/inst/new'); os.chmod(W+'/inst/new',0o755); os.rename(W+'/inst/new',W+'/inst/'+n)
put(A)
for k,v in (('user.name','t'),('user.email','t@example.invalid'),('init.defaultBranch','main')): subprocess.run(['git','config','--global',k,v],env=env)
subprocess.run([W+'/inst/se','new','demo'],cwd=W,env=env,capture_output=True)
p=subprocess.Popen([W+'/inst/se','mcp'],cwd=W+'/demo',env=env,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=open(W+'/err','w'))
buf=b''
def lines(t):
    global buf
    end=time.time()+t; out=[]
    while time.time()<end:
        if select.select([p.stdout],[],[],0.1)[0]:
            d=os.read(p.stdout.fileno(),1<<20)
            if not d: out.append('EOF'); break
            buf+=d
            while b'\n' in buf:
                l,buf=buf.split(b'\n',1); out.append(json.loads(l))
    return out
def ask(id,m,params=None,t=15):
    p.stdin.write((json.dumps({'jsonrpc':'2.0','id':id,'method':m,'params':params or {}})+'\n').encode()); p.stdin.flush()
    end=time.time()+t; seen=[]
    while time.time()<end:
        for x in lines(0.2):
            if isinstance(x,dict) and x.get('id')==id: return x,seen
            seen.append(x)
            if x=='EOF': return None,seen
    return None,seen
def tools(id):
    x,seen=ask(id,'tools/list'); return (sorted(t['name'] for t in x['result']['tools']) if x and 'result' in x else x), [s if s=='EOF' else s.get('method') for s in seen]
x,_=ask(1,'initialize',{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'t','version':'1'}}); print('start',x['result']['serverInfo'],x['result']['capabilities'])
p.stdin.write(b'{"jsonrpc":"2.0","method":"notifications/initialized"}\n'); p.stdin.flush()
a,_=tools(2); print('tools of the old one',len(a))
put(B); said=[s if s=='EOF' else s.get('method') for s in lines(8)]
must('the open session says that its tools changed','notifications/tools/list_changed' in said)
b,_=tools(3); print('new',sorted(set(b or [])-set(a)),'gone',sorted(set(a)-set(b or [])))
must('it gives the tools of the new build',bool(b) and b!=a)
x,_=ask(4,'tools/call',{'name':'se_help','arguments':{'question':'push'}})
must('a call works after the update',bool(x) and 'result' in x and not x['result'].get('isError'))
put(A); lines(8); c,_=tools(5); must('back on the first build it gives the first tools',c==a)
p.stdin.close(); must('it ends with the session',p.wait(10)==0)
sys.exit(1 if broken else 0)
