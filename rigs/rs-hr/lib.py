from rig import *
import signal
def ps(r):
    out=[]
    for d in glob.glob('/proc/[0-9]*'):
        try: x=os.readlink(d+'/exe'); c=open(d+'/cmdline','rb').read().split(b'\0'); st=open(d+'/stat').read().rsplit(')',1)[1].split()
        except OSError: continue
        if x.startswith(r.d+'/home/'): out.append((int(d[6:]),x.split('/')[-1],b' '.join(c[1:]).decode()[-60:],int(st[11])+int(st[12]),st[0],int(st[1])))
    return sorted(out)
def hub(r):
    try: h=json.load(open(glob.glob(r.d+'/run/**/hub.json',recursive=True)[0]))
    except Exception: return 0
    p=h['Pid'] if 'Pid' in h else h.get('pid')
    try: os.kill(p,0); return p
    except OSError: return 0
F='git push --force origin main'
def word(r,p,t=20):
    a,b=r.pre(p,F); return a if a!='err' else 'err '+b[-45:]
def waithub(r,p,last,t=15):
    e=time.time()+t
    while time.time()<e:
        h=hub(r)
        if h and h!=last: return h
        time.sleep(.02)
    return 0
def key(a,b):
    a2='notchk' if 'not checked' in b or 'did not check' in b else a
    return a2 if a!='err' else 'err:'+('refused' if 'refused' in b else b[-40:])
def timeline(r,p,secs,until=None):
    out=[];t0=time.time();mx=0
    while time.time()-t0<secs:
        s=time.time(); a,b=r.pre(p,F); d=time.time()-s; mx=max(mx,d); k=key(a,b)
        if not out or out[-1][0]!=k: out.append([k,round(s-t0,1),0,0])
        out[-1][2]+=1; out[-1][3]=max(out[-1][3],round(d,2))
        if until and k==until: break
        time.sleep(.05)
    return out
def waiting(r,p):
    last=0
    for k in range(4):
        h=waithub(r,p,last); assert h,('no hub',k)
        e=time.time()+15
        while word(r,p)!='deny' and time.time()<e: time.sleep(.05)
        time.sleep(.3); os.kill(h,9); last=h
    time.sleep(.5); return last
def mk(v,tag): 
    r=Rig(v,tag,yaml="project:\n  name: proj\n"); p=r.start(); time.sleep(1.5); return r,p
def port(r): return json.load(open(r.d+'/cfg/se/hook.json'))['port']
