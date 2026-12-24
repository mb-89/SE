S='/tmp/claude-0/s/696064399085/scratchpad/rs-w2c'
src=open(S+'/fault.py').read(); exec(src[src.index('F=['):src.index('for i,(p,a')])
for i,(p,a,b,t) in enumerate(F):
    if a is None or i in (1,3): continue
    f=S+'/new/'+p; s=open(f).read()
    if s.count(a)!=1: print(i,'NOT FOUND',s.count(a),p); continue
    open(f,'w').write(s.replace(a,b)); print(i,p)
