from lib import *
v,n=sys.argv[1],int(sys.argv[2]); r,p=mk(v,'on'); ps_=[p]+[r.project() for _ in range(n-1)]
for q in ps_:
    for i in range(40):
        w=word(r,q)
        if w=='deny': break
        time.sleep(.5)
    else: print(q[-8:],w)
time.sleep(2)
for k in range(3):
    q=ps_[k]; os.kill(hub(r),9); T=time.time(); kinds={}
    while time.time()-T<20:
        a,b=r.pre(q,F); kinds[key(a,b)]=kinds.get(key(a,b),0)+1
        if a=='deny': break
        time.sleep(.02)
    print(v,n,'first verdict after',round(time.time()-T,2),kinds,flush=True); time.sleep(6)
r.stop(); time.sleep(2); r.stop(); shutil.rmtree(r.d,ignore_errors=True)
