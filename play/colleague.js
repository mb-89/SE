// A colleague with nothing but a browser, no network and no SE.
//   node colleague.js look  <copy.html> <picture.png>                 what they see: the text of the page, and a picture
//   node colleague.js write <copy.html> <saved.html> <name> "<words of a paragraph>=<comment>" ...     comments there, and saves
const {chromium}=require('playwright');const path=require('path');
(async()=>{const [,,what,file,out,who,...notes]=process.argv;const b=await chromium.launch();const c=await b.newContext({offline:true,viewport:{width:1100,height:900},acceptDownloads:true});const p=await c.newPage();
p.setDefaultTimeout(6000);await p.addInitScript(()=>{window.showSaveFilePicker=undefined});p.on('dialog',d=>d.accept(who||'Colleague'));
await p.goto('file://'+path.resolve(file));await p.waitForTimeout(900);
if(what==='look'){console.log((await p.locator('body').innerText()).slice(0,6000));await p.screenshot({path:out,fullPage:true});return b.close()}
await p.click('[aria-label="Open bars menu"]');await p.click('[aria-label="Dock Comments right"]');await p.waitForTimeout(500);await p.keyboard.press('Escape');
const name=p.locator('input:visible:not([placeholder])').first();if(await name.count()){await name.fill(who);await name.press('Tab')}
for(const n of notes){const [at,...t]=n.split('=');const el=p.locator('[data-node-id]',{hasText:at}).last();if(!await el.count()){console.log('no paragraph has: '+at);continue}
 await el.scrollIntoViewIfNeeded();const y=(await el.boundingBox()).y;const bs=p.locator('button:visible',{hasText:'💬'});const ys=await bs.evaluateAll(es=>es.map(e=>e.getBoundingClientRect().top));
 let i=0;ys.forEach((v,k)=>{if(Math.abs(v-y)<Math.abs(ys[i]-y))i=k});await bs.nth(i).click();await p.waitForTimeout(400);await p.keyboard.type(t.join('='));await p.waitForTimeout(300);console.log('commented beside: '+at)}
const [d]=await Promise.all([p.waitForEvent('download'),p.locator('button:visible',{hasText:'Save'}).first().click()]);await d.saveAs(out);console.log('saved '+out);await b.close()})().catch(e=>{console.log('the colleague is stuck: '+e.message.split('\n')[0]);process.exit(1)})
