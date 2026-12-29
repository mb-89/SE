// usage: SEFLOW=<clone of se-flow> REPO=<this repository> node page-reads.js <ref>
// Reads the list of the provisional work as the cockpit does it (src/page/pieces.js): 100 commits at a time, ten times at most, and on only while the
// list says that more follows. rows.js reads 400 at once, so it does not see when the page stops too early. Run this one after each push.
const { execFileSync } = require('child_process');
const { pieces } = require(process.env.SEFLOW + '/src/provisional.js');
const git = (...a) => execFileSync('git', ['-C', process.env.REPO, ...a], { encoding: 'utf8', maxBuffer: 1 << 28 });
const line = [];
let next = git('rev-parse', process.argv[2]).trim(), reads = 0;
for (; next && reads < 10 && (!reads || pieces(line).more); reads += 1) {
  const page = git('log', '-100', '--format=%H%x1f%P%x1f%B%x1e', next).split('\x1e').map((x) => x.trim()).filter(Boolean).map((x) => x.split('\x1f'));
  const by = new Map(page.map(([sha, parents, message]) => [sha, { sha, parent: parents.split(' ')[0], message }]));
  while (by.has(next)) { const c = by.get(next); line.push({ sha: c.sha, message: c.message }); next = c.parent; }
}
const shown = pieces(line), all = pieces(git('log', '--first-parent', '-n', '1000', '--format=%H%x1f%B%x1e', process.argv[2]).split('\x1e').map((x) => x.trim()).filter(Boolean)
  .map((x) => { const [sha, message] = x.split('\x1f'); return { sha, message }; }));
const n = (r) => `${r.pieces.length} pieces, ${r.pieces.reduce((k, p) => k + p.decisions.length, 0)} decisions`;
console.log(`the page shows ${n(shown)} after ${reads} reads; the branch holds ${n(all)}`);
if (n(shown) !== n(all) || shown.more) { console.log('NOT the same: the newest commit must hold the line "Provisional list starts after <commit>"'); process.exit(1); }
