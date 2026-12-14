---
id: PG1.5
title: Page test kit
group: PG1
serves: [IF4.f]
in: [PG1.1]
where: [se/tests/pages/]
---
# PG1.5 Page test kit

For the person:

- One test kit for every SE page. In a real browser it fails a page with a cut-off label, a page wider than a phone or a desktop window, or a button that is enabled while SE would refuse its action.
- It also checks that a refusal from SE shows on the page with why, what is expected and what to do.
- It checks that the page loads nothing from outside, and that the top band holds only Home, the breadcrumbs, the tabs and the menu.
- It takes light and dark screenshots at phone and desktop width for the reviews.
- It drives Chrome, Edge or Chromium from Go. Rejected: Playwright (Node or Python). Risk: a machine with no such browser cannot run the page tests.

## What the package does

It gives every page package one kit to test its page. The kit takes a page file that PG1.1's frame built. It finds
the page's actions, checks that the page loads nothing from outside, and, in a real browser, checks the layout:
no clipped label, no overflow of the window, and no action that is enabled while SE would refuse it. It also
checks that a refusal from SE's server shows on the page with cause, expectation and remedy. It takes screenshots
for the reviews. IT22 and IT23 use it; each page package's test is "page test kit passes".

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| K1 | Package `se/tests/pages` (`kit`). The checks are pure functions over a **snapshot** of a page: its elements with their boxes, text, scroll sizes, disabled state, action names and the requests the page made. | Memory first: the checks run in memory on planted snapshots. Only the browser meets the real world. | Checks that drive the browser themselves: no in-memory test. |
| K2 | A browser door, `se/internal/io/browser`, takes the snapshot: `Snapshot(page, width, theme, intercept) (Snapshot, error)` and `Screenshot(...)`. The real door uses `chromedp` (Go, CDP) on Chrome, Edge or Chromium, found on the path or in `SE_CHROMIUM`. The fake returns a given snapshot. | One language: Go. Edge is Chromium and is on every Windows machine. The container has Chromium. | Playwright: Node or Python. `obs-html --check-rendered`: it checks console errors only, not layout; PG1.1 still uses it. |
| K3 | With `SE_REAL=1` and no browser found, the real suite fails and names the install; it does not skip. | The same rule as PG1.1 T12. | Skip: a missing browser would look green. |
| K4 | **Clipped label:** a visible element with text whose `scrollWidth` or `scrollHeight` exceeds its client box while its overflow hides the rest, or whose text box leaves its clipping parent. | The card's first planted fault. | Pixel compares: brittle across fonts. |
| K5 | **Overflow:** the document's `scrollWidth` exceeds the window at 360 px and at 1280 px wide. | The card's second fault; phone and desktop widths. | One width only: the phone case is where it breaks. |
| K6 | **Enabled unavailable action:** for each action of the page, the kit asks an `Availability` function (the page package gives it the fake hub's answer for the page's state). An action that is enabled while its request would be refused fails the kit. | The card's third fault. The server's refusal is the truth (DEC-U22: proof and rung are the server's). | Trust the page's own state: the page can be stale. |
| K7 | **Refusal shown:** the door intercepts the page's answer POST (CDP Fetch) and answers with a scripted refusal. The snapshot after the click must hold its cause, expectation and remedy. | The card's "server refusals"; Q5 on the page. A live server is PG1.2; the intercept needs none. | Wait for PG1.2: the kit would not cover refusals until then. |
| K8 | **Nothing loads from outside:** every request the page made in the browser must be `file:` of the page itself or `data:`. In memory, PG1.1's `frame.Offline` does the static part. | PG1.1 finding for PG1.5. | |
| K9 | **The band:** the top band holds only Home, the breadcrumbs, the tabs and the menu (PG1.1 F13). Any other visible element there fails the kit. | PG1.1 finding: the person's change at the bless. | |
| K10 | **Actions:** `Actions(file)` lists the page's actions with their request names, from obs-html's action markers in the HTML, in memory. A control that sends but carries no request name fails the kit. IT23 reads this list. | IF4.f: every act of a person is on a typed command or a page action. The build session names obs-html's exact marker from its source. | Read actions from the vault: the page is what the person uses. |
| K11 | **Screenshots:** light and dark, 360 px and 1280 px, written to a folder the test names (default the test's temporary folder). | Reviews of page packages need them (PG1.1 added two by hand). | Screenshots in the repository by default: derived files. |
| K12 | No wall-clock time: the door waits for the page's load event and a quiet network, not for a time. A hard limit of the door ends a hung browser. | Brief: no wall-clock time in a normal test. The limit is a door detail. | |

## Ports and message types

None of the hub. The kit uses the browser door and the `Availability` function that a page package passes. No
contract row for PG1.5.

## Tests

In memory (`se/tests/pages/kit_test.go`, planted snapshots):

- K-1 `TestClippedLabelFails`, K-2 `TestOverflowFails`, K-3 `TestEnabledUnavailableActionFails` (the card): each
  planted fault gives one failure that names the element; a clean snapshot gives none.
- K-4 `TestRefusalMustShow`: a snapshot after a refusal without the remedy fails.
- K-5 `TestOutsideRequestFails`, K-6 `TestBandHoldsOnlyItsParts`.
- K-7 `TestActionsFound`: a fixture page gives its actions with request names; a nameless send control fails.

Door suite (`se/internal/io/browser/`, fake and `SE_REAL=1`):

- B-1 the three fixture pages of the card (a clipped label, an overflow, an enabled unavailable action) each fail
  the kit in a real browser; a clean page built by PG1.1's frame passes.
- B-2 a refusal intercepted on a fixture page shows its three texts.
- B-3 screenshots: four files, each with the page's size.
- B-4 no browser with `SE_REAL=1`: the failure names the install.
