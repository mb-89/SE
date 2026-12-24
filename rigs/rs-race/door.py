import sys
R='/tmp/claude-0/s/696064399085/scratchpad/rs-race'
sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
import rig; rig.S=R
from a import *
r=mk('race','d'); r.env['GORACE']=f'log_path={r.d}/race/r halt_on_error=0'
p=r.project()
def look(w):
    t0=time.time()
    while time.time()-t0<40:
        a=r.pre(p,'git push --force origin main')
        if a[0]=='deny': break
        time.sleep(.3)
    j=json.load(open(r.d+'/cfg/se/hook.json')); print(w,a[0],a[1][:90],round(time.time()-t0,1),'port same',j['port']==r.port,[c[-40:] for _,c in procs(r)],flush=True)
print(r.sh('"$HOME/.se/bin/se" next',p)[1]); look('start')
for n,(w,s) in enumerate((('se modules ',9),('se-hub',9),('se modules ',15),('se-hub',15),('se modules ',9),('se-hub',9))):
    for q,c in procs(r,w): os.kill(q,s)
    time.sleep(3); o=r.sh('"$HOME/.se/bin/se" next',p); print(o[1],o[0][:150].replace('\n',' ')); look(f'{w} {s}')
r.stop(); time.sleep(5); print(procs(r),len(glob.glob(r.d+'/race/*')))
print(os.popen(f'find {r.d} -name "*.log*" -o -name "*.jsonl" | head; tail -c 1500 {r.d}/state/se/*.log').read())
