// The work item template's checks and its Bottom line (PS2.10), on the cockpit's own item checks, with no browser.
// Run: node tools/cockpit/test/workitem.cjs
'use strict';
const fs = require('fs');
const path = require('path');
const vm = require('vm');
const { execFileSync } = require('child_process');

const DIR = path.resolve(__dirname, '..');
const BODY = fs.readFileSync(path.join(__dirname, 'work-item.md'), 'utf8');

function loadChecks() {
  const html = fs.readFileSync(path.join(DIR, 'cockpit.html'), 'utf8');
  const m = /<script id="item-checks">([\s\S]*?)<\/script>/.exec(html);
  const ctx = vm.createContext({});
  vm.runInContext(m[1] + '\n;this.SEChecks = SEChecks;', ctx);
  return ctx.SEChecks;
}
const C = loadChecks();

function assert(c, msg) { if (!c) throw new Error('assert: ' + msg); }
function eq(a, b, msg) { const x = JSON.stringify(a), y = JSON.stringify(b); if (x !== y) throw new Error('assert ' + msg + ': got ' + x + ', want ' + y); }
function edit(body, from, to) { assert(body.includes(from), 'fixture has ' + JSON.stringify(from)); return body.replace(from, to); }
const issue = (body, st) => ({ number: 7, title: 'ER1.4', state: 'open', labels: [{ name: st }], body });
const probs = (body, st) => C.problems(issue(body, st || 'se:wait-output'), null);
function has(list, ...words) { return list.some((p) => words.every((w) => p.includes(w))); }

const tests = [];
const test = (name, fn) => tests.push([name, fn]);

