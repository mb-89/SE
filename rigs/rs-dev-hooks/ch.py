import cases
from cases import *
D="project:\n  name: proj\n"
B="head -c 2000000 /dev/zero | tr '\\0' a > big.txt; git add big.txt; "
C=[('stacked branch','git checkout -q -b o main; '+B+'git commit -qm big; git push -q origin o; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm small',['git push origin p']),
('stacked branch, handover','git checkout -q -b o main; echo h > HANDOVER.md; git add HANDOVER.md; git commit -qm h; git push -q origin o; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm small',['git push origin p']),
('rename and back','git checkout -q main; '+B+'git commit -qm big; git push -q origin main; git checkout -q -b p; git mv big.txt bog.txt; git commit -qm a; git mv bog.txt big.txt; git commit -qm b',['git push origin p']),
('added and removed',"git checkout -q -b p main; "+B+"git commit -qm big; git rm -q big.txt; git commit -qm away",['git push origin p']),
]
res={}
for v in('base','new'):
    r=Rig(v,'h',yaml=D); r.start()
    for c in C: res.setdefault(c[0],{})[v]=run(r,c)
    r.stop()
for n,d in res.items():
    print('##',n)
    for v in d: print('  ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),' ;; '.join(d[v][1])[:420])
