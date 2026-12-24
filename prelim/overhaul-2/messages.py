#!/usr/bin/env python3
# traces: F22.g
"""The messages between modules as contracts: which blocks of contracts.cue changed, who uses each, and who must be worked on again. Usage: messages.py <checkout with its history>"""
import subprocess,re,collections,glob,yaml,sys
d=sys.argv[1]; P='se/internal/msg/contracts.cue'
g=lambda *a:subprocess.run(['git','-C',d,*a],capture_output=True,text=True).stdout
def blocks(t):
    out={};ls=t.split('\n');i=0
    while i<len(ls):
        m=re.match(r'(#requests|#values): "([^"]+)"',ls[i]) or re.match(r'(#)(\w+):',ls[i]) or re.match(r'()(\w+):',ls[i])
        if m:
            j=i
            if re.search(r'[{(\[]\s*(//.*)?$',ls[i]):
                while j+1<len(ls) and not re.match(r'[})\]]',ls[j+1]): j+=1
                j+=1
            b='\n'.join(re.sub(r'\s*//.*$','',l) for l in ls[i:j+1]); b=re.sub(r'\s+',' ',b)
            out[('req ' if m[1]=='#requests' else 'val ' if m[1]=='#values' else 'type ')+m[2]]=b; i=j
        i+=1
    return out
port=collections.defaultdict(set); own={}
ty=collections.defaultdict(set)
for f in g('ls-files','se/internal').split():
    if f.endswith('module.yaml'):
        y=yaml.safe_load(open(d+'/'+f))
        for n,p in (y.get('ports') or {}).items():
            if isinstance(p,dict) and 'name' in p:
                w=p['port'].split(); port[p['name']].add(y['element'])
                if w[0] in('out','answer'): own.setdefault(p['name'],y['element'])
                for t in w[1:]: ty[t].add(p['name'])
now=blocks(open(f'{d}/{P}').read())
print(len(now),'blocks:',collections.Counter(k.split()[0] for k in now), 'lines', len(open(f'{d}/{P}').read().split('\n')))
size=collections.Counter()
for k,b in now.items():
    if k.startswith(('req','val')): size[own.get(k.split(' ')[1],'?')]+=1
ch=collections.defaultdict(collections.Counter); coms=[];seen=set()
for c in g('log','--no-merges','--since=2 weeks ago','--format=%H','--',P).split():
    a,b=blocks(g('show',f'{c}^:{P}')),blocks(g('show',f'{c}:{P}')); w=[]
    for k in a.keys()|b.keys():
        if a.get(k)!=b.get(k):
            v='new' if k not in a else 'gone' if k not in b else 'changed'; w.append((k,v,a.get(k),b.get(k)))
    s=tuple(sorted((k,x,y) for k,v,x,y in w)) 
    if w and hash(str(s)) not in seen:
        seen.add(hash(str(s))); coms.append((c,w))
        for k,v,_,_ in w: ch[k][v]+=1
print(len(coms),'different commits; blocks touched per commit:',sorted(len(w) for c,w in coms))
def users(k):
    kind,n=k.split(' ',1)
    if kind!='type': return port.get(n,set())
    low=n[0].lower()+n[1:].lower(); u=set()
    for m in ty.get(n.lower(),()): u|=port[m]
    for q,b in now.items():
        if q!=k and re.search('#'+n+r'\b',b) and not q.startswith('type'): u|=port.get(q.split(' ',1)[1],set())
    return u
print('\nchanged n times, modules, name')
small=[x for x in coms if len(x[1])<=12]
print(len(small),'commits with 12 blocks or fewer; of these only one owner:',sum(1 for c,w in small if len({own.get(k.split(" ",1)[1]) for k,v,_,_ in w if not k.startswith("type")}-{None})<=1 and not any(k.startswith('type') for k,v,_,_ in w)))
n=collections.Counter()
for c,w in small:
    for k,v,_,_ in w:
        if v!='new': n[k]+=1
for k,v in sorted(n.items(),key=lambda x:-x[1]*max(1,len(users(x[0]))))[:16]: print(v,len(users(k)),k,'owner',own.get(k.split(' ',1)[1],'-'),'|',' '.join(sorted(users(k))))
print('\nnames by owner:',dict(size.most_common()))
exp=sum(len(set().union(*[users(k) for k,v,_,_ in w if v!='new'] or [set()])) for c,w in coms)/len(coms); print('modules to work on again, by the block that changed, mean:',round(exp,1),'of',len({m for s in port.values() for m in s}))
