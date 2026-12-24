import sys,time,os,signal,threading,json
sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from rig import *
def procs(r,sub=''):
    out=[]
    for d in glob.glob('/proc/[0-9]*'):
        try: x=os.readlink(d+'/exe'); c=open(d+'/cmdline').read().replace('\0',' ')
        except OSError: continue
        if x.startswith(r.d+'/home/.se/') and sub in c: out.append((int(d[6:]),c[-90:]))
    return out
def mk(ver,tag):
    r=Rig(ver,tag); os.makedirs(r.d+'/race',exist_ok=True)
    r.env['GORACE']=f'log_path={r.d}/race/r halt_on_error=0'
    return r
if __name__=='__main__':
    r=mk(sys.argv[1],'a')
    p=r.project()
    for c in ['status','status services','next','cfg get','note add x','status notes','help error hub.module.broken','cockpit','items requirements','hub','id take R 2']:
        t=time.time(); o,code=r.sh('"$HOME/.se/bin/se" '+c,p,agent=False); print('##',c,code,round(time.time()-t,2)); print(o[:1500])
    print(procs(r))
    print(os.popen(f'find {r.d} -name "*.json" -path "*run*" | head; ls -R {r.d}/run | head -40').read())
    r.stop()
