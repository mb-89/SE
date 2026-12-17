// The page test kit's browser part (PG1.5, stage 2). Go prepends `const input = {...};` and runs it with
// `node -`. It only opens, measures, clicks and answers JSON; every rule is decided in Go (layout.go).
const fs = require("fs");
const {pathToFileURL} = require("url");
const {chromium} = require("playwright");

// measure runs in the page: it marks each element the browser does not show, and gives the shown elements with
// text of their own, their boxes, their overflow and their nearest clipping parent.
const measure = () => {
  const where = e => e.tagName.toLowerCase() + (e.id ? "#" + e.id : "") +
    (typeof e.className === "string" && e.className.trim() ? "." + e.className.trim().split(/\s+/).join(".") : "");
  const hides = v => v === "hidden" || v === "clip";
  const box = r => [r.x, r.y, r.width, r.height];
  for (const e of document.querySelectorAll("*")) {
    if (!e.checkVisibility({opacityProperty: true, visibilityProperty: true})) e.setAttribute("data-se-kit-hidden", "");
  }
  const elements = [];
  for (const e of document.body.querySelectorAll("*")) {
    if (e.hasAttribute("data-se-kit-hidden") || ["SCRIPT", "STYLE", "TEMPLATE"].includes(e.tagName)) continue;
    const text = [...e.childNodes].filter(n => n.nodeType === 3).map(n => n.textContent).join(" ").replace(/\s+/g, " ").trim();
    const r = e.getBoundingClientRect();
    if (!text || (r.width === 0 && r.height === 0)) continue;
    const s = getComputedStyle(e);
    let clip = [];
    for (let p = e.parentElement; p && p !== document.documentElement; p = p.parentElement) {
      const ps = getComputedStyle(p);
      if (ps.overflowX === "visible" && ps.overflowY === "visible") continue;
      if (hides(ps.overflowX) || hides(ps.overflowY)) clip = box(p.getBoundingClientRect());
      break; // a scroll box lets the person reach the text: no clip
    }
    elements.push({where: where(e), text: text.slice(0, 80), box: box(r), scroll: [e.scrollWidth, e.scrollHeight],
      client: [e.clientWidth, e.clientHeight], hides: [hides(s.overflowX), hides(s.overflowY)], clip,
      font: parseFloat(s.fontSize)});
  }
  return {html: document.documentElement.outerHTML, docWidth: document.documentElement.scrollWidth,
    winWidth: window.innerWidth, elements};
};

// settle lets the page's own reactions run: two animation frames, no wall-clock wait.
const settle = page => page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))));

(async () => {
  const out = {views: [], refusals: []};
  const browser = await chromium.launch();
  try {
    const address = pathToFileURL(input.page).href;
    for (const width of input.widths) for (const theme of input.themes) {
      const context = await browser.newContext({viewport: {width, height: 900}, colorScheme: theme});
      const page = await context.newPage();
      const requests = [], errors = [];
      page.on("request", r => requests.push(r.url()));
      page.on("console", m => { if (m.type() === "error") errors.push(m.text()); });
      page.on("pageerror", e => errors.push(String(e && e.message || e)));
      // The page itself and data: go through; every other request is recorded and stays out.
      await context.route("**/*", r => (r.request().url() === address || r.request().url().startsWith("data:")) ? r.continue() : r.abort());
      await page.goto(address, {waitUntil: "load"});
      await page.waitForLoadState("networkidle");
      await settle(page);
      if (input.shots) await page.screenshot({path: `${input.shots}/${width}-${theme}.png`, fullPage: true});
      out.views.push({width, theme, page: address, requests, errors, ...(await page.evaluate(measure))});
      await context.close();
    }
    // A refusal run serves the page at a made-up origin through the route, since a file: page cannot be routed.
    const origin = "http://page.se.invalid/", body = fs.readFileSync(input.page);
    for (const r of input.refusals) {
      const context = await browser.newContext({viewport: {width: 1280, height: 900}});
      await context.route("**/*", route => {
        const q = route.request();
        if (q.method() === "GET" && q.url() === origin + "page.html") return route.fulfill({status: 200, contentType: "text/html", body});
        if (q.method() === "POST") return route.fulfill({status: 409, contentType: "application/json",
          body: JSON.stringify({type: "verdict", allow: false, cause: r.cause, expectation: r.expectation, remedy: r.remedy, reason: r.cause})});
        return route.abort();
      });
      const page = await context.newPage();
      await page.goto(origin + "page.html", {waitUntil: "load"});
      await page.waitForLoadState("networkidle");
      let target = page.locator(`[data-se-action="${r.request}"]`).first();
      if (await target.count() && await target.evaluate(e => e.tagName === "FORM")) target = target.locator("button, [type=submit]").first();
      const shown = {request: r.request, clicked: false, text: ""};
      if (await target.count() && await target.isEnabled()) {
        await Promise.all([page.waitForResponse(x => x.request().method() === "POST"), target.click()]);
        shown.clicked = true;
        await settle(page);
      }
      shown.text = await page.evaluate(() => document.body.innerText);
      out.refusals.push(shown);
      await context.close();
    }
  } finally {
    await browser.close();
  }
  process.stdout.write(JSON.stringify(out));
})().catch(e => { process.stderr.write(String(e && e.stack || e) + "\n"); process.exit(1); });
