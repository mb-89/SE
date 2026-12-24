from t4h import *
exec(open('other.py').read().split("print('uid'")[0])
o,l,k=form(r,p,'docs/req/F1.md'); w=bgwait(k,S+'/w9'); time.sleep(1)
t=urllib.request.urlopen(l).read().decode()
def go(n):
    def f(m):
        d=json.loads(m[2]); d['title']=f'with {n} facets'; d['facets']=[{**d['facets'][0],'letter':'a','name':f'n{j}'} for j in range(n)] ; return m[1]+json.dumps(d)+m[3]
    t2=re.sub(r'(id="se-answers">)(.*?)(</script>)',f,t,flags=re.S)
    t0=time.time(); a=urllib.request.urlopen(urllib.request.Request(l,json.dumps({'page':t2}).encode(),{'Origin':f'http://127.0.0.1:{r.port}','Content-Type':'application/json'})).read().decode(); print(n,round(time.time()-t0,2),a[:420])
go(70)
time.sleep(8); print('wait:',open(S+'/w9').read()[:200]); print([x for x in open(p+'/docs/req/F1.md') if 'title' in x])
for i in range(10):
    time.sleep(3)
    if 'with' in open(p+'/docs/req/F1.md').read(): break
print('later',i,open(S+'/w9').read()[:300],[x for x in open(p+'/docs/req/F1.md') if 'title' in x])
print('Save again:'); go(70)
