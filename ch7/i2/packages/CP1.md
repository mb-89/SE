---
id: CP1
title: Cockpit as one HTML file on GitHub
group: CP1
serves: [DEC-U43, DEC-U27, IF6.b]
in: [SP4, SP5]
where: [tools/cockpit/]
---
# CP1 Cockpit as one HTML file on GitHub

## For the person

You bless these points. Everything after this list is technical and mine to decide.

1. **What you get:** one file, `tools/cockpit/cockpit.html`. Open it from disk with a double click. It needs no
   install, keeps no data of its own and talks only to GitHub.
2. **What you see:** three collapsible queues with counts: "Waiting for you", "Being worked on" and "Buffer" (work
   agents can do without you). Done work and blocked work are not shown; a line at the bottom counts them.
3. **How you answer:** a waiting item opens with its "For the person" summary, a link to the full issue, and three
   buttons: Bless (or Accept), Bless with changes, Send back. The last two need typed text.
4. **Your answer is written once:** a comment with your text and a fingerprint of what you read, then a label. If the
   issue changed after you opened it, the page refuses the answer and shows the new version.
5. **Token:** a fine-grained GitHub token for this repository only (issues read and write). The page keeps it in
   the browser's local storage. The built-in help says how to make it, and how to remove it. Risk: other HTML files
   opened from disk in the same browser can read it.
6. **Live:** the page asks GitHub every 5 seconds whether anything changed. An unchanged answer costs no rate.

## Changes at bless

The person blessed this design input with three changes. They replace D12 and add D14 and D15.

1. **Proof of a person** (DEC-U22, finding 3). An answer counts only if a person wrote it, never an agent under a
   person's login. SP4's probe showed that agent sessions write as the person's login, with
   `performed_via_github_app` set to the Claude app. A person's own token writes with no app mark. So a reader
   accepts an `se:answer` comment only when it is written by a user login (not a bot) with no app mark (D14).
   After its own write, the page checks that GitHub stored its comment without an app mark.
2. **Any account and any repository** (D15). The cockpit is a standalone tool and is not bound to `mb-89/SE`. The
   repository is a setting in the page, kept with the token in the browser. The first use suggests this SE
   repository. A colleague with the file and their own token for the same repository works the same queue, and
   their answers count as theirs. Any project can use it if its agents write their issues in the protocol; the
   protocol is the only contract. The file holds no data.
3. **SE's own writes** (finding for IS1 and WQ2). SE's local tools write to GitHub through an app or a bot account,
   never with a person's plain token. Else the proof cannot tell SE from the person.

What this adds to the build: tests T13, T14 and T15. An item whose newest answer is missing or fails the check shows
under "Problems" as "answer not proven", and the page does not count it as answered. The setting "Person's login"
is gone; the page refuses only a bot token.

## Bottom line

The cockpit is a hand-written HTML file with plain JavaScript and no build step. It reads the work packages from
the issues of one repository, sorts them into three queues by their `se:` state label, and writes the person's
answers back as one comment and one label change. Agents and the cockpit never talk; the issues are the only
shared state. This file also fixes the issue protocol that IS1.1, WQ2 and WQ5 must write and read. You decide the
six points above.

## What the package does

- Opens from `file://`. On first use, it shows the token help and asks for the repository (`owner/name`) and the
  token. Both go into local storage. The menu at the top right holds Help, Settings, Forget token and the last
  poll's state.
- Reads all open issues with the label `se:package` once, then polls with the head probe of SP4.
- Puts each open package into one of three queues by its state label (see "Issue protocol"), in issue number order.
  The issue number is the plan order, because IS1.1 writes the issues in plan order.
