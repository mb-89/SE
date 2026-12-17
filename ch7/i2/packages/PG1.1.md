---
id: PG1.1
title: Page frame
group: PG1
serves: [IF4.c]
in: [MSG1.2]
where: [se/internal/pages/frame/]
---
# PG1.1 Page frame

## For the person

You bless these points. Everything below this list is technical and mine to decide.

1. **What you see:** one HTML file. It opens with a double click, with no server and no network.
2. **The look:** the page uses the full width of the window and has no paper frame. Each view is a tab in the top
   band. "Show as pages" in the menu gives the document view of the same content.
3. **The style:** the colours come from obs-html-style-generic, light or dark as your system is set. SE holds no
   look of its own.
4. **Decided for you:** SE makes every page with obs and obs-html, from a vault of one note per item. This is the
   direction you agreed in principle; this package makes it real.
5. **Risk taken:** obs, obs-html and the style are on provisional branches, not releases. Pages work now, but
   these must be released before SE releases.
6. **Your change at the bless:** nothing technical shows in the band. The connection status, "Show as pages" and
   build details live only in the menu at the top right. The band holds Home, the breadcrumbs, the tabs and the menu.
7. **Not in this package:** live updates from SE's server (PG1.2), saving answers (PG1.3) and views with real
   content (PG1.4 and later).

## Bottom line

The page frame is the one way SE makes a page. SE writes no HTML or CSS of its own. It writes a small obs vault
and gives it to obs and obs-html, with the generic style from the style repository.

What you will see: one HTML file. You open it with a double click, with no server and no network. It uses the full
width of the window and has no paper frame. The top band shows Home, the breadcrumbs, one tab per view and the
menu; nothing technical. The colours are those of obs-html-style-generic, light or dark as your system is. "Show as
pages" in the menu gives the document view of the same content.

PG1.1 builds only this shell. The live connection is PG1.2, saving answers is PG1.3, and the views with real
content are PG1.4 and the later pages.

A note on the name: the card says "page frame". It means SE's base page. It does not mean a paper frame; the page
has none.

## What the package does

It takes a page from SE: a title and a list of views, each with its Markdown and its item notes. It writes this
page as an obs vault in a temporary folder. It runs `obs-document` (obs) to make the JSON Document, then `obs-html`
to make one HTML file with the style. It checks that the file loads nothing from outside itself, then removes the
temporary vault.

## The obs and obs-html features it uses

All are on the provisional branch `claude/se-ui-provisional` of each repository (see `ch7/i2/night1/obs-run.md`).

