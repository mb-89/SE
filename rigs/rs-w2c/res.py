import json,collections
j=json.load(open('2230ccba434f5667d94780f61c82fc628659f8d6-83cedd4b8427.json')); t=j['tests']
print(type(t), list(t.items())[:2] if isinstance(t,dict) else t[:2])
c=collections.Counter()
for k,v in (t.items() if isinstance(t,dict) else [(x.get('id'),x) for x in t]):
    s=v if isinstance(v,str) else v.get('result') or v.get('outcome'); c[('/'.join(k.split('::')[0].split('/')[:5 if '/io/' in k else 3]),s)]+=1
for k in sorted(c,key=str): print(k,c[k])
