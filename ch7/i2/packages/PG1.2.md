---
id: PG1.2
title: Server first, own data second
group: PG1
serves: [DEC-2a]
in: [PG1.1, MSG1.2]
where: [se/internal/pages/data/]
estimate_min: 240
---
# PG1.2 Server first, own data second

Outcome: the person opens any SE page, the cockpit included, and sees it live from SE; to keep or send a page, they
make a snapshot of it, each page decides what its snapshot holds, and the comments of a returned snapshot become
private notes.

## Versions

| v | What changed |
|---|---|
| v1 | First design input: pages served by obs-html, with a standalone file beside each page. |
| v2 | Send-back (DEC-U54, DEC-U55): everything served first; one snapshot mechanism, each page with its own rule. |
| v3 | Bless with changes (DEC-U64): no new door; `pages/snapshot` is a hub request in the contracts; the comments of a returned snapshot become notes from outside. |

## Changes at bless

The person blessed v2 with two changes.

1. **No new door.** The door is the HTML pages, with their snapshot. `pages/snapshot` is an internal hub request
   between modules: the agent and the shell ask Pages for a snapshot. The integrator said yes. I add the request to
   `contracts.cue`, `contracts.json`, `ports.yaml` and `wiring.yaml`, and `se snapshot <page>` goes through it.
2. **Comments that come back are notes (DEC-U64).** A returned snapshot is read through the files door. Each of its
   comments becomes one note through the notes path (`notes/add`). The note is marked as from outside, private and
   unverified. Nothing acts on it as an instruction. The read-back is one function with its tests (D18).

## For the person

Open the sketch at phone width: [`PG1.2/snapshot.html`](PG1.2/snapshot.html) (also at
https://claude.ai/artifact/LK6DnBsZ25aSWK31J9FbAK). It is drawn by hand; obs-html draws the real pages.

1. **Answer to your note:** I redesigned PG1.2 around your two rules. Every page is served first: the cockpit, app
   pages and documents. No page is built as a file first. To keep or send a page, you make a snapshot. All pages
   use one snapshot mechanism, but each page decides what its snapshot holds. There is no default "holds
   everything".
2. **What a snapshot holds is the page's rule.** A document holds all of its content. The cockpit holds no data:
   its snapshot is the cockpit page itself, which reads GitHub again when you open it. Another page holds its
   current data, or none, or asks you first ("Include the current rows?"). A page that has no rule cannot be
   snapshotted; SE says so and names the page.
3. **The marker:** every snapshot carries a small "Static snapshot" marker with the page and the time. Where it
   sits on the page is a later decision. Until then it is the first line of the page, and only one function moves
   it.
4. **A snapshot can change afterwards:** obs-html's comment bar and save stay on in it. A colleague adds review
   comments, saves, and sends it back; the marker stays. Snapshot files go to the project's `review/` folder,
   which SE keeps out of Git (DEC-U55). A returned snapshot comes back in through the files door. Each comment in
   it becomes a private note, marked "from outside, unverified" (DEC-U64). SE does not act on it.
5. **How you make one, in this package:** `se snapshot <page>` or ask the agent ("snapshot the cockpit"). A
   Snapshot entry in the page's own menu needs a small obs-html change; I name it as a finding and do not build it
   here. Rejected: snapshot by the browser's own save (it cannot apply a page's rule).
6. **Risk taken:** the cockpit keeps your GitHub token in the browser per address. So SE serves the cockpit at one
   fixed address on your machine, else you would paste the token again after each restart. A cockpit snapshot
   opened from a file is a new address, so it asks for the token once.

## Bottom line

PG1.2 answers `pages/open`: it serves the page on the person's machine and opens it in their browser. Pages from
an obs vault are served by `obs-html serve --live`; a page that is one finished file (the cockpit) is served by a
small file server of SE at a fixed address. It also builds the one snapshot mechanism, `pages/snapshot`: it asks
the page's own rule what goes in, builds a static file with the marker, and writes it to `review/`. It builds no
page and no rule of a page except the two the person named: documents hold all, the cockpit holds no data.

