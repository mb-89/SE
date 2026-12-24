import os,glob,signal
for d in glob.glob('/proc/[0-9]*'):
    try: x=os.readlink(d+'/exe'); e=open(d+'/environ','rb').read(); c=os.readlink(d+'/cwd')
    except OSError: continue
    if x.startswith('/tmp/claude-0/s/696064399085/scratchpad/rs-w2b/') or b'scratchpad/rs-w2b/rig/' in e and int(d[6:])!=os.getpid():
        print(d,x); os.kill(int(d[6:]),15)