- Shows a waiting item's executive summary, its link, and the three buttons. Writes the answer.
- Shows each item of "Being worked on" with its state (designing or building), its assignee, and its last change.
- Shows the size of the Buffer as its count. The count tells the person whether they can step away.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | One hand-written HTML file, plain JavaScript, inline CSS, no framework and no build step. | The person opens it from disk; nothing to install or build. A small page needs no framework. | obs and obs-html: they make documents from a vault, not a live client; and they need Python and a build (`direction.md`). React or Preact from a CDN: a network host other than GitHub. |
| D2 | No WebAssembly. | Nothing needs it: GitHub renders the Markdown (D5), the browser hashes (D7). | A Go-to-wasm Markdown renderer: about 2 MB for a job GitHub already does. |
| D3 | Talk to `api.github.com` only, through REST, with `X-GitHub-Api-Version: 2022-11-28`. | GitHub answers `Access-Control-Allow-Origin: *` and exposes `ETag` and the rate headers, so a `file://` page (origin `null`) can call it with a token (checked against this repository). | GraphQL: no ETags, every query costs points. A local proxy or server: an install, and DEC-U43 forbids it. |
| D4 | Poll with SP4's head probe: `GET /issues?labels=se:package&state=all&sort=updated&direction=desc&per_page=1` with `If-None-Match`, every 5 seconds (setting, minimum 2). On a 200, one `since=` read of the changed issues. Every request uses `fetch` with `cache: "no-store"`; the page keeps the ETags itself. | A 304 costs no rate (SP4: 24 of 24). `no-store` stops the browser from serving GitHub's `max-age=60` copy (SP4 finding 6). `state=all` lets the page see a close and drop the item. | Polling every page (5 calls, a page re-read for one change). The browser's own HTTP cache: it can serve a 60-second-old list. Events API: it lags by minutes. |
| D5 | Ask GitHub for rendered HTML (`Accept: application/vnd.github.full+json`), and pass `body_html` through an allowlist sanitizer before it enters the page. | GitHub renders the issue as the person sees it on github.com. The sanitizer is a second wall: the token sits in this page's storage. | A Markdown library in the page: more code, and its own escape bugs. Trusting `body_html` alone: one GitHub bug would expose the token. A sandboxed iframe per summary: sizing and links get awkward; the allowlist is simpler. |
| D6 | The summary is the section under the heading "For the person" in the body: the first one for a design input, the one inside "Output" for an output. Without it, the item shows "No summary" and only Send back is offered. | The brief already demands this section in every package file, and IS1.2 copies the file into the body. A missing summary is a broken package, not a reason to bless blind. | A summary in a separate comment: two places to keep in step. The first N lines of the body: front matter and headings come first. |
| D7 | Each answer carries `body_sha256`, the SHA-256 of the raw issue body the person read (WebCrypto). | WQ5.3 binds a bless to its content. An agent can check that the person blessed what it wrote. | The issue's `updated_at`: it also changes for a label or a comment. |
| D8 | Write once, in SP4's order: read the issue again with `If-None-Match`; on 304, post the answer comment, then change the labels; on 200, refuse and show the new version. | GitHub has no `If-Match` on issues (SP4). This keeps the open window to one round trip. | Writing blind: an answer to text the person never saw. |
| D9 | The comment is the record; the label is the index. If the label change fails after the comment, the page retries it on the next poll. | One comment is the person's answer with its text; labels are only for filtering and can be fixed from the comment. | Label first: a label without its text loses the person's words. |
| D10 | Token in `localStorage` under `se-cockpit.token`. "Forget token" deletes it. The help says how to revoke it on GitHub. | The person asked for local storage. A repository-only token with issues access limits the harm. | Session storage only: the person types the token after every browser restart. A token in the file: the file goes into Git. |
| D11 | The API base can change only to `http://127.0.0.1` or `http://localhost` (for the fake), through `#api=` in the page address. | The tests need a fake GitHub. Any other host could steal the token through a crafted link. | A free setting for the API base. |
| D12 | The page acts as the token's GitHub user (`GET /user`, shown in the menu). It refuses every write when that user is a bot. Any person's token may answer (change at bless). | Blessing is reserved for a person (F56.e); a colleague's answer counts as theirs. | A fixed "person's login" setting: it binds the tool to one person. |
| D14 | Proof of a person (change at bless). An answer is proven when it is the newest `se:answer` comment, its author is a user (not a bot), and its `performed_via_github_app` is null. For each item in `se:input-blessed`, `se:sent-back` or `se:accepted`, the page reads the comments with `If-None-Match` and checks this. An unproven item shows under "Problems". | An agent under a person's login must not be able to bless (DEC-U22). SP4: agent comments carry the Claude app's mark, set by GitHub, not by the writer. The comment read happens only when the item changed, and a 304 is free. | Trusting the label: any writer can set it. Trusting the login alone: agent sessions may act under the person's login. |
| D15 | Any account and repository (change at bless). The repository (`owner/name`) is a setting kept in local storage; the help suggests `mb-89/SE` on first use. | The protocol is the only contract; any project whose agents follow it can use the page. | A repository built into the file. |
| D13 | Tests run in Node with the pre-installed Playwright and Chromium, against a fake GitHub API in the same Node process. One read probe runs against `mb-89/SE`, read only, outside the normal suite. | Same pattern as SP5's `run.cjs`. Playwright for Go is not installed. No write reaches a real repository (DEC-U40). | `chromedp` in a Go test: a new module dependency for one tool page. |

