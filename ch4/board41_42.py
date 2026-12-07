import json
d=json.load(open('functions.json')); s42=json.load(open('step42.out.json'))
L=-11000; Y=3808
def table(x,y,cols,rows,size='small'):
    c={f'c{i+1}':{'at':i+1,'w':w} for i,(n,w) in enumerate(cols)}
    r={'r0':{'at':0,**{f'c{i+1}':n for i,(n,w) in enumerate(cols)}}}
    for j,row in enumerate(rows): r[f'r{j+1}']={'at':j+1,**{f'c{i+1}':v for i,v in enumerate(row)}}
    return {'type':'table','size':size,'x':x,'y':y,'cols':c,'rows':r}
def text(x,y,t,size=None,wrap=None):
    e={'type':'text','x':x,'y':y,'text':t}
    if size: e['size']=size
    if wrap: e['wrap']=wrap
    return e
def shape(x,y,w,h,t):
    return {'type':'shape','kind':'rect','color':'white','size':'small','textAlign':'left','x':x,'y':y,'w':w,'h':h,'text':t}
E={}
E['e915']=text(L,Y-140,'Chapter 4 outputs: first pass on SE itself',size='title')
E['e916']=text(L,Y-60,'4.1 Function structure',size=None)
fl=d['flows']
E['e917']=table(L,Y,[('ID',50),('Function',210),('Serves',150),('In',330),('Out',330)],
  [[f['id'],f['name'],', '.join(f['reqs']),', '.join(f['in']),', '.join(f['out'])] for f in d['functions']])
def ends(fid,side):
    fs=[f['id'] for f in d['functions'] if fid in f[side]]
    ext=fl[fid].get('from' if side=='out' else 'to')
    return ', '.join(fs+([ext] if ext else []))
E['e918']=table(L+1110,Y,[('Flow',130),('Kind',46),('Type',300),('From',190),('To',230)],
  [[k,v['kind'],v['type'],ends(k,'out'),ends(k,'in')] for k,v in fl.items()])
names={f['id']:f['name'] for f in d['functions']}
moved={'K1':'f04 from the tests: it runs once per machine, at install; the tests only read its number.',
 'K2':'As the tool found.','K3':'The tool left four singles: they share only the step context. Joined: they serve one step for the person.',
 'K4':'As the tool found.','K5':'The tool left six singles: each sends findings to f24, a star it does not merge. Joined: one place for findings.',
 'K6':'f25, f26 from the tool\'s test cluster.','K7':'f29 from the tests: the release uses test results, but it is a release.','K8':'f31, f32, f35 were singles; f33, f34 as found. Joined: they read the logs and change SE.'}
E['e919']=text(L+2060,Y,'Clusters: the tool (quack v3 dsm.ts, Thebeau-style, fixed seed) proposed, two levels; the agent moved what is named. Rows of 4.4.',size='small',wrap=900)
E['e920']=table(L+2060,Y+50,[('Cluster',170),('Functions',330),('Moved, and why',400)],
  [[f"{k} {v['name']}",', '.join(f"{i} {names[i]}" for i in v['functions']),moved[k]] for k,v in d['clusters'].items()])
m=json.load(open('clusterdsm.json')); ks=list(d['clusters'])
E['e921']=table(L+2060,Y+1150,[('Flows from row to column',190)]+[(k,40) for k in ks],
  [[f"{a} {d['clusters'][a]['name']}"]+[str(m[a][b] or '') for b in ks] for a in ks])
E['e922']=shape(L+2060,Y+1560,900,330,
 "**4.1 findings**\n- Checks (tool): 2 flows had no consumer (tag, trace). Fixed: the tag goes to the remote, the trace to the person. Now: every flow closed, every F requirement has a function, no function names a technology.\n- Shared stores: the installation (14 functions) and the project repository (13). Left out of the DSM, since they would glue every cluster; they become interfaces in 5.5.\n- Gaps for chapter 3: no requirement says a step writes its outputs in its template's shape (UC4 \"produces outputs\"); none says SE marks the projects it creates (UC6 needs the marker).\n- Renames: 18 of 35 functions restate one F requirement. No skip: there are gaps, and the clusters show more than one element.\n- Data and tools: `ch4/functions.json`, `ch4/step41.ts` on branch concept-research.")
