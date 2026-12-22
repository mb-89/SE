// The browser side of the real suite (real_test.go): node drive.cjs <file with the jobs>. Each job opens an address,
// does its steps and gives what they saw. offline: the network is off. speech: a made-up speech service says a line.
const {chromium} = require("playwright");
const fs = require("fs");
const jobs = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));

const speech = words => {
    window.SpeechRecognition = window.webkitSpeechRecognition = class {
        start() { setTimeout(() => { this.onresult({resultIndex: 0, results: [Object.assign([{transcript: words}], {isFinal: true})]}); this.stop(); }, 0); }
        stop() { this.onend(); }
    };
};
const none = () => { delete window.SpeechRecognition; window.SpeechRecognition = undefined; window.webkitSpeechRecognition = undefined; };

const run = async (browser, job) => {
    const context = await browser.newContext({timezoneId: "UTC", viewport: {width: job.width || 412, height: 900}, acceptDownloads: true});
    context.setDefaultTimeout(8000);
    if (job.offline) await context.setOffline(true);
    await context.addInitScript(() => { window.showSaveFilePicker = undefined; });
    if (job.speech === "none") await context.addInitScript(none);
    else if (job.speech) await context.addInitScript(speech, job.speech);
    const page = await context.newPage();
    const out = {read: "", says: "", errors: [], asked: [], count: [], scroll: 0};
    page.on("pageerror", e => out.errors.push(String(e)));
    page.on("request", r => out.asked.push(r.method() + " " + r.url().split("?")[0]));
    await page.goto(job.url);
    for (const s of job.steps || []) {
        const at = s.at && page.locator(s.at).first();
        if (s.do === "fill") await at.fill(s.text);
        if (s.do === "select") await at.selectOption({label: s.text});
        if (s.do === "check") await at.check();
        if (s.do === "focus") await at.focus();
        if (s.do === "press") await page.keyboard.press(s.text);
        if (s.do === "view") await page.screenshot({path: s.text});
        if (s.do === "click") await at.click();
        if (s.do === "wait") await page.waitForTimeout(Number(s.text));
        if (s.do === "says") await page.waitForFunction(w => document.getElementById("se-says")?.textContent.includes(w), s.text, {timeout: 8000});
        if (s.do === "count") out.count.push(await page.locator(s.at).count());
        if (s.do === "text") out.count.push(await at.textContent());
        if (s.do === "value") out.count.push(await at.inputValue());
        if (s.do === "shot") await page.screenshot({path: s.text, fullPage: true});
        if (s.do === "save") {
            const [d] = await Promise.all([page.waitForEvent("download"), page.locator("#se-act").click()]);
            await d.saveAs(s.text);
        }
        if (s.do === "open") await page.goto("file://" + s.text);
    }
    out.read = await page.evaluate(() => window.SEForm ? JSON.stringify(window.SEForm.read()) : "");
    out.says = await page.evaluate(() => document.getElementById("se-says").textContent);
    out.scroll = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    out.address = page.url();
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
