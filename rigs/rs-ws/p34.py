from r0 import *
from t2h import *
r,p=world('p')
for t in ('src/x.md','../../out.md','.git/x.md','docs/req/x.txt'): print('to',t,'->',form(r,p,'form-requirement --to '+t)[0].strip()[:230])
SV="const sv=async(m)=>{await g.click('#se-act');await g.waitForTimeout(3500);console.log(m,(await g.textContent('#se-says')).slice(0,330),'| disabled',await g.isDisabled('#se-act'))};"
print('=== 3 deleted meanwhile'); o,l,k=form(r,p,'docs/req/F4.md')
print(node(head(l)+SV+f"g.on('download',async d=>{{const q='{S}/dl.html';await d.saveAs(q);console.log('FILE HOLDS WORDS',require('fs').readFileSync(q,'utf8').includes('precious words'))}});await g.fill('{T}','precious words');require('fs').unlinkSync('{p}/docs/req/F4.md');await g.waitForTimeout(800);await sv('1');await sv('2');"))
print('=== 4 typing during a Save'); o,l,k=form(r,p,'docs/req/F1.md')
print(node(head(l)+SV+f"await g.route('**/form/*',async x=>{{if(x.request().method()=='POST')await new Promise(z=>setTimeout(z,1500));await x.continue()}});await g.fill('{T}','First');await g.click('#se-act');await g.waitForTimeout(300);await g.fill('{W}','typed while SE saves');await g.waitForTimeout(3500);console.log('A',await g.textContent('#se-says'),'| disabled',await g.isDisabled('#se-act'));await sv('B');await g.fill('{W}','typed after complete');await g.waitForTimeout(300);console.log('C',await g.textContent('#se-says'),'| disabled',await g.isDisabled('#se-act'));await sv('D');"))
print([x for x in open(p+'/docs/req/F1.md') if x.startswith(('why','title'))])
r.stop()
