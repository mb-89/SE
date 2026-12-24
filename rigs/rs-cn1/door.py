import sys; sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from a import *
r=mk(sys.argv[1],'d'); p=r.start(); print('port',r.port)
def st(n):
    print(n,r.pre(p,'git push --force origin main')[0],open(r.d+'/cfg/se/hook.json').read(),[ (q,c[-25:]) for q,c in procs(r)])
st('up')
for k in range(7):
    for q,c in procs(r,'se-hub'): os.kill(q,9)
    time.sleep(3); st('killed hub %d'%k)
    if k==3: time.sleep(40); st('waited')
print(r.sh('"$HOME/.se/bin/se" status problems',p,agent=False)[0]); st('status')
for k in range(4):
    for q,c in procs(r,' install clock'): os.kill(q,9)
    time.sleep(3); st('killed host %d'%k)
o=r.sh('"$HOME/.se/bin/se" status problems; "$HOME/.se/bin/se" next',p,agent=False); print(o[0][:1500])
for k in range(8): time.sleep(10); st('t+%d'%(k*10+10)); 
o=r.sh('"$HOME/.se/bin/se" status problems; "$HOME/.se/bin/se" next',p,agent=False); print(o[0][:1500])
r.stop(); time.sleep(3); print(procs(r))
