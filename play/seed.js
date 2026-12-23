// The issues of the project rig in the stand-in for GitHub: node seed.js <number>=<state> ..., after github.sh. It replaces what is there.
//   ready        nobody has it yet
//   design       its design waits for the person
//   commented    the same, with a comment of the person that no word answers yet
//   sent-back    the person sent the design back, with a comment on a line
//   blessed      the design is blessed: a worker may build it
//   output       its result waits for the person
'use strict';
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const FLOW = path.join(__dirname, 'flow');
const sha = (t) => crypto.createHash('sha256').update(t).digest('hex');
const [input, output] = fs.readFileSync(path.join(FLOW, 'work-item.md'), 'utf8').split(/(?=^## Implementation$)/m);
const row = '## Versions\n\n| Version | Date | Event | By | What changed |\n|---|---|---|---|---|\n| v1 | 2026-12-20 | Implementation | | The part is built. |\n\n';
const like = (t, n) => t.replace(/ER1\.4/g, `WP-${n}`).replace('se/internal/learn/notes/, se/internal/log/', `parts/${n}/`).replace('refs: ["ER1.0: the error shape and its check"]', 'refs: []');
const design = (n) => like(input, n).trimEnd();
const whole = (n) => like(input.replace(/^# /m, `${row}# `) + output, n);
const mark = (v) => `<!-- se:answer ${JSON.stringify({ v: 1, ...v })} -->\n`;
const states = {
  ready: ['se:ready', design, () => []],
  design: ['se:wait-input', design, () => []],
  commented: ['se:wait-input', design, () => ['Which sensor does this part read? Please say it in the design.']],
  'sent-back': ['se:sent-back', design, (b) => [`${mark({ tab: 'input', act: 'send-back', body_sha256: sha(b) })}**Sent back** (design input)\n\n- The design does not say what happens when the sensor is silent.\n`]],
  blessed: ['se:input-blessed', design, (b) => [`${mark({ tab: 'input', act: 'bless', body_sha256: sha(b) })}**Blessed** (design input)\n`]],
  output: ['se:wait-output', whole, () => []],
};

const file = process.env.FLOW_GITHUB, hub = JSON.parse(fs.readFileSync(file, 'utf8')), repo = hub.repos['mb-89/rig'], one = repo.issues[0];
const now = new Date().toISOString();
repo.issues = [];
repo.comments = {};
for (const arg of process.argv.slice(2)) {
  const [n, state] = [Number(arg.split('=')[0]), arg.split('=')[1]];
  if (!n || !states[state]) throw new Error(`"${arg}" is no <number>=<state>; expected a state of ${Object.keys(states).join(', ')}; remedy: node seed.js 12=design 15=blessed`);
  const [label, text, says] = states[state], body = text(n);
  repo.issues.push({ ...one, number: n, title: `Part ${n} of the rig`, body, labels: ['se:package', label].map((name) => ({ name })), updated_at: now, waits_on: [] });
  repo.comments[n] = says(body).map((t, i) => ({ ...one, id: n * 100 + i, created_at: now, updated_at: now, body: t }));
}
fs.writeFileSync(file, JSON.stringify(hub));
