// SP5 browser run: node run.cjs <spike binary> [headed]
// Drives the container's Chromium through the pre-installed Playwright and writes out/results.json
// and the saved copies to testdata/browser/.
const {chromium} = require("playwright");
const {spawn, execFileSync} = require("child_process");
const fs = require("fs");
const path = require("path");

const bin = path.resolve(process.argv[2]);
const headed = process.argv[3] === "headed";
const here = __dirname;
const out = path.join(here, "out");
const keep = path.join(here, "testdata", "browser");
fs.mkdirSync(out, {recursive: true});
fs.mkdirSync(keep, {recursive: true});

const PORT = "47815";
const LIVE = `http://127.0.0.1:${PORT}`;
const pagePath = path.join(out, "page.html");
const pageURL = "file://" + pagePath;
const results = {headed, cases: {}};

const startServer = (mode) => new Promise((resolve) => {
    const proc = spawn(bin, ["serve", PORT, mode]);
    proc.log = [];
    proc.stderr.on("data", (d) => {
        proc.log.push(...d.toString().trim().split("\n"));
        if (d.toString().includes("ready")) resolve(proc);
    });
});
const stop = (proc) => new Promise((resolve) => { proc.on("exit", resolve); proc.kill(); });

// The same changes in every save case: three field edits, a comment with a reply, the comment
// resolved, and the bless.
const makeChanges = async (page) => {
    const fill = async (name, value) => {
        await page.fill(`input[name="${name}"]`, value);
        await page.dispatchEvent(`input[name="${name}"]`, "change");
    };
    await fill("title", "First title");
    await fill("title", "Save in place");
    await fill("owner", "Ann <ann>");
    await fill("field-07", "</script> stays text");
    await page.fill("[data-comment-text]", "Is the size right?");
    await page.click("[data-comment-add]");
    await page.evaluate(() => {
        const first = sePage.core.comments[0].id;
        sePage.comment("Yes, under 200 KB.", first);
        sePage.resolve(first);
    });
    await page.click('[data-decide="accepted"]');
};

const fieldValues = (page) => page.evaluate(() =>
    Object.fromEntries([...document.querySelectorAll("[data-fields] input")].map((i) => [i.name, i.value])));

