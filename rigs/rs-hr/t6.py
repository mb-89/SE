from lib import *
# kill the new hub d ms after its process appears; does a hub ever come back (window 6 s)?
v=sys.argv[1]
def hubproc(r): return [x[0] for x in ps(r) if x[1]=='se-hub' or x[2].strip()=='hub']
for d in (0,.02,.05,.1,.15,.2,.3,.4,.6):
    r,p=mk(v,'t6'); old=hubproc(r)[0]; os.kill(old,9); n=0; t=time.time()
    while time.time()-t<5:
        q=[x for x in hubproc(r) if x!=old]
        if q: time.sleep(d); os.kill(q[0],9); n=1; break
    time.sleep(.3); a=ps(r); tl=timeline(r,p,12,'deny')
    print(v,'killed',d,'s after its start:',tl[-1][0],'after',tl[-1][1],'left then',[x[2][:20] for x in a],flush=True); r.stop(); time.sleep(1); r.stop()
