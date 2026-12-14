---
title: obs, obs-html and the style
---
# obs, obs-html and the style

> [!bluf]
> obs and obs-html have O1 to O7 on their provisional branches; the style's values wait for one push. Nothing is
> merged or released, and obs-html must pin a released obs again before its own release.


A reduced run of SE's process on obs, obs-html and obs-html-style-generic: design input, decisions, spec first,
then test-first code and a review. All of it is provisional, on the branch `claude/se-ui-provisional` in each
repository. Nothing is merged or released. The direction is in [[direction|UI direction for SE's pages]].

## Design input

SE's first iteration builds its pages with obs and obs-html. Its pages are UIs, not documents: a cockpit with
views, a queue, a progress map, a process view, a trace, a settings page and a template form. They need:

1. A UI layout: full width, no page frame, views as tabs.
2. A live connection to SE's server, and standalone mode without it.
3. Field edits that go back to SE, and choice fields.
4. Progress bars.
5. One tree view for the process, the dependencies, the skill tree and the trace.

## What obs-html has already

- The layout `screens` shows each chapter at full width with no page frame. It walks the chapters with arrows.
- A tab control, with badges, in decision figures and in a table's detail.
- Property editors: one front-matter text field per fence, saved in the returned copy.
- Answers: `sendAnswers` hands one JSON object to a registered sink, the local server of `obs-html serve`, or the
  text to copy. The server takes any JSON object that carries its token.
- Live data: rows read once when the page opens, laid over the saved rows (`obsLiveData`), `https` only.
- Semantic assets: colours and icons have semantic names in `assets.json`; a style component may hold its own
  `assets.json` and `style.css`.

## What the rest of the world does

| Need | Prior art | What we take |
|---|---|---|
| Tokens | [[refs/design-tokens|Design Tokens Format Module 2025.10]], the first stable version of the W3C community group format | Semantic names in obs-html; concrete values in the style component. Names follow the existing `assets.json` scheme, not a second registry. |
| Tabs | [[refs/apg|WAI-ARIA APG]] tabs pattern | The existing tab control: `tablist`, arrow keys, one tab stop. |
| Tree | [[refs/apg-treeview|APG tree view]], [[refs/apg-treegrid|APG treegrid]] | A tree with rich rows: `role="tree"`, arrow keys open and close, type-ahead. A treegrid only where cells take focus. |
| Progress | [[refs/carbon-progress|Carbon progress bar]], [[refs/spectrum-progress|Spectrum]], [[refs/fluent-progress|Fluent 2]] | Determinate bars with a value label; states active, success and error. A page carries values, so no indeterminate bar. |
| Live | [[refs/sse-websocket|SSE compared with WebSocket]] | Server-sent events: the browser reconnects by itself and resumes with the last event ID. Answers and edits already go by POST. |
| Choice | Native `select`, as every design system wraps it | A native `select`: it is accessible and needs no script. |

## Decisions (provisional)

| # | Decision | Because | Rejected |
|---|---|---|---|
| O1 | A new layout `obsHtml.layout: app`. It is `screens` without the walk: full width, no page frame, and the top-level chapters are tabs in the top band. A tab's own children stay in its breadcrumbs. "Show as pages" still gives the document view. | A UI is not a document. `screens` already removed the page frame; tabs switch faster than a walk. | A new Markdown grammar for UIs: that is the Go port's grid of widgets. |
| O2 | `obs-html serve --live` watches the vault, rebuilds on a change and sends server-sent events at `/obs-events` on the page's origin. The URL carries an `obs-live` token, as `obs-answers` does. Event `rows` lays changed front-matter fields over the rows; event `rebuilt` reloads the page and keeps the tab, the scroll, the filter and the drafts. The top band shows live, reconnecting or standalone. | Server first, else standalone, with the smallest protocol a Go server can repeat. | WebSocket: no reconnect of its own. Polling: late and wasteful. Live data over `https` only: it does not reach a local server. |
| O3 | Send also carries committed field edits: `edits: [{note, field, value}]` in obs's answers file. obs checks each edit against the note's property-editor contract. The caller applies them; obs never writes the vault from an answer. Send shows where a chapter asks for a bless or a note has a property editor. | The template form and the settings page need edits to reach SE, through the server or as text. | Edits only in a saved copy: SE would have to decode the page's data island. |
| O4 | A property-editor fence may hold `options`, a list of 1 to 50 texts. The page shows a native select, and a value outside the list fails the build and the answer check. | Item type, state, priority and backlog moves are choices. | Typed numbers and dates now: text checked by SE is enough for iteration 1. |
| O5 | A Base property may be presented as `progress`: a number from 0 to 1, or a count with its total (`obsHtml.progress: {total: <property or number>}`). It renders a `progress` element with its value as text, in tables, cards and the tree. A state property may map to success or error. | The progress map, the plan and the queue show progress. | An indeterminate bar: a page has values, not running work. |
| O6 | A table view may be shown as a tree: `obsHtml.tree: {parent: <link property>}`. The rows become a tree with the view's other columns as compact cells. A note with two parents shows under each; the second and later show "also under" and do not repeat their children. A cycle fails the build and names its notes. A filter keeps each match with its ancestors. Obsidian still sees a plain table view. | Process, dependencies, skills and trace are all trees. One renderer serves all. | A layered graph: Mermaid already draws graphs. A view type of its own: Obsidian would not open it. |
| O7 | New semantic names (progress track, fill, success, error; tree guide; active tab) go in obs-html's asset index; their values, light and dark, go in obs-html-style-generic. | obs and obs-html hold only semantic styles; the style component holds the concrete look. | Values in obs-html: the style could not change them. |

## Out of scope tonight

- The bless rework. The person leads it.
- The Go port.

## Work

| Repository | Work | Result |
|---|---|---|
| obs | O3 and O4 in the input model, the answers and property-editor schemas, `obs-document --answers` | pushed after the person allowed it, e627054: 1547 tests, 18 new, 15 red first |
| obs-html | O1 and O2 | pushed, d3a0c25: 1851 passed, 290 in real Chromium, red first; `app` needs no core change; four changes from the decision and six open points (handover) |
| obs-html | O5 and O6, the O7 names (O3 and O4 wait for the core push) | pushed, eef1969 and 9079ea8: 1901 passed, 290 in real Chromium, red first; the tree is a treegrid; progress in tables and trees, not in card metrics (a core change) |
| obs-html | O3 and O4, against the obs core branch | pushed, 44e5ae6: 1912 passed, 290 in real Chromium, 11 red first; Send carries edits through the existing bless path; the core pin points at the obs branch and must go back to a tag before a release |
| obs-html-style-generic | O7 values | built, commit f272fef in the session only: attaching the repository with push access was refused; waits for the person |
