const h=JSON.parse(require('fs').readFileSync(process.env.FLOW_GITHUB));const r=h.repos['mb-89/rig'];
for(const i of r.issues) console.log(i.number,i.labels.map(l=>l.name).join(','),'|',(r.comments[i.number]||[]).map(c=>c.body.slice(0,300).replace(/\n/g,' ')).join(' || '));
console.log(Object.keys(r), Object.keys(h));
