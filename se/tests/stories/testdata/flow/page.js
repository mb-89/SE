// A person opens the page of the flow tool: node page.js <file> <owner/name> opens the file in Chromium as a double click
// does, gives a token and the repository in its dialogs, and prints what the page then shows, first in its list. Each
// question of the page to GitHub goes through https of node, where github.js answers it. Nothing else leaves the page.
'use strict';
const https = require('https');
const { pathToFileURL } = require('url');
const { chromium } = require('playwright');

if (!process.env.FLOW_GITHUB) throw new Error('page.js asks the stand-in alone: load github.js first, and name its file in FLOW_GITHUB');
const [file, repo] = process.argv.slice(2);
const address = pathToFileURL(file).href;
const open = { 'access-control-allow-origin': '*', 'access-control-allow-headers': '*', 'access-control-allow-methods': '*' };

function github(q) {
  return new Promise((done) => {
    const req = https.request(q.url(), { method: q.method() }, (res) => {
      let body = '';
      res.on('data', (b) => { body += b; });
      res.on('end', () => done({ status: res.statusCode, contentType: 'application/json', headers: open, body }));
    });
    req.end(q.postData() || '');
  });
}

(async () => {
  const browser = await chromium.launch();
  try {
    const context = await browser.newContext();
    const errors = [];
    await context.route('**/*', async (route) => {
      const q = route.request();
      if (q.url().split('#')[0] === address) return route.continue();
      if (new URL(q.url()).hostname !== 'api.github.com') return route.abort();
      return route.fulfill(q.method() === 'OPTIONS' ? { status: 204, headers: open } : await github(q));
    });
    const page = await context.newPage();
    page.on('pageerror', (e) => errors.push(String(e)));
    await page.goto(address);
    await page.fill('#t-token', 'github_pat_standin0000');
    await page.click('#t-save');
    await page.fill('#f-repo', repo);
    await page.click('#f-save');
    await page.waitForFunction(() => document.body.dataset.conn === 'live');
    await page.getByRole('tab', { name: 'List' }).click();
    if (errors.length) throw new Error(errors.join('\n'));
    console.log(await page.evaluate(() => document.body.innerText));
  } finally {
    await browser.close();
  }
})().catch((e) => { console.error(String((e && e.stack) || e)); process.exit(1); });
