# traces: F54.e
import json,sys
def load(p):
    els={}
    for line in open(p):
        i=line.find('{')
        if i<0: continue
        try:o=json.loads(line[i:])
        except ValueError: continue
        els[o['id']]=o['data']
    return els
def table(d):
    cols=sorted(d['cols'],key=lambda c:d['cols'][c]['at']); rows=sorted(d['rows'].values(),key=lambda r:r['at'])
    out=[]
    for n,r in enumerate(rows):
        out.append('| '+' | '.join(str(r.get(c,'')).replace('\n','<br>') for c in cols)+' |')
        if n==0: out.append('|'+'---|'*len(cols))
    return '\n'.join(out)
def text(d): return table(d) if d.get('type')=='table' else (d.get('text') or '').strip()
def inside(d,c): return c['x']<=d.get('x',0)<=c['x']+c['w'] and c['y']<=d.get('y',0)<=c['y']+c['h']
def export(p,title):
    els=load(p)
    conts={k:d for k,d in els.items() if d.get('type')=='container'}
    def parent(k,d):
        best=None
        for ck,c in conts.items():
            if ck!=k and inside(d,c) and (best is None or c['w']*c['h']<conts[best]['w']*conts[best]['h']): best=ck
        return best
    kids={}
    for k,d in els.items():
        if d.get('type') in ('arrow','link'): continue
        kids.setdefault(parent(k,d),[]).append(k)
    def render(k,lvl):
        d=els[k]
        if d.get('type')=='container':
            s=['#'*lvl+' '+(d.get('text') or '').replace('\n',' ')]
            for c in sorted(kids.get(k,[]),key=lambda c:(els[c].get('y',0),els[c].get('x',0))): s.append(render(c,lvl+1))
            return '\n\n'.join(x for x in s if x)
        return text(d)
    top=sorted(kids.get(None,[]),key=lambda c:(els[c].get('y',0),els[c].get('x',0)))
    return f'# {title}\n\n'+'\n\n'.join(x for x in (render(k,2) for k in top) if x)+'\n'
print(export(sys.argv[1],sys.argv[2]))