## Issue protocol

IS1.1 writes it, WQ2 and the dispatcher (WQ3) read and set it, the worker skill (IS1.2) sets its own states. The
cockpit reads all of it and writes only the person's answers. All SE labels start with `se:`, so they never clash
with the old SE's labels in `mb-89/SE` (`ready`, `in-progress`, and others).

**Fixed labels**

- `se:package`: every package issue. The cockpit and the dispatcher filter on it, so pull requests never wake a
  poll (SP4).
- `se:iter-<n>`: the iteration (DEC18). The cockpit shows one iteration; the setting is the label, default the
  highest one found.

**State labels.** An open package has at most one.

| Label | Set by | Meaning | Cockpit queue |
|---|---|---|---|
| none, with `blocked_by` 0 | IS1.1 | ready to start | Buffer |
| none, with `blocked_by` above 0 | IS1.1 | waits for another package | not shown, counted as blocked |
| `se:design` | worker | design input in work | Being worked on |
| `se:wait-input` | worker | design input waits for the person | Waiting for you |
| `se:input-blessed` | cockpit | input blessed, build not started | Buffer |
| `se:build` | worker | build in work | Being worked on |
| `se:wait-output` | worker | output waits for the person | Waiting for you |
| `se:sent-back` | cockpit | sent back, rework not started | Buffer |
| `se:accepted` | cockpit | output accepted, merge by SE | not shown (done) |
| closed issue | SE (WQ2.3) | merged | not shown (done) |

`blocked_by` is `issue_dependencies_summary.blocked_by` in the list, so the cockpit needs no link read (SP4 finding
3). An open issue with two state labels shows under "Problems" in the bottom line, with its number.

**The answer comment.** The cockpit writes exactly one comment per answer. Its first line is a machine line in an
HTML comment, so GitHub does not show it:

```
<!-- se:answer {"v":1,"tab":"input","act":"bless-with-changes","body_sha256":"<64 hex>"} -->
**Blessed with changes** (design input)

<the person's text>
```

- `tab`: `input` or `output`.
- `act`: `bless`, `bless-with-changes` or `send-back`. For the output tab, the page says "Accept", the protocol
  still says `bless`, as F56 does.
- The text is required for `bless-with-changes` and `send-back`, and absent for `bless`.
- Then the labels: remove the wait label, add `se:input-blessed`, `se:accepted` or `se:sent-back`.

**What the readers must do.** The worker reads the newest `se:answer` comment. It counts only one written by a user
login (not a bot) with no app mark (D14). It
checks `body_sha256` against the body it wrote. A mismatch means the person saw another version: the worker puts the
item back to the wait label and says so. Agents never write an `se:answer` comment (finding for IS1.2).

## Tests

All but T12 run in Chromium headless, with the page opened from `file://` and every request routed. A request to
any host other than the fake fails the test.

