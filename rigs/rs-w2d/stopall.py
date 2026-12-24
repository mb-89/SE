import os,glob,signal
S='/tmp/claude-0/s/696064399085/scratchpad/rs-w2d'
for d in glob.glob('/proc/[0-9]*'):
    try: x=os.readlink(d+'/exe'); c=os.readlink(d+'/cwd'); a=open(d+'/cmdline').read()
    except OSError: continue
    if int(d[6:])==os.getpid(): continue
    if (x.startswith(S) and '/mh/' not in x) or ('python' in x and c==S and ('runq' in a or 'sweep' in a)): os.kill(int(d[6:]),9)
