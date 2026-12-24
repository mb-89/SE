from w import *
import collections
res=collections.defaultdict(list)
for k in range(int(sys.argv[1])):
  for v in 'on':
    d=f'{S}/h-{v}y{k}/proj'; shutil.rmtree(os.path.dirname(d),ignore_errors=True); shutil.copytree(S+'/base',d)
    sh(v,'git init -q -b main .; git add -A; git commit -qm one',d); se(v,'check --all',d)
    p=d+'/requirements/Q22.md'
    os.remove(p); os.symlink('../..' if len(sys.argv)<3 else sys.argv[2],p)
    r=[]
    for q in ('check --all','check --trace','check --changed','check --all'):
        o,c=se(v,q,d); r.append(('C' if 'is a directory' in o else 'ok'))
    time.sleep(3); o,c=se(v,'check --all',d); r.append(('C' if 'is a directory' in o else 'ok'))
    open(d+'/raid/DEC1.md','a').write('\nmore\n'); time.sleep(1); o,c=se(v,'check --all',d); r.append(('C' if 'is a directory' in o else 'ok'))
    print(v,k,r,flush=True); shutil.rmtree(os.path.dirname(d))
