const { chromium } = require('playwright');
(async () => { const b = await chromium.launch(); const p = await b.newPage({ viewport: { width: 1950, height: 1000 }, deviceScaleFactor: 1.5 });
await p.goto('file://' + process.cwd() + '/box.html'); await p.screenshot({ path: 'box.png', fullPage: true }); await b.close(); })();
