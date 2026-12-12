const { chromium } = require('playwright');
(async () => { const b = await chromium.launch(); const p = await b.newPage({ viewport: { width: 1800, height: 1480 }, deviceScaleFactor: 2 });
await p.goto('file://' + process.cwd() + '/functions-hub.svg'); await p.screenshot({ path: 'functions-hub.png' }); await b.close(); })();
