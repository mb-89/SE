import subprocess,time,re,collections,glob
S='/tmp/claude-0/s/804623947464/scratchpad/gohook'; R='/tmp/claude-0/s/804623947464/scratchpad/run3030/se'
print(subprocess.run(['go','build','./internal/...'],cwd=R,capture_output=True,text=True).stderr[:400])
def vet(name):
    a=time.time(); r=subprocess.run(['go','vet','-vettool='+S+'/bin/needsvet','./internal/...'],cwd=R,capture_output=True,text=True)
    ls=sorted(set(l for l in r.stderr.splitlines() if ' reaches ' in l and '_test.go' not in l.split(':')[0]))
    print(name,'exit',r.returncode,round(time.time()-a,1),'s',len(ls),'findings'); return ls,r.stderr
first,err=vet('first'); vet('again')
f=[p for p in sorted(glob.glob(R+'/internal/state/*.go')) if not p.endswith('_test.go')][0]
open(f,'a').write('\n// x\n'); vet('after an edit in state')
other=[l for l in err.splitlines() if ' reaches ' not in l and not l.startswith('#')]; print('other lines',other[:3])
c=collections.Counter(re.search(r'reaches (\w+)',l).group(1) for l in first); print(c)
print('packages with findings',len({l.split(':')[0].rsplit('/',1)[0] for l in first}))
open(S+'/se1.txt','w').write('\n'.join(first))
print(collections.Counter(l.split(' -> ')[-1] for l in first).most_common(12))
for l in first[::max(1,len(first)//14)]: print(l[:330])
