// The browser side of the real suite (real_test.go): node drive.cjs <file with the jobs>. Each job opens a page in
// Chromium with the network off, does its steps, and gives what the page reads back after each. A job with save writes
// the page as the browser holds it, opens that copy, and gives what the copy reads back.
const {chromium} = require("playwright");
const fs = require("fs");

const jobs = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));

const step = async (page, s) => {
    const at = page.locator(s.at).first();
    if (s.do === "fill") await at.fill(s.text);
    if (s.do === "check") await at.check();
    if (s.do === "select") await at.selectOption(s.text);
    if (s.do === "click") await at.click();
    if (s.do === "seen") return at.evaluate(e => getComputedStyle(e, "::before").content);
};

const run = async (browser, job) => {
    const context = await browser.newContext({viewport: {width: job.width || 412, height: 900}});
    await context.setOffline(true);
    const page = await context.newPage();
    const out = {read: [], errors: [], seen: []};
    page.on("pageerror", e => out.errors.push(String(e)));
    const read = async p => out.read.push(await p.evaluate(() => JSON.stringify(window.SEForm.read())));
    await page.goto("file://" + job.page);
    await read(page);
    for (const s of job.steps || []) {
        const seen = await step(page, s);
        if (seen !== undefined) out.seen.push(seen);
        await read(page);
    }
    out.block = await page.evaluate(() => document.getElementById("se-answers").textContent);
    out.scroll = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    if (job.save) {
        fs.writeFileSync(job.save, "<!doctype html>\n" + await page.evaluate(() => document.documentElement.outerHTML));
        const copy = await context.newPage();
        copy.on("pageerror", e => out.errors.push(String(e)));
        await copy.goto("file://" + job.save);
        await read(copy);
    }
    await context.close();
    return out;
};

(async () => {
    const browser = await chromium.launch();
    try {
        const out = [];
        for (const j of jobs) out.push(await run(browser, j));
        process.stdout.write(JSON.stringify(out));
    } finally {
        await browser.close();
    }
})().catch(e => { process.stderr.write(String(e && e.stack || e) + "\n"); process.exit(1); });