| # | Test | Shows |
|---|---|---|
| T1 | The page opens from disk with only the fake reachable; it loads no other resource; the file is one file under 100 KB. | No install, no other host |
| T2 | First use with empty storage shows the token help with every step; the menu opens it again; "Forget token" empties `se-cockpit.token`. | Token help walks a first use |
| T3 | A fake with one issue per state row puts each in the right queue, with the right counts; closed, accepted and blocked issues are not shown; the bottom line counts them; each queue collapses. | Three queues |
| T4 | A waiting item shows exactly its "For the person" section (input or output section by its label), the issue link and three buttons; an item without the section offers only Send back. | Summary |
| T5 | Bless writes one comment with the machine line and the right `body_sha256`, then removes the wait label and adds the new one. Bless with changes and Send back refuse an empty text. | A bless writes a label and a comment |
| T6 | The fake changes the body after the page shows it; Bless writes nothing and the new version shows. | Write once on a stale read |
| T7 | Twenty polls with nothing changed: every request carries `If-None-Match`, the fake answers 304, and the fake's rate count does not move. The fake answers `Cache-Control: max-age=60`, and it still sees every poll. | Unchanged poll costs no rate |
| T8 | A label change in the fake shows in the page within one poll; a close removes the item. | Live |
| T9 | A body with `<script>`, an `onerror` attribute and a `javascript:` link shows none of them and runs nothing. | Sanitizer |
| T10 | A 401 opens the help with "token refused"; a 403 with `Retry-After` stops polling for that time and says so; a bot token cannot write. | Errors and the reserved act |
| T11 | `#api=https://example.com` is refused, and the token goes to no host but the API base. | Token stays home |
| T13 | Proof: answered items in the fake. An answer by the person without an app mark counts, and so does a colleague's. An answer with the person's login and an app mark, a bot's answer, an older proven answer under a newer unproven one, and no answer: each shows under "Problems" as "answer not proven". | Proof of a person |
| T14 | After a bless, the fake returns the stored comment with an app mark; the page reports "answer not proven" for that item and does not show it as done. | Own write checked |
| T15 | A colleague's token answers an item; the comment carries the colleague's login, and the page shows it as their answer. | Any account |
| T12 | Read probe, not in the normal suite: the page, from `file://`, reads `mb-89/SE` twice with the head probe; the second read is a 304 and `X-RateLimit-Used` does not move. No write. | Real GitHub, read only |

## Findings for later packages

1. **Two buffers.** The person's "Buffer" is the agents' ready work. DEC-U27 counts the items that wait for the
   person, which is the cockpit's "Waiting for you". WQ3.2 must count `se:wait-input` and `se:wait-output`. The
   words in DEC-U27 and F57.c should follow the person's meaning (open point for WQ3.2).
2. **State in labels, not the assignee.** IF6.b says the assignee shows whose turn it is. All agents act through one
   GitHub login, so the assignee cannot tell a worker from the person. The protocol uses state labels; the assignee
   stays a hint. IS1.1 and WQ2.1 take this protocol.
3. **The reserved act is only as strong as the login.** If agents write with the person's own GitHub login, an
   agent could write an `se:answer`. IS1.2 must refuse it; a separate bot login for agents would close it.
4. **Shared file origin.** In Chromium, pages opened from disk share one storage. A page served from GitHub Pages
   would get its own origin. PG work can offer that later.
5. **Body above the limit.** If a body lacks its summary because it was cut at 65,536 characters (DEC-U43 size
   rule), the cockpit shows "No summary". The split happens in the cut, not here.

## Red

The tests ran first against a page with only a title. Each failed because the element it checks does not exist.
The failure line was the same for all 13:

- T1 to T9, T13, T14: `page.waitForSelector: Timeout 5000ms exceeded.` (no `body[data-ready]`, no `#help`).
- T10, T11: `page.waitForSelector: Timeout 30000ms exceeded.` (no `#help`, no `#banner`).

T12 is the read probe against GitHub; it has no red run.

## Output

**Bottom line:** built and green. The cockpit is `tools/cockpit/cockpit.html`, one file of about 41 KB. The 13
tests against the fake pass (three runs in a row before the changes from the person, then again after them). The read probe against `mb-89/SE` held in part; see T12.

### For the person

