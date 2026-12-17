// The browser side of the real suite (real_test.go): node drive.cjs '<json>'. It drives the container's
// Chromium through the pre-installed Playwright at 412 px wide (DEC-U45) and prints one JSON result.
// Modes: rule (obs-html's choice per link), edit (edit, Send, Save, reopen the saved copy).
const {chromium} = require("playwright");
const fs = require("fs");

const ask = JSON.parse(process.argv[2]);
const VALUE = "zq-answer-7";

const ready = page => page.evaluate(() => globalThis.obsHtmlReady);
const notices = page => page.evaluate(() =>
    [...document.querySelectorAll("[data-notice-list] > *")].map(e => e.textContent.trim()));

// Without a picker (Firefox, Safari): remove it. In place: a handle from the origin private file system,
// which has the picker handle's createWritable (SP5; a file page has no such system, so the page is served).
const pickers = {
    none: () => { window.showSaveFilePicker = undefined; },
    handle: () => {
        window.showSaveFilePicker = async () =>
            (await navigator.storage.getDirectory()).getFileHandle("saved.html", {create: true});
    },
};

const edit = async (browser) => {
    const ctx = await browser.newContext({viewport: {width: 412, height: 900}, acceptDownloads: true});
    await ctx.addInitScript(pickers[ask.picker]);
    const page = await ctx.newPage();
    await page.goto(ask.link);
    await ready(page);
    const editor = page.locator("textarea[data-property-field=answer]");
    await editor.fill(VALUE);
    await editor.dispatchEvent("change");
    await editor.blur();
    await page.locator("[data-bless-send]").click({force: true});
    // Send's own notice: "Sent" or "Not sent".
    await page.waitForFunction(() => [...document.querySelectorAll("[data-notice-list] > *")]
        .some(e => /^(Not sent|Sent)/.test(e.textContent.trim())));
    const out = {notices: await notices(page),
        scrollWidth: await page.evaluate(() => document.documentElement.scrollWidth)};
    if (ask.picker === "none") {
        const [download] = await Promise.all([page.waitForEvent("download"),
            page.evaluate(() => globalThis.obsComments.saveReviewedCopy())]);
        await download.saveAs(ask.out);
        out.saved = "download";
    } else {
        await page.evaluate(() => globalThis.obsComments.saveReviewedCopy());
        fs.writeFileSync(ask.out, await page.evaluate(async () =>
            (await (await (await navigator.storage.getDirectory()).getFileHandle("saved.html")).getFile()).text()));
        out.saved = "handle";
    }
    out.announcer = await page.evaluate(() => document.querySelector("[data-comment-announcer]").textContent);
    const again = await ctx.newPage();
    await again.goto("file://" + ask.out);
    await ready(again);
    out.reopened = await again.locator("textarea[data-property-field=answer]").inputValue();
    await ctx.close();
    return out;
};

const rule = async (browser) => {
    const out = {};
    for (const link of ask.links) {
        const ctx = await browser.newContext({viewport: {width: 412, height: 900}});
        const page = await ctx.newPage();
        await page.goto(link);
        await ready(page);
        out[link] = await page.evaluate(() => globalThis.ObsHtmlAnswers.server() !== null);
        await ctx.close();
    }
    return out;
};

(async () => {
    const browser = await chromium.launch();
    try {
        const out = await {edit, rule}[ask.mode](browser);
        process.stdout.write(JSON.stringify(out));
    } finally {
        await browser.close();
    }
})().catch(error => { console.error(error); process.exit(1); });
