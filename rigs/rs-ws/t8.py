from t4h import *
from concurrent.futures import ThreadPoolExecutor as TP
exec(open('other.py').read().split("print('uid'")[0])
F={}
for i in range(1,9): F[i]=form(r,p,f'docs/req/F{i}.md')[1]
pages={i:urllib.request.urlopen(F[i]).read().decode() for i in F}
def save(i):
    t=re.sub(r'(id="se-answers">)(.*?)(</script>)',lambda m:m[1]+json.dumps({**json.loads(m[2]),'title':f'word {i}'})+m[3],pages[i],flags=re.S)
    t0=time.time(); a=urllib.request.urlopen(urllib.request.Request(F[i],json.dumps({'page':t}).encode(),{'Origin':f'http://127.0.0.1:{r.port}','Content-Type':'application/json'})).read().decode(); return i,round(time.time()-t0,2),a
print(save(1)); print(save(2))
def snap(n): return se(r,p,f'snapshot form-requirement --choices item=F{n}')[0][:150]
with TP(12) as t:
    ss=[t.submit(snap,1+n%8) for n in range(8)]; time.sleep(.3)
    for i in t.map(save,range(3,9)): print(i)
    print(ss[0].result())
time.sleep(3)
for i in F: print(i,[x.strip() for x in open(f'{p}/docs/req/F{i}.md') if 'title' in x])