## Changes after send-back

DEC-U54 and DEC-U55. What stays from the first version: the obs-html live server, the vault in the state folder,
the sidecar and the claims (DEC-U46), opening the browser, the cloud-session line, the phone width. What changes:

- The cockpit is served too (D8). The first version opened CP1's file from disk.
- "Own data second" no longer means a page built as a file. A served page that loses SE keeps the data it showed and
  says "standalone". A page as a file is always a snapshot (D10).
- New: the snapshot mechanism (D10 to D16), the request `pages/snapshot`, and tests S-1 to S-9 and S-R1.
- Removed: "the same page as a file shows the data it was built with" as a rule for all pages. Each page decides.

## What the package does

- **Serve.** `pages/open` finds the page in the page list, starts its server when none answers, and opens the
  served address in the person's browser. A second open reuses the running server.
- **Snapshot.** `pages/snapshot` asks the page's rule for its questions and its content, builds one static HTML
  file with the marker, and gives it to the hub as a declared output for `review/`.
- **Shared, not per page.** The page list, the rule interface, the marker and the file name are shared. Each page
  package (PG1.4, PG3.1, PG5, WQ6 and the others) registers its page and gives its own rule.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `se/internal/pages/data/`, answering `pages/open` and `pages/snapshot` as the instance `pages`. `page` defaults to `cockpit` (the contract's default). | The card's names and `where`. | A package per request: they share the page list. |
| D2 | A vault page is served by obs-html's `serve --live MANIFEST` (O2): it builds, watches the vault and sends `rows` and `rebuilt` events behind the `obs-live` token. Kept. | O2 is built and tested in obs-html. | A Go server for vault pages: the Go port's later work. |
| D3 | The vault of a served page stays in the state folder, `<state>/pages/<workspace>/<page>/`, written by the hub as the declared output of the ask (DEC-U46). Kept. | `serve --live` needs a vault on disk. The state folder is outside the repository (F44.c). | Serve from the repository: derived files there. |
| D4 | One server per page per workspace, started through the programs module's detached start. Its address and token live in the sidecar of the workspace and Pages. The workspace claims it as `page:<workspace>:<page>`; at zero claims the hub stops it. A dead server is started again. Kept. | DEC-U46: no state in a module; claims die with their claimer. | A new server per open. A claim by Pages: an idle stop would stop open pages. |
| D5 | The address is `http://127.0.0.1:<port>/<page>.html?obs-live=<token>&obs-answers=<token>`. Same origin, so no cross-origin headers. Kept. | SP5: a file page needs CORS and a token to go live. | Make file pages live: any page could read the data (SP5). |
| D6 | `pages/open` opens the address in the default browser of the machine where SE runs (browser door: `xdg-open`, `open`, `start`) and answers "opened <page>". The answer's `link` still carries the address. In a cloud session the answer is one line: "SE runs in a cloud session and cannot open a browser on your machine; open SE on your machine for its pages". Kept. | The person's earlier change: open, do not hand out a link. | Hand out a link. Refuse with no reason. |
| D7 | A page package registers a `Page`: its name, its kind (`vault` or `file`), whether it is a document, how to get its content, and its snapshot `Rule`. The page list is pure code in the Pages module. | One way in for every page; served first by construction (DEC-U54). | Each page package starts its own server: many servers to manage. |
| D8 | The cockpit is a `file` page: CP1's `cockpit.html`, served as it is by SE's small file server. One server per machine at a fixed port, kept in SE's settings; each workspace that opens the cockpit claims `page:cockpit`. SE gives the cockpit no data; it still reads GitHub itself (DEC-U43). | DEC-U54: the cockpit is served first. The cockpit keeps its token in the browser per address, so the address must not change. | Open CP1's file from disk (the first version): against DEC-U54. Rewrite the cockpit as an obs vault: CP1's choice, not this package's. `obs-html serve` for it: it builds from a manifest and has no way to serve a finished file. |
| D9 | Every page that `pages/open` serves and every snapshot passes the phone width at 412 px (DEC-U45): no sideways scroll, text at least 14 px, wide tables scroll in their own box. PG1.2 adds only the marker to a page, so another failure is a finding for the page package or obs-html. | DEC-U45. | Check only the desktop width. |
| D10 | A served page that loses SE keeps what it shows and says "standalone" (obs-html O2). It does not fall back to a file. A file of a page is always a snapshot. | DEC-U54: no page is built as a file first. This is "own data second" now. | A standalone build of every page beside the served one (the first version). |
| D11 | One snapshot mechanism, `data.Snapshot`. It asks the page's `Rule` for the content, adds the marker, builds a vault page with `frame.Build` (or takes the file page's bytes), checks it offline (PG1.1), and returns the file as the declared output. | DEC-U54: one mechanism for all pages. | A snapshot builder per page: the shared part would drift. |
| D12 | No default rule. A page with no `Rule` is refused at snapshot time, with cause, expectation and remedy (Q5). Two shared rules exist: `HoldsAll` (the page's whole vault; documents use it) and `HoldsNoData` (the page without its data; the cockpit uses it). Any page may give its own. | The person: "saying generally that we always store everything, that's not true." Each page decides. | `HoldsAll` as a default: the very rule the person rejected. |
| D13 | A rule may ask the person first: `Rule.Questions()` gives questions with their options. A snapshot ask without the answers is answered with the questions, not built; the agent or the CLI asks the person and asks again with `choices`. | DEC-U54: "a page may ask the person what goes in". The agent relays it, so no new UI is needed. | Ask in the page: needs the obs-html menu change (D16). |
| D14 | The marker is data first: `Marker{Page, Made, Rule, ID}`. It goes into the file as `<meta name="se-snapshot">` and as a visible line. Its place is one function, `Place`; today it is the first line of the first view, an obs `[!info]` callout "Static snapshot of <page>, <time>". `Made` comes from the clock port. | DEC-U54: a marker, place decided later. One function keeps the slot. The `ID` lets a later package match a returned snapshot. | Wait for the place: the snapshot would show nothing. A style rule of SE: obs-html holds the look (PG1.1 F1). |
| D15 | A snapshot has no `obs-live` or `obs-answers` token and no server address, so it never goes live. obs-html's comment bar and save stay on, so the snapshot can change: comments saved into it keep the marker (PG1.3's save writes into a snapshot). | DEC-U54 and DEC-U55: a snapshot can be changed afterwards. | Strip the comment bar: a returned review could not carry comments. |
| D16 | The file goes to `review/<page>-<ID>.html` at the project top; the hub writes it and adds `review/` to `.git/info/exclude` once through the Git door's `Exclude`. PG1.2 builds this; PG3.1's review copy then uses it. | DEC-U55: snapshot files go to the review folder, out of Git. One path for all snapshots. | The state folder: the person would not find it. `.gitignore`: a tracked change nobody asked for. |
| D18 | A returned snapshot is read with `data.ReadBack`. It reads the file through the files door, takes the obs comment island (the SP5 reader, comments only), and asks `notes/add` once per comment. The note text starts "From outside, unverified:" and names the author and the file. Notes are private by DEC-U9. Replies are notes too; states and decisions are not read. | DEC-U64: comments that come back are notes, private and not assumed correct. `notes/add` is the existing notes path, so Learn picks the store. | A new note field for "outside": a contract change for one mark. A new channel for returned comments: DEC-U64 forbids it. |
| D17 | A snapshot is asked for through `pages/snapshot` (CLI `se snapshot <page>`, the agent). A Snapshot entry in the page's menu is an obs-html change; it would post to the same request. I do not build it here. | The request is the shared way in. The menu entry is obs-html's code. | Snapshot by the browser's save: it cannot apply the page's rule. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Open a page | the person, the agent | `se cockpit`, `/se:cockpit`, NATS request `pages/open` | `msg.Request{args: {page?: text}}`; `page` defaults to `cockpit` | `msg.Answer{text: "opened <page>", link: <served address>}`; in a cloud session, `text` is the one line of D6; `msg.Refusal` for an unknown page |
| Make a snapshot | the person, the agent | `se snapshot <page> [--choices key=value,...]`, `/se:snapshot`, NATS request `pages/snapshot` | `msg.Request{args: {page: text, choices?: text}}`; `choices` is `key=value` pairs, split by commas | `msg.Answer{text, link: "review/<page>-<ID>.html"}`; with questions open: `msg.Answer{text: the questions and their options}` and no `link`; `msg.Refusal` for a page with no rule |
| Register a page | a page package | Go: `data.Register(p Page)` | `Page{Name string; Kind Kind; Document bool; Content func(Ask) (frame.Page, error); File string; Rule Rule}`, `Kind` is `Vault` or `File` | an error for a duplicate name or a page with neither `Content` nor `File` |
| Snapshot rule | the snapshot mechanism | Go interface `data.Rule` | `Name() string`; `Questions() []Question` (`Question{Key, Text string; Options []string}`); `Holds(p frame.Page, choices map[string]string) (frame.Page, error)` | the page content the snapshot keeps; a file page's rule returns the page unchanged or refuses |
| Shared rules | page packages | `data.HoldsAll`, `data.HoldsNoData` | as `Rule` | `HoldsAll`: every note; `HoldsNoData`: the views' notes without item notes and without front-matter values other than the title |
| Marker slot | the snapshot mechanism | Go: `data.Place(m Marker, p frame.Page) frame.Page`; `Marker{Page, Rule, ID string; Made time.Time}` | a marker and the snapshot's content | the content with the marker in its place |
| Page server, vault | Pages, through the hub | programs module, detached `obs-html serve --live <manifest>` | the manifest in the state folder | its address on stdout; read into the sidecar |
| Page server, file | Pages, through the hub | programs module, detached `se pages serve-file --port <fixed> --token <t> <file>` | one file and its token | serves `GET /<name>.html?se-page=<token>` only; anything else is 404 |
| Browser | Pages, through the hub | browser door `Open(url)` | an address | done, or "no display" |
| Snapshot file | the hub | files door, declared output; Git door `Exclude("review/")` | the file's path and bytes | written |
| Read a returned snapshot | the person, the agent, Pages | Go: `data.ReadBack(read, path, session)`, then one `notes/add` call per comment | the snapshot's path in `review/`; the file comes through the files door | `[]msg.Note`-shaped texts kept by Learn: `From outside, unverified: <author> on <path>: <comment>` |

