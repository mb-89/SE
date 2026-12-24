from lib import *
import threading
v,n=sys.argv[1],int(sys.argv[2]); r,p=mk(v,'cr'); ps_=[p]+[r.project() for _ in range(n-1)]
for q in ps_: assert word(r,q)=='deny',q
time.sleep(1); 
def run(name,victims):
    last=hub(r); vic=victims(); T=time.time()
    for x in vic:
        try: os.kill(x,9)
        except OSError: pass
    out={}
    def f(q):
        l=[]
        while time.time()-T<8:
            s=time.time(); a,b=r.pre(q,F); l.append((round(s-T,2),key(a,b),round(time.time()-s,2),b[:160] if a=='pass' else ''))
        out[q]=l
    th=[threading.Thread(target=f,args=(q,)) for q in ps_]; [t.start() for t in th]; [t.join() for t in th]
    bad=[]
    for q,l in out.items():
        fd=[x for x in l if x[1]=='deny']; bad.append((q[-8:-5],[(x[0],x[1],x[2]) for x in l if x[1]!='deny'][:6],'first',fd[0][0]+fd[0][2] if fd else None,'mxwait',max(x[2] for x in l)))
        for x in l:
            if x[1]=='pass': print('  SILENT',q[-8:-5],x)
    print(v,name); [print('  ',b) for b in bad]
H=lambda sub:[x[0] for x in ps(r) if sub(x)]
print([x[:3] for x in ps(r)])
run('hub',lambda:[hub(r)]); time.sleep(3)
run('hub+all',lambda:H(lambda x:True)[:0] or [x[0] for x in ps(r)]) if 0 else None
run('hosts',lambda:H(lambda x:x[0]!=hub(r) and 'modules' in x[2]))
time.sleep(2); print(r.sh('"$HOME/.se/bin/se" status warnings',p,agent=False)[0][:1500]); print(ps(r))
r.stop(); time.sleep(2); r.stop(); shutil.rmtree(r.d,ignore_errors=True)
