// T12: read probe against real GitHub, read only. Not in the normal suite (it needs the network).
// Run: node tools/cockpit/test/probe.cjs [owner/name] [token]
// The page opens from file:// with the default API. Every request but GET (and the CORS preflight) is aborted,
// so nothing can be written. Without a token argument it sends a dummy one; the session's proxy may replace it.
//
// Timing mode: node tools/cockpit/test/probe.cjs --time [owner/name ...]
// A fresh browser (no cache) opens the page and the probe gives three times from the page start: the connection
// mark, the first item drawn, and the full read. In a cloud session the browser gets no credentials from the
// proxy, but the shell does. So in this mode the probe answers each GET of the page with curl from the shell.
// Each answer then costs one curl start more than in a browser; the times are for comparison, before and after.
'use strict';
const path = require('path');
const { execFile } = require('child_process');
const { chromium } = require('playwright');

const PAGE_URL = 'file://' + path.resolve(__dirname, '..', 'cockpit.html');
const args = process.argv.slice(2);
const timing = args[0] === '--time';

function viaShell(req) {
  // One GET with curl. The proxy of the session adds the credentials. The answer goes back to the page unchanged.
  const h = req.headers();
  const a = ['-s', '-D', '-', '--compressed', '-H', 'Origin: null', '-H', 'Accept: ' + (h['accept'] || '*/*'), '-H', 'X-GitHub-Api-Version: 2022-11-28'];
  if (h['if-none-match']) a.push('-H', 'If-None-Match: ' + h['if-none-match']);
  a.push(req.url());
  return new Promise((resolve, reject) => {
    execFile('curl', a, { maxBuffer: 64 * 1024 * 1024, encoding: 'buffer' }, (err, out) => {
      if (err) return reject(err);
      let s = out;
      let head;
      // Skip the proxy's "Connection Established" block.
      for (;;) {
        const i = s.indexOf('\r\n\r\n');
        head = s.slice(0, i).toString('latin1');
        s = s.slice(i + 4);
        if (!/^HTTP\/\S+ 200 Connection established/i.test(head)) break;
      }
      const lines = head.split('\r\n');
      const status = Number(lines[0].split(' ')[1]);
      const headers = {};
      for (const l of lines.slice(1)) { const k = l.indexOf(':'); if (k > 0) { const n = l.slice(0, k).toLowerCase(); if (n !== 'content-encoding' && n !== 'content-length' && n !== 'transfer-encoding') headers[n] = l.slice(k + 1).trim(); } }
      resolve({ status, headers, body: s });
    });
  });
}

async function timeRun(list) {
  const proxy = process.env.HTTPS_PROXY || process.env.https_proxy;
  const browser = await chromium.launch(proxy ? { proxy: { server: proxy } } : {});
  const ctx = await browser.newContext();
  await ctx.addInitScript((p) => {
    if (!sessionStorage.getItem('p')) { localStorage.setItem('se-cockpit.token', 'probe-dummy-token'); localStorage.setItem('se-cockpit.repos', p.repos); sessionStorage.setItem('p', '1'); }
    // The marks, in ms from the page start.
    const t = (window.__marks = {});
    const tick = () => {
      const s = document.getElementById('status');
      if (t.mark == null && s && s.dataset.state && s.dataset.state !== 'idle') { t.mark = performance.now(); t.markState = s.dataset.state; }
      if (t.first == null && document.querySelector('[data-item]')) t.first = performance.now();
      if (t.full == null && document.body && document.body.dataset.ready === '1') t.full = performance.now();
      if (t.full == null) setTimeout(tick, 5);
    };
    tick();
  }, { repos: list.join('\n') });
  let n = 0;
  const blocked = [];
  await ctx.route('**/*', async (r) => {
    const req = r.request();
    if (req.url().startsWith('file:')) return r.continue();
    if (!req.url().startsWith('https://api.github.com/') || req.method() !== 'GET') { blocked.push(req.method() + ' ' + req.url()); return r.abort(); }
    n += 1;
    try { await r.fulfill(await viaShell(req)); } catch (e) { await r.abort(); }
  });
  const page = await ctx.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await page.goto(PAGE_URL);
  await page.waitForFunction(() => window.__marks.full != null, null, { timeout: 300000, polling: 100 }).catch(() => {});
  const m = await page.evaluate(() => window.__marks);
  const counts = await page.$$eval('[data-queue] .count', (els) => els.map((e) => e.closest('[data-queue]').dataset.queue + '=' + e.textContent));
  const banner = await page.textContent('#banner');
  const r = (x) => (x == null ? null : Math.round(x));
  console.log(JSON.stringify({ repos: list, connectionMarkMs: r(m.mark), markState: m.markState, firstItemMs: r(m.first), fullReadMs: r(m.full), requests: n, counts, banner, blocked, errors }, null, 1));
  await browser.close();
}

if (timing) {
  const list = args.slice(1).length ? args.slice(1) : ['mb-89/SE'];
  timeRun(list).then(() => process.exit(0), (e) => { console.error(e); process.exit(1); });
} else {
const repo = args[0] || 'mb-89/SE';
const token = args[1] || 'probe-dummy-token';
(async () => {
  const proxy = process.env.HTTPS_PROXY || process.env.https_proxy;
  const browser = await chromium.launch(proxy ? { proxy: { server: proxy } } : {});
  const ctx = await browser.newContext();
  await ctx.addInitScript((p) => { if (!sessionStorage.getItem('p')) { localStorage.setItem('se-cockpit.token', p.token); localStorage.setItem('se-cockpit.repo', p.repo); localStorage.setItem('se-cockpit.interval', '2'); sessionStorage.setItem('p', '1'); } }, { token, repo });
  const blocked = [];
  await ctx.route('**/*', (r) => {
    const req = r.request();
    if (req.url().startsWith('file:')) return r.continue();
    if (!req.url().startsWith('https://api.github.com/') || !['GET', 'OPTIONS'].includes(req.method())) { blocked.push(req.method() + ' ' + req.url()); return r.abort(); }
    return r.continue();
  });
  const page = await ctx.newPage();
  const heads = [];
  page.on('response', async (res) => {
    const u = res.url();
    if (/\/issues\?.*per_page=1(&|$)/.test(u)) {
      const h = await res.allHeaders();
      heads.push({ status: res.status(), used: h['x-ratelimit-used'], limit: h['x-ratelimit-limit'], inm: res.request().headers()['if-none-match'] || null, origin: res.request().headers()['origin'] || null });
    }
  });
  const errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await page.goto(PAGE_URL);
  const end = Date.now() + 20000;
  while (Date.now() < end && heads.length < 4) await new Promise((r) => setTimeout(r, 200));
  const banner = await page.textContent('#banner');
  const help = !!(await page.$('#help[open]'));
  console.log(JSON.stringify({ repo, heads, banner, helpOpen: help, blocked, errors }, null, 1));
  const later = heads.slice(1);
  const ok = heads.length >= 3 && later.every((h) => h.status === 304 && h.inm) && later.every((h) => h.used === heads[0].used) && blocked.length === 0;
  console.log(ok ? 'PASS T12 read probe: repeat polls 304, rate unchanged' : 'FAIL T12 read probe');
  await browser.close();
  process.exit(ok ? 0 : 1);
})();
}
