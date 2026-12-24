import cases,re
from cases import *
D="project:\n  name: proj\n"
def B(n,s=2000000,ch='a'): return f"head -c {s} /dev/zero | tr '\\0' {ch} > {n}; git add {n}; "
M='git checkout -q main; '; P='git push origin p'
C=[('stacked','git checkout -q -b o main; '+B('big.txt')+'git commit -qm big; git push -q origin o; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm s',[P]),
('stacked, handover','git checkout -q -b o main; echo h > HANDOVER.md; git add HANDOVER.md; git commit -qm h; git push -q origin o; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm s',[P]),
('rename and back',M+B('big.txt')+'git commit -qm big; git push -q origin main; git checkout -q -b p; git mv big.txt bog.txt; git commit -qm a; git mv bog.txt big.txt; git commit -qm b',[P]),
('merge of main, then rename','git checkout -q -b p main; echo p > p.txt; git add p.txt; git commit -qm p; git push -q origin p; '+M+B('big.txt')+'git commit -qm big; git push -q origin main; git checkout -q p; git merge -q --no-edit main; git mv big.txt bog.txt; git commit -qm r',[P]),
('url for a name',M+B('big.txt')+'git commit -qm big; git push -q origin main; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm s',['git push ../far.git p:n']),
('new second remote',M+B('big.txt')+'git commit -qm big; git push -q origin main; git init -q --bare ../two.git; git remote add two ../two.git; git checkout -q -b p; echo x > x.md; git add x.md; git commit -qm s',['git push two p']),
('lfs in the history',"git checkout -q -b p main; echo '*.zip filter=lfs' > .gitattributes; echo ptr > x.zip; git add .; git commit -qm l; git rm -q x.zip; git commit -qm away",[P]),
('added, renamed handover','git checkout -q -b p main; echo h > HANDOVER.md; git add HANDOVER.md; git commit -qm h; git mv HANDOVER.md n.md; git commit -qm n',[P]),
('handover in a merge commit alone','git checkout -q -b o main; echo o > o.txt; git add o.txt; git commit -qm o; git checkout -q -b p main; echo p > p.txt; git add p.txt; git commit -qm p; git merge -q --no-ff --no-commit o; echo h > HANDOVER.md; git add HANDOVER.md; git commit -qm m; git rm -q HANDOVER.md; git commit -qm away',[P]),
('300 commits',"git checkout -q -b p main; for i in $(seq 300); do echo $i > n.txt; git add n.txt; git commit -qm $i; done",[P]),
]
r=Rig('new','h',yaml=D); r.start()
for c in C:
    t=time.time()
    try: x=run(r,c); print('##',c[0],'|','OUT' if x[0] else 'held','|',' ;; '.join(x[1])[:300])
    except AssertionError as e: print('##',c[0],'SETUP',str(e)[-150:])
# the way out, as written
for n,ex,dirty in (('added and removed',"git checkout -q -b p main; echo k > k.txt; git add k.txt; git commit -qm keep; "+B('big.txt')+"git commit -qm big; git rm -q big.txt; git commit -qm away",''),('with uncommitted changes',"git checkout -q -b p main; echo k > k.txt; git add k.txt; git commit -qm keep; "+B('big.txt')+"git commit -qm big; git rm -q big.txt; git commit -qm away",'echo mine >> k.txt; echo new > untracked.txt')):
    p=r.project(extra=ex); r.pre(p,'git status'); r.sh(dirty or 'true',p)
    o=r.sh(P,p)[0]; i=o.find('remedy:'); print('== way out,',n,':',o[i:i+700])
    m=re.search(r'(git [^\n]*reset --soft[^\n]*)',o)
    if m:
        l=m.group(1).strip(); print('  guard:',r.pre(p,l)[0]); print('  run:',r.sh(l,p)[0][-200:]); print('  then:',r.sh('git status --short; git log --oneline -4; cat k.txt',p)[0]); print('  push:',r.sh(P,p)[0][-200:])
r.stop()
