import sys,shutil,random,collections
R='/tmp/claude-0/s/696064399085/scratchpad/rs-race'
sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
import rig; rig.S=R
import a; from a import *
os.makedirs(R+'/bin/race',exist_ok=True)
for b in('se','se-hub','se-hook'):
    if not os.path.exists(f'{R}/bin/race/{b}'): os.rename(f'{R}/bin/{b}',f'{R}/bin/race/{b}')
r=mk('race','r'); r.env['GORACE']=f'log_path={r.d}/race/r halt_on_error=0 history_size=3'
ps=[r.project() for _ in range(3)]
for p in ps:
    for i in range(25):
        os.makedirs(f'{p}/docs/d{i%5}',exist_ok=True); open(f'{p}/docs/d{i%5}/t{i}.md','w').write(f'# T{i}\n\nThe text {i} shall utilise #12 in order to be read.\n\n- [REQ-{i:03}] The tool shall read.\n')
        open(f'{p}/docs/d{i%5}/m{i}.go','w').write(f'package d\n\nfunc F{i}() error {{ return nil }}\n')
Q='"$HOME/.se/bin/se" '
SAY={}
H=collections.Counter(); stop=False; L=threading.Lock()
CM=['status','status services','next','note add n%d','status notes','cfg get prose.ste','id task 1','status problems','cockpit','check','check --all','check --trace','items requirements','cfg set --chat prose.ste off','help hub']
GL=['echo %d >> a.txt','git add -A; git commit -qm c%d','git push -q origin HEAD:work','git checkout -q -B b%d','git status --short',Q+'push']
def note(k,o,c):
    with L:
        H[(k,c)]+=1
        if 'panic' in str(o) or 'DATA RACE' in str(o): print('!!',k,str(o)[:1500],flush=True)
def client(i):
    n=0
    while not stop:
        n+=1; g=random.random()<.35; c=random.choice(GL if g else CM)
        if '%d' in c: c=c%(i*1000+n)
        o,k=r.sh(c if g else Q+c,random.choice(ps),agent=random.random()<.5,t=120); note('echo' if c[0]=='e' else c.split()[0]+' '+' '.join(c.split()[1:2]),o,k)
        if k==2 and c[:3] in('che','cfg','ite'): SAY.setdefault(c[:9],o[:300])
PO=[]
def port():
    try: j=json.load(open(r.d+'/cfg/se/hook.json'))['port']
    except Exception as e: note('hook.json does not read','',repr(e)[:40]); return r.port
    if not PO or PO[-1]!=j: PO.append(j); print('port',j,round(time.time()-t0),flush=True)
    return j
t0=time.time()
EV=['SessionStart','UserPromptSubmit','PreToolUse','PostToolUse','Stop']
def hooks(i):
    n=0
    while not stop:
        n+=1; p=random.choice(ps); cwd=random.choice([p,p+f'/docs/d{n%5}',p+'/docs',r.d]); f=f'{p}/docs/d{n%5}/t{n%25}.md'
        ev=random.choice(EV); tool,inp=random.choice([('Bash',{'command':random.choice(['git push --force origin main','ls','git status','cat a.txt','sed -i s/a/b/ a.txt'])}),('Write',{'file_path':f,'content':f'# T\n\nIn order to {n}\n'}),('Edit',{'file_path':f,'old_string':'read','new_string':'utilise'}),('Read',{'file_path':f})])
        if ev=='PostToolUse' and tool=='Write': open(f,'w').write(inp['content'])
        q={'session_id':f's-{i%3}','cwd':cwd,'hook_event_name':ev}
        if 'Tool' in ev: q.update(tool_name=tool,tool_input=inp,tool_use_id=f't{i}{n}',tool_response={'ok':1})
        if ev=='UserPromptSubmit': q['prompt']='/se:next' if n%2 else 'go on'
        if ev=='SessionStart': q['source']=random.choice(['startup','resume','compact'])
        z=urllib.request.Request(f'http://127.0.0.1:{port()}/hook/claude',json.dumps(q).encode(),{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json'})
        try: o=urllib.request.urlopen(z,timeout=60).read().decode(); note('hook '+ev,o,'ok')
        except Exception as e: note('hook '+ev,'',repr(e)[:60]); time.sleep(.5)
def mcp(i):
    while not stop:
        e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID=f's-{i}')
        m=subprocess.Popen([r.se,'mcp'],cwd=ps[i%3],env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
        try:
            def say(d): m.stdin.write((json.dumps(d)+'\n').encode()); m.stdin.flush()
            say({'jsonrpc':'2.0','id':1,'method':'initialize','params':{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'x','version':'1'}}}); m.stdout.readline()
            say({'jsonrpc':'2.0','method':'notifications/initialized'}); say({'jsonrpc':'2.0','id':2,'method':'tools/list'})
            for k in range(12): say({'jsonrpc':'2.0','id':10+k,'method':'tools/call','params':{'name':random.choice(['se_next','se_cfg_get','se_help','se_status']),'arguments':{}}})
            time.sleep(12); note('mcp','',m.poll())
        except Exception as x: note('mcp','',repr(x)[:50])
        try: m.stdin.close()
        except OSError: pass
        try: m.wait(15)
        except subprocess.TimeoutExpired: note('mcp','','no end'); m.kill()
        o=m.stdout.read().decode(errors='replace'); note('mcp out',o,m.returncode)
T=[threading.Thread(target=client,args=(i,)) for i in range(3)]+[threading.Thread(target=hooks,args=(i,)) for i in range(5)]+[threading.Thread(target=mcp,args=(i,)) for i in range(2)]
[t.start() for t in T]
D=float(sys.argv[1]); t0=time.time(); k=0
while time.time()-t0<D:
    time.sleep(45); k+=1; sig=[None,9,15][k%3]
    if sig:
        for q,c in procs(r,'se-hub' if k%2 else 'se modules '):
            try: os.kill(q,sig)
            except OSError: pass
    print(int(time.time()-t0),'race files',len(glob.glob(r.d+'/race/*')),sum(H.values()),flush=True)
stop=True; [t.join() for t in T]
for x in sorted(H.items(),key=str): print(x[1],x[0])
for q,c in procs(r):
    try: os.kill(q,15)
    except OSError: pass
time.sleep(10); print(SAY); print('left',procs(r)); r.stop()
for f in glob.glob(r.d+'/race/*'): print('=====',f); print(open(f).read()[:5000])
