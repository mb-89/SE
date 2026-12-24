from lib import *
import threading,collections,random
# se status at random moments in the wait: hubs, hosts, port
v,n,cmd=sys.argv[1],int(sys.argv[2]),sys.argv[3]
r,p=mk(v,'t4'+cmd); random.seed(5); C=collections.Counter(); stop=[0]; T0=time.time(); odd=[]
def run():
    while not stop[0]:
        s=time.time(); a,b=r.pre(p,F); d=time.time()-s; k=key(a,b); C[k]+=1
        if k.startswith('err') and 'refused' not in k or d>1.5: odd.append((round(s-T0,2),round(d,2),k))
        time.sleep(.05)
th=threading.Thread(target=run); th.start()
last=0
for i in range(n):
    for k in range(4):
        h=waithub(r,p,last,20)
        if not h: break
        time.sleep(.4); os.kill(h,9); last=h
    if not h: print('NO HUB',i,ps(r)); break
    d=random.uniform(0,4.5); time.sleep(d); s=time.time()
    if cmd=='status': o,c=r.sh('"$HOME/.se/bin/se" status',p,agent=False,t=30)
    elif cmd=='two':
        o,c=r.sh('for i in 1 2 3; do "$HOME/.se/bin/se" status >/dev/null 2>&1 & done; wait',p,agent=False,t=30)
    elif cmd=='hook':
        o,c=r.sh('echo \'{"session_id":"s-1","cwd":"%s","hook_event_name":"SessionStart","source":"startup"}\' | "$HOME/.se/bin/se-hook" claude SessionStart'%p,p,agent=True,t=30)
    e=time.time()-s; h=waithub(r,p,last,10); time.sleep(3); P=ps(r)
    hubs=[x for x in P if x[1]=='se-hub' or x[2].strip()=='hub']; hosts=[x for x in P if 'install clock' in x[2] or 'modules checks' in x[2]]
    t=word(r,p); print(i,'wait',round(d,1),'cmd rc',c,round(e,1),'s hubs',len(hubs),'hosts',len(hosts),'port ok',port(r)==r.port,t,'' if c==0 else o[:200],flush=True)
    if not(len(hubs)==1 and len(hosts)==1 and t=='deny'): print('   ODD',P)
    last=0 if h!=last else last
    time.sleep(3.5)
stop[0]=1; th.join(); print(v,cmd,dict(C),'odd',odd[:20])
if 'st' in cmd: print(r.sh('"$HOME/.se/bin/se" status warnings',p,agent=False)[0][:600])
r.stop(); time.sleep(1.5); r.stop()
