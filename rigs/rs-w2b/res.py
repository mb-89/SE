import json,glob,collections,sys
for f in sorted(glob.glob('new/.se/results/*.json')):
    j=json.load(open(f)); print(f[-28:],type(j).__name__,list(j)[:8] if isinstance(j,dict) else j[:1])
    def walk(x):
        if isinstance(x,dict):
            if any(k in x for k in('id','ID','test')) and any(k in x for k in('result','status','outcome','passed')): yield x
            for v in x.values(): yield from walk(v)
        elif isinstance(x,list):
            for v in x: yield from walk(v)
    rs=list(walk(j)); c=collections.Counter(); pk=collections.Counter()
    for r in rs:
        s=str(r.get('result',r.get('status',r.get('outcome',r.get('passed'))))); i=str(r.get('id',r.get('ID',r.get('test')))); c[s]+=1; pk[i.split('::')[0].rsplit('/',1)[0]]+=1
        if s not in('passed','pass','True','ok'): print('  ',s,i[:150])
    print(c,dict(pk)); 
