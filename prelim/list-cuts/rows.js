// usage: node rows.js <ref> [full]   prints the rows of "Done without you" as the page would get them
const { execFileSync } = require('child_process');
// SEFLOW: the folder of a clone of se-flow (0b28cda or newer); REPO: the folder of this repository
const p = require(process.env.SEFLOW + '/src/provisional.js');
const out = execFileSync('git', ['-C', process.env.REPO, 'log', '--first-parent', '-n', '400', '--format=%H%x1f%B%x1e', process.argv[2]], { maxBuffer: 1 << 28 }).toString();
const commits = out.split('\x1e').map((x) => x.trim()).filter(Boolean).map((x) => { const [sha, message] = x.split('\x1f'); return { sha, message }; });
const r = p.pieces(commits);
let theme = null, n = 0;
for (const x of [...r.pieces].sort((a, b) => (a.theme || '').localeCompare(b.theme || ''))) {
  if (x.theme !== theme) { theme = x.theme; console.log(`\n## ${theme || '(no theme)'}`); }
  n += x.decisions.length;
  console.log(`- ${x.id}${x.number ? ' #' + x.number : ''} | ${x.what} | sees: ${x.sees} | decisions ${x.decisions.length}`);
  if (process.argv[3]) for (const d of x.decisions) console.log(`    * ${d.choice}\n        instead: ${d.instead}\n        why: ${d.why}`);
}
console.log(`\npieces ${r.pieces.length}, decisions ${n}, more ${r.more}`);
