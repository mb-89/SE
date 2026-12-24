"""python3 -I count.py <rig>/<player> ...: what each player did, from the logs of its sessions and not from its own words"""
import json,glob,re,sys
for P,N in (x.split('/') for x in sys.argv[1:]):
    acts=[]
    for f in glob.glob(f'/tmp/se-day-{P}/{N}/.claude/projects/*/*.jsonl'):
        u={}
        for l in open(f):
            e=json.loads(l); c=e['message']['content']; s=f.split('/')[-1][:-6]
            if isinstance(c,str): acts.append([e['timestamp'],s,'person',c,'',False]); continue
            for b in c:
                if b['type']=='tool_use': a=[e['timestamp'],s,b['name'],json.dumps(b['input']),'',False]; u[b['id']]=a; acts.append(a)
                elif b['type']=='tool_result' and b['tool_use_id'] in u: a=u[b['tool_use_id']]; a[4]=str(b['content']); a[5]=b['is_error']
                elif b['type']=='text': acts.append([e['timestamp'],s,b['text'].split()[0],b['text'],'',False])
    acts.sort(); 
    first=next(i for i,a in enumerate(acts) if a[2].endswith('flow__claim') and not a[5])
    asks=[a[3] for a in acts if a[2]=='ASK']
    ref=[a for a in acts if 'hook error' in a[4] or a[5] and a[2]!='Bash' or 'isError": true' in a[4]]
    sh=[json.loads(a[3])['command'] for a in acts if a[2]=='Bash']
    print('==',N,'acts',len(acts),'| acts before first claim',first,'| asks',len(asks),'| refusals',len(ref),'| shell',len(sh),'of them se',sum(bool(re.search(r'\bse (test|check|status|next|help)',x)) for x in sh),'flow.html',sum('flow.html' in x for x in sh))
    for a in ref: print('   ',a[2][-22:],a[3][:90],'->',re.sub(r'.*?"text": "','',a[4])[:150])
    print('    shell beside:',[x[:60] for x in sh if not re.search(r'\bse (test|check|status|next|help)|flow\.html|^\s*git ',x)][:14])
