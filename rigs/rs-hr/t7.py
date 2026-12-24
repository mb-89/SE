from lib import *
v,how=sys.argv[1:]
r,p=mk(v,'t7'+how)
if how=='mcp':
    e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1'); m=[subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL) for _ in range(3)]; time.sleep(1)
    waiting(r,p); print(v,timeline(r,p,75,'deny')); time.sleep(5); print(port(r)==r.port,ps(r)); [x.kill() for x in m]
if how=='hostkill':
    waiting(r,p); [os.kill(x[0],9) for x in ps(r)]; print(v,how,timeline(r,p,65,'deny'),ps(r)); s=time.time(); o,c=r.sh('"$HOME/.se/bin/se" status',p,agent=False); print('then se status',c,round(time.time()-s,1),timeline(r,p,10,'deny'))
if how=='store':
    # state store broken: each start of the hub fails at once
    H=[x for x in ps(r) if x[2].strip()=='hub' or x[1]=='se-hub'][0][0]
    d=[r.d+'/state/se/hub/jetstream']; print(d); os.kill(H,9)
    for x in d: shutil.rmtree(x); open(x,'w').write('x')
    seen=set(); t=time.time(); n=[]
    while time.time()-t<150:
        for x in ps(r):
            if x[0] not in seen: seen.add(x[0]); n.append((round(time.time()-t,1),x[1],x[2][:12]))
        time.sleep(.02)
    print(v,'starts',n,'left',ps(r)); 
    for x in d: os.remove(x)
    print('store whole again',timeline(r,p,70,'deny')); print(r.sh('"$HOME/.se/bin/se" status',p,agent=False)[0][:200])
if how=='termhub':
    H=[x for x in ps(r) if x[2].strip()=='hub' or x[1]=='se-hub'][0][0]; os.kill(H,15); time.sleep(1.5); print(v,'after TERM of the hub',ps(r))
if how=='many':
    ps2=[p]+[r.project() for _ in range(3)]
    for q in ps2: print(word(r,q))
    waiting(r,p); print(timeline(r,p,75,'deny')); print([word(r,q) for q in ps2],ps(r))
r.stop(); time.sleep(1.5); r.stop()
