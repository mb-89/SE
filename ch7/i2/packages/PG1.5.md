---
id: PG1.5
title: Page test kit
group: PG1
serves: [IF4.f]
in: [PG1.1]
where: [se/tests/pages/]
---
# PG1.5 Page test kit

## Bottom line

One test kit for every SE page, in two stages. Stage 1 reads the HTML file in Go, with no browser. Stage 2 opens the
page in a real browser and runs only what stage 1 cannot decide. Stage 2 runs only when stage 1 passed. A person
always reviews the HTML page itself; screenshots are only a tool for agents.

## For the person

1. **Stage 1, no browser:** the kit reads the page's HTML and CSS in Go. It fails a page with a control that has no
   label, a send without a request name, an unavailable action that is not disabled with its reason, anything
   other than Home, the breadcrumbs, the tabs and the menu in the top band, a load from outside, a forbidden
   pattern, or a viewport that blocks a phone.
2. **Stage 2, a real browser:** only when stage 1 passed. It fails a cut-off label, a page wider than the window at
   412 px or 1280 px, text under 14 px, a console error, and a refusal from SE that the page does not show with its
   cause, expectation and remedy. A page that obs-html draws with script gets the stage 1 rules again on what the
   browser drew.
3. **Your review gets the HTML:** the kit's report for a person names the HTML file to open. It never names a
   screenshot. Screenshots exist only when an agent asks for them, in a folder the agent names.
4. **The browser:** Chromium through Playwright, which the container has. Go starts one small Node script through
   SE's programs module and reads its answer. All rules stay in Go. Rejected: chromedp (a new Go dependency of
   about 30 000 lines for the same browser) and checks written in JavaScript.
5. **Risk taken:** a machine with no Node and Playwright cannot run stage 2. With `SE_REAL=1` the test then fails
   and names the install; it does not skip.

## Changes at bless

The person blessed the design input with these notes: "human review should always get the html not screenshots.
agents can use whatever works for them. think about going in stages. the test page kit should have a parser that
tests everything that can be tested statically first."

- **Stages.** Stage 1 is a static check in Go: it parses the HTML and, where needed, its CSS. Stage 2, the real
  browser, runs only what stage 1 cannot decide, and only when stage 1 passed. The table "Checks and their stage"
  gives the owner of each check. K10 and parts of K6, K8 and K9 moved to stage 1.
- **HTML for the person.** K11 changed: no screenshots by default, and never in the report for a person. The
  report names the HTML file first.
