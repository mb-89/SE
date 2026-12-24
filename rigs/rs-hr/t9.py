from lib import *
v=sys.argv[1]; r,p=mk(v,'t9')
def size(): return {x:(int(subprocess.run(['du','-sk',r.d+'/'+x],capture_output=True,text=True).stdout.split()[0]),sum(len(f) for _,_,f in os.walk(r.d+'/'+x))) for x in('run','state','cache','tmp','cfg')}
a=size(); last=0; T=time.time(); ks=[]; bad=[]
while len(ks)<40:
    h=waithub(r,p,last,15)
    if not h: print('NO HUB after',len(ks)); break
    k,b=r.pre(p,F); k=key(k,b)
    if k.startswith('err') and 'refused' not in k: bad.append((len(ks),k))
    os.kill(h,9); last=h; ks.append(round(time.time()-T,1))
    e=time.time()+.4
    while time.time()<e:
        k,b=r.pre(p,F); k=key(k,b)
        if k.startswith('err') and 'refused' not in k: bad.append((len(ks),k))
print(v,'crashes',len(ks),'in',ks[-1],'s; files before',a,'after',size()); print('lost',bad[:10],len(bad)); print(len(ps(r)),r.port==port(r)); r.stop(); time.sleep(1); r.stop()
