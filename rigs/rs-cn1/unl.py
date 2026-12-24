p='/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/new/se/internal/hub/services.go'
s=open(p).read(); a='	a.mu.Lock()\n	defer a.mu.Unlock()\n	s := a.by[name]'; assert a in s
open(p,'w').write(s.replace(a,'	s := a.by[name]'))
