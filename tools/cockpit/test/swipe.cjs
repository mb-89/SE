// Swipe (CP1.13): the gesture and the deck order, on the cockpit's own pure functions, with no browser; and the Pages
// workflow that serves the page to a phone.
// Run: node tools/cockpit/test/swipe.cjs
'use strict';
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const DIR = path.resolve(__dirname, '..');
const ROOT = path.resolve(DIR, '..', '..');
function loadChecks() {
  const html = fs.readFileSync(path.join(DIR, 'cockpit.html'), 'utf8');
  const m = /<script id="item-checks">([\s\S]*?)<\/script>/.exec(html);
  const ctx = vm.createContext({});
  vm.runInContext(m[1] + '\n;this.SEChecks = SEChecks;', ctx);
  return ctx.SEChecks;
}
const C = loadChecks();
function eq(a, b, msg) { const x = JSON.stringify(a), y = JSON.stringify(b); if (x !== y) throw new Error('assert ' + msg + ': got ' + x + ', want ' + y); }
function assert(c, msg) { if (!c) throw new Error('assert: ' + msg); }

const tests = [];
const test = (name, fn) => tests.push([name, fn]);

// A card of 360 × 600 px: right and left need 108 px, up needs 150 px, or a fling of 0.5 px/ms over 40 px.
const W = 360, H = 600;
test('S1 right blesses, left sends back, past 30% of the width (F56.b, F56.d)', () => {
  eq(C.swipeOf(120, 10, 1000, W, H, false), 'bless', 'right');
  eq(C.swipeOf(-120, -30, 1000, W, H, true), 'send-back', 'left, also with some upward move');
  eq(C.swipeOf(100, 0, 1000, W, H, false), null, 'a slow short move');
});
test('S2 a fast fling counts below the distance; a tap or a jitter does not', () => {
  eq(C.swipeOf(60, 5, 80, W, H, false), 'bless', 'a fling right');
  eq(C.swipeOf(-60, 5, 80, W, H, false), 'send-back', 'a fling left');
  eq(C.swipeOf(30, 0, 20, W, H, false), null, 'under 40 px is no fling');
  eq(C.swipeOf(0, 0, 0, W, H, true), null, 'a tap');
});
test('S3 up parks only at the end of the text; down never parks (F56.a)', () => {
  eq(C.swipeOf(10, -200, 1000, W, H, true), 'park', 'up at the end');
  eq(C.swipeOf(10, -200, 1000, W, H, false), null, 'up above the end scrolls');
  eq(C.swipeOf(0, -60, 80, W, H, true), 'park', 'a fling up at the end');
  eq(C.swipeOf(0, 300, 1000, W, H, true), null, 'down');
  eq(C.swipeOf(0, -100, 1000, W, H, true), null, 'up, short and slow');
});
test('S4 a diagonal goes to the larger axis', () => {
  eq(C.swipeOf(130, -120, 1000, W, H, true), 'bless', 'more right than up');
  eq(C.swipeOf(120, -200, 1000, W, H, true), 'park', 'more up than right');
});
test('S5 the deck: the unparked cards in the given order, then the parked ones in it (F56.a)', () => {
  const items = [{ n: 1, v: 1 }, { n: 2, v: 5, p: true }, { n: 3, v: 3 }, { n: 4, v: 9, p: true }, { n: 5, v: 7 }];
  const byValue = (xs) => xs.slice().sort((a, b) => b.v - a.v);
  eq(C.swipeOrder(items, (i) => !!i.p, byValue).map((i) => i.n), [5, 3, 1, 4, 2], 'parked last, each part by value');
  eq(C.swipeOrder([], (i) => !!i.p, byValue), [], 'an empty queue');
  eq(C.swipeOrder(items.filter((i) => i.p), (i) => !!i.p, byValue).map((i) => i.n), [4, 2], 'only parked ones');
});
test('S6 the Pages workflow publishes only the cockpit, at /cockpit/, on a change in main or by hand (IF6)', () => {
  const y = fs.readFileSync(path.join(ROOT, '.github', 'workflows', 'pages.yml'), 'utf8');
  assert(/^name: pages$/m.test(y) && /group: pages\b/.test(y), 'one workflow and one group for the whole site');
  assert(/push:\s*\n\s*branches: \[main\]\s*\n\s*paths: \[tools\/cockpit\/cockpit\.html, \.github\/workflows\/pages\.yml\]/.test(y), 'on a push to main that changes a published file');
  assert(/\n  workflow_dispatch:/.test(y), 'and by hand');
  assert(/actions\/upload-pages-artifact@v\d+\s*\n\s*with:\s*\n\s*path: site\b/.test(y), 'it uploads the folder site');
  const cps = [...y.matchAll(/^\s*cp (\S+) (\S+)$/gm)].map((m) => m[1] + '>' + m[2]);
  eq(cps, ['tools/cockpit/cockpit.html>site/cockpit/index.html'], 'the site holds the cockpit only, at /cockpit/');
  const code = y.split('\n').filter((l) => !/^\s*#/.test(l)).join('\n');
  eq((code.match(/\bsite\/\S*/g) || []).sort(), ['site/cockpit', 'site/cockpit/index.html'], 'nothing else goes into site');
  assert(/sparse-checkout: tools\/cockpit\/cockpit\.html/.test(y), 'the job checks out the one file');
  assert(/actions\/deploy-pages@v\d+/.test(y), 'it deploys');
});

let fail = 0;
for (const [name, fn] of tests) {
  try { fn(); console.log('PASS ' + name); } catch (e) { fail += 1; console.log('FAIL ' + name + '\n     ' + e.message); }
}
console.log(fail ? fail + ' failed' : 'all passed');
process.exit(fail ? 1 : 0);
