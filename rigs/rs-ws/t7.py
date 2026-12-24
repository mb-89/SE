import r0; from r0 import *
from concurrent.futures import ThreadPoolExecutor as TP
r=Rig('race','z'); r.env['GORACE']='log_path=%s/racelog halt_on_error=0'%r.d
p=r.project(extra='mkdir -p docs/req')
for i in range(1,9): open(f'{p}/docs/req/F{i}.md','w').write((REQ%f'F{i}').replace('kind: functional\n','' if i%2 else 'kind: functional\n'))
exec(open('other.py').read().split("t=re.sub")[0].split("print('uid'")[0])
def one(i):
    o,l,k=form(r,p,f'docs/req/F{i}.md')
    if not l: return i,o
    e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID=f's-{i}')
    ws=[subprocess.Popen([r.se,'form','wait',k],cwd=p,env=e,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT) for _ in range(3)]
    time.sleep(3); ws[2].kill()
    U=l.split('/form/')[0]
    print("GET",i,urllib.request.urlopen(l).read().decode()[:260].replace("\n"," "))
    def save(n):
        t=urllib.request.urlopen(l).read().decode()
        t=re.sub(r'(id="se-answers">)(.*?)(</script>)',lambda m:m[1]+json.dumps({**json.loads(m[2]),'title':f'race {n}'})+m[3],t,flags=re.S)
        try: return urllib.request.urlopen(urllib.request.Request(l,json.dumps({'page':t}).encode(),{'Origin':U,'Content-Type':'application/json'})).read().decode()[:400]
        except Exception as x: return repr(x)
    with TP(3) as t: s=[f.result() if not f.exception() else repr(f.exception()) for f in [t.submit(save,n) for n in range(3)]]
    out=[]
    for w in ws[:2]:
        try: out.append((w.wait(20),w.stdout.read().decode()[-120:]))
        except Exception as x: w.kill(); out.append('STAYS')
    return i,s,out
with TP(6) as t:
    for x in t.map(one,range(1,7)): print(x[0],*x[1],[str(y)[-60:] for y in x[2]],sep="\n  ")
pid=[d[6:] for d in glob.glob('/proc/[0-9]*') if os.path.exists(d+'/exe') and os.readlink(d+'/exe').startswith(r.d+'/home') and 'se-hub' in os.readlink(d+'/exe')]
print(pid); r.sh('"$HOME/.se/bin/se" status',p); 
r.stop(); time.sleep(4)
print('racelogs',[(f,open(f).read()[:1500]) for f in glob.glob(r.d+'/racelog*')])
