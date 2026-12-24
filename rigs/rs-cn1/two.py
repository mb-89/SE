import sys; sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from a import *
def sts(r): 
    try: return json.load(open(r.d+'/run/se/hub.json'))['pid']
    except Exception as e: return repr(e)[:40]
r=mk(sys.argv[1],'t'); p=r.project(); B=r.d+'/home/.se/bin/'
# 1: four hubs by hand at once, and 6 clients in the same moment, five rounds
for n in range(5):
    hs=[subprocess.Popen([B+'se-hub'],env=r.env,cwd=p,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT) for _ in range(4)]
    out=[None]*6
    def f(i): out[i]=r.sh('"$HOME/.se/bin/se" next',p,agent=False)
    T=[threading.Thread(target=f,args=(i,)) for i in range(6)]; [t.start() for t in T]; [t.join() for t in T]
    time.sleep(2)
    hub=[q for q,c in procs(r,'se-hub')]; codes=[h.poll() for h in hs]
    print('round',n,'hubs',hub,'standing',sts(r),'codes',codes,'clients',[(o[1],o[0][:60].replace('\n',' ')) for o in out if o[1]])
    for h in hs:
        if h.poll() is not None: 
            x=h.stdout.read().decode()
            if h.returncode!=4: print('  odd end',h.returncode,x[:300])
    for q in hub: os.kill(q,9 if n%2 else 15)
    for h in hs: h.wait()
    if n%2==0:
        for i in range(100):
            if not procs(r): break
            time.sleep(.1)
        else: print('left after TERM',procs(r))
r.stop(); time.sleep(4)
# 2: a lock folder that is gone and a broken standing file, book
sh=lambda c: r.sh('"$HOME/.se/bin/se" '+c,p,agent=False)
for name,txt in (('hub.json','{"url":"nats://127.0.0.1:1","pid":1,"admin":"x"}'),('hub.json','garbage'),('hub.json',''),('workspaces.json','garbage'),('workspaces.json','{"a":1}'),('hub.starting','x')):
    for q,c in procs(r): os.kill(q,9)
    time.sleep(1); open(f'{r.d}/run/se/{name}','w').write(txt); t=time.time(); o=sh('next'); print(name,repr(txt[:20]),o[1],round(time.time()-t,1),o[0][:120].replace('\n',' '),sts(r)==[q for q,c in procs(r,'se-hub')][0] if procs(r,'se-hub') else 'no hub')
r.stop(); time.sleep(6); print(procs(r), 'race',len(glob.glob(r.d+'/race/*')))
