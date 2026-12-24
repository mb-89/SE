import sys; sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from a import *
import select
a,b=sys.argv[1:3]
r=mk(a,'v'); p=r.project(); B=r.d+'/home/.se/bin/'
def run(ver,c):
    t=time.time(); o=r.sh(f'"{S}/bin/{ver}/se" '+c,p,agent=False); return o[1],round(time.time()-t,1),o[0][:230].replace('\n',' / ')
r.start()
print('hub is',a); hub0=procs(r,'se-hub')
for v in (a,b,a,b):
    for c in ('next','cfg get prose.sentence.level',"cfg set chk-010.level off",'status services','note add x','status problems','id D 1','help hub','status'): print(v,c,run(v,c))
print('same hub',hub0==procs(r,'se-hub'))
class Mcp:
    def __init__(s,path):
        s.p=subprocess.Popen([path,'mcp'],env=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1'),cwd=p,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=open(r.d+'/mcp.err','a')); s.n=0; s.buf=b''
        s.ask('initialize',{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'x','version':'1'}}); s.send({'jsonrpc':'2.0','method':'notifications/initialized'})
    def send(s,m): s.p.stdin.write(json.dumps(m).encode()+b'\n'); s.p.stdin.flush()
    def ask(s,m,q,t=40):
        s.n+=1; s.send({'jsonrpc':'2.0','id':s.n,'method':m,'params':q}); e=time.time()+t
        while time.time()<e:
            if b'\n' in s.buf:
                l,s.buf=s.buf.split(b'\n',1); j=json.loads(l)
                if j.get('id')==s.n: return j
                continue
            if select.select([s.p.stdout],[],[],1)[0]:
                x=os.read(s.p.stdout.fileno(),65536)
                if not x: return 'EOF'
                s.buf+=x
        return 'TIMEOUT'
m=Mcp(B+'se'); tl=m.ask('tools/list',{}); names=[t['name'] for t in tl['result']['tools']]; print(names)
def call(): t=time.time(); return str(m.ask('tools/call',{'name':names[[i for i,n in enumerate(names) if 'next' in n][0]],'arguments':{}}))[:170],round(time.time()-t,1)
print('mcp',call())
def up(v,extra=0):
    for x in ('se','se-hub','se-hook'):
        shutil.copy(f'{S}/bin/{v}/{x}',B+x+'.t')
        if extra: open(B+x+'.t','ab').write(b'x'*extra)
        os.rename(B+x+'.t',B+x)
run(a,'cfg set --chat x y')
for i,(v,x) in enumerate(((b,0),(a,3),(b,5))):
    up(v,x); 
    for k in range(6): print('update to',v,k,'mcp',call(),'hook',r.pre(p,'git push --force origin main')[0],'cli',r.sh('"$HOME/.se/bin/se" next',p,agent=False)[1]); time.sleep(.7)
print([open(f'/proc/{q}/cmdline').read()[-40:] for q,c in procs(r)], 'mcp alive',m.p.poll())
print(r.sh('"$HOME/.se/bin/se" status problems; "$HOME/.se/bin/se" status notes; "$HOME/.se/bin/se" cfg get chk-010.level',p,agent=False)[0][:900])
m.p.stdin.close(); print('mcp ends',m.p.wait(20)); r.stop(); time.sleep(6); print(procs(r),'race',len(glob.glob(r.d+'/race/*')))
