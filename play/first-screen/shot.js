const fs = require('fs'), { pathToFileURL } = require('url'), { chromium, devices } = require('playwright');
const [file, state, ...ns] = process.argv.slice(2);
const address = pathToFileURL(file).href;
const open = { 'access-control-allow-origin': '*', 'access-control-allow-headers': '*', 'access-control-allow-methods': '*', 'access-control-expose-headers': '*' };
const issues = ns.map((n) => { const i = JSON.parse(fs.readFileSync(`${n}.json`)); const bodyFile = `new-${n}.md`; if (process.env.NEW && fs.existsSync(bodyFile)) i.body = fs.readFileSync(bodyFile, 'utf8');
  const st = state === 'as-is' ? null : state; if (st) i.labels = [{ name: 'se:package' }, { name: st }]; i.state = 'open'; i.closed_at = null; return i; });
const comments = (n) => { let c = JSON.parse(fs.readFileSync(`${n}.c.json`)); const hand = c.map((x, k) => (/^Handed in/.test(x.body) ? k : -1)).filter((k) => k >= 0).pop(); return hand == null ? c : c.slice(0, hand + 1); };
(async () => {
  const b = await chromium.launch(); const ctx = await b.newContext({ ...devices['iPhone 13'] });
  const asked = new Set();
  await ctx.route('**/*', async (r) => {
    const q = r.request(), u = new URL(q.url()); if (q.url().split('#')[0] === address) return r.continue();
    if (u.hostname !== 'api.github.com') return r.abort();
    if (q.method() === 'OPTIONS') return r.fulfill({ status: 204, headers: open });
    if (q.method() !== 'GET') { console.log('WRITE STOPPED', q.method(), u.pathname); return r.abort(); }
    const p = u.pathname.replace(/^\/repos\/mb-89\/(SE|se)\/?/, ''); let m, a = [];
    if (p === '') a = { default_branch: 'main', full_name: 'mb-89/SE', permissions: { push: true } };
    else if (p === 'issues') { const l = (u.searchParams.get('labels') || '').split(',').filter(Boolean); a = u.searchParams.get('state') === 'closed' ? [] : issues.filter((i) => l.every((x) => i.labels.some((y) => y.name === x))); if (Number(u.searchParams.get('page') || 1) > 1) a = []; }
    else if ((m = /^issues\/(\d+)$/.exec(p))) a = issues.find((i) => i.number === +m[1]) || null;
    else if ((m = /^issues\/(\d+)\/comments$/.exec(p))) a = fs.existsSync(`${m[1]}.c.json`) ? comments(m[1]) : [];
    else if (/^actions/.test(p)) a = { workflow_runs: [], variables: [], secrets: [] };
    else if (u.pathname === '/user') a = { login: 'mb-89' };
    asked.add(p.replace(/\d+/g, 'N'));
    return r.fulfill({ status: a ? 200 : 404, contentType: 'application/json', headers: open, body: JSON.stringify(a || {}) });
  });
  const page = await ctx.newPage(); page.on('pageerror', (e) => console.log('ERR', String(e).slice(0, 200)));
  await page.goto(address + '#repos=mb-89/SE');
  await page.waitForTimeout(800);
  if (await page.locator('#t-token').isVisible().catch(() => false)) { await page.fill('#t-token', 'github_pat_standin0000'); await page.click('#t-save'); }
  await page.waitForTimeout(5000);
  await page.screenshot({ path: `${process.env.OUT || 'shot'}-list.png` });
  const items = page.locator('#queues details.item'); console.log('items', await items.count(), [...asked].join(' '));
  fs.writeFileSync(`${process.env.OUT || 'shot'}-list.txt`, await page.locator('body').innerText());
  await b.close();
})();
