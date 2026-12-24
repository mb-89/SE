from lib import *
v,how=sys.argv[1:]
r,p=mk(v,'t2'+how)
if how=='noses': print('end',r.post(p,'SessionEnd','',{})[:100]); time.sleep(.5)
if how=='noses':
    last=0
    for k in range(4): h=waithub(r,p,last); assert h,k; time.sleep(1); os.kill(h,9); last=h
    time.sleep(2.5); print(how,'left',ps(r)); r.stop(); sys.exit()
last=waiting(r,p); W=ps(r); print(v,how,'waiting',W,flush=True)
t0=time.time()
if how=='cpu':
    c0=sum(x[3] for x in W); time.sleep(40); W=ps(r); print('ticks (10ms) in 40 s idle',sum(x[3] for x in W)-c0,W)
    print(timeline(r,p,40,'deny'))
if how=='term':
    for x in W: os.kill(x[0],15)
    time.sleep(1); print('after TERM',ps(r)); print(timeline(r,p,3))
if how=='gone':
    shutil.rmtree(r.d+'/home/.se/bin'); 
    while ps(r) and time.time()-t0<70: time.sleep(.1)
    print('ended after',round(time.time()-t0,1),ps(r),glob.glob(r.d+'/run/**',recursive=True))
if how=='swap':
    for b in('se','se-hub','se-hook'):
        t=r.d+'/home/.se/bin/'+b; shutil.copy(t,t+'.n'); open(t+'.n','ab').write(b'x'); os.rename(t+'.n',t)
    print(timeline(r,p,75,'deny'),ps(r))
if how=='broken':
    for b in('se-hub',) if v=='A' else ('se',):
        t=r.d+'/home/.se/bin/'+b; os.rename(t,t+'.good'); open(t,'w').write('garbage'); os.chmod(t,0o755)
    ticks=[];
    for i in range(30):
        time.sleep(5); ticks.append(sum(x[3] for x in ps(r)))
    print('cpu ticks each 5s',ticks,ps(r)); 
    os.rename(t+'.good',t); print('file whole again',timeline(r,p,75,'deny'))
r.stop(); time.sleep(1.5); print('left',ps(r))
