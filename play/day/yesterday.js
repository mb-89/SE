// all that stands on the issues is of yesterday evening; a ready issue has no label of its state
const fs = require('fs'), f = process.env.FLOW_GITHUB, h = JSON.parse(fs.readFileSync(f, 'utf8')), r = h.repos['mb-89/rig'];
const at = new Date(Date.now() - 14 * 3600e3).toISOString();
for (const i of r.issues) {
  i.updated_at = at; i.labels = i.labels.filter((l) => l.name !== 'se:ready');
  for (const c of r.comments[i.number]) c.created_at = c.updated_at = at;
}
fs.writeFileSync(f, JSON.stringify(h));
