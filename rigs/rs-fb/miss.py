import subprocess,sys,re,collections
def g(*a): return subprocess.run(['git',*a],capture_output=True,text=True,errors='replace').stdout
C={'1':['3a117ccec'],'2':['b22c47846'],'3':['9eb774e14','711778917'],'5':['ec9f36871'],'6':['8f0673335','33b1da525'],'7':['df3cb74f9','7ab011bc2'],'8':['84bbf9e14','c6c884a30'],'10':['0cd2bc81f'],'11':['b4c2c79b2','85349d91b'],'12':['b2338c83c']}
tree=g('grep','-hI','','HEAD','--','.',':!se/internal/msg/contract/testdata/refusals.json')
al=set(l.strip() for l in tree.split('\n'))
out=collections.OrderedDict()
for n,cs in C.items():
  for c in cs:
    d=g('show','--format=',c,'--no-renames','-U0'); f=None
    for l in d.split('\n'):
        if l.startswith('--- '): f=l[6:]
        elif l.startswith('-') and len(l.strip())>6 and l[1:].strip() not in al: out.setdefault((n,c,f),[]).append(l[1:])
    st=g('show','--format=','--no-renames','--diff-filter=D','--name-only',c).split()
    for p in st:
        if not g('ls-tree','HEAD',p): print('NOT BACK',n,c,p)
for k,v in out.items():
    print('##',*k,len(v))
    if '-v' in sys.argv:
        for x in v[:12 if k[0]=='2' else 60]: print('   ',x.strip()[:220])
