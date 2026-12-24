from r0 import *
from t2h import *
import signal
r,p=world('c')
NP="await c.addInitScript(()=>{window.showSaveFilePicker=undefined});g.on('download',async d=>{await d.saveAs('%s/dl.html');console.log('FILE has words',require('fs').readFileSync('%s/dl.html','utf8').includes('precious words'))});await g.reload();"%(S,S)
def hub():
    return [int(d[6:]) for d in glob.glob('/proc/[0-9]*') if os.path.exists(d+'/exe') and os.readlink(d+'/exe').startswith(r.d) and 'se-hub' in os.readlink(d+'/exe')]
def bgwait(k,out):
    e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    return subprocess.Popen([r.se,'form','wait',k],cwd=p,env=e,stdin=subprocess.DEVNULL,stdout=open(out,'w'),stderr=subprocess.STDOUT)
print('=== comment thrice: notes'); 
f=p+'/docs/req/F6.md'; open(f,'w').write((REQ%'F6').replace('kind: functional\n','')); time.sleep(1)
o,l,k=form(r,p,'docs/req/F6.md')
print(node(head(l)+f"await g.fill('#se-comment','unique comment 77');await save(g);await save(g);await save(g);")[:80])
print(subprocess.run(f'grep -rc "unique comment 77" {p} {r.d}/state {r.d}/data {r.d}/home/.se 2>/dev/null | grep -v ":0"',shell=True,capture_output=True,text=True).stdout)
print('=== second tab, no picker')
o,l,k=form(r,p,'docs/req/F1.md')
print(node(head(l)+NP+f"const h=await c.newPage();h.on('download',async d=>{{await d.saveAs('{S}/dl.html');console.log('FILE has words',require('fs').readFileSync('{S}/dl.html','utf8').includes('precious words'))}});await h.goto('{l}');await g.fill('{T}','one');await save(g);await h.fill('{T}','precious words');await h.click('#se-act');await h.waitForTimeout(1500);console.log(await h.textContent('#se-says'))"))
print(se(r,p,'form dl.html')[0][:300] if os.system(f'cp {S}/dl.html {p}/dl.html')==0 else '')
print('=== broken wait: what the page says')
o,l,k=form(r,p,'docs/req/F2.md')
w=bgwait(k,S+'/w1'); time.sleep(1.5)
q=subprocess.run(['ps','-eo','user,args'],capture_output=True,text=True).stdout; print('PS',[x for x in q.split('\n') if k in x])
w.kill(); w.wait(); time.sleep(2)
print(node(head(l)+f"await g.fill('{T}','x');await save(g);"))
print('=== other OS user')
o,l,k=form(r,p,'docs/req/F3.md'); w=bgwait(k,S+'/w2'); time.sleep(1)
print(subprocess.run(['setpriv','--reuid=65534','--regid=65534','--clear-groups','bash','-c','''id -un; K=$(ps -eo args | grep -o "form wait [0-9a-f]\\{64\\}" | tail -1 | cut -d" " -f3); echo key ${K:0:6}; P=%d; U=http://127.0.0.1:$P; curl -s $U/form/$K | sed -E 's/("title": ?)"[^"]*"/\\1"by another user"/' > /tmp/o-$$; python3 -c "import json;print(json.dumps({'page':open('/tmp/o-$$').read()}))" | curl -s -H "Origin: $U" -H 'Content-Type: application/json' --data-binary @- $U/form/$K; rm /tmp/o-$$'''%r.port],capture_output=True,text=True))
time.sleep(1); print('wait says:',open(S+'/w2').read()); print([x for x in open(p+'/docs/req/F3.md') if 'title' in x])
print('=== key in files'); print(subprocess.run(f'grep -rl {k} {r.d} | head',shell=True,capture_output=True,text=True).stdout)
