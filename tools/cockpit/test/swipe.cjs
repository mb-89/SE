// Swipe (CP1.13): the deck order, on the cockpit's own pure functions, with no browser; and the Pages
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

test('S5 the deck: the unparked cards in the given order, then the parked ones in it (F56.a)', () => {
  const items = [{ n: 1, v: 1 }, { n: 2, v: 5, p: true }, { n: 3, v: 3 }, { n: 4, v: 9, p: true }, { n: 5, v: 7 }];
  const byValue = (xs) => xs.slice().sort((a, b) => b.v - a.v);
  eq(C.swipeOrder(items, (i) => !!i.p, byValue).map((i) => i.n), [5, 3, 1, 4, 2], 'parked last, each part by value');
  eq(C.swipeOrder([], (i) => !!i.p, byValue), [], 'an empty queue');
  eq(C.swipeOrder(items.filter((i) => i.p), (i) => !!i.p, byValue).map((i) => i.n), [4, 2], 'only parked ones');
});
let fail = 0;
for (const [name, fn] of tests) {
  try { fn(); console.log('PASS ' + name); } catch (e) { fail += 1; console.log('FAIL ' + name + '\n     ' + e.message); }
}
console.log(fail ? fail + ' failed' : 'all passed');
process.exit(fail ? 1 : 0);
