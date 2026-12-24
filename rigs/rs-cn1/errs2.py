import subprocess,re,yaml
R='/tmp/claude-0/s/696064399085/scratchpad/r-cn'
g=lambda *a: subprocess.run(['git','-C',R,*a],capture_output=True,text=True,check=True).stdout
def consts(c): return dict(re.findall(r'^const (\w+) known = ("[^"]+")',g('show',f'{c}:se/internal/errid/ids_gen.go'),re.M))
a,b=consts('ce7949a98'),consts('HEAD'); print('consts',len(a),len(b),'same',a==b, set(a.items())^set(b.items()))
def ent(c):
    out={}
    for f in g('ls-tree','-r','--name-only',c,'se').split():
        if f.endswith('.yaml') and ('module.yaml' in f or 'process' in f):
            try: d=yaml.safe_load(g('show',f'{c}:{f}'))
            except Exception: continue
            if isinstance(d,dict):
                for k in('errors','rules'):
                    for e in d.get(k) or []:
                        if isinstance(e,dict) and 'id' in e: out[e['id']]=(f,e)
    return out
x,y=ent('ce7949a98'),ent('HEAD'); print('entries',len(x),len(y),'gone',set(x)-set(y),'came',set(y)-set(x))
for i in x:
    if i in y and x[i][1]!=y[i][1]: print(i,x[i],'\n   ->',y[i])
    if i in y and x[i][0]!=y[i][0]: print('moved',i,x[i][0],y[i][0])
