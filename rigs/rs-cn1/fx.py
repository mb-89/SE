p='/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/faults.py'; s=open(p).read()
s=s.replace("'	return hostUpWait\\n}\\n\\n// ready polls'","'	return max(d, hostUpWait)\\n}\\n\\n// ready polls'").replace("'if def','se/internal/msg'","'if (!missing || true) && def','se/internal/msg'")
open(p,'w').write(s)
