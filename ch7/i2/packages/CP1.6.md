---
id: CP1.6
title: Folded groups and one status light
estimate_min: 30
---
# CP1.6 Folded groups and one status light

Outcome: the person folds each heading of the cockpit with one click, and sees the state of the work only in one
status light per repository and chapter.

## For the person

- **Every heading folds:** "Design inputs: bless the plan", "Design outputs: accept the result", "Parked" and the
  groups of the Buffer fold and open on a click, as Blocked and Problems do. Each repository in the Plan folds too.
- **No yellow banner:** a repository without SE packages turns its light yellow. Point at the light to read why.
- **No "SE cockpit" status bar:** the round light and the title "SE cockpit" go from the top bar. The bar keeps the
  version, one light per repository and chapter, and the menu.
- Your words: "in general, headings should fold." And: "We have one status light per chapter, per repo, so we
  don't need another one."

## Decisions

1. Each part of a queue that has a heading is a `<details>` fold with the heading as its `<summary>`. "Being worked
   on" has no part heading, so nothing changes there.
2. The groups are open at each start, as the queues are. The draw never opens or folds them, so a poll keeps a
   folded group folded. The page stores nothing about a fold. Rejected: "Parked" folded at the start; you did not
   ask for it.
3. The group heading shows no count of its own. The queue heading already has the count. Rejected: a count per group,
   because it repeats numbers.
4. Each repository group in the Plan is a fold, open at the start. The page keeps the fold while it is open, so a
   redraw does not open it again.
5. The yellow line "No SE packages in owner/name" goes. That repository's light turns yellow, and the light's text
   says "No SE packages in owner/name. Is this the right repository?".
6. The round light and the title "SE cockpit" go from the top bar. The browser tab keeps the title.
7. The state of the whole page (wait, offline, error) now shows in each repository light: yellow for a wait or no
   connection, red for an error. The text line under the tabs that says why stays, with its help link.
8. The help text (chapters 4, 5 and 7) and the agent guide say the same. PAGE_VERSION is 1.6. The cache version is
   `cp1-16`, so a saved state from 1.5 is read again.

## Interfaces

- Person, through the browser: a click, Enter or Space on a group heading folds or opens it. Pointing at a light
  shows its reason. Nothing is written to GitHub or to local storage.
- Tests, through the page: `<body data-conn>` holds the state of the whole page (`idle`, `live`, `paused`,
  `offline`, `error`); `data-polls` and `data-interval-ms` moved from the old light to `<body>`. Each light is
  `#where .conn[data-repo]` with `data-state` `checking`, `ok`, `empty`, `warn` or `error`.

## Tests

- T62 (new): "Design inputs: bless the plan", "Design outputs: accept the result", "Parked" and "Ready to design" are
  fold groups, open at the start. A click folds each and hides its rows. A poll keeps a group folded. Enter opens it.
  A Plan repository group folds on a click.
- T63 (new): no `#status` light and no "SE cockpit" title in the bar. The bar has exactly one light per repository.
  Offline turns each light yellow; green again after. With one repository, the light names the iteration.
- T20 (replaced): a repository without SE packages has a yellow light with the reason. No banner and no `#empty`.
  The light goes green once packages exist.
- T23, T36, T40 and T53 read the page state from `<body>`, not from the old light. T53 also checks that the light
  turns yellow when offline. Tests that count polls read `<body data-polls>`.
- `cd tools/cockpit && node test/run.cjs` prints "all passed". `python3 ch6/i2/verify65.py` has errors 0.

## Red

- T20: `timeout waiting for yellow light`.
- T62: `assert: Design inputs: bless the plan is a fold group`.
- T63: `assert no round mark for the whole page: got {"_type":"ElementHandle",...}, want null`.
- T21, T23, T27 failed on the moved attributes (`assert default 10 s: got null, want "10000"`), as expected.

## Design output

### For the person

- **Accept:** every heading of the cockpit folds on a click: the groups in the queues, Blocked, Problems and each
  repository in the Plan. The yellow banner and the "SE cockpit" light are gone.
- **Outcome reached:** yes. A repository without SE packages, a wait or a lost connection turns the repository
  light yellow. The page has no second light.
- **Differs from the input:** no.
- **Open point:** the text line under the tabs for a wait, no connection or an error stays. It says why and links
  to the help. Tell us if you want that text only in the light too.

### What was built

- `tools/cockpit/cockpit.html` (version 1.6):
  - Each queue part with a heading is a `details.part` with a `summary.part-head` and a small arrow.
  - `setConn()` keeps the page state on `<body data-conn>` and draws the lights again. `drawWhere()` gives each
    repository light its state and its text, also for the page state and for a repository without packages.
  - The `#status` light, the `<h1>` and the `#empty` line are removed, with their CSS and click handler.
  - The Plan repository groups are `details.plan-repo`; a set in memory keeps a folded group folded on a redraw.
  - Help chapters 4, 5 and 7 and the agent guide are updated. PAGE_VERSION 1.6, cache `cp1-16`.
- `tools/cockpit/test/run.cjs`: T62 and T63 are new, T20 is replaced. The `polls()` helper and four tests read the
  page state from `<body>`.
- Checks: `node test/run.cjs` prints "all passed" (61 tests). `python3 ch6/i2/verify65.py` prints errors 0.
  Chromium screenshots at 1280 px and 390 px wide: the folds, the yellow light and the Plan look right.

### Findings for later packages

- "Forget token" clears only the first part of each queue (`$('.items', ...)` finds one list). The next render
  removes the rest, so nobody sees it. A later package can clear all parts.
- The Plan list has two borders: `#plan-list` and each group's list both have the class `plan-list`. This was so
  before CP1.6.

### Time

- Work: 12 min (read the code, red tests, build, help text, screenshots).
- Overhead: 4 min (brief, issue, CP1.4 and CP1.5, this file, push).
- Lost: 2 min (a script edit ran in the wrong order; "Forget token" still used the removed `#empty`).
