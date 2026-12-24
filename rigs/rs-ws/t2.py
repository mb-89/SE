from r0 import *
r,p=world('a')
T='''[data-n="title"] textarea'''
W='''[data-n="why"] textarea'''
S1='''[data-n="statement"] textarea'''
def head(l,n='g'): return f'''
const c=await b.newContext({{acceptDownloads:true}});const {n}=await c.newPage();{n}.on('pageerror',e=>console.log('PAGEERR',e.message));{n}.on('console',m=>console.log('CONSOLE',m.text()));{n}.on('download',d=>console.log('DOWNLOAD',d.suggestedFilename()));
await {n}.goto({json.dumps(l)});
const save=async(g)=>{{await g.click('#se-act');await g.waitForFunction(()=>{{const t=document.querySelector('#se-says').textContent;return t&&t!='Saving.'}});console.log('SAYS',await g.textContent('#se-says'),'| disabled',await g.isDisabled('#se-act'))}};
'''
print('=== 1 new item, in src: fill, Save twice')
o,l,k=form(r,p,'form-requirement --to src/x.md')
print(node(head(l)+f"await g.fill('{T}','Words of the person');await save(g);await save(g);"), os.path.exists(p+'/src/x.md'))
o,l,k=form(r,p,'form-requirement --to ../../out.md')
print(node(head(l)+f"await g.fill('{T}','Words of the person');await save(g);await save(g);"), os.path.exists(p+'/../../out.md'))
print('=== 2 new item: id and title, Save; then change the title and add why, Save')
o,l,k=form(r,p,'form-requirement --to docs/req/n.md')
print(node(head(l)+f"await g.locator('[data-n=\"id\"]').locator('input,textarea').first().fill('F77');await g.fill('{T}','First');await save(g);await g.fill('{T}','Second, better');await g.fill('{W}','Long reason that the person typed');await save(g);await save(g);"))
print(subprocess.run(['cat',p+'/docs/req/n.md'],capture_output=True,text=True).stdout)
print('=== 3 existing with an open answer: change title, Save, change again, Save')
f=p+'/docs/req/F2.md'; open(f,'w').write((REQ%'F2').replace('kind: functional\n',''))
time.sleep(1); o,l,k=form(r,p,'docs/req/F2.md')
print(node(head(l)+f"await g.fill('{T}','First');await save(g);await g.fill('{T}','Second, better');await g.fill('{W}','new why');await save(g);await save(g);"))
print(open(f).read())
