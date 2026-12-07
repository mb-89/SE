import json,re
md=open('options-prior-art.md').read()
own=json.load(open('options_own.json'))
secs=re.split(r'^## (K\d) ',md,flags=re.M)
opts=[];pruned=[]
for i in range(1,len(secs),2):
    k=secs[i]; body=secs[i+1]
    for line in body.splitlines():
        if line.startswith('| ') and not line.startswith('| Option') :
            c=[x.strip() for x in line.strip('|').split(' | ')]
            if len(c)==5: opts.append(dict(cluster=k,finder='prior art',name=c[0],does=c[1],source=c[2],flows=c[3],evidence=c[4]))
        m=re.match(r'- \*\*(.+?)\*\*:? ?(.*)',line)
        if m and 'Pruned' in body[:body.find(line)]: pruned.append(dict(cluster=k,name=m.group(1).rstrip(':'),reason=m.group(2),kind='known failure' if 'not a constraint break' in m.group(2) else 'requirement break'))
for k,lst in own.items():
    for f,n,d,s,fl,ev in lst: opts.append(dict(cluster=k,finder=f,name=n,does=d,source=s,flows=fl,evidence=ev))
# miss check: second searcher (options-gap-search.md); "Update" rows change listed options and are not new
gap=open('options-gap-search.md').read()
for part in re.split(r'^## ',gap,flags=re.M)[1:]:
    head=part.split('\n',1)[0]
    m=re.match(r'(K\d) ',head); k=m.group(1) if m else ('K3' if head.startswith('f15') else None)
    if not k: continue
    inpr=False
    for line in part.splitlines():
        if line.startswith('**Pruned'): inpr=True; continue
        if line.startswith('| ') and not line.startswith('| Option') and not line.startswith('|---'):
            c=[x.strip() for x in line.strip('|').split(' | ')]
            if len(c)==6 and not c[0].startswith('Update'):
                opts.append(dict(cluster=k,finder='miss check',name=c[0],does=c[1],source=c[2],flows=c[3],evidence=c[4]+('; '+c[5] if c[5].lower() not in ('none','none found') else '')))
        mp=re.match(r'- (?:\*\*)?(.+?)(?:\*\*)?(?:: | \((?=Q|C|IF))(.*)',line)
        if inpr and mp: pruned.append(dict(cluster=k,name=mp.group(1),reason=mp.group(2),kind='requirement break'))
# validators
bad=[o['name'] for o in opts if not o['source'] or not o['flows']]
print('options',len(opts),'pruned',len(pruned),'missing source/flows',bad)
finders=['prior art','TRIZ','analogy','trimming','heuristics','SCAMPER','probe','miss check']
skip={('K1','analogy'):'install is solved; prior art has 9',('K1','heuristics'):'prior art covers it',('K1','SCAMPER'):'no change to an option gave a new one',('K1','probe'):'every option is shipped',
('K2','SCAMPER'):'beads and OpenSpec already are substitutes',('K2','probe'):'options shipped or cheap to try in 5.2',
('K3','TRIZ'):'its one option was a twin of Agent Skills, merged',('K3','heuristics'):'the guidance heuristics are the findings of quack v4 (prior art)',('K3','probe'):'tried in quack v1 to v4',
('K4','TRIZ'):'no contradiction found that prior art leaves open',('K4','SCAMPER'):'no new option',('K4','probe'):'shipped options',
('K5','TRIZ'):'the lenient-strict contradiction is solved by the requirement itself (separation in time)',('K5','SCAMPER'):'no new option',('K5','probe'):'Vale is shipped; tried at quack level zero',
('K6','analogy'):'build caches are already the prior art',('K6','heuristics'):'kern test rules are the prior art',('K6','SCAMPER'):'no new option',('K6','probe'):'the counter-evidence exists (old SE battery)',
('K7','TRIZ'):'no contradiction found',('K7','analogy'):'merge queue is the analogy, pruned for C7; its local form is in prior art',('K7','heuristics'):'not rocket science rule is in prior art',('K7','probe'):'shipped options',
('K8','TRIZ'):'no contradiction found',('K8','heuristics'):'quack retro rules are the prior art'}
cov=[]
for k in sorted({o['cluster'] for o in opts}):
    row=[k]
    for f in finders:
        n=sum(1 for o in opts if o['cluster']==k and o['finder'].split(' (')[0]==f)
        row.append(str(n) if n else ('skip: '+skip.get((k,f),'MISSING REASON')))
    cov.append(row)
miss=[(r[0],finders[i]) for r in cov for i,c in enumerate(r[1:]) if 'MISSING' in c]
print('coverage cells without count or reason',miss)
merged=[('K3','Progressive disclosure (TRIZ)','same as Agent Skills (prior art)'),('K5','Trace by ids in test names (analogy)','same as OpenFastTrace tags (prior art)')]
json.dump(dict(options=opts,pruned=pruned,coverage=cov,finders=finders),open('step43.out.json','w'),ensure_ascii=False,indent=1)
