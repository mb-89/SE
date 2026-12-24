import json,sys,subprocess,collections
seen=set();n=0;ms=[];told=0;named=0;errs=0;info=collections.Counter()
for fn in sys.argv[1:]:
  for l in open(fn):
    j=json.loads(l)
    if j['to'] in seen: continue
    seen.add(j['to']); n+=1; ms.append(j['ms'])
    if j['err']: print('ERR',j['to'][:9],j['err'][:200])
    fs=[f for f in j['found'] or [] if f['rule']=='chk-124']
    if fs: told+=1
    for f in fs: info[f['severity']+(' named' if 'goes on purpose' in f['cause'] else '')]+=1
    es=[f for f in fs if f['severity']=='error']
    if es:
        t=subprocess.run(['git','-C','/home/user/SE','log','-1','--format=%h [%p] %s',j['to']],capture_output=True,text=True).stdout.strip()
        print('##',fn,t,j['ms'],'ms')
        for f in es: print('   -',f['path'],'|',f['cause'][:420])
ms.sort(); print(n,'distinct; with a chk-124 word',told,dict(info),'ms median',ms[n//2],'90%',ms[n*9//10],'max',ms[-4:])
