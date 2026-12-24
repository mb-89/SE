import sys; sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
from a import *
r=Rig.__new__(Rig); r.d=S+'/s-newrace'; print('still there',procs(r))
r=mk('newrace','a'); p=r.start()
for q,c in procs(r): print(c[-30:],[x for x in open(f'/proc/{q}/environ').read().split('\0') if 'RACE' in x or 'SE_' in x])
r.stop()
t=time.time()
while procs(r) and time.time()-t<30: time.sleep(.1)
print('gone after',time.time()-t,procs(r))
