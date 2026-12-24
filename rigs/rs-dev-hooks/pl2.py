src=open('pl.py').read(); import re
exec(src[:src.index("C=[('stacked'")])
r=Rig('new','h',yaml=D); r.start()
X="git checkout -q -b p main; echo k > k.txt; git add k.txt; git commit -qm keep; "+B('big.txt')+"git commit -qm big; git rm -q big.txt; git commit -qm away"
P='git push origin p'
for n,ex,dirty in (('plain',X,'true'),('changes not staged',X,'echo mine >> k.txt; echo new > untracked.txt'),('changes staged',X,'echo mine >> k.txt; git add k.txt'),
 ('big one still there',"git checkout -q -b p main; echo k > k.txt; git add k.txt; git commit -qm keep; "+B('big.txt')+"git commit -q -n -qm big",'true'),
 ('a join between',"git checkout -q -b o main; "+B('big.txt')+"git commit -qm big; git checkout -q -b p main; echo p > p.txt; git add p.txt; git commit -qm p; git merge -q --no-edit o; git rm -q big.txt; git commit -qm away",'true'),
 ('handover to a remote never fetched',"git init -q --bare ../two.git; git remote add two ../two.git; git checkout -q -b p main; echo h > HANDOVER.md; git add HANDOVER.md; git commit -qm h; git rm -q HANDOVER.md; git commit -qm a",'true')):
    p=r.project(extra=ex); r.pre(p,'git status'); r.sh(dirty,p); q='git push two p' if 'never' in n else P
    o=r.sh(q,p)[0]; m=re.search(r'(git diff --cached --quiet && .*?git commit -m "[^"]*")',o); print('==',n)
    if not m: print('   ',[l for l in o.split('\n') if l.startswith('se:')][:2] and [l[-330:] for l in o.split('\n') if l.startswith('se:')][:2]); continue
    l=m.group(1); print('   guard:',r.pre(p,l)); a,k=r.sh(l,p); print('   run rc',k,a[-160:].strip().replace('\n',' / ')); print('   then:',r.sh('git status --short; git log --oneline -3; cat k.txt',p)[0].replace('\n',' / ')); print('   push rc',r.sh(q,p)[1])
r.stop()
