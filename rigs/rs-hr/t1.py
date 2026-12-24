from lib import *
v=sys.argv[1]
r=Rig(v,'t1',yaml="project:\n  name: proj\n"); p=r.start(); time.sleep(2)
print(v,ps(r),'port',r.port,flush=True); last=0
for k in range(5):
    h=waithub(r,p,last); 
    if not h: print('no hub'); break
    os.kill(h,9); last=h
    if k==0 or k==3: s=time.time()
    print('kill',k+1,timeline(r,p,75,'deny'),[x[:3] for x in ps(r)],flush=True)
    time.sleep(1)
print('port now',json.load(open(r.d+'/cfg/se/hook.json'))['port'],r.port)
r.stop(); time.sleep(2); print('left',ps(r))
