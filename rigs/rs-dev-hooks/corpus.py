from rig import *
import re,glob,collections
D="project:\n  name: proj\n"
L=set()
def lits(t):
    for m in re.finditer(r'`([^`]*)`|"((?:[^"\\\n]|\\.)*)"',t):
        if m.group(1) is not None: yield m.group(1)
        else:
            try: yield json.loads('"'+m.group(2).replace("\\'","'")+'"')
            except Exception: pass
for root in ('base/se/internal','../r-dev-hooks/se/internal'):
    for f in glob.glob(root+'/guard/*_test.go')+glob.glob(root+'/process/**/*_test.go',recursive=True)+glob.glob(root+'/testkit/hostile/*.go')+glob.glob(root+'/agent/**/*_test.go',recursive=True):
        for s in lits(open(f).read()):
            if ' ' in s and len(s)<600 and re.match(r'^[\$&({\[\w./~\\\'"-]',s) and re.search(r'[a-z]',s): L.add(s)
L=sorted(L); print(len(L))
out={}
for v in('base','new'):
    r=Rig(v,'k',yaml=D); r.start(); p=r.project(); r.pre(p,'git status')
    r.sh('mkdir -p sub d docs .se/scratch; echo x> sub/a.txt; ln -s /etc etcl; dd if=/dev/urandom of=big.bin bs=1M count=3 2>/dev/null',p,agent=False)
    for tool in('Bash','PowerShell'):
        for l in L:
            a,w=r.pre(p,l,tool); out[(v,tool,l)]=(a,w.split(':')[0] if a=='deny' else w[:80] if a=='warn' else '')
            if a=='err': print('ERR',v,tool,l[:80],w)
    r.stop()
json.dump([[*k,*v] for k,v in out.items()],open('corpus.json','w'))
for tool in('Bash','PowerShell'):
    c=collections.defaultdict(list)
    for l in L:
        b,n=out[('base',tool,l)],out[('new',tool,l)]
        if b!=n: c[(b,n)].append(l)
    for k,ls in sorted(c.items(),key=lambda x:-len(x[1])): print('==',tool,k,len(ls)); [print('     ',repr(l[:170])) for l in ls[:400]]
