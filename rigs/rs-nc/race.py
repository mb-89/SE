from lib import *
import threading
r=Rig('race','rc',yaml="project:\n  name: proj\n"); os.makedirs(r.d+'/race'); r.env['GORACE']=f'log_path={r.d}/race/r halt_on_error=0'
p=r.start(); P=[p]+[r.project() for _ in range(3)]; print([word(r,q) for q in P]); stop=False; Q='"$HOME/.se/bin/se" '
import random
def hooks():
    while not stop: r.pre(random.choice(P),random.choice([F,'ls'])); time.sleep(.02)
def cli():
    while not stop: r.sh(Q+random.choice(['status','next','status notes','note add x','check --all','status services']),random.choice(P),agent=False,t=60)
T=[threading.Thread(target=hooks) for _ in range(3)]+[threading.Thread(target=cli) for _ in range(2)]; [t.start() for t in T]
time.sleep(6); L=0
os.rename(P[3],P[3]+'-x')  # away for the whole time > 30 looks
for i in range(3):
    h=waithub(r,p,L); 
    if h: os.kill(h,9); L=h
    print('kill',h); time.sleep(9)
for x in ps(r):
    if 'modules' in x[2]: os.kill(x[0],9)
time.sleep(8); shutil.rmtree(r.d+'/run/se'); time.sleep(36); os.rename(P[3]+'-x',P[3]); time.sleep(6)
os.rename(P[2],P[2]+'-x'); time.sleep(3); os.rename(P[2]+'-x',P[2]); time.sleep(4)
h=hub(r); os.kill(h,19); time.sleep(2); os.kill(h,18); time.sleep(3)
stop=True; [t.join() for t in T]; print('end',[word(r,q) for q in P],[x[:2] for x in ps(r)])
r.stop(); time.sleep(5); r.stop(); time.sleep(2); r.stop()
fs=glob.glob(r.d+'/race/*'); print('race files',len(fs))
for f in fs: print(open(f).read()[:3500])
