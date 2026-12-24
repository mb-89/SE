from t2h import *
from r0 import *
r=Rig('new','d'); r.env['CLAUDE_CODE_REMOTE']='true'; p=r.project(extra='mkdir -p docs/req'); open(p+'/docs/req/F1.md','w').write(REQ%'F1')
for a,to in(('docs/req/F1.md',''),('form-requirement --to docs/req/n.md',' --to docs/req/n.md')):
    o,c=se(r,p,'form '+a); print(o); f=re.search(r'review/\S+\.html',o).group(0)
    js=head('file://'+p+'/'+f).replace("const g=await","await c.addInitScript(()=>{window.showSaveFilePicker=undefined});const g=await")
    print(node(js+f"g.on('download',async d=>{{await d.saveAs('{p}/back.html')}});await g.locator('[data-n=\"id\"]').locator('input,textarea').first().fill('F9').catch(e=>0);await g.fill('{T}','by file');await save(g);await g.waitForTimeout(500)",120))
    print(se(r,p,'form back.html'+to)[0][:300])
r.stop()