The contract's in-ports of Pages for page data (`items/changed`, `work/packages` and the others) are not called by
PG1.2: the page packages read them. I skip those rows and name them here.

## Tests

Contract (`se/internal/pages/data/contract_test.go`): answers "se cockpit" and "/se:cockpit" with a link; refuses a
newer major version.

Element, in memory (`se/internal/pages/data/open_test.go`, programs fake, browser fake, clock fake):

- O-1 `TestStartsServerOnceAndReusesIt`.
- O-2 `TestDeadServerStartedAgain`.
- O-3 `TestLinkCarriesTokens`.
- O-4 `TestVaultKeptInStateFolder`.
- O-5 `TestOpensBrowserOnce` and `TestCloudSessionSaysItCannotOpen`.
- O-8 `TestCockpitIsServed` (DEC-U54): `cockpit` starts the file server on the fixed port with CP1's file; no vault
  is built; a second open after a restart gives the same address.
- O-9 `TestServerFollowsWorkspaceClaim` (DEC-U46).
- O-10 `TestSameAnswerAfterRestart`: Pages restarted between two opens gives the same answer; two workspaces get
  two servers.

Snapshot, in memory (`se/internal/pages/data/snapshot_test.go`):

- S-1 `TestPageWithoutRuleIsRefused`: cause, expectation, remedy; the page is named.
- S-2 `TestSnapshotHoldsWhatTheRuleSays`: a rule that keeps one of three notes gives a vault with that note only.
- S-3 `TestDocumentHoldsAll`: a document page with `HoldsAll` keeps every note and every field.
- S-4 `TestCockpitSnapshotHoldsNoData`: the cockpit snapshot is CP1's file plus the marker, byte for byte else.
- S-5 `TestQuestionsBeforeSnapshot`: a rule with a question and no choice answers with the question and builds
  nothing; with the choice it builds, and the rule sees the choice.
