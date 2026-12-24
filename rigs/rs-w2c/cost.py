from w import *
exec(open(S+'/big.py').read().split('for k,f in cases')[0].split('import *',1)[1])
f=cases[sys.argv[1]]
D={v:proj(v,f,'c') for v in 'on'}
for i in range(3):
    for v in 'on':
        d=D[v]; open(d+'/docs/x.md','a').write(f'More {i}. See #1.\n\n')
        t=time.time(); se(v,'check --all',d); a=time.time()-t
        t=time.time(); se(v,'check docs/x.md',d); b=time.time()-t
        t=time.time(); o=se(v,'check --cost',d)[0]; print(v,round(a,1),round(b,1),round(time.time()-t,1)); 
        if i==2: print(o[:700])
