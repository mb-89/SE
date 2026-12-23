// The phone side of the real suite (real_test.go): node phone.cjs <file with the pages>. It opens each page on two phones with
// a finger, light and dark, with no network, and gives what a person would trip over.
const {chromium} = require("playwright");
const fs = require("fs");
const pages = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
const phones = [[390, 844], [360, 740]];

const look = () => {
    const out = [], wide = document.documentElement.scrollWidth - innerWidth;
    if (wide > 0) out.push(`${wide} px too wide`);
    for (const e of document.querySelectorAll("button,a[href],select,textarea,input[type=text],label:has(input[type=radio])")) {
        const r = e.getBoundingClientRect(), more = getComputedStyle(e, "::after");
        if (!r.width) continue;
        const grown = more.position === "absolute" && more.content !== "none" ? -2 * Math.min(0, parseFloat(more.top)) : 0; // a touch area
        const [w, h] = [r.width + grown, r.height + grown].map(Math.round);
        if (w < 44 || h < 44) out.push(`${e.tagName} ${e.getAttribute("aria-label") || e.textContent.trim().slice(0, 30)}: ${w} x ${h}`);
        if (e.matches("select,textarea,input") && parseFloat(getComputedStyle(e).fontSize) < 16) out.push(`${e.tagName}: the phone zooms in at a text below 16 px`);
    }
    return out;
};

const run = async (browser, page, [width, height], colorScheme) => {
    const context = await browser.newContext({viewport: {width, height}, hasTouch: true, isMobile: true, offline: true, colorScheme});
    const tab = await context.newPage(), out = [];
    tab.on("pageerror", e => out.push(String(e)));
    await tab.goto("file://" + page);
    for (const add of await tab.locator(".se-form [data-act=add]").all()) if (await add.isVisible()) await add.tap();
    out.push(...await tab.evaluate(look));
    await tab.setViewportSize({width, height: Math.round(height * 0.52)}); // the keyboard is open
    for (const field of await tab.locator(".se-form :is(input[type=text],textarea):visible").all()) {
        await field.focus();
        await tab.keyboard.type("x");
        const under = await field.evaluate(e => e.getBoundingClientRect().bottom - document.querySelector(".act").getBoundingClientRect().top);
        if (under > 1) out.push(`the bar covers ${Math.round(under)} px of a field`);
    }
    await context.close();
    return [...new Set(out)].map(s => `${page.split("/").pop()}, ${width} x ${height} ${colorScheme}: ${s}`);
};

(async () => {
    const browser = await chromium.launch();
    try {
        const jobs = pages.flatMap(p => phones.flatMap(s => ["light", "dark"].map(c => [p, s, c]))), out = [];
        await Promise.all([1, 2, 3, 4].map(async () => { while (jobs.length) out.push(...await run(browser, ...jobs.shift())); }));
        process.stdout.write(JSON.stringify(out));
    } finally {
        await browser.close();
    }
})().catch(e => { process.stderr.write(String(e && e.stack || e) + "\n"); process.exit(1); });