test('T1a the sample work item has no problem', () => {
  eq(probs(BODY), [], 'problems of the sample');
});
test('T1b a missing chapter that is due is refused, by its name', () => {
  const cut = BODY.slice(0, BODY.indexOf('## Field report'));
  const p = probs(cut);
  assert(has(p, 'Field report', 'missing'), 'names the missing chapter: ' + p);
  // Not due in the design review: the same body is fine there.
  eq(probs(cut.slice(0, cut.indexOf('## Implementation')), 'se:wait-input'), [], 'design review without the later chapters');
});
test('T1c an extra section is refused', () => {
  const p = probs(edit(BODY, '## Design\n', '## Notes\n\nA note.\n\n## Design\n'));
  assert(has(p, 'Notes', 'extra section'), 'names the extra section: ' + p);
  const q = probs(edit(BODY, '## Overview\n', '## Bottom line\n\nWritten by hand.\n\n## Overview\n'));
  assert(has(q, 'Bottom line', 'extra section'), 'a written Bottom line is an extra section: ' + q);
});
test('T1d a row without its Met is refused, with the row ID', () => {
  const p = probs(edit(BODY, '| O2 | Which checks show it is done? | yes |', '| O2 | Which checks show it is done? | |'));
  assert(has(p, 'O2', 'Met'), 'names O2 and Met: ' + p);
  const q = probs(edit(BODY, '| D3 | Which traps could sink the implementation? | yes | | Wrapped errors lose the ID: errors.As in every test |\n', ''));
  assert(has(q, 'D3', 'missing'), 'names the missing row D3: ' + q);
  const r = probs(edit(BODY, '| D2 | Does it change a contract? | yes |', '| D2 | Does it change a contract? | maybe |'));
  assert(has(r, 'D2', 'maybe'), 'names the bad Met: ' + r);
});
test('T1e a point needs a known criticality and a disposition; IDs are unique', () => {
  const p = probs(edit(BODY, '| OP2 | The log has 3 more errors in its door module. | to do | #2772 |', '| OP2 | The log has 3 more errors in its door module. | urgent | |'));
  assert(has(p, 'OP2', 'urgent'), 'names the bad criticality: ' + p);
  assert(has(p, 'OP2', 'disposition'), 'names the missing disposition: ' + p);
  const q = probs(edit(BODY, '| OP3 | Offer', '| OP2 | Offer'));
  assert(has(q, 'OP2', 'twice'), 'names the double ID: ' + q);
});
test('T1f each chapter ends with its bottom line; the Overview has its Outcome and metadata', () => {
  const p = probs(edit(BODY, 'Bottom line: 14 errors get IDs', 'Summary: 14 errors get IDs'));
  assert(has(p, 'Design', 'Bottom line'), 'names the chapter without a bottom line: ' + p);
  const q = probs(edit(BODY, 'Outcome: a person', 'A person'));
  assert(has(q, 'Overview', 'Outcome'), 'names the missing Outcome: ' + q);
  const r = probs(edit(BODY, 'guidance: [work agent, Go code, error messages]\n', ''));
  assert(has(r, 'guidance'), 'names the missing metadata: ' + r);
});
test('T1g the mockup question is asked of a page only', () => {
  const p = probs(edit(BODY, 'kind: port', 'kind: page'));
  assert(has(p, 'D6', 'missing'), 'a page needs D6: ' + p);
});
test('T1i a body with the chapter Overview is a work item, as the card runner reads it; it needs its template line', () => {
  const b = edit(BODY, 'template: work-item\n', '');
  assert(C.isWorkItem(b), 'Overview makes it a work item');
  assert(has(probs(b), 'template', 'work-item'), 'names the missing template line: ' + probs(b));
  assert(!C.isWorkItem('---\nestimate_min: 5\n---\n# X\n\n## For the person\n\n- One.\n'), 'the old form is no work item');
});
test('T2 a Met other than yes needs an explanation', () => {
  const p = probs(edit(BODY, '| O3 | Do the run flags follow the criteria? | partly | | Implementation not trivial: texts reach the person. |', '| O3 | Do the run flags follow the criteria? | partly | | |'));
  assert(has(p, 'O3', 'explanation'), 'names O3: ' + p);
  // Yes needs none.
  eq(probs(edit(BODY, '| D2 | Does it change a contract? | yes | | No |', '| D2 | Does it change a contract? | yes | | |')), [], 'yes without evidence');
});
test('T3a the Bottom line of the implementation lists the red and yellow lines, the points and the ! rows, most critical first', () => {
  const w = C.workItem(BODY);
  const b = C.bottomLine(w, 'implementation');
  eq(b.lines.map((l) => l.id + ':' + l.colour), ['OP3:r', 'F6:r', 'M1:y', 'DV1:y', 'OP2:g'], 'lines');
  eq(b.shares, { g: 20, y: 40, r: 40 }, 'shares');
  eq(b.bottoms.map((x) => x.chapter), ['Overview', 'Design', 'Implementation', 'Field report'], 'chapter bottom lines');
});
test('T3b the Bottom line of the design', () => {
  const b = C.bottomLine(C.workItem(BODY), 'design');
  eq(b.lines.map((l) => l.id + ':' + l.colour), ['D4:r', 'O3:y', 'OP1:g'], 'lines');
  eq(b.shares, { g: 75, y: 13, r: 12 }, 'shares');
});
test('T3c colours: a point is red at the highest criticality or with no issue', () => {
  const w = C.workItem(edit(BODY, '| DV1 | "Store not readable" split into two errors. | risk | #2775 |', '| DV1 | "Store not readable" split into two errors. | breaking | #2775 |'));
  eq(C.bottomLine(w, 'implementation').lines.map((l) => l.id + ':' + l.colour), ['DV1:r', 'OP3:r', 'F6:r', 'M1:y', 'OP2:g'], 'breaking is red, in body order among the red');
});
test('T4a blockers: a red line not blessed, or a sent-back line, blocks Bless', () => {
  const lines = C.bottomLine(C.workItem(BODY), 'implementation').lines;
  eq(C.blockers(lines, {}), ['OP3', 'F6'], 'red lines block');
  eq(C.blockers(lines, { OP3: 'bless', F6: 'bless' }), [], 'blessed red lines do not');
  eq(C.blockers(lines, { OP3: 'bless', F6: 'bless', M1: 'send-back' }), ['M1'], 'a sent-back line blocks');
});
test('T5a a line is found by its ID after an edit', () => {
  const moved = edit(BODY, '| D1 | Are all interfaces named? | yes |', '| D4 | Will the implementation be trivial? | no | ! | Now a longer reason. |\n| D1 | Are all interfaces named? | yes |')
    .replace('| D4 | Will the implementation be trivial? | no | ! | A text the person reads changes. |\n', '');
  const l = C.bottomLine(C.workItem(moved), 'design').lines.find((x) => x.id === 'D4');
  assert(l && l.evidence === 'Now a longer reason.', 'D4 is found with its new text');
});
test('T1h check.cjs refuses a bad work item with exit 1', () => {
  const tmp = fs.mkdtempSync(path.join(require('os').tmpdir(), 'wi-'));
  const f = path.join(tmp, 'issue.json');
  fs.writeFileSync(f, JSON.stringify(issue(edit(BODY, '| O2 | Which checks show it is done? | yes |', '| O2 | Which checks show it is done? | |'), 'se:wait-output')));
  let code = 0, out = '';
  try { execFileSync('node', [path.join(DIR, 'check.cjs'), f], { encoding: 'utf8' }); } catch (e) { code = e.status; out = e.stdout; }
  eq(code, 1, 'exit code');
  assert(out.includes('O2'), 'names O2: ' + out);
});

let failed = 0;
for (const [name, fn] of tests) {
  try { fn(); console.log('PASS ' + name); } catch (e) { failed++; console.log('FAIL ' + name + ': ' + (e && e.message)); }
}
console.log(failed ? failed + ' failed' : 'all passed');
process.exitCode = failed ? 1 : 0;
