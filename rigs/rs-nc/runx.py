from lib import *
import threading
v,how=sys.argv[1:3]; r,p=mk(v,'rx'+how); q=r.project(); word(r,q); time.sleep(1.5)
e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
r.sh('"$HOME/.se/bin/se" note add keepme',p)
m=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL)
def say(d): m.stdin.write((json.dumps(d)+'\n').encode()); m.stdin.flush(); return m.stdout.readline().decode()[:200]
say({'jsonrpc':'2.0','id':1,'method':'initialize','params':{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'x','version':'1'}}})
N=[5]
def tool(): N[0]+=1; return say({'jsonrpc':'2.0','id':N[0],'method':'tools/call','params':{'name':'se_next','arguments':{}}})
print('mcp',tool()); print('tree',[x[len(r.d):] for x in glob.glob(r.d+'/run/**',recursive=True)])
h=hub(r); print('hub',h,[x[:2] for x in ps(r)],'port',port(r))
def show(n): print(n,timeline(r,p,8)); print('  q',word(r,q),'hubs',[x[0] for x in ps(r) if x[1]=='se-hub'],'standing',hub(r),'port',port(r)==r.port)
if how=='rt': shutil.rmtree(r.d+'/run/se'); show('rm se'); print('mcp',tool()); print(r.sh('"$HOME/.se/bin/se" status notes',p,agent=False)); shutil.rmtree(r.d+'/run/se'); show('rm se again'); 
if how=='race': # clients at the very moment
    shutil.rmtree(r.d+'/run/se'); out=[]
    T=[threading.Thread(target=lambda:out.append(r.sh('"$HOME/.se/bin/se" status notes',p,agent=False))) for _ in range(6)]; [t.start() for t in T]; [t.join() for t in T]; print([(o[1],o[0][:80]) for o in out]); show('race'); print(timeline(r,p,60,'deny'),port(r)==r.port)
if how=='parent': shutil.rmtree(r.d+'/run'); show('rm run'); print(r.sh('"$HOME/.se/bin/se" status notes',p,agent=False)); os.makedirs(r.d+'/run',mode=0o700,exist_ok=True); show('run back')
if how=='file': os.remove(glob.glob(r.d+'/run/**/hub.json',recursive=True)[0]); show('rm hub.json')
if how=='mv': os.rename(r.d+'/run/se',r.d+'/run/old'); show('mv')
if how=='ro':  # the folder goes and a file stands in its place, then is right again
    shutil.rmtree(r.d+'/run/se'); open(r.d+'/run/se','w').write('x'); show('file in place'); os.remove(r.d+'/run/se'); show('place free')
print('mcp',tool()); m.kill()
print(r.sh('"$HOME/.se/bin/se" status notes; "$HOME/.se/bin/se" status warnings',p,agent=False)[0][:900]); print([x[:3] for x in ps(r)])
r.stop(); time.sleep(2); print('left',ps(r)); r.stop(); shutil.rmtree(r.d,ignore_errors=True)
