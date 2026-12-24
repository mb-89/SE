from t4h import *
print('=== other OS user')
o,l,k=form(r,p,'docs/req/F3.md'); w=bgwait(k,S+'/w2'); time.sleep(1)
q=subprocess.run(['setpriv','--reuid=65534','--regid=65534','--clear-groups','python3','-c',open(S+'/other.py').read(),str(r.port)],capture_output=True,text=True); print(q.stdout,q.stderr[-300:])
time.sleep(1); print('wait says:',open(S+'/w2').read()); print([x for x in open(p+'/docs/req/F3.md') if 'title' in x])
CUT="const go=async(m)=>{await g.click('#se-act');const t=Date.now();let s='';for(let i=0;i<60;i++){await g.waitForTimeout(500);s=await g.textContent('#se-says');if(s!='Saving.')break}console.log(m,(Date.now()-t)+' ms',s,'| disabled',await g.isDisabled('#se-act'))};const sh=x=>{try{require('child_process').execSync(x)}catch(e){}};"
for name,sig in(('kill -9','-9'),('TERM','-15')):
    print('=== hub ends by',name)
    r.sh('"$HOME/.se/bin/se" status',p); time.sleep(1)
    o,l,k=form(r,p,'docs/req/F2.md'); w=bgwait(k,S+'/w3'); time.sleep(1.5); h=hub(); print('hubs',h)
    print(node(head(l)+NP+CUT+f"await g.fill('{T}','precious words');sh('kill {sig} {' '.join(map(str,h))}');await go('SAVE');await g.waitForTimeout(3000);"))
    time.sleep(2); print('wait',w.poll(),open(S+'/w3').read()); print('hubs now',hub())
    if w.poll() is None: w.kill()
print('=== hub that hangs (STOP)')
r.sh('"$HOME/.se/bin/se" status',p); time.sleep(1)
o,l,k=form(r,p,'docs/req/F2.md'); h=hub()
print(node(head(l)+NP+CUT+f"await g.fill('{T}','precious words');sh('kill -STOP {' '.join(map(str,h))}');await go('SAVE');"))
os.system('kill -CONT '+' '.join(map(str,h)))
print(se(r,p,'hub --help')[0][:800])
