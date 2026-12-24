from lib import *
import threading
v,d,ns=sys.argv[1],sys.argv[2],int(sys.argv[3]); r,p=mk(v,'sl'); P=[p]+[r.project() for _ in range(6)]
for q in P: assert word(r,q)=='deny'
time.sleep(1); 
for q in P[:ns]: open(q+'/.slow','w').write(d)
os.kill(hub(r),9); T=time.time(); out={}
def f(q,delay):
    time.sleep(delay); l=[]
    while time.time()-T<16:
        s=time.time(); a,b=r.pre(q,F); k=key(a,b)
        if not l or l[-1][0]!=k: l.append([k,round(s-T,1),0,0])
        l[-1][2]+=1; l[-1][3]=max(l[-1][3],round(time.time()-s,2)); time.sleep(.05)
        if a=='pass' and k=='pass': print('SILENT',b)
    out[q]=l
th=[threading.Thread(target=f,args=(q,0 if i<4 else 4)) for i,q in enumerate(P)]; [t.start() for t in th]; [t.join() for t in th]
for i,q in enumerate(P): print(v,'slow' if i<ns else 'fast',out[q])
print(r.sh('"$HOME/.se/bin/se" status warnings; "$HOME/.se/bin/se" status critical',p,agent=False)[0][:1300])
r.stop(); time.sleep(2); r.stop(); time.sleep(1); r.stop(); shutil.rmtree(r.d,ignore_errors=True)
