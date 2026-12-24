import json
a,b=[json.load(open(f'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/exp.{x}.json')) for x in('old','new')]
print('equal as data',a==b)
def d(a,b,p=''):
    if type(a)!=type(b): print(p,a,b)
    elif isinstance(a,dict):
        for k in a.keys()|b.keys():
            if k not in a or k not in b: print(p,k,'only',k in a)
            else: d(a[k],b[k],p+'/'+k)
        if list(a)!=list(b): print(p,'order',list(a),list(b)) if len(p)<40 and len(a)<14 else None
    elif a!=b: print(p,str(a)[:100],str(b)[:100])
d(a,b)
