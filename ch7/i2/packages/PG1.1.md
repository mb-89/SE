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
   band. The band says "Standalone". "Show as pages" gives the document view of the same content.
3. **The style:** the colours come from obs-html-style-generic, light or dark as your system is set. SE holds no
   look of its own.
4. **Decided for you:** SE makes every page with obs and obs-html, from a vault of one note per item. This is the
   direction you agreed in principle; this package makes it real.
5. **Risk taken:** obs, obs-html and the style are on provisional branches, not releases. Pages work now, but
   these must be released before SE releases.
6. **Not in this package:** live updates from SE's server (PG1.2), saving answers (PG1.3) and views with real
   content (PG1.4 and later).

## Bottom line

The page frame is the one way SE makes a page. SE writes no HTML or CSS of its own. It writes a small obs vault
and gives it to obs and obs-html, with the generic style from the style repository.

What you will see: one HTML file. You open it with a double click, with no server and no network. It uses the full
width of the window and has no paper frame. The top band shows one tab per view, and the status "Standalone". The
colours are those of obs-html-style-generic, light or dark as your system is. "Show as pages" in the page gives the
document view of the same content.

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
- **The live band status** (obs-html, O2): a page that no server served live reads "Standalone".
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
| F8 | PG1.1 builds the standalone file only. It does not run `obs-html serve`. | The live connection (O2) is PG1.2's card. Opened as a file, the band reads "Standalone", which is correct. | Serve now: it takes PG1.2's work and its tests. |
| F9 | `obs-document` and `obs-html` run through the programs module (C38, PR1). They go on its program list as two new adapters. Tests use `programs.Fake`. | C38: one place starts programs. The fake keeps the normal tests in memory, with no Python. | `os/exec` in the frame: a second place that starts programs. |
| F10 | The build time is the clock port's time, given to `obs-html` as `SOURCE_DATE_EPOCH` through the programs module's `Env`. | The brief: no wall-clock time. The same input and time then give the same bytes, so a page can be compared. | The machine clock: each build differs, and a test could not compare two builds. |
| F11 | The vault lives in a temporary folder per build and is removed after. Only the HTML file stays, at the path SE gives. | The vault is derived. A committed derived file is refused (F44.c). | Keeping the vault in the repository: derived files in Git. |
| F12 | The frame does not check tool versions in iteration 1. The real suite names the install it used. | Both tools are on provisional branches with no release to compare against. | A version check now: there is no version to check for. |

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
- T4 `TestBadSlugIsRefused`: a duplicate slug, an empty slug and a slug with `/` or `..` are refused with a remedy.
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

Real suite, only with `SE_REAL=1`. It needs `obs-html` from its provisional branch (which pins obs's branch) on
the path, and the style checkout in `SE_OBS_STYLE`. With `SE_REAL=1` and a missing tool, the test fails and names
the install; it does not skip.

- T12 `TestRealPageOpensOfflineInOneFile` (the card's test): a page with two views builds. The output folder
  holds one file. The offline check finds no load. `obs-html --check-rendered` passes. The HTML holds the tab
  list "Views" with one tab per view.
- T13 `TestRealSameInputSameBytes`: two builds with the same page and clock give the same bytes.

A check in a real browser with the network cut off belongs to the page test kit (PG1.5).

## Open

- **DEC-U40 is not in my base.** `ch5/i2/records.md` on `claude/happy-tesla-va0d5i-night` ends at DEC-U37. I
  follow DEC-U40 as the integrator gave it: pages use the style through `obs-html --style` on a checkout of the
  style's provisional branch. The record must be added.
- **The eight contract rows on PG1.1.** They belong to the views that read those ports, not to the frame. I
  propose to move them to the cockpit and view packages (PG1.4 and PG2 on). The person or the integrator decides.
- **Two new programs on the program list.** `obs-document` and `obs-html` become adapters of the programs module
  (C38). Python, uv, Playwright and Chromium are accepted dependencies until the Go port (direction).
- **Provisional pins.** obs-html pins obs's branch, not a tag. Before SE releases, obs-html must pin a released
  obs, and the style must be released. Then F4 can change to `obs.style` with an installed component.
