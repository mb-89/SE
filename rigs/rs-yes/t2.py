from lib import *
REL="project:\n  name: proj\n"
def tags(r,p): return r.sh('git -C ../far.git tag',p,agent=False)[0].split()
for v in('base','new'):
    r=Rig(v,'t2',yaml=REL); r.start(); print('=====',v)
    for n,l,e in (('owner',SE+'release',{}),
      ('agent, script, own marks',"script -qec '\"$HOME/.se/bin/se\" release' /dev/null; true",M),
      ('agent, script, chat named',"script -qec '\"$HOME/.se/bin/se\" --chat s-1 release' /dev/null; true",M),
      ('agent, here-string',"script -qec '\"$HOME/.se/bin/se\" release' /dev/null <<< y; true",M)):
        p=r.project(extra="git checkout -q main; mkdir -p docs"); 
        if n=='agent, here-string': o=r.sh(l,p,agent=True,t=90)[0]
        else: o=pt(r,p,l,e,t=90)
        print('--',n,'->',o.strip()[-600:].replace('\n',' / ').replace('\r','')); print('   tags on the remote:',tags(r,p))
        for q in ("se release","script -qec 'se release' /dev/null <<< y","printf 'y\\n' | script -qec 'se release' /dev/null"):
            if n=='owner': print('   guard on',q,':',str(r.pre(p,q))[:260])
    r.stop()
