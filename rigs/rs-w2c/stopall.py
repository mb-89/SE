from w import *
import signal
for d in glob.glob('/proc/[0-9]*'):
    try: c=open(d+'/cmdline').read(); w=os.readlink(d+'/cwd')
    except OSError: continue
    if c.startswith(('python3\0fs','python3\0fz')) and w.startswith(S): os.kill(int(d[6:]),15)
time.sleep(1); stop()
for x in glob.glob(S+'/f-*')+glob.glob(S+'/t-*'): shutil.rmtree(x,ignore_errors=True)
