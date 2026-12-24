import json
T='''[data-n="title"] textarea'''
W='''[data-n="why"] textarea'''
S1='''[data-n="statement"] textarea'''
def head(l,n='g'): return f'''
const c=await b.newContext({{acceptDownloads:true}});const {n}=await c.newPage();{n}.on('pageerror',e=>console.log('PAGEERR',e.message));{n}.on('console',m=>console.log('CONSOLE',m.text()));{n}.on('download',d=>console.log('DOWNLOAD',d.suggestedFilename()));
await {n}.goto({json.dumps(l)});
const save=async(g)=>{{await g.click('#se-act');await g.waitForFunction(()=>{{const t=document.querySelector('#se-says').textContent;return t&&t!='Saving.'}});console.log('SAYS',await g.textContent('#se-says'),'| disabled',await g.isDisabled('#se-act'))}};
'''