- **The browser door changed** (the integrator's note: Playwright is in the container, keep the browser part small).
  K2 now runs one Node script with Playwright through the programs module, not chromedp. K12 stays: no wall clock.
- **412 px, not 360 px** (DEC-U45, "checks each page at 412 px wide"). DEC-U45's 14 px text and the viewport rule are
  added.

## Checks and their stage

| Check | What fails | Stage | Why this stage |
|---|---|---|---|
| parse | HTML the parser cannot read; no `lang`; no `<title>` | 1 | Markup only. |
| viewport (DEC-U45) | no `<meta name="viewport">` with `width=device-width`; `user-scalable=no` or `maximum-scale` under 2 | 1 | Markup only. |
| offline (K8) | a load from outside the file in the markup or CSS (PG1.1 `frame.Offline`) | 1 | Markup and CSS. |
| requests (K8) | a request the browser made that is not the page itself or `data:` | 2 | Script can load; only a browser sees it. |
| forbidden | `<iframe>`, `<object>`, `<embed>`, `<base>`, `<meta http-equiv="refresh">`, a `javascript:` address, an `on…` handler attribute | 1 | Markup only. |
| labels | a button, link, field, summary or control role with no name (text, `aria-label`, `aria-labelledby`, `title`, `alt` or `<label>`) | 1 | Markup only. |
| actions (K10) | a `<form>` or `formaction` without `data-se-action`; a request name that is not `area/verb` | 1 | Markup only. |
| unavailable (K6) | an action that `Availability` refuses and that is not disabled, or that gives no reason (`title` or `aria-describedby`) | 1 | The markup says disabled. Script can still enable it: stage 2 runs the rule again on the drawn page. |
| band (K9) | a shown element in the top band other than Home, the breadcrumbs, the tabs and the menu | 1 | Hidden by `hidden`, a `style` attribute or a simple CSS rule outside `@media`. Stage 2 runs it again on the drawn band. |
| clipped (K4) | a shown text whose box is cut by its own overflow or by a clipping parent | 2 | Needs layout. |
| overflow (K5, DEC-U45) | the document is wider than the window at 412 px or 1280 px | 2 | Needs layout. |
| text size (DEC-U45) | shown text under 14 px | 2 | Needs the cascade; CSS alone is not reliable. |
| console | an error in the console | 2 | Needs script. |
| refusal (K7) | after a scripted refusal, the page does not show its cause, expectation and remedy | 2 | Needs script and a click. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Stage 1 | a page package's test, IT22, IT23 | Go: `pages.Static(page []byte, avail Availability) []Finding` | the HTML bytes; `Availability func(request string) (ok bool, why string)` | `Finding{Check, Where, Msg string; Stage int}` |
| Actions | IT23, page packages | Go: `pages.Actions(page []byte) []Action` | the HTML bytes | `Action{Request, Label, Where string; Disabled bool; Why string}` |
| Stage 2 checks | the kit itself | Go: `pages.Layout(s Snapshot, avail Availability, refusals []Refusal) []Finding` | a `Snapshot` | findings |
| The whole kit | a page package's test | Go: `pages.Kit{Programs, Shots}.Check(path string, page []byte, avail Availability, refusals []Refusal) Report` | the page's file path and bytes; `Refusal{Request, Cause, Expectation, Remedy string}` | `Report{Page string; Stage int; Findings []Finding}`; `Report.String()` names the HTML file first |
| The browser | the kit | the programs module: `node -` (sealed), the script on stdin | the script with its input: page path, widths 412 and 1280, themes light and dark, refusals, shots folder | JSON on stdout: `Snapshot{Views []View; Refusals []Shown}` |

`View` holds `Width`, `Theme`, `HTML` (the drawn markup, hidden elements marked `data-se-kit-hidden`), `DocWidth`,
`WinWidth`, `Elements` (shown elements with text: `Where`, `Text`, `Box`, `Scroll`, `Client`, `Hides`, `Clip`,
`Font`), `Requests` and `Errors`. `Shown` holds `Request`, `Clicked` and `Text`. The refusal answer the browser
gives is SE's verdict shape (contracts `#Verdict`): `{allow: false, cause, expectation, remedy}` with HTTP 409.

No NATS subject, MCP tool or CLI command: the kit is a test library. A person meets it only through the report,
which names the HTML file to open.

## What the package does

It gives every page package one kit to test its page. Stage 1 parses the page file with the HTML tokenizer of
`golang.org/x/net/html` and matches simple CSS rules with `cascadia`. When stage 1 finds nothing, stage 2 runs one
Node script with Playwright through the programs module. The script opens the page at 412 px and 1280 px, light and
dark, measures each shown text element, records every request and console error, and clicks each scripted refusal.
It answers JSON. Go decides every rule on that JSON. IT22 and IT23 use the kit; each page package's test is "page
test kit passes".

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| K1 | Package `se/tests/pages` (`pages`). The checks are pure functions: stage 1 over the HTML bytes, stage 2 over a **snapshot** the browser gives. | Memory first: both stages run in memory in tests, on fixtures and planted snapshots. | Checks that drive the browser themselves: no in-memory test. |
| K2 | The browser part is one Node script (embedded in Go) that runs Playwright. The kit runs it with `Sealed("node", ["-"], script)` of the programs module; `node` joins the program list. The fake programs module answers a planted snapshot. | The bless: Playwright is there; keep the browser part small. C38: one place starts programs. Sealed, the run shows that it needs no network. The kit then imports no `os`. | chromedp: a large new dependency. A browser door in `internal/io`: the programs module already is the door. |
| K3 | With `SE_REAL=1` and no `node` or Playwright, the real suite fails and names the install; it does not skip. | The same rule as PG1.1 T12. | Skip: a missing browser would look green. |
| K4 | **Clipped:** a shown element with own text, whose scroll size exceeds its client size while its overflow hides the rest, or whose box leaves the box of its nearest clipping parent. Tolerance 1 px. | The card's first fault. | Pixel compares: brittle across fonts. |
| K5 | **Overflow:** the document's `scrollWidth` exceeds the window at 412 px or 1280 px. | The card's second fault; DEC-U45's width. | 360 px: DEC-U45 names 412. |
| K6 | **Unavailable:** for each action, the kit asks `Availability` (the page package gives the fake hub's answer). An action that is refused must be disabled and give its reason. | The card's third fault. The server's refusal is the truth (DEC-U22). The reason follows Q5. | Trust the page's own state: it can be stale. |
| K7 | **Refusal shown:** for a refusal run, the script serves the page at `http://page.se.invalid/` through Playwright's route, clicks `[data-se-action="REQUEST"]`, and answers its POST with the scripted verdict. The shown text after the click must hold the cause, expectation and remedy. | Q5 on the page. Playwright cannot route a `file:` request, so this run uses a route-served origin. No server is started. | Wait for PG1.2's server. |
| K8 | **Offline:** stage 1 runs PG1.1's `frame.Offline`. Stage 2 records every request; each must be the page itself or `data:`. Every other request is aborted. | PG1.1 finding. | |
| K9 | **The band:** `[data-top-band]` shows only Home (`[aria-label="Home"]`), the breadcrumbs (`[data-top-band-path]`), the tabs (`[role="tablist"]`) and the menu (`[data-menu-button]`). A wrapper that holds only these is fine. | PG1.1 F13, the person's change at that bless. | |
| K10 | **Actions:** SE's marker is `data-se-action="area/verb"` on a control or its form. obs-html has no action marker of its own (its `answers.js` posts one payload with no name). `Actions` lists them; a `<form>` or `formaction` without the marker fails. | IF4.f: each act of a person is a typed command or a page action. | A marker in obs-html: this session can only read obs-html. |
| K11 | **Review and screenshots:** `Report.String()` starts with "Review the HTML page: PATH". Screenshots are written only when `Kit.Shots` names a folder (light and dark, 412 px and 1280 px), and the report never lists them. | The bless: a person always gets the HTML. | Screenshots by default; screenshots in the repository. |
| K12 | No wall-clock time: the script waits for the load event and a quiet network. Playwright's own limit ends a hung browser. | Brief: no wall clock in a normal test. | |
| K13 | Stage 2 runs only when stage 1 found nothing. The report says which stage stopped. | The bless: static first; a browser run costs seconds. | Both stages always. |

## Ports and message types

None of the hub. The kit uses the programs module (`Sealed`) and the `Availability` function that a page package
passes. No contract row for PG1.5.

## Tests

In memory (`se/tests/pages/`, fixtures and planted snapshots, `programs.Fake`):

- K-1 `TestClippedLabelFails`, K-2 `TestOverflowFails`, K-3 `TestEnabledUnavailableActionFails` (the card): each
  planted fault gives one finding that names the element; a clean snapshot or page gives none.
- K-4 `TestRefusalMustShow`: a snapshot after a refusal without the remedy fails.
- K-5 `TestOutsideRequestFails`, K-6 `TestBandHoldsOnlyItsParts`.
- K-7 `TestActionsFound`: a fixture page gives its actions with request names; a nameless form fails.
- K-8 `TestStaticRules`: each static fixture (no label, no viewport, a locked zoom, an iframe, `javascript:`, an
  `onclick`, no `lang`) gives one finding of its check; the clean fixture gives none.
- K-9 `TestStage2OnlyAfterStage1`: a page with a stage 1 finding runs no program; a clean page runs `node` sealed
  once, and the report holds the stage 2 findings.
- K-10 `TestReportNamesTheHTML`: the report's first line names the HTML file; no line names a `.png`.
- K-11 `TestSmallTextFails`, K-12 `TestConsoleErrorFails`.

Real suite (`se/tests/pages/real_test.go`, `SE_REAL=1`):

- B-1 the card's three fixture pages (a clipped label, an overflow, an enabled unavailable action) each fail the
  kit in a real browser; the clean fixture passes.
- B-2 a refusal on a fixture page shows its three texts; a fixture that hides the remedy fails.
- B-3 with `Shots` set: four files, light and dark at 412 px and 1280 px.
- B-4 no `node` with `SE_REAL=1`: the failure names the install.
- B-5 a page built by PG1.1's frame (needs obs-html, as PG1.1's real suite): the kit runs both stages and its
  findings are written to the test log; they are findings for obs-html, not failures of this package.
