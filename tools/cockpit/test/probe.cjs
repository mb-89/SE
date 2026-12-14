// T12: read probe against real GitHub, read only. Not in the normal suite (it needs the network).
// Run: node tools/cockpit/test/probe.cjs [owner/name] [token]
// The page opens from file:// with the default API. Every request but GET (and the CORS preflight) is aborted,
// so nothing can be written. Without a token argument it sends a dummy one; the session's proxy may replace it.
'use strict';
const path = require('path');
const { chromium } = require('playwright');

const repo = process.argv[2] || 'mb-89/SE';
const token = process.argv[3] || 'probe-dummy-token';
const PAGE_URL = 'file://' + path.resolve(__dirname, '..', 'cockpit.html');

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
