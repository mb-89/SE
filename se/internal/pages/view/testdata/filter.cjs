// The browser side of TestRealOneFilterLanguage: node filter.cjs <page> <file with the filter texts>. It puts each text
// into the filter of the table, as a person does, and gives the notes of the rows that are left, or that the page refuses it.
const {chromium} = require("playwright");
const fs = require("fs");
const [page, texts] = process.argv.slice(2);

(async () => {
    const browser = await chromium.launch();
    try {
        const tab = await (await browser.newContext({viewport: {width: 412, height: 900}, offline: true})).newPage();
        const errors = [];
        tab.on("pageerror", e => errors.push(String(e)));
        await tab.goto("file://" + page);
        await tab.waitForFunction(() => globalThis.obsFilter);
        await tab.getByLabel("Table options").first().click();
        await tab.getByRole("button", {name: "Filter", exact: true}).first().click();
        const input = tab.getByRole("searchbox", {name: "Filter table"});
        const out = [];
        for (const text of JSON.parse(fs.readFileSync(texts, "utf8"))) {
            await input.fill(text);
            await tab.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));
            out.push(await tab.evaluate(() => {
                const says = document.querySelector("span.data-table-status");
                return {refused: !says.hidden && says.textContent !== "",
                    rows: [...document.querySelectorAll("tr[data-row-note]")].map(r => r.dataset.rowNote)};
            }));
        }
        process.stdout.write(JSON.stringify({out, errors}));
    } finally {
        await browser.close();
    }
})().catch(e => { process.stderr.write(String(e && e.stack || e) + "\n"); process.exit(1); });
