import re,subprocess
R='/tmp/claude-0/s/696064399085/scratchpad/r-cn'
def show(c,f): return subprocess.run(['git','-C',R,'show',f'{c}:{f}'],capture_output=True,text=True,check=True).stdout
def parse(t):
    out={}; order=[]
    for l in t.split('\n'):
        l=l.strip()
        if l.startswith('{ID:'):
            l=l.replace('errid.',''); i=re.match(r'\{ID: (\w+), Name: "([^"]+)"',l); out[i[1]]=l; order.append(i[1])
    return out,order
o,oo=parse(show('ce7949a98','se/internal/errid/ids_gen.go')); n,no=parse(show('HEAD','se/internal/errid/register/entries_gen.go'))
print(len(o),len(n),'only old',set(o)-set(n),'only new',set(n)-set(o)); print('changed',[(o[k],n[k]) for k in o if k in n and o[k]!=n[k]]); print('order same',oo==no)
c=lambda t:dict(re.findall(r'^\s*(\w+)\s+(?:known|ID)?\s*=?\s*(?:known\()?("[^"]+")',t,re.M))
a=show('ce7949a98','se/internal/errid/ids_gen.go'); fs=subprocess.run(['git','-C',R,'ls-files','se/internal/errid'],capture_output=True,text=True).stdout.split(); print(fs)