- S-6 `TestMarkerInEverySnapshot`: the meta and the visible line carry page, rule, ID and the clock's time;
  `Place` puts it first.
- S-7 `TestSnapshotNeverGoesLive`: no `obs-live`, no `obs-answers`, no `127.0.0.1` in the file.
- S-8 `TestSnapshotGoesToReviewOutOfGit`: the declared output is `review/<page>-<ID>.html`; `Exclude("review/")` is
  asked once over two snapshots.
- S-9 `TestServedPageHasNoMarker`: `pages/open` serves the page without the marker.
- S-10 `TestReturnedCommentsBecomeNotes` (DEC-U64): a returned snapshot with two comments and a reply gives three
  `notes/add` calls; each text starts "From outside, unverified:" and names the author and the file; a file without
  one comment island is refused with cause, expectation and remedy.

Contract, `pages/snapshot` (`contract_test.go`): answers "se snapshot cockpit" with a link into `review/`; refuses
"a page with no rule"; the shell reaches it through `se snapshot cockpit`.

Real suite (`SE_REAL=1`, `se/internal/pages/data/real_test.go`, headless Chromium as PG1.1's T12):

- O-6 `TestLiveWithSERunning` (the card): a served page shows a new value after a change in the vault, with no
  reload by the test.
- O-7 `TestOwnDataWithout` (the card): with the server stopped, the open page keeps its data and says
  "standalone"; its snapshot opened as a file shows the data its rule kept.
- O-11 `TestPagesReadAt412` (DEC-U45): O-6's page and O-7's snapshot at 412 px wide: no sideways scroll, text at
  least 14 px.
- S-R1 `TestSnapshotCanBeChanged` (DEC-U55): a comment added to a snapshot and saved (an injected file handle, as
  SP5) is in the file when it is opened again, and so is the marker.

The page test kit (PG1.5) is not accepted yet, so these tests do not use its code.

## Open

- **Contract change for `pages/snapshot`.** Resolved at bless: the integrator said yes. It is an internal hub
  request, not a door.
- **Findings for other packages.** PG3.1: its review copy is a document snapshot through `data.Snapshot` with
  `HoldsAll`; its R4 file path and `Exclude` move here. PG1.4: its `Holds` plugs into `Rule.Holds`. PG1.3: save in
  place writes into a snapshot, and its connected path is D5's address. obs-html: a Snapshot menu entry that posts
  to `pages/snapshot`; the marker's final place. CP1: the cockpit is now served at a fixed address; its token is per
  address.

## Red

Each test failed against stubs with the right signatures, for its own reason (before any behaviour was built):

- `TestContractOpenAnswersTheExamples`: `contract_test.go:53: refused: no responder answers pages/open. Expected: pages answers pages/open while se runs. Remedy: run the command again; if it  …`
- `TestContractSnapshotAnswersTheExample`: `contract_test.go:69: refused: no responder answers pages/snapshot. Expected: pages answers pages/snapshot while se runs. Remedy: run the command again …`
- `TestContractSnapshotRefusesAPageWithNoRule`: `contract_test.go:80: refusal refused: no responder answers pages/snapshot. Expected: pages answers pages/snapshot while se runs. Remedy: run the comma …`
- `TestContractSnapshotAsksTheQuestions`: `contract_test.go:89: refused: no responder answers pages/snapshot. Expected: pages answers pages/snapshot while se runs. Remedy: run the command again …`
- `TestContractRefusesNewer`: `contract_test.go:113: pages/open v2: nats: no responders available for request; want a refusal`
- `TestShellSnapshotGoesThroughTheHub`: `contract_test.go:136: se snapshot cockpit: 2 true, out "", err "se: refused: no responder answers pages/snapshot; expected: pages answers pages/snapsh …`
- `TestStartsServerOnceAndReusesIt`: `open_test.go:19: starts [], links "" and ""; want one start and one link`
- `TestDeadServerStartedAgain`: `open_test.go:33: starts [], link ""; want a second start and the new server's link`
- `TestLinkCarriesTokens`: `open_test.go:43: link ""; want "http://127.0.0.1:40001/status.html?obs-live=t1&obs-answers=t1"`
- `TestVaultKeptInStateFolder`: `open_test.go:55: vaults map[]; want the vault of status`
- `TestOpensBrowserOnce`: `open_test.go:68: browser [], answer {Text: Link:}; want one open of the link and "opened status"`
- `TestCloudSessionSaysItCannotOpen`: `open_test.go:79: answer {Text: Link:}, starts [], browser []; want the cloud line only`
- `TestCockpitIsServed`: `open_test.go:90: starts []; want [file 47130 tools/cockpit/cockpit.html]`
- `TestServerFollowsWorkspaceClaim`: `open_test.go:115: claims []; want [page:ws:status page:cockpit]`
- `TestSameAnswerAfterRestart`: `open_test.go:131: answers {Text: Link:}, {Text: Link:}, {Text: Link:}, starts []; want the same answer twice and a second server`
- `TestUnknownPageIsRefused`: `open_test.go:140: got <nil>; want a refusal`
- `TestFileServerServesOneFile`: `open_test.go:159: GET /cockpit.html?se-page=k1: 404; want 200`
- `TestReturnedCommentsBecomeNotes`: `readback_test.go:35: fakehub: the scripted call 1, notes/add, did not happen`
- `TestPageWithoutRuleIsRefused`: `snapshot_test.go:50: got <nil>; want a refusal`
- `TestSnapshotHoldsWhatTheRuleSays`: `snapshot_test.go:66: snapshot ""; want wp-12 and not wp-14`
- `TestDocumentHoldsAll`: `snapshot_test.go:79: snapshot lacks "The work.":`
- `TestCockpitSnapshotHoldsNoData`: `snapshot_test.go:98: cockpit snapshot:`
- `TestQuestionsBeforeSnapshot`: `snapshot_test.go:124: without a choice: {Path: Questions:[]}, files []; want the question and no file`
- `TestMarkerInEverySnapshot`: `snapshot_test.go:147: cockpit snapshot lacks "":`
- `TestSnapshotNeverGoesLive`: `snapshot_test.go:176: no snapshot`
- `TestSnapshotGoesToReviewOutOfGit`: `snapshot_test.go:196: path ""; want review/cockpit-<ID>.html`
- `TestServedPageHasNoMarker`: `snapshot_test.go:214: vaults map[]; want the vault of status`

## Design output

Outcome: reached in code, not yet for the person. The serve logic, the one snapshot mechanism, the marker, the
read-back of returned comments and the `pages/snapshot` request are built and tested in memory. The person cannot
run `se cockpit` or `se snapshot` end to end yet: no module serves on the real hub, and four doors are missing.

### For the person

1. **Answer to your note:** no new door. `pages/snapshot` is a hub request in the contracts, beside `pages/open`.
   `se snapshot <page>` and the agent tool `snapshot` reach it through the hub.
2. **Returned comments become notes (DEC-U64).** `data.ReadBack` reads a returned snapshot through the files door.
   Each comment and reply becomes one note through `notes/add`, the existing notes path. The note text starts "From
   outside, unverified:", then the author and the file. Notes are private (DEC-U9). Nothing acts on a comment.
3. **The marker earns its place (DEC-U62).** The visible line is "Static snapshot of <page>, <time> UTC". The rule
   and the ID are only in the `se-snapshot` meta, for SE. This changes S-6 from the design input.
4. **Risk:** the real suite (O-6, O-7, O-11, S-R1) is not built. obs-html, the browser door, the Git door's
   `Exclude`, the sidecar and the claims do not exist here. The logic uses them through small interfaces.

### What I built, where

All in `se/internal/pages/data/`.

| File | What |
|---|---|
| `page.go` | `Page`, `Kind`, `Rule`, `Question`, the page list `List` with `Register`, `Cockpit`, the shared rules `HoldsAll` and `HoldsNoData`. |
| `marker.go` | `Marker` with `Line` and `Meta`; the slot `Place` (vault page) and `PlaceFile` (file page). |
| `snapshot.go` | `Snapshot`: the rule, its questions, the marker, the build, the offline check, `Exclude("review/")`, the write to `review/<page>-<ID>.html`. |
| `open.go` | `Open`: the page list, the vault in the state folder, one server per page and workspace (the cockpit: one per machine at a fixed port), reuse or restart, the claim, the browser, the cloud line. |
| `fileserver.go` | `FileServer`: the HTTP handler of one finished file with its token; anything else is 404. |
| `readback.go` | `ReadBack` and the comment island reader (SP5's reader, comments only). |
| `serve.go` | `Module.Serve`: answers `pages/open` and `pages/snapshot` on the port of `pages`; `Choices`. |

Contracts: `pages/snapshot` in `contracts.cue` (one example, one error case), `contracts.json` (by `cue export`
through `contracts63.py`, 0 errors), `ports.yaml` and `wiring.yaml` (`pages.snapshot`, `agent.snapshot`,
`shell.snapshot`, and `pages.note: notes/add` for the read-back), copied to `se/internal/hub/contracts/`. The
command `snapshot` in `se/internal/registry/manifests/pages.yaml`.

Tests: 27 in the package. Contract (6): the two `pages/open` examples, the `pages/snapshot` example and error case,
its questions, a newer major version, and `se snapshot cockpit` from the shell through the hub. Open (11): O-1 to
O-5, O-8 to O-10, an unknown page, the file server. Snapshot (9): S-1 to S-9. Read-back (1): S-10. They pass with
the hub on and with `SE_HUB_OFF=1`.

### How it differs from the design input

- `Register` is a method of `List`, and `HoldsAll` and `HoldsNoData` are types. SE forbids package-level state
  (`TestNoGlobalState`).
- `choices` is one text of `key=value` pairs split by commas. The command line has no map input.
- The marker's visible line holds the page and the time only (DEC-U62); the meta holds all four fields.
- The snapshot ID is the time and the start of a hash of the content, so two snapshots are two files.
- The doors are interfaces in the package (`Servers`, `Sidecar`, `Claims`, `Browser`, `Excluder`, `WriteVault`,
  `Doors`). Their real versions belong to door and hub packages (findings 1 to 3).
- Not built: the real suite, the command `se pages serve-file`, and the wiring of `Module` into the running `se`.
- The contract script warns that the command `snapshot` is in no story. I did not change a story (brief rule).

### Findings for later packages

1. **Hub (HUB1.x):** the sidecar, the claims and the declared output (DEC-U46) do not exist. `Open` needs all three;
   `Snapshot` needs the declared output for `review/`.
2. **Doors:** a browser door (`xdg-open`, `open`, `start`), the Git door's `Exclude`, and the programs door's
   detached start that reads the server's address from stdout.
3. **App:** `cli.Line.Answered` is nil in `se`, so every hub command prints "not built yet". A package must start
   the modules on the real hub and set `Answered`.
4. **Read-back way in:** `ReadBack` has no command or agent tool yet. The smallest way is an arg of
   `pages/snapshot` (for example `returned: <path>`). It is a contract change, so I did not add it.
5. **Stories:** a story line for `se snapshot` would clear the contract warning.
6. **PG3.1:** its review copy is `Snapshot` with `HoldsAll{}`; its file path and `Exclude` are here. **PG1.4:**
   its `Holds` fits `Rule.Holds`. **obs-html:** a Snapshot menu entry that posts to `pages/snapshot`.
7. **DEC-U65 (merged during the build):** `ReadBack` writes no note itself. It asks `notes/add`, so the note
   template belongs to Learn's notes package. A snapshot is a copy of a page, not content of a new kind.
