# Step 4.3, row 2: Person and pages (D1, D5, C14)

Functions in this row (from `ch4/i2/v2/model.py`):
- D1 Talk to the person (IF4, Q20, F8.h, Q5): puts `request`; takes `answer`, `finding`, `page`, `state`.
- D5 Exchange with colleagues (F59, IF5): puts `item`, `finding`; takes `page`.
- C14 Render (IF4.c, IF5.b, F44.c, F63.b): puts `page`; takes `item`, `settings`.

The row has four parts. An option may cover one part or several:
chat (C), command line (L), page rendering (R), answers and comments coming back (B).

All web sources were checked on 2026-12-12. Evidence: shipped, shown, described, idea.

## 1. Options

| # | Name | What it does | Source (checked 2026-12-12) | Message types in / out | Evidence | Finder |
|---|---|---|---|---|---|---|
| O1 | Go `html/template`, one self-contained HTML file per page, data in a JSON island (R) | SE fills one base page per template. The item's data sits in one `<script type="application/json">` block. Style and the small script are inline. No network needed. | [html/template](https://pkg.go.dev/html/template); probe P1 below | in `item`, `settings` / out `page` | shown (probe) | prior art, probe |
| O2 | Save into the file by download, "quine" page (B) | The page writes the answers into its own JSON island and downloads itself as a new file. The person sends the file back by any channel. | [TiddlyWiki HTML5 saver](https://tiddlywiki.com/static/Saving%2520with%2520the%2520HTML5%2520saver.html), [ember-quine](https://www.npmjs.com/package/ember-quine), [localhtml-lib](https://github.com/SageRalph/localhtml-lib); probe P1 | in `page` / out `item` (read back) | shipped (others); shown (probe) | prior art, probe |
| O3 | Save in place with the File System Access API, download elsewhere (B) | Where the browser allows it, the page overwrites its own file. Elsewhere it falls back to O2. | [web.dev: save a file](https://web.dev/articles/files/save-a-file) (Chrome and Edge only; Firefox and Safari no); [TiddlyStow](https://tiddlywiki.com/static/Saving%2520on%2520Browser%2520with%2520TiddlyStow.html); quack v1 `adr-comment-save-path` | in `page` / out `item` | shipped (others, Chromium only); shipped (quack v1, own use) | prior art |
| O4 | Optional feedback server named in the page (B) | The page names the server it answers to. "Send" posts the answers there when it answers. When it is out of reach, the page says so and offers O2. Local first; may run hosted later for colleagues. | Probe P2 below; quack v1 `ask.go` (hand-off page served when a server runs) | in `page` / out `request`, `item` | shown (probe, Chromium) | probe, TRIZ, SCAMPER |
| O5 | Local review server (old SE baseline) (R, B) | SE serves pages on localhost while it runs. Files for colleagues are exported separately. | Old SE `components/cmd/se/page.go` (work-queue page opened in the browser); [git-appraise-web](https://gitee.com/mirrors_google/git-appraise-web) | in `item`, `state` / out `page`, `request` | shipped (own use) | prior art |
| O6 | obs-html style document page with bless, drafts and copy fallback (R, B) | One HTML page per document; verdicts and comments per chapter; drafts kept in the tab until sent; where no send works, the page shows the answers to copy and paste into the chat. | Old SE `components/render/deck/deck_answers.js`, `docs/documentation.md` | in `item` / out `page`; back as `request` (pasted) | shipped (own use) | prior art |
| O7 | Decision deck: one page per decision, all open decisions in one pass (R, B) | Every open decision is a one-pager; the person answers all in one pass; the answers file is the record. | Old SE `docs/decision-deck.md` | in `item`, `state` / out `page`, `request` | shipped (own use) | prior art |
| O8 | Comment layer in the file: W3C Web Annotation island, quote and position anchors, CSS highlights (B, F59) | Comments live in one JSON island in Web Annotation vocabulary. Anchors are quote plus position. Highlights use the CSS Custom Highlight API, so the text is never changed. A reader lists the comments of a returned copy. | quack v1 `adr-comment-storage-island`, `adr-comment-anchoring`, `adr-comment-highlight-api`, `adr-comment-readback-lister`; [W3C note: embedding annotations in HTML](https://w3c.github.io/web-annotation/serialization-html-note/); [Firefox 140 adds Custom Highlight API](https://developer.mozilla.org/en-US/docs/Mozilla/Firefox/Releases/140) | in `page` / out `item` (review comments), `finding` (lost place) | shipped (quack v1, own use) | prior art, SCAMPER |
| O9 | Anchoring library inlined (Apache Annotator) (B) | A tested library finds the place of a comment from its selectors. | [Apache Annotator](https://apache.googlesource.com/incubator-annotator-website/+/refs/heads/asf-site/content/index.html) | in `page` / out `item` | shipped (library) | prior art |
| O10 | JSON Schema form library inlined in the page (R) | The browser builds the form from the template's schema. | [jsonform](https://cdnjs.com/libraries/jsonform), [Brutusin json-forms](https://github.com/kaveh1018/json-forms) | in `item`, `settings` / out `page` | shipped (libraries); inlining is an idea | prior art |
| O11 | Form built in Go from the schema (R) | SE turns the template's JSON Schema into the form's HTML before writing the file; the page runs no form library. | [swaggest/jsonform-go](https://pkg.go.dev/github.com/swaggest/jsonform-go), [TobiEiss/go-jsonforms](https://github.com/TobiEiss/go-jsonforms) | in `item`, `settings` / out `page` | shipped (libraries) | prior art |
| O12 | Local htmx page served by the Go binary (R, B) | One binary serves live pages; htmx swaps parts of the page; no build step. | [htmx_dash](https://pkg.go.dev/github.com/ClaCodes/htmx_dash) | in `item`, `state` / out `page`, `request` | shown | prior art |
| O13 | MCP elicitation, form mode (C) | SE asks the harness to show a small form; the answer comes back typed. Flat schemas only: strings, numbers, booleans, enums. | [MCP spec 2025-11-25, elicitation](https://modelcontextprotocol.io/specification/2025-11-25/client/elicitation) | in `request` / out `answer` (and back `request`) | shipped (protocol); harness support varies | prior art |
| O14 | MCP Apps: an HTML page shown inside the harness (R, C) | SE serves a `ui://` HTML resource that the harness shows beside the chat. | [SEP-1865](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp), [MCP Apps post](https://blog.modelcontextprotocol.io/posts/2025-11-21-mcp-apps/) | in `item`, `state` / out `page`, `request` | shipped (protocol); host list not confirmed | prior art |
| O15 | Cockpit in the agent platform's own page store (R) | Queue and status in a hosted page with a database. Only one harness offers it, so it can only be an optional extra view. | This project's cockpit | in `state` / out `page` | shown (own use) | prior art |
| O16 | Word round trip through pandoc (F59) | Export the document to Word; colleagues comment in Word; pandoc reads the comments back. Comments on unaccepted insertions get lost; some round trips break the file. | [pandoc issue 9833](https://github.com/jgm/pandoc/issues/9833); [pandoc comment test](https://hackage.haskell.org/package/pandoc-3.8.3/src/test/command/6959.md) | in `item` / out `page`; back `item` | shipped (lossy) | prior art, analogy |
| O17 | PDF form with FDF or XFDF data back (IF5.b) | Form goes out as a fillable PDF; the field data comes back as FDF or XFDF. | [Apryse forms guide](https://docs.apryse.com/android/guides/forms); [Adobe community: FDF vs HTML](https://community.adobe.com/t5/acrobat-discussions/pdf-forms-and-fdf-data-vs-html-forms/td-p/11933254) | in `item` / out `page`; back `item` | shipped | prior art, analogy |
| O18 | Single-file document export by an outside renderer (R) | A publishing tool embeds every resource into one HTML file. | [Quarto embed-resources](https://quarto.org/docs/output-formats/html-publishing) | in `item` / out `page` | shipped | prior art |
| O19 | Terminal forms for the command line (L) | The same template is filled in the terminal, field by field, with validation. No non-interactive mode; a wrapper adds one. | [charmbracelet/huh](https://github.com/charmbracelet/huh), [huhx](https://github.com/cabljac/huhx) | in `item`, `settings` / out `request` | shipped | prior art, SCAMPER |
| O20 | Command line generated from the registry, with man and Markdown help (L) | One command per step and tool; help pages generated from the same tree. | [cobra doc generation](https://sources.debian.org/src/golang-github-spf13-cobra/1.10.1-1/doc/man_docs.go), [cobraman](https://github.com/carlwr/cobraman) | in `answer`, `finding` / out `request` | shipped | prior art |
| O21 | Phone lane: one-tap card through a push relay, bound by a correlation id (C, B) | A decision that waits on the person reaches their phone; the tap carries the id of the live offer. Opt-in; silent without it. | quack v1 `ask.go`, quack v2 `engine/phone.ts`; [ntfy](https://railway.com/deploy/ntfy-push-notifications) | in `answer` / out `request` | shipped (own use) | prior art, SCAMPER |
| O22 | Review comments as Git notes (F59, for colleagues with Git) | Comments are stored in the repository as Git objects; a web viewer exists. | [git-appraise](https://github.com/tml/git-appraise/blob/master/README.md) | in `item` / out `item` | shipped | prior art |
| O23 | Chat style projected per harness from one source (C, F8.h) | The chat rules (lead with the point, end with the need) are one source, written into each harness's instruction file. Checked by a judged suite test. | quack v4 `spec/config/projections.json` | in `settings` / out (guidance, no hub message) | shipped (own use) | prior art, trimming |
| O24 | Progressive page (TRIZ: dynamics) (R, B) | One file that works fully offline, and turns live (send, current state) only when its server answers. O1 + O2 + O4 as one design. | Probe P1 and P2 | in `item`, `settings` / out `page`, `request`, `item` | shown (probe) | TRIZ |
| O25 | Shell and island apart (TRIZ: taking out) (R, B) | The page's look and script are one versioned shell; the data is the island. SE rewrites only the island; a re-render with a newer shell keeps the answers. Saving with no change is a no-op. | quack v1 `adr-comment-storage-island` | in `item`, `settings` / out `page` | shipped (quack v1, own use) | TRIZ |
| O26 | Generic renderer: one widget per field type (TRIZ: universality) (R) | One base page renders any template from its field types; no page is written by hand. New pages are new templates. | IF4.c; agreed template model | in `item`, `settings` / out `page` | idea | TRIZ, heuristics |
| O27 | Stamped return (analogy: postal vote envelope) (B) | Each page carries the item id, the template version and the hash of the source it was rendered from. On return, SE matches the copy to its source and flags a stale copy before it reads it. | Idea; quack v1 phone lane uses the same correlation-id idea | in `page` / out `item`, `finding` | idea | analogy |
| O28 | Return by mail link (analogy: voting buttons in mail) (B) | "Send by mail" opens the colleague's mail program with the answers in the body; no server and no file handling. Body length is limited. | Idea | in `page` / out `request` (mail read by the person or agent) | idea | analogy |
| O29 | Ticket rail view (analogy: kitchen order rail) (R) | The cockpit is a rail of tickets in plan order, each with its state and age; nothing else. | Idea | in `state` / out `page` | idea | analogy |
| O30 | Drafts kept in the browser per item and source hash (B) | Unsent answers survive closing the tab; they are keyed so a newer copy does not take old drafts. | SCAMPER on O6 (obs-html keeps drafts only in the tab's session) | in `page` / out `page` | idea | SCAMPER |
| O31 | One page kind with three modes: view, form, comment (R, B) | The review copy (F59) and the fill-in form (IF5.b) are the same file with different parts switched on. | SCAMPER on O6, O7, O8 | in `item`, `settings` / out `page` | idea | SCAMPER |
| O32 | Dead pages: no logic in the page beyond save and send (R) | Every derived value (named values, state) is computed by SE at render time; the page only shows and collects. | SCAMPER (reverse) on O6; C11 | in `item`, `settings` / out `page` | idea | SCAMPER, heuristics |
| O33 | No chat machinery: the chat stays the harness's (C) | D1 adds nothing to the chat channel itself; F8.h is met by guidance (O23) and a judged test. D1 keeps the command line and pages. | Trimming of D1 | in `answer`, `finding` / out `request` | idea | trimming |
| O34 | No feedback server at all: file only (B) | Answers come back only as saved files and pasted text. | Trimming of O4 | in `page` / out `item` | shown (probe P1) | trimming |

## 2. Pruned options

| Option | Breaks |
|---|---|
| No pages, Markdown only | IF4.c (every template as view and form), IF5.b (fill-in form as one HTML file) |
| No cockpit page; the queue only in chat and command line | IF4.c names the cockpit page |
| Colleagues review through pull requests on the Git host | F59.b (only a browser), IF5.a (any channel, offline), IF6.c (works without a remote) |
| O5 local review server as the only way back | IF5.a and IF5.b: a colleague without SE has no server. Kept only together with an export |
| O12 htmx served pages as the only way | Same as above; usable offline only while SE runs (IF4.c "usable offline") |
| O13 and O14 MCP elicitation or MCP Apps as the primary human interface | Q20 and IF4.c (pages work without an agent); support differs per harness, so nothing may require them. Kept as optional extras |
| O15 cockpit in one agent platform's page store as required | Harness neutrality rule; kept as an optional view only |
| O3 save in place as the only save | Firefox and Safari lack the API (web.dev table); F59.b "a common browser". Kept with the O2 fallback |
| O10 JSON Schema form library pulled from a CDN at open time | F59.a and IF4.c: must open offline. Kept only inlined |
| O16 Word round trip as the review path | F59.c "no comment is lost": comments on unaccepted insertions are dropped (pandoc issue 9833); adds pandoc, not Go. Kept as prior art |
| O17 PDF forms | Needs a PDF reader that writes FDF; F59.b "only a browser"; a PDF toolchain outside Go. Kept as prior art |
| O18 outside renderer (Quarto) | Fixed block Go: adds a second toolchain (Quarto, pandoc) for what `html/template` does. Kept as prior art |
| O22 Git notes for colleagues' comments | IF5: colleagues may not use Git; F59.b only a browser |

## 3. Coverage

| Finder | Result |
|---|---|
| 1 Prior art and benchmarks | 23 options (O1 to O23); web searches on 2026-12-12; old SE `main` (`page.go`, `render/deck`, `decision-deck.md`, `documentation.md`) and Quackitect v1, v2, v4 read |
| 2 TRIZ | 3 options (O24, O25, O26). Contradiction: a page must be live (answers back at once, state current) and must also work offline as one file with nothing behind it (IF4.c, IF5). Principles: 15 dynamics (live only when the server answers), 2 taking out (shell apart from data island), 6 universality (one renderer for all templates); 24 intermediary backs O4 |
| 3 Analogy | 3 new options (O27 postal vote envelope, O28 mail voting buttons, O29 kitchen order rail); also supports O16 and O17 (paper and office forms) |
| 4 Trimming | 2 options kept (O33, O34); 3 pruned (no pages; no cockpit page; reviews through the host) |
| 5 Heuristics | 0 new options; they point at existing ones: rule of least power ([W3C TAG](https://www.w3.org/2001/tag/doc/leastPower.html)) toward O1 and O32 over O10 and O12; progressive enhancement toward O24; separate content from presentation toward O25 (and F44.c); Postel's law toward O27 (read any returned copy, flag what is off) |
| 6 SCAMPER | 3 new options (O30 modify, O31 combine, O32 reverse). Also: substitute obs-html (outside component) by Go `html/template` (O1); adapt the quack phone lane to the page's feedback server, hosted later (O4, O21); eliminate obs-html's per-harness send adapters, keeping one server or the file (O4, O34); put the terminal to other use as a form (O19) |
| 7 Probe | 2 probes run, see below |

**P1, file round trip** (Go 1.25, headless Chromium 158). Go renders a page from one template with a JSON island. The
browser fills two fields and clicks "Save as": a download of the whole page with the answers in the island. The
saved copy, reopened with the network off, shows the answers. Go reads the answers back from the saved copy. Result:
O1, O2, O25 and O34 are options. Size of the page: 1.5 KB.

**P2, feedback server from a file page** (same setup). The page opened from `file://` posts its answers to a Go
server on `127.0.0.1`; the server receives them (with `Access-Control-Allow-Origin: *`). With the server stopped,
the page says "server out of reach, use Save as". Result: O4 and O24 are options in Chromium. Not tested: Firefox,
Safari, Windows, and Chrome's Local Network Access prompt
([Chrome blog](https://developer.chrome.com/blog/local-network-access), shipped from Chrome 141 for public and
intranet pages; how it treats `file://` pages was not found).

## 4. Open questions for the person

1. Colleagues' browsers: is Chromium (Chrome, Edge) enough for in-place save (O3) and the feedback server (O4), or must Firefox and Safari get the same, which leaves download (O2) as the common path?
2. When O4 runs hosted later, who may post to it: anyone with the page, or only named colleagues? This decides whether O27's stamp must also prove who answered.
