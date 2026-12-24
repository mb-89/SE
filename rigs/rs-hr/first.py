from lib import *
v=sys.argv[1]; r,p=mk(v,'fi')
for q in [r.project() for _ in range(4)]:
    x=[r.pre(q,F) for _ in range(3)]; print(v,[(a,b[:120]) for a,b in x])
r.stop(); time.sleep(1); r.stop()