1. **What you accept:** the file `tools/cockpit/cockpit.html`. Open it from disk; the help shows on first use.
2. **It does what you blessed:** three queues with counts, the summary, the link and three buttons per waiting item,
   one comment and one label change per answer, polling every 5 seconds at no rate when nothing changed.
3. **Proof of a person, as you asked:** an answer counts only when a person's login wrote it without an app. An
   agent's answer shows under "Problems" as "answer not proven", and the item does not count as answered.
4. **Any repository, any person:** the repository is a setting (first use suggests `mb-89/SE`). A colleague with
   their own token works the same queue; their answers show as theirs.
5. **Not yet proven on GitHub:** a real write, and a real poll from the browser with a token. The tests used a
   fake. Your first use is the device check.
6. **One change from the design:** the first read also reads closed packages, for the done count. This costs one
   rate point per 100 packages, once per page start.

### What was built

| File | What |
|---|---|
| `tools/cockpit/cockpit.html` | The page: plain JavaScript, inline CSS, light and dark. No resource from outside. |
| `tools/cockpit/test/fake-github.cjs` | The fake GitHub API: ETags (weak on 200, strong on 304), the rate count, CORS, `Cache-Control: max-age=60`, GitHub's heading wrapper in `body_html`, the app mark on comments. |
| `tools/cockpit/test/run.cjs` | T1 to T11, T13 to T15. |
| `tools/cockpit/test/probe.cjs` | T12, read only: it aborts every request but GET and the preflight. |
| `tools/cockpit/README.md` | How to use and test it. |

Test run: `node tools/cockpit/test/run.cjs` gives `all passed` (14 tests). Go: no Go code changed; `go test ./...`
in `se/` passes.

### T12, the read probe

- **In the browser, from `file://`, with the default API:** the page called `api.github.com` with an
  `Authorization` header. The CORS preflight passed, and the page read GitHub's answer and its headers. The session's
  proxy does not add credentials to Chromium. GitHub therefore saw an unauthenticated call from a shared address, and
  answered with its rate limit. The page paused and said why, as T10 tests against the fake. A browser run with a
  real token needs the person's device. The permission check refused the session's own token in the browser.
- **From the shell, with `Origin: null`:** the head probe on `mb-89/SE` gave 200 with an ETag. Three repeats with
  `If-None-Match` gave 304, and `X-RateLimit-Used` stayed at 1. The 304 carries `Access-Control-Allow-Origin: *`
  and exposes `ETag` and the rate headers, so a browser can read it.
- **Not checked from the shell:** the preflight itself. The session's proxy answers `OPTIONS` with 405. The
  browser run above shows that the real preflight passes.

### Differences from the design input

1. **Done count (D4).** The first read uses `state=all`, not `state=open`, so that merged packages are counted.
   It costs one point per 100 packages, once per start.
2. **Refused API address (D11).** The page then sends nothing at all. It does not fall back to `api.github.com`,
   because the token would then go to real GitHub from a test link. T11 checks it.
3. **Own write not proven (D14, T14).** The item stays under "Waiting for you" and also shows under "Problems". The
   labels do not move.
4. **Summary (D6).** Besides the heading form, the page takes a paragraph that starts with "For the person:" and
   the list after it.
5. **A bot's token (D12).** The page refuses to write with it. The page's check only guards the page; the real
   proof is the readers' check of each answer (WQ5).

### Findings for later packages

1. **WQ5.2, WQ5.3 and IS1.2:** port the page's `judge()` rule to Go: newest `se:answer` comment, a user login (not a bot),
   `performed_via_github_app` null, tab and act fit the state label, `body_sha256` fits the body.
2. **IS1 and WQ2 (change at bless):** SE's own local writes go through an app or a bot account, never with a
   person's plain token. Else the proof cannot tell SE from the person.
3. **IS1.1:** create the `se:` labels with colours and descriptions. A label that the cockpit adds is created by
   GitHub with a default colour.
4. **Rate on a shared address:** without a token, GitHub limits by address. The page handles it with a pause; the
   help says a token is needed.
5. **Device check:** the person's first use is the real browser test with a token: the queues fill, a poll gives
   304, and one bless on a test issue writes one comment and one label change.
