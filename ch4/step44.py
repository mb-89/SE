import json,re,itertools
d=json.load(open('step43.out.json')); O=d['options']
F=json.load(open('functions.json'))
# short ids per cluster: K1.1 ...
cnt={}
for o in O:
    cnt[o['cluster']]=cnt.get(o['cluster'],0)+1; o['id']=f"{o['cluster']}.{cnt[o['cluster']]}"
byidx={i:o for i,o in enumerate(O)}
def oid(i): return O[i]['id']
# tool fit check: a trimming option removes functions; their flows vanish if no other function makes them
removes={66:['f04'],74:['f17'],77:['f20','f21'],80:['f25'],82:['f28'],87:['f31','f32','f33','f34','f35']}
fn={f['id']:f for f in F['functions']}
excl=[]
def lhs(o): return o['flows'].split('→')[0] if '→' in o['flows'] else ''
def side_flows(o):  # flows an option needs: names on the input sides, and any work-result it relies on
    return set(re.findall(r'[a-z]+(?:-[a-z]+)*',o['flows']))
for t,fs in removes.items():
    made=set(x for f in fs for x in fn[f]['out'])
    still=set(x for f in F['functions'] if f['id'] not in fs for x in f['out'])
    gone=made-still
    for i,o in enumerate(O):
        if o['cluster']==O[t]['cluster']: continue
        need=set()
        for part in o['flows'].split(';'):
            if '→' in part:
                a,b=part.split('→',1)
                need|=set(re.findall(r'[a-z]+(?:-[a-z]+)*',a))
                if 'work-result' in b and 'work-result' in gone: need.add('work-result')
        hit=need&gone
        if hit: excl.append([oid(t),oid(i),'tool',f"{O[t]['id']} removes {', '.join(sorted(hit))}, which {O[i]['id']} needs"])
judg=[(65,14,'One pins SE per project, the other forbids a pin (f08)'),
      (6,29,'Two container layers; on Windows 11 both need WSL2 and a container engine'),
      (77,82,'No check runs before the release: nothing warns while working (Guardrails)'),
      (74,27,'Same row: no workers vs worker-driven development (shown for clarity; rows hold one choice)')]
for a,b,r in judg[:3]: excl.append([oid(a),oid(b),'judgment',r])
lines={
 'L0 Baseline: old SE, local path':[0,8,9,14,16,17,25,33,42,48,49,56],
 'L1 Harness-native':[0,1,2,66,10,67,68,69,18,21,73,26,30,34,35,41,78,43,44,46,81,47,50,51,52,55,58,84,86],
 'L2 SE as one tool':[3,1,2,7,12,68,70,71,72,21,28,75,76,26,79,37,40,41,78,42,44,47,51,83,55,84,57,62,85],
 'L3 Lean (reference only)':[0,1,2,66,13,68,72,22,74,77,36,78,80,50,52,87],
 'L4 Buy and integrate':[3,7,12,15,20,19,21,27,26,34,35,37,43,44,46,50,52,58,62,63]}
pairs={(a,b) for a,b,_,_ in excl}|{(b,a) for a,b,_,_ in excl}
probs=[]
for n,L in lines.items():
    ids=[oid(i) for i in L]
    for a,b in itertools.combinations(ids,2):
        if (a,b) in pairs: probs.append((n,a,b))
    rows={O[i]['cluster'] for i in L}
    if len(rows)!=8: probs.append((n,'missing rows',sorted({f'K{k}' for k in range(1,9)}-rows)))
print('line problems',probs)
used={i for L in lines.values() for i in L}
unused=[oid(i)+' '+O[i]['name'] for i in range(len(O)) if i not in used]
print('excluded',len(excl),'unused',len(unused))
json.dump(dict(options=O,excluded=excl,lines={n:[oid(i) for i in L] for n,L in lines.items()},unused=unused),open('step44.out.json','w'),ensure_ascii=False,indent=1)
for e in excl: print(e)
for u in unused: print(' ',u)
