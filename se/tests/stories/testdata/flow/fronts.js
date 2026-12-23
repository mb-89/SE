// The build of story 11 on the stand-in for GitHub: node fronts.js <what>, with the file of github.js in $FLOW_GITHUB.
//   start    the project rig: WP-7 and WP-8 wait with their output, WP-12 to WP-14 with their design input. A worker builds
//            WP-9, on which WP-14 rests. Workers design WP-15 to WP-19.
//   blessed  the person has blessed the design input of WP-15 to WP-19: the comment and the label that the page writes
//   pushed   the workers of WP-15 to WP-19 have pushed their commits to their branches, and their texts lie here as <number>.md
//   plan     prints the plan: each issue with its title, its labels and what it waits for
//   input <n>  prints the design input of an issue
'use strict';
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const LATER = [15, 16, 17, 18, 19];
const sha = (t) => crypto.createHash('sha256').update(t).digest('hex');
const like = (part, n) => part.replace(/ER1\.4/g, `WP-${n}`).replace('se/internal/learn/notes/, se/internal/log/', `parts/${n}/`)
  .replace('refs: ["ER1.0: the error shape and its check"]', n === 14 ? 'in: [WP-9]\nrefs: []' : 'refs: []');
const [input, output] = fs.readFileSync(path.join(__dirname, 'work-item.md'), 'utf8').split(/(?=^## Implementation$)/m);
const row = '## Versions\n\n| Version | Date | Event | By | What changed |\n|---|---|---|---|---|\n| v1 | 2026-12-20 | Implementation | | The part is built. |\n\n';
const whole = (n) => like(input.replace(/^# /m, `${row}# `) + output.replace(/Work 41 min.*?conflict/, 'Most went into a merge conflict'), n);
// An open point is no trivial build, and WP-14 gets one.
const design = (n) => (n === 14 ? like(input, n).replace('implementation_trivial: true', 'implementation_trivial: false').replace(/(\| D4 \|.*\?) \| yes/, '$1 | no') : like(input, n)).trimEnd();
const labels = (state) => ['se:package', `se:${state}`].map((name) => ({ name }));

const does = {
  start(repo) {
    const one = repo.issues[0], at = '2026-12-20T00:00:00Z';
    const issue = (state, text) => (n) => ({ ...one, number: n, title: `Part ${n} of the rig`, body: text(n), labels: labels(state), updated_at: at, waits_on: [] });
    const claim = (phase) => (n) => [n, [{ ...one, id: n, created_at: new Date().toISOString(), body: `Claimed by it (${phase}).\n\n<!-- flow:claim {"owner":"session:session_of_worker_${n}"} -->` }]];
    repo.issues = [...[7, 8].map(issue('wait-output', whole)), issue('build', design)(9), ...[12, 13, 14].map(issue('wait-input', design)), ...LATER.map(issue('design', design))];
    repo.comments = Object.fromEntries([claim('build')(9), ...LATER.map(claim('design'))]);
  },
  blessed(repo) {
    for (const issue of repo.issues.filter((i) => LATER.includes(i.number))) {
      const answer = { v: 1, tab: 'input', act: 'bless', body_sha256: sha(issue.body) };
      Object.assign(issue, { labels: labels('input-blessed'), updated_at: new Date().toISOString() });
      repo.comments[issue.number].push({ ...issue, id: 100 + issue.number, created_at: issue.updated_at, body: `<!-- se:answer ${JSON.stringify(answer)} -->\n**Blessed** (design input)\n` });
    }
  },
  pushed(repo) {
    repo.pushed = Object.fromEntries(LATER.map((n) => [`work/WP-${n}`, [`parts/${n}/part.go`]]));
    for (const n of LATER) fs.writeFileSync(`${n}.md`, whole(n));
  },
  plan: (repo) => console.log(repo.issues.map((i) => [i.number, i.title, ...i.labels.map((l) => l.name), `waits on ${i.waits_on}`].join(' ')).join('\n')),
  input: (repo, n) => console.log(repo.issues.find((i) => i.number === Number(n)).body.replace(/^[^]*?(?=^## Design$)/m, '')),
};

const file = process.env.FLOW_GITHUB, hub = JSON.parse(fs.readFileSync(file, 'utf8'));
does[process.argv[2]](hub.repos['mb-89/rig'], process.argv[3]);
fs.writeFileSync(file, JSON.stringify(hub));
