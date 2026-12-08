import json,re,itertools
d=json.load(open('step43.out.json')); O=d['options']
F=json.load(open('functions.json'))
# short ids per cluster: K1.1 ...
cnt={}
for o in O:
    cnt[o['cluster']]=cnt.get(o['cluster'],0)+1; o['id']=f"{o['cluster']}.{cnt[o['cluster']]}"
byidx={i:o for i,o in enumerate(O)}
def oid(i): return O[i]['id']
I={o['id']:i for i,o in enumerate(O)}
# tool fit check: a trimming option removes functions; their flows vanish if no other function makes them
removes_by_id={'K1.12':['f04'],'K4.9':['f17'],'K5.10':['f20','f21'],'K6.7':['f25'],'K7.9':['f28'],'K8.12':['f31','f32','f33','f34','f35']}
removes={I[k]:v for k,v in removes_by_id.items()}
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
judg=[('K1.11','K2.6','One pins SE per project, the other forbids a pin (f08)'),
      ('K1.7','K4.5','Two container layers; on Windows 11 both need WSL2 and a container engine'),
      ('K5.10','K7.9','No check runs before the release: nothing warns while working (Guardrails)'),
      ('K4.9','K4.3','Same row: no workers vs worker-driven development (shown for clarity; rows hold one choice)')]
for a,b,r in judg[:3]: excl.append([a,b,'judgment',r])
lines_by_id={
 'L0 Baseline: old SE, local path':['K1.1','K1.9','K2.1','K2.6','K2.8','K3.1','K4.1','K5.1','K6.1','K7.1','K7.2','K8.1','K2.21'],
 'L1 Harness-native':['K1.13','K2.13','K3.12','K3.16','K3.18','K3.21','K5.17','K8.13','K1.1','K1.2','K1.3','K1.12','K2.2','K2.9','K2.10','K2.11','K3.2','K3.5','K3.11','K4.2','K4.6','K5.2','K5.3','K5.9','K5.11','K6.2','K6.3','K6.5','K6.8','K6.6','K7.3','K7.4','K7.5','K7.8','K8.3','K8.9','K8.11','K2.7','K2.5','K2.12','K7.10','K8.7','K4.12','K5.23','K5.24','K2.20','K2.21'],
 'L2 SE as one tool':['K3.20','K3.21','K8.13','K1.4','K1.2','K1.3','K1.8','K2.4','K2.10','K2.12','K3.9','K3.10','K3.5','K4.4','K4.10','K4.11','K4.2','K5.12','K5.5','K5.8','K5.9','K5.11','K6.1','K6.3','K6.6','K7.4','K7.10','K7.8','K8.9','K8.2','K8.7','K8.10','K2.2','K2.7','K3.11','K2.11'],
 'L3 Lean (reference only)':['K2.13','K1.1','K1.2','K1.3','K1.12','K2.5','K2.10','K3.10','K3.6','K4.9','K5.10','K5.4','K5.11','K6.7','K7.3','K7.5','K8.12'],
 'L4 Buy and integrate':['K1.14','K3.17','K3.18','K1.4','K1.8','K2.4','K2.7','K3.4','K3.3','K3.5','K4.3','K4.2','K5.2','K5.3','K5.5','K6.2','K6.3','K6.5','K7.3','K7.5','K8.3','K8.7','K8.8','K2.2','K2.12','K3.6','K2.11','K4.6','K5.9','K7.10','K8.9','K4.12']}
lines={n:[I[i] for i in L] for n,L in lines_by_id.items()}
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
FF='added by the feed forward of story 3.2 after Gate 5; 5.x chose W, so only the lines W comes from (L1) and the baseline get an option'
CR3='added by CR-3 during chapter 7; 5.x chose W, so only the lines with K6.6 get an option'
absent={'L2 SE as one tool':{'f37':FF},'L4 Buy and integrate':{'f37':FF,'f39':CR3},'L0 Baseline: old SE, local path':{'f06':'old SE has no foreign-project mode','f14':'old SE keeps no corrections; its retro mines them from transcripts','f15':'old SE has no explain step; the agent reads the skill text when asked'},
 'L3 Lean (reference only)':{f:'reference candidate: lean output only, not a full SE' for f in ['f05','f11','f13','f15','f18','f19','f27','f29','f36','f39']}}
ref=[f['id'] for f in F['functions']]
json.dump(dict(absent=absent,options=O,excluded=excl,lines={n:[oid(i) for i in L] for n,L in lines.items()},unused=unused),open('step44.out.json','w'),ensure_ascii=False,indent=1)
for e in excl: print(e)
for u in unused: print(' ',u)
