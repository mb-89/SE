from lib import *
import collections
v,tag=sys.argv[1:]; r,p=mk(v,'lo'+tag); c=collections.Counter()
for q in [r.project() for _ in range(12)]:
    s=time.time(); a,b=r.pre(q,F); c[(a,b[:110] if a!='deny' else '')]+=1
print(v,dict(c)); r.stop(); time.sleep(1); r.stop()
