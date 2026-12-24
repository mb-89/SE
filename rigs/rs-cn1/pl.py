import sys; sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from a import *
r=mk('planted','p'); p=r.start()
T=[threading.Thread(target=lambda: [r.sh('"$HOME/.se/bin/se" next',p,agent=False) for _ in range(4)]) for _ in range(6)]; [t.start() for t in T]; [t.join() for t in T]
r.stop(); time.sleep(7); f=glob.glob(r.d+'/race/*'); print(len(f)); print(open(f[0]).read()[:700] if f else 'none')
