import sys; sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from a import *
import random,re,collections,shutil
ver,other=sys.argv[1],(sys.argv[2] if len(sys.argv)>2 else None)
r=mk(ver,'s'); ps=[r.project() for _ in range(3)]
CM=['status','status services','next','note add n%d','status notes','cfg get prose.ste','id task 1','status problems','cockpit','help hub','cfg set --chat prose.ste off']
H=collections.Counter(); ex={}; mx={}; stop=False; phase='start'; L=threading.Lock()
def norm(o): return re.sub(r'\d+','N',re.sub(r'n-[0-9a-f]+|/tmp\S+|nats://\S+','X',o))[:170]
def client(i):
    n=0
    while not stop:
        c=random.choice(CM); n+=1
        if '%d' in c: c=c%(i*1000+n)
        ph=phase; t=time.time(); o,code=r.sh('"$HOME/.se/bin/se" '+c,random.choice(ps),agent=False,t=60); d=time.time()-t
        k=c.split()[0]
        with L:
            if code not in(0,2) or 'refused' in o or 'panic' in o:
                H[(ph,k,code,norm(o))]+=1; ex.setdefault((ph,k,code,norm(o)),o[:600])
            H[(ph,'ok' if code==0 else 'code%d'%code)]+=1
            mx[ph]=max(mx.get(ph,(0,'')),(round(d,1),c))
def hooks(i):
    n=0
    while not stop:
        ph=phase; t=time.time(); a=r.pre(random.choice(ps),'git push --force origin main'); d=time.time()-t
        with L: H[(ph,'hook',a[0],norm(a[1]) if a[0]!='deny' else '')]+=1; mx[ph+' hook']=max(mx.get(ph+' hook',(0,'')),(round(d,1),''))
        time.sleep(.05)
# an mcp session open the whole time
T=[threading.Thread(target=client,args=(i,)) for i in range(8)]+[threading.Thread(target=hooks,args=(i,)) for i in range(2)]
[t.start() for t in T]
def ph(x): 
    global phase; phase=x; print('phase',x,flush=True)
time.sleep(12)
ph('kill hub')
for _ in range(5):
    for q,c in procs(r,'se-hub'): os.kill(q,9)
    time.sleep(3)
ph('settle1'); time.sleep(5)
ph('kill host')
for _ in range(2):
    for q,c in procs(r,'se modules '):
        if 'judge' not in c: os.kill(q,9)
    time.sleep(5)
ph('settle2'); time.sleep(4)
ph('kill all')
for _ in range(2):
    for q,c in procs(r,'se modules ')+procs(r,'se-hub'): 
        try: os.kill(q,9)
        except OSError: pass
    time.sleep(5)
ph('term hub')
for _ in range(2):
    for q,c in procs(r,'se-hub'): os.kill(q,15)
    time.sleep(4)
ph('update')
for n in range(3):
    for b in ('se','se-hub'):
        src=f'{S}/bin/{other or ver}/{b}'; d=f'{r.d}/home/.se/bin/{b}'
        shutil.copy(src,d+'.t'); open(d+'.t','ab').write(b'x'*(n+1)); os.rename(d+'.t',d)
    time.sleep(8)
ph('settle3'); time.sleep(6)
stop=True; [t.join() for t in T]
print('procs',procs(r))
for k,v in sorted(H.items(),key=str): print(v,k)
print('max',mx)
for q,c in procs(r): os.kill(q,15)
time.sleep(6); print('left',procs(r))
fs=glob.glob(r.d+'/race/*'); print('race files',len(fs))
