// SP5 headed probe: node headed.cjs (under xvfb-run). Checks only the picker in a headed Chromium.
const {chromium} = require("playwright");
const path = require("path");
const log = (k, v) => console.log(JSON.stringify({[k]: v}));
const within = (p, ms) => Promise.race([p, new Promise((r) => setTimeout(() => r("(no answer in " + ms + " ms)"), ms))]);
(async () => {
    const browser = await chromium.launch({headless: false});
    log("browser", browser.version());
    const page = await (await browser.newContext()).newPage();
    await page.goto("file://" + path.join(__dirname, "out", "page.html"));
    log("picker", await page.evaluate(() => typeof showSaveFilePicker));
    log("noGesture", await within(page.evaluate(() => showSaveFilePicker({suggestedName: "x.html"})
        .then(() => "opened", (e) => `${e.name}: ${e.message}`)), 3000));
    await within(page.click("[data-save]"), 3000);
    await page.waitForTimeout(2000);
    log("afterClick", (await within(page.getAttribute("body", "data-save-result"), 2000)) ||
        "(no result: a dialog waits for a person)");
    await within(browser.close(), 3000);
    process.exit(0);
})().catch((e) => { log("error", String(e)); process.exit(1); });
