import json,sys
els={}
for l in open(sys.argv[1]):
    i=l.find('{'); 
    if i<0: continue
    try: e=json.loads(l[i:])
    except Exception: continue
    els[e['id']]=e['data']
def md(id):
    d=els[id]
    if d['type']=='table':
        cols=sorted(d['cols'],key=lambda c:d['cols'][c]['at'])
        rows=sorted(d['rows'].values(),key=lambda r:r['at'])
        out=[]
        for j,r in enumerate(rows):
            out.append('| '+' | '.join(str(r.get(c,'')).replace('\n','<br>').replace('|','\\|') for c in cols)+' |')
            if j==0: out.append('|'+'---|'*len(cols))
        return '\n'.join(out)
    return d.get('text','')
parts=['# Chapter 4 Candidates: method and first pass on SE','',
 '## Chapter intro',md('e724'),'',md('e768'),'',md('e733'),'',
 '## Step models']
for s in ['e780','e797','e813','e831','e847']: parts+=[md(s),'']
parts+=['## Outputs of the first pass']
for s in ['e916','e917','e918','e919','e920','e921','e922','e923','e924','e925','e926','e927','e928','e929','e930','e931','e932','e933','e934','e935','e936','e937','e938','e939','e940','e941','e942']:
    d=els[s]; parts+=[('### '+d['text']) if d['type']=='text' else md(s),'']
open('chapter4.md','w').write('\n'.join(parts))
print(len('\n'.join(parts)))