- **obs vault:** one Markdown note per item, with front matter (direction: "SE keeps its state readable as an obs
  vault"). Obsidian can still open the vault.
- **`obs-document --source MANIFEST --document FILE`** (obs): reads the vault and writes the JSON Document.
- **`obsHtml.layout: app`** (obs-html, O1): full width, no page frame, the top-level chapters are tabs in the top
  band ("Views", WAI-ARIA tabs). A tab's children are in its breadcrumbs. "Show as pages" gives the document view.
- **`obs-html DOCUMENT PAGE.html --style FOLDER`** (obs-html): renders one self-contained HTML file. Its scripts
  are vendored and pinned in `vendor.json`, so the page works offline.
- **The live band status** (obs-html, O2): a page that no server served live reads "Standalone". The frame hides
  it in the band (F13).
- **`obsHtml.cssSnippets`** (obs-html): CSS snippets from the vault's `.obsidian/snippets/`, laid after the style.
- **The menu's "Settings + exports"** (obs-html): holds "Show as pages" and "Export to PDF".
- **Semantic colour names** (obs-html, O7): the tabs, the progress bars and the live status use names such as
  `color.tab-active` and `color.live-standalone`. Their values come from the style.
- **obs-html-style-generic** (O7 values): `style.css` and `assets.json` with light and dark values.
- **`SOURCE_DATE_EPOCH`** (obs-html): fixes the build time in the page, so the same input gives the same bytes.
- **`obs-html --check-rendered PAGE.html`** (obs-html): opens the page headless and fails on a console error. Only
  the real suite uses it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | The frame writes an obs vault and calls obs and obs-html. SE has no HTML template or stylesheet of its own. | The direction: SE's pages use obs and obs-html until the Go port. Styles are semantic there, values in the style repository. | Go HTML templates in SE: a second look to keep in step, and work the Go port does later. |
| F2 | The manifest sets `obsHtml.layout: app` and `appearance: system`. | O1: a UI is not a document. Full width, no paper frame, views as tabs. `system` follows the reader's light or dark setting. | `screens`: it walks the chapters with arrows, like slides. `paged`: a document with paper sheets. |
| F3 | Each view is one top-level chapter note, in the order SE gives. A view's item notes are its children. Each item is one note with front matter. | Tabs come from the top-level chapters (O1). One note per item keeps the vault readable in Obsidian (direction). | One note per page with headings for views: no tabs, and items lose their front matter. |
| F4 | The style comes in through `obs-html --style FOLDER`, with FOLDER a checkout of obs-html-style-generic on `claude/se-ui-provisional` (DEC-U40). The frame refuses a folder without `style.css` and `assets.json`, and names the remedy. | The O7 values are on that branch and not released yet. `--style` is the one way to use an unreleased style. | `obs.style` with `obs-components install`: it needs a release. Values copied into SE: O7 puts them in the style repository only. |
| F5 | Two calls, `obs-document` then `obs-html`. Not `obs-document --adapter obs-html`. | The adapter options in `adapter.json` do not carry `--style`. Only a direct `obs-html` call takes it. | Adding `--style` to the adapter options: a change to obs-html that tonight's run did not make. |
| F6 | The frame checks the finished file: one file only, and no load from outside it. A load is `src`, a stylesheet `href`, a CSS `url()` or an `@import` that names `http:`, `https:` or another file. A link a reader clicks is not a load. A `data:` URI is not a load. | The card's test: "a page opens offline in one file". obs-html vendors its own scripts, but a note can still name an outside image. | Trust obs-html alone: one outside image in a note would break offline use without a sign. |
| F7 | The light edition: no `--embed-attachments`, no `--embed-source`. | The frame has no attachments, and the source archive makes the file larger with no use for a page. A later page can turn either on. | The evidence edition by default: a larger file for no reader. |
| F8 | PG1.1 builds the standalone file only. It does not run `obs-html serve`. | The live connection (O2) is PG1.2's card. Opened as a file, the page is standalone; its status is hidden from the band (F13). | Serve now: it takes PG1.2's work and its tests. |
| F9 | `obs-document` and `obs-html` run through the programs module (C38, PR1), sealed (C9): no git, every proxy leads nowhere. They go on its program list as two new adapters. Tests use `programs.Fake`. | C38: one place starts programs. Sealed, the build itself shows that it needs no network. The fake keeps the normal tests in memory, with no Python. | `os/exec` in the frame: a second place that starts programs. |
| F10 | The build time is the clock port's time, given to `obs-html` as `SOURCE_DATE_EPOCH` through the programs module's `Env`. | The brief: no wall-clock time. The same input and time then give the same bytes, so a page can be compared. | The machine clock: each build differs, and a test could not compare two builds. |
| F11 | The vault lives in a temporary folder per build and is removed after. Only the HTML file stays, at the path SE gives. | The vault is derived. A committed derived file is refused (F44.c). | Keeping the vault in the repository: derived files in Git. |
| F12 | The frame does not check tool versions in iteration 1. The real suite names the install it used. | Both tools are on provisional branches with no release to compare against. | A version check now: there is no version to check for. |
| F13 | The band holds Home, the breadcrumbs, the tabs and the menu only (the person's change at the bless). obs-html already keeps "Show as pages" in the menu. For the live status, the frame adds one CSS snippet, `se-band`, through `obsHtml.cssSnippets`: it hides the status in the band. | obs-html on its provisional branch puts the status in the band and has no option to move it. The snippet is the smallest step in SE. | Leave the status in the band: against the bless. Change obs-html here: this session can only read obs-html. |

## Ports and message types

None. The frame calls no port of the hub and sends no message. It uses the programs module and the clock as Go
values, as other packages do.

The card's contract rows are for the Pages element's in-ports: `findings/install` 3, `findings/items` 3,
`items/changed` 3, `results/tests` 3, `steps/resolved` 4, `work/backlog` 3, `work/packages` 4, `work/unbacklog` 2.
The frame reads none of these, so per the brief I skip them and name them here. The views that read them must
carry them (see Open).

## Tests

Normal suite, in memory, with `programs.Fake` and the fake clock:

- T1 `TestVaultHasAppLayout`: the manifest has the page's title, `obsHtml.layout: app` and the views in SE's order.
- T2 `TestEachViewIsAChapter`: each view is a top-level chapter note; its item notes are its children.
- T3 `TestItemNoteKeepsFrontMatter`: an item's front matter reads back with the same fields and values.
- T4 `TestBadSlugIsRefused`: a duplicate slug, an empty slug, a slug with `/` or `..`, the slug `manifest`, a title
  with `|`, a field `title` and a page with no view are refused with a remedy.
- T5 `TestStyleFolderIsChecked`: a folder without `style.css` or `assets.json` is refused. The refusal names the
  folder and the branch to check out.
- T6 `TestBuildCallsObsDocumentThenObsHtml`: the fake sees two lines in this order, with the manifest, the
  Document, the page path and `--style FOLDER`.
- T7 `TestBuildTimeComesFromTheClock`: the environment for `obs-html` holds `SOURCE_DATE_EPOCH` of the fake clock.
- T8 `TestBuildFailsOnAToolError`: an exit code that is not zero fails the build with the tool's message. No page
  file stays behind.
- T9 `TestOfflineFindsEachLoad`: fixtures with an outside script, image, stylesheet, CSS `url()`, `@import` and a
  relative file each give one finding that names it. A clicked link and a `data:` URI give none.
- T10 `TestBuildRefusesAPageThatLoads`: when the fake `obs-html` writes a page with an outside image, the build
  fails, names the image and removes the page.
- T11 `TestTemporaryVaultIsRemoved`: after a build, good or failed, the temporary folder is gone.
- T14 `TestBuildChecksTheStyleFirst`: a bad style folder is refused before any program runs.

Real suite, only with `SE_REAL=1`. It needs `obs-html` from its provisional branch (which pins obs's branch) on
the path, and the style checkout in `SE_OBS_STYLE`. With `SE_REAL=1` and a missing tool, the test fails and names
the install; it does not skip.

- T12 `TestRealPageOpensOfflineInOneFile` (the card's test): a page with two views builds. The output folder
  holds one file. The offline check finds no load. `obs-html --check-rendered` passes (headless
  Chromium, no console error). The page opens in the app layout and carries the band snippet. `obs-html
  --print-chapter` gives each view and item with its text.
- T13 `TestRealSameInputSameBytes`: two builds with the same page and clock give the same bytes.

A check in a real browser with the network cut off belongs to the page test kit (PG1.5).

## Red

Stage 1, every function a stub (`Vault`, `CheckStyle` and `Offline` give nothing; `Build` does nothing):

- T1 to T3: `no front matter:` (the vault is empty).
- T4: `got <nil>; want a refusal with a remedy`, for each of the eight cases.
- T5: `got <nil>; want a refusal naming the folder and the branch`, for each of the three folders.
- T6: `page "", open .../page.html: no such file or directory`.
- T7: `env []; want SOURCE_DATE_EPOCH=1797238800`.
- T8: `got <nil>; want the tool's message`, for both tools.
- T9: `got []; want one finding naming https://cdn.example/x.js` (and so on for all eight loads).
- T10: `got <nil>; want a refusal naming the load`.
- T11: `fail false: vault "", left in the temporary folder []`; `fail true: got <nil>`.
- T14: `got <nil> after runs []; want a refusal before any run`.
- T12, T13 (`SE_REAL=1`): `the output folder holds 0 files; want one`; `open .../page.html: no such file or
  directory`.

Stage 2, the frame built, the program list not yet changed:

- T6 to T8, T10, T11: `obs-document is not on the program list of SE; a new program needs a new adapter in SE`.
  This is F9's red.
- T9: `<img srcset="a.png 1x, data:image/png;base64,AA 2x">: got ["<img srcset> loads a.png" "<img srcset> loads
  AA"]`. A `data:` address holds a comma of its own; the srcset parser now follows the HTML rule.
- T12: `the page lacks Cockpit`. obs-html packs the chapters, so the text is not in the bytes. T12 now reads each
  chapter with `obs-html --print-chapter`.

## Design output

**Built.**

- `se/internal/pages/frame/frame.go`: `Page`, `View`, `Note`; `Vault` (the vault's files), `CheckStyle`, `Build`
  and `Real`. The band snippet `Snippet`.
- `se/internal/pages/frame/offline.go`: `Offline`, on the HTML tokenizer of `golang.org/x/net/html` (already in
  the module graph, now a direct dependency at the same version, v0.42.0).
- `se/internal/io/programs/programs.go`: `obs-document` and `obs-html` on the program list (F9).
  `TestAdapters` in `contract_test.go` names them; it still skips while `apt` and `winget` are on the list.
- Tests: `frame_test.go` (T1 to T11, T14) and `real_test.go` (T12, T13).
- Screenshots of a page the frame built, light and dark: `ch7/i2/packages/PG1.1/pg11-light.png` and
  `pg11-dark.png`. The band shows Home, the breadcrumbs, the tabs "Cockpit" and "Queue", and the menu.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass after the merge of the base, the old tests included.
`SE_REAL=1 SE_OBS_STYLE=<style checkout> go test ./internal/pages/... ./internal/io/programs/` passes, with
obs-html from `claude/se-ui-provisional` installed as in `real_test.go`. A Playwright check of the built page by
hand: no request left the file, the live status is not visible, and the tabs are "Cockpit" and "Queue".

**Differences from the design input.**

- The bless added F13: nothing technical in the band. "Show as pages" was in the menu already ("Settings +
  exports"). The live status is hidden in the band by the vault's snippet `se-band`. It does not show in the menu
  yet: obs-html has no option for that (see Open).
- The programs run sealed (F9). The real build passes sealed, so obs and obs-html need neither git nor network.
- T12 reads the chapters with `obs-html --print-chapter`, not from the bytes. It does not look for the tab list:
  obs-html makes the tabs in the browser, and only a browser test sees them (PG1.5).
- T14 is new: the style is checked before any program runs.

**Findings for later packages.**

- PG1.2: `obs-html serve --live MANIFEST` takes a vault on disk. The frame removes its vault after the build. A live
  page needs a vault that stays while the server runs; PG1.2 should keep the vault from `Vault` in a folder of its
  own and serve it.
- PG1.4 and later: a view's body is Markdown; obs's Bases, property editors (O3, O4), progress (O5) and trees (O6)
  go into the notes as obs fences. The frame needs no change for them.
- PG1.5: the band's contents and the tabs exist only in a browser. The page test kit should check "nothing
  technical in the band" and "no request leaves the file".
- obs-html (for the person's obs work): in the app layout the breadcrumbs repeat the selected tab ("Cockpit" twice
  in the band). This is obs-html's, not SE's.

## Open

Answered by the integrator: DEC-U40 is now in the records; the eight view rows are skipped and move to the view
packages; the two programs join the list; the provisional pins are in the item for the person.

- **The live status in the menu.** obs-html on `claude/se-ui-provisional` puts the status in the band
  (`live.js`, `[data-top-band-end]`) and has no option to put it into the menu. The smallest change in obs-html:
  a profile option `obsHtml.liveStatus: menu`, which shows the status as a line in the menu and not in the band.
  When obs-html has it, the frame drops its snippet and sets the option. Until then the status is hidden, not
  moved. This session can only read obs-html, so the change is not made.
- **The snippet depends on obs-html's markup.** `[data-top-band] .live-status` is obs-html's internal selector,
  not a contract. If obs-html renames it, the status shows again. The real suite checks only that the rule is in
  the page; a browser check (PG1.5) would see the status come back.
