import cases
from cases import *
D="project:\n  name: proj\n"
def B(n,s): return f"head -c {s} /dev/zero | tr '\\0' a > {n}; git add {n}; "
M='git checkout -q main; '
C=[('rename 2 MB',M+B('big.txt',2000000)+'git commit -qm big; git push -q origin main; git checkout -q -b p',['git mv big.txt bog.txt; git commit -qm a']),
('rename 20 MB',M+B('big.txt',20000000)+'git commit -qm big; git push -q origin main; git checkout -q -b p',['git mv big.txt bog.txt; git commit -qm a']),
('folder move',M+'mkdir d; '+B('d/x.zip',3000)+'git commit -qm big; git push -q origin main; git checkout -q -b p',['git mv d e; git commit -qm a']),
('new big file','',[B('big.txt',2000000)+'git commit -qm a']),
('staged, then gone from the disk','',[B('big.txt',2000000)+'rm big.txt; git commit -qm a']),
('handover','',['echo h > HANDOVER.md; git add -A; git commit -qm a']),
('small staged, big on the disk','',["echo a > big.txt; git add big.txt; head -c 2000000 /dev/zero | tr '\\0' a > big.txt; git commit -qm a"]),
('merge, a held file grows','echo a > b.txt; git add b.txt; git commit -qm b; git checkout -q -b o main; echo o > o.txt; git add o.txt; git commit -qm o; git checkout -q work',["git merge -q --no-ff --no-commit o; head -c 2000000 /dev/zero | tr '\\0' a > b.txt; git add -A; git commit -qm x"]),
('octopus with a zip','git checkout -q -b o main; echo o > o.txt; git add o.txt; git commit -qm o; git checkout -q -b o2 main; '+B('x.zip',3000)+'git commit -qm z; git checkout -q work',['git merge -q o o2']),
('stacked push','git checkout -q -b o main; '+B('big.txt',2000000)+'git commit -qm big; git push -q origin o; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm small',['git push origin p']),
]
r=Rig('new','h',yaml=D); r.start()
for c in C:
    try: x=run(r,c); print('##',c[0],'|',' ;; '.join(x[1])[:230])
    except AssertionError as e: print('##',c[0],'SETUP',str(e)[-150:])
r.stop()