# 4.2
Y2=Y+2800
E['e923']=text(L,Y2-60,'4.2 Decision criteria',size=None)
crit=[
 ['1','Speed','The agent finishes good work faster than without SE; SE\'s own checks, tests and logs cost little time','Benchmark time at equal quality; time SE\'s checks take per landing','VP Speed + R1 group (P4, I5)','F33, Q1, Q2, F27, F29, F30, C6, Q11, Q14, Q15','3'],
 ['2','Guidance','The method loads with the agent; a correction sticks','Corrections made twice; guidance a step loads but does not use','VP Guidance','F8','3'],
 ['3','Guardrails','Output keeps its shape: warnings while working, strict at release','Improper work that lands or reaches a release','VP Guardrails','F10 (and F11 to F16, F26 to F28 by chapter 3)','3'],
 ['4','Lean output','Output carries only what a requirement needs','Code and prose that no requirement needs','VP Lean output','F31, F32','3'],
 ['5','Tools','Frequent work runs as fast, deterministic tools','Time and tokens on boilerplate','VP Tools','C5, F8, F23, F33','2'],
 ['6','Removable rules','A rule or guardrail can go without touching others','Changes that a removal spans','R2 group (P3, I4)','F25, Q10','2'],
 ['7','Harness portability','SE works in Claude Code and Copilot, and a new harness needs no change to the guidance','Harness-specific parts','DEP1 group (P2, I4)','IF1, Q13','2'],
 ['8','Modularity','Components you choose, order and add without touching others\'','Changes that span components; loaded parts not used','VP Modularity','none yet (gap)','2'],
 ['9','Delegation','Long work runs in workers while the person can talk to SE','Reply time during long work; context carried across workers','A4 + UC4 group (P3, I4)','F19, C1, C2, C3, C4','1'],
 ['10','State and recovery','Stop at any point, go on anywhere, nothing done twice','Work lost after a killed session; time to resume','UC2 group','F4, F5, F6, F18, F26, C7, Q8','1'],
 ['11','Without an agent','A person can do every step without an agent, from a CLI and HTML forms','Steps a person cannot do without an agent','VP Without an agent','none yet (gap)','1']]
E['e924']=table(L,Y2,[('#',30),('Criterion',140),('Definition',300),('How judged',260),('Source',170),('Requirements',220),('Weight',60)],crit)
gr=s42['groups']
E['e925']=table(L+1230,Y2,[('Group (source)',150),('Importance',80),('Difficulty',80),('Score',50),('RAID',110),('Result',300)],
  [[g['group'],g['imp'],g['dif'],str(g['score']),', '.join(g['raid']),
    {'R1':'Merged into Speed: R1 is the speed risk','A4':'Merged with UC4 into Delegation','R2':'Criterion 6','UC4':'Its own part (F19, C1 to C4) into Delegation; the rest is in Guidance, Guardrails, Lean output',
     'DEP1':'Criterion 7 (tie at 4, judgment: candidates differ most on the harness)','UC2':'Criterion 10 (tie at 4)','UC1':'Out (tie at 4): install differs little between candidates','UC9':'Out (tie at 4): mostly in Tools',
     'I1':'Covered by Speed','A5':'Covered by Lean output'}.get(g['group'],'Out: below the cut')] for g in gr])
E['e926']=shape(L+2030,Y2,900,560,
 "**4.2 findings and order**\n- Rating function (tool, `ch4/step42.py`): importance from the RAID impact, or for a use case from its number of stories; difficulty from the highest probability of a RAID entry that names the group's requirements. H 3, M 2, L 1; score = importance + difficulty, weights 1 and 1, yours to change.\n- Gap for chapter 3: no requirement traces to Modularity or Without an agent. They stay criteria, judged on the value proposition alone.\n- Overlap found: the R1 group is the speed risk, so it joined Speed rather than count twice. A4 and UC4 shared C1 to C4: joined as Delegation.\n- A four-way tie at score 4 (DEP1, UC1, UC2, UC9) for two places: decided by judgment, reasons in the table.\n- Order: Speed first (the goal system's ruling and the top risk), then the bet's three (Guidance, Guardrails, Lean output); Tools serve Speed; the rest are enablers. Weights: three bands, 3, 2, 1.\n- Guess: the order and the bands are mine; correct them. No candidate existed when this was written.")
json.dump(E,open('els41_42.json','w'),ensure_ascii=False)
print(len(json.dumps(E)))
