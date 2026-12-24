from w import *
import re
cs=sys.argv[1:]
for c in cs:
    r={}
    for v in 'on':
        d=f'{S}/t-{v}'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d); d+='/proj'
        clone(d,c)
        t=time.time(); r[v]=se(v,'check --all',d); print(c,v,r[v][1],round(time.time()-t,1),r[v][0][:300].replace('\n',' / '))
    print('SAME' if r['o']==r['n'] else 'DIFF',len(r['o'][0]))
    open(f'{S}/o1.{c}','w').write(r['o'][0]);open(f'{S}/n1.{c}','w').write(r['n'][0])
stop()