(async () => {
    const gen = JSON.parse(execFileSync(bin, ["gen", pagePath, LIVE]).toString());
    results.size = {page20: gen.bytes};
    const browser = await chromium.launch({headless: !headed});
    results.browser = {name: "chromium", version: browser.version(), headless: !headed};

    // 1 Offline: file page, network off, no server.
    {
        const ctx = await browser.newContext({offline: true});
        const page = await ctx.newPage();
        const t0 = Date.now();
        await page.goto(pageURL);
        const live = await page.evaluate(() => sePage.live);
        results.cases.offline = {
            openMillis: Date.now() - t0, status: await page.getAttribute("[data-status]", "data-status"),
            live, title: (await fieldValues(page)).title, fields: Object.keys(await fieldValues(page)).length,
        };
        await ctx.close();
    }

    // 2 Live: the file page and the served page against SE's stand-in server, with and without headers.
    for (const mode of ["cors", "bare"]) {
        const server = await startServer(mode);
        for (const [origin, url] of [["file", pageURL], ["served", `${LIVE}/page.html`]]) {
            const ctx = await browser.newContext();
            const page = await ctx.newPage();
            const errors = [];
            page.on("console", (m) => { if (m.type() === "error") errors.push(m.text()); });
            await page.goto(url);
            const live = await page.evaluate(() => sePage.live);
            results.cases[`live-${origin}-${mode}`] = {
                status: await page.getAttribute("[data-status]", "data-status"), live,
                field03: (await fieldValues(page))["field-03"], console: errors,
            };
            await ctx.close();
        }
        results.cases[`server-log-${mode}`] = server.log.filter((l) => l.startsWith("live"));
        await stop(server);
    }

    // 3 Save in place: the picker's presence and its gesture rule; the write through a file handle
    // from the origin private file system, which has the same createWritable as the picker's handle.
    for (const [origin, url, serverMode] of [["file", pageURL, null], ["served", `${LIVE}/page.html`, "cors"]]) {
        const server = serverMode ? await startServer(serverMode) : null;
        const ctx = await browser.newContext();
        const page = await ctx.newPage();
        await page.goto(url);
        await page.evaluate(() => sePage.live);
        await makeChanges(page);
        const res = await page.evaluate(async () => {
            const r = {picker: typeof showSaveFilePicker, openPicker: typeof showOpenFilePicker,
                secure: isSecureContext};
            try {
                await showSaveFilePicker({suggestedName: "x.html"});
                r.noGesture = "opened";
            } catch (e) {
                r.noGesture = `${e.name}: ${e.message}`;
            }
            try {
                const root = await navigator.storage.getDirectory();
                const handle = await root.getFileHandle("WP-12.html", {create: true});
                const t0 = performance.now();
                await sePage.writeTo(handle);
                r.saveMillis = performance.now() - t0;
                const t1 = performance.now();
                r.text = await (await handle.getFile()).text();
                r.readMillis = performance.now() - t1;
            } catch (e) {
                r.write = `${e.name}: ${e.message}`;
            }
            return r;
        });
        // A click is a user gesture: the picker opens and waits for a person; it cannot be answered here.
        await page.click("[data-save]");
        await page.waitForTimeout(1500);
        res.afterClick = (await page.getAttribute("body", "data-save-result")) ||
            (await page.textContent("[data-announcer]")) || "(no answer: the picker waits for a person)";
        if (res.text) {
            fs.writeFileSync(path.join(out, `saved-in-place-${origin}.html`), res.text);
            // A file page may not use the origin private file system (see the note), so the served copy is kept.
            if (origin === "served") fs.writeFileSync(path.join(keep, "saved-in-place.html"), res.text);
            res.bytes = Buffer.byteLength(res.text);
            delete res.text;
        }
        results.cases[`save-in-place-${origin}`] = res;
        await ctx.close();
        if (server) await stop(server);
    }

    // 4 Fallback: the API removed, as in Firefox and Safari; the same button downloads.
    {
        const ctx = await browser.newContext({acceptDownloads: true});
        await ctx.addInitScript(() => { delete window.showSaveFilePicker; delete window.showOpenFilePicker; });
        const page = await ctx.newPage();
        await page.goto(pageURL);
        await page.evaluate(() => sePage.live);
        await makeChanges(page);
        const t0 = Date.now();
        const [download] = await Promise.all([page.waitForEvent("download"), page.click("[data-save]")]);
        const target = path.join(keep, "saved-download.html");
        await download.saveAs(target);
        results.cases.fallback = {
            picker: await page.evaluate(() => typeof showSaveFilePicker),
            suggested: download.suggestedFilename(), saveMillis: Date.now() - t0,
            bytes: fs.statSync(target).size, announcer: await page.textContent("[data-announcer]"),
        };
        await ctx.close();
    }

    // 5 Reopen each saved copy offline: the page shows the person's changes from its island.
    for (const name of ["saved-in-place.html", "saved-download.html"]) {
        if (!fs.existsSync(path.join(keep, name))) {
            results.cases[`reopen-${name}`] = "not saved";
            continue;
        }
        const ctx = await browser.newContext({offline: true});
        const page = await ctx.newPage();
        await page.goto("file://" + path.join(keep, name));
        const v = await fieldValues(page);
        results.cases[`reopen-${name}`] = {
            title: v.title, owner: v.owner, field07: v["field-07"],
            comments: await page.$$eval("[data-comment-list] li", (li) => li.map((x) => x.textContent)),
        };
        await ctx.close();
    }

    await browser.close();
    fs.writeFileSync(path.join(out, headed ? "results-headed.json" : "results.json"),
        JSON.stringify(results, null, 2));
    console.log(JSON.stringify(results, null, 2));
})().catch((e) => { console.error(e); process.exit(1); });
