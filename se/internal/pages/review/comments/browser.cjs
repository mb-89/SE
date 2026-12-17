// The browser run of PG3.2's real suite (C9, C10, C11), started by real_test.go with one scene as JSON. It opens the
// snapshot from file:// with the network off, comments as a colleague does through obs-html's Comments bar, saves,
// and opens the saved copy again offline. It prints what it saw as JSON. Node with the pre-installed Playwright.
"use strict";
const {chromium} = require("playwright");
const fs = require("fs");

const scene = JSON.parse(process.argv[2]);

// The save path. "download": no picker, as Firefox and Safari have. "handle": the picker gives a handle to the
// test's file; obs-html's own write code runs on it. Headless Chromium cancels the real dialog (SP5).
const pickerScript = (mode) => mode === "download"
    ? () => { delete window.showSaveFilePicker; }
    : () => {
        window.showSaveFilePicker = async () => ({
            createWritable: async () => {
                const parts = [];
                return {
                    write: async (chunk) => { parts.push(typeof chunk === "string" ? chunk : await new Blob([chunk]).text()); },
                    close: async () => { await window.seSaved(parts.join("")); },
                };
            },
        });
    };

const ready = async (page) => {
    await page.waitForFunction(() => globalThis.obsHtmlReady !== undefined);
    await page.evaluate(() => globalThis.obsHtmlReady);
};

// openBar opens the bars menu and docks the Comments bar: at the right on a wide page, at the bottom on a phone.
const openBar = async (page) => {
    await page.click("[data-menu-button]");
    const side = scene.width < 600 ? "bottom" : "right";
    await page.click(`[data-dock-bar="comments"][data-dock-direction="${side}"]`);
    await page.waitForSelector("[data-comment-author]", {state: "visible"});
    await page.keyboard.press("Escape");
    await page.waitForSelector("[data-bars-menu]", {state: "hidden"});
};

const editors = (page) => page.$$eval("[data-comment-list] .comment-text-editor", (all) => all.map((e) => e.value));

// fillEmpty types text into the one new comment's editor: the reader's own, still empty.
const fillEmpty = async (page, text) => {
    const at = await page.$$eval("[data-comment-list] .comment-text-editor", (all) =>
        all.findIndex((e) => !e.readOnly && e.value === ""));
    if (at < 0) throw new Error("the new comment has no empty editor");
    await page.locator("[data-comment-list] .comment-text-editor").nth(at).fill(text);
};

(async () => {
    const browser = await chromium.launch();
    const result = {saved: scene.out, shown: [], message: ""};
    try {
        const context = await browser.newContext({viewport: {width: scene.width, height: 900}, offline: true,
            acceptDownloads: true});
        await context.exposeBinding("seSaved", (_source, text) => fs.writeFileSync(scene.out, text));
        await context.addInitScript(pickerScript(scene.save));
        const page = await context.newPage();
        const errors = [];
        page.on("pageerror", (e) => errors.push(e.message));
        await page.goto("file://" + scene.page);
        await ready(page);
        await openBar(page);
        // The reader types the name and leaves the field with Tab. A click straight after typing is lost: the name's
        // change event re-renders the list between mouse down and mouse up (finding for obs-html).
        await page.fill("[data-comment-author]", scene.reader);
        await page.press("[data-comment-author]", "Tab");

        if (scene.quote) {
            const marked = await page.evaluate((quote) => {
                const body = document.querySelector("[data-chapter-body]");
                const walker = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
                while (walker.nextNode()) {
                    const at = walker.currentNode.textContent.indexOf(quote);
                    if (at < 0) continue;
                    const range = document.createRange();
                    range.setStart(walker.currentNode, at);
                    range.setEnd(walker.currentNode, at + quote.length);
                    const selection = getSelection();
                    selection.removeAllRanges();
                    selection.addRange(range);
                    return true;
                }
                return false;
            }, scene.quote);
            if (!marked) throw new Error(`the page lacks the text "${scene.quote}"`);
            await page.waitForSelector("[data-comment-add]:not([disabled])");
            const before = (await editors(page)).length;
            await page.click("[data-comment-add]");
            await page.waitForFunction((n) => document.querySelectorAll("[data-comment-list] .comment-text-editor").length > n, before);
            await fillEmpty(page, scene.text);
        }
        if (scene.reply) {
            const id = await page.$$eval("[data-comment-list] [data-comment-id]", (cards, text) => {
                const found = cards.find((c) => c.querySelector(":scope .comment-text-editor")?.value === text);
                return found?.dataset.commentId;
            }, scene.reply);
            if (!id) throw new Error(`no comment "${scene.reply}" to reply to`);
            const before = (await editors(page)).length;
            await page.locator(`[data-comment-id="${id}"] button`, {hasText: "Reply"}).first().click();
            await page.waitForFunction((n) => document.querySelectorAll("[data-comment-list] .comment-text-editor").length > n, before);
            await fillEmpty(page, scene.answer);
        }

        if (scene.save === "download") {
            const [download] = await Promise.all([page.waitForEvent("download"), page.click("[data-comment-save]")]);
            await download.saveAs(scene.out);
        } else {
            await page.click("[data-comment-save]");
            await page.waitForFunction(() => /saved|could not/i.test(document.querySelector("[data-comment-announcer]")?.textContent || ""));
        }
        await page.waitForFunction(() => (document.querySelector("[data-comment-announcer]")?.textContent || "") !== "");
        result.message = await page.textContent("[data-comment-announcer]");
        if (errors.length) throw new Error("the page failed: " + errors.join("; "));
        await context.close();

        // The saved copy, opened again offline in a fresh browser context.
        const again = await browser.newContext({viewport: {width: scene.width, height: 900}, offline: true});
        const reopened = await again.newPage();
        await reopened.goto("file://" + scene.out);
        await ready(reopened);
        result.shown = await editors(reopened);
        await again.close();
    } finally {
        await browser.close();
    }
    process.stdout.write(JSON.stringify(result));
})().catch((e) => { console.error(e.stack || String(e)); process.exit(1); });
