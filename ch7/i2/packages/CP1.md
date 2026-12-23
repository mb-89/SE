---
id: CP1
title: Cockpit as one HTML file on GitHub
group: CP1
serves: [DEC-U43, DEC-U27, IF6.b]
in: [SP4, SP5]
where: [tools/cockpit/]
estimate_min: 90
---
# CP1 Cockpit as one HTML file on GitHub

Outcome: the person opens the cockpit and sees within about one second whether it is connected. Then the person
sees the queues fill one item at a time (CP1.2).

## For the person

You bless these points. Everything after this list is technical and mine to decide.

1. **What you get:** one file, `tools/cockpit/cockpit.html`. Open it from disk with a double click. It needs no
   install and talks only to GitHub. It keeps an answer that you give without a connection, and sends it later.
2. **What you see:** three collapsible queues with counts: "Waiting for you", "Being worked on" and "Buffer" (work
   agents can do without you). Done work and blocked work are not shown; a line at the bottom counts them.
3. **How you answer:** a waiting item opens with its "For the person" summary and a link to the full issue. It has
   three buttons: Bless (or Accept), Bless with changes, Send back. The last two need typed text.
4. **Your answer is written once:** a comment with your text and a fingerprint of what you read, then a label. If the
   issue changed after you opened it, the page refuses the answer and shows the new version.
5. **Token:** a fine-grained GitHub token for this repository only (issues read and write). The page keeps it in
   the browser's local storage. The built-in help says how to make it, and how to remove it. Risk: other HTML files
   opened from disk in the same browser can read it.
6. **Live:** the page asks GitHub every 5 seconds whether anything changed. An unchanged answer costs no rate.

## Changes at bless

The person blessed this design input with two changes. They replace D12 and add D14 and D15. A first version of
the proof rule was relaxed by the person during the build; the rule below is the final one.

1. **Any account and any repository** (D15). The cockpit is a standalone tool and is not bound to `mb-89/SE`. The
   repository is a setting in the page, kept with the token in the browser. The first use suggests this SE
   repository. A colleague with the file and their own token for the same repository works the same queue, and
   their answers count as theirs. Any project can use it if its agents write their issues in the protocol; the
   protocol is the only contract. The file holds no data.
2. **Who answered is information, not a gate** (D14). The person is responsible for all that their agents do, and
   several tokens are fine. An answer from any login with write access counts, through an app or not. The page
   shows who wrote each answer and the app it came through, if any. There is no bot-account fallback.

What this adds to the build: tests T13, T14 and T15. An answered item shows its author, for example "by
pat-person via claude". Sometimes an item's state says answered, but its newest answer is missing, unreadable or does
not fit the state. Such an item shows under "Problems" as "no valid answer". The setting "Person's login" is gone.

## Bottom line

The cockpit is a hand-written HTML file with plain JavaScript and no build step. It reads the work packages from
the issues of one repository and sorts them into three queues by their `se:` state label. It writes the person's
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
| D6 | The summary is the section under the heading "For the person" in the body. For a design input it is the first one. For an output it is the one inside "Output". Without it, the item shows "No summary" and only Send back is offered. | The brief already demands this section in every package file, and IS1.2 copies the file into the body. A missing summary is a broken package, not a reason to bless blind. | A summary in a separate comment: two places to keep in step. The first N lines of the body: front matter and headings come first. |
| D7 | Each answer carries `body_sha256`, the SHA-256 of the raw issue body the person read (WebCrypto). | WQ5.3 binds a bless to its content. An agent can check that the person blessed what it wrote. | The issue's `updated_at`: it also changes for a label or a comment. |
| D8 | Write once, in SP4's order: read the issue again with `If-None-Match`. On 304, post the answer comment, then change the labels. On 200, refuse and show the new version. | GitHub has no `If-Match` on issues (SP4). This keeps the open window to one round trip. | Writing blind: an answer to text the person never saw. |
| D9 | The comment is the record; the label is the index. If the label change fails after the comment, the page retries it on the next poll. | One comment is the person's answer with its text; labels are only for filtering and can be fixed from the comment. | Label first: a label without its text loses the person's words. |
| D10 | Token in `localStorage` under `se-cockpit.token`. "Forget token" deletes it. The help says how to revoke it on GitHub. | The person asked for local storage. A repository-only token with issues access limits the harm. | Session storage only: the person types the token after every browser restart. A token in the file: the file goes into Git. |
| D11 | The API base can change only to `http://127.0.0.1` or `http://localhost` (for the fake), through `#api=` in the page address. | The tests need a fake GitHub. Any other host could steal the token through a crafted link. | A free setting for the API base. |
| D12 | The page acts as the token's GitHub user (`GET /user`, shown in the menu). Any token with write access may answer (change at bless). | The person is responsible for their agents; a colleague's answer counts as theirs. | A fixed "person's login" setting, or a refusal of bots and apps: the person does not want the gate. |
| D14 | The answer behind the state (change at bless). For each item in `se:input-blessed`, `se:sent-back` or `se:accepted`, the page reads the comments with `If-None-Match`. The newest `se:answer` comment must exist and fit the state; the page shows its login and its `performed_via_github_app`, if any. Else the item shows under "Problems". | A label alone says nothing about who answered; the person wants to see it. The comment read happens only when the item changed, and a 304 is free. | Trusting the label alone. Refusing answers by app mark or login: the person does not want it. |
| D15 | Any account and repository (change at bless). The repository (`owner/name`) is a setting kept in local storage; the help suggests `mb-89/SE` on first use. | The protocol is the only contract; any project whose agents follow it can use the page. | A repository built into the file. |
| D13 | Tests run in Node with the pre-installed Playwright and Chromium, against a fake GitHub API in the same Node process. One read probe runs against `mb-89/SE`, read only, outside the normal suite. | Same pattern as SP5's `run.cjs`. Playwright for Go is not installed. No write reaches a real repository (DEC-U40). | `chromedp` in a Go test: a new module dependency for one tool page. |

## Issue protocol

IS1.1 writes it, WQ2 and the dispatcher (WQ3) read and set it, and se-flow sets the states for the worker. The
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
| `se:design` | se-flow | design input in work | Being worked on |
| `se:wait-input` | se-flow | design input waits for the person | Waiting for you |
| `se:input-blessed` | cockpit | input blessed, build not started | Buffer |
| `se:build` | se-flow | build in work | Being worked on |
| `se:wait-output` | se-flow | output waits for the person | Waiting for you |
| `se:sent-back` | cockpit | sent back, rework not started | Buffer |
| `se:accepted` | cockpit | output accepted, merge by SE | not shown (done) |
| closed issue | se-flow (WQ2.3) | merged | not shown (done) |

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

**What the readers must do.** The worker reads the newest `se:answer` comment, from any login (D14). It checks `body_sha256` against the body it wrote. A mismatch means the person saw another version: the worker puts the
item back to the wait label and says so. Agents never write an `se:answer` comment (finding for IS1.2).

## Tests

All but T12 run in Chromium headless, with the page opened from `file://` and every request routed. A request to
any host other than the fake fails the test.

| # | Test | Shows |
|---|---|---|
| T1 | The page opens from disk with only the fake reachable; it loads no other resource; the file is one file under 100 KB. | No install, no other host |
| T2 | First use with empty storage shows the token help with every step; the menu opens it again; "Forget token" empties `se-cockpit.token`. | Token help walks a first use |
| T3 | A fake with one issue per state row puts each in the right queue, with the right counts. Closed, accepted and blocked issues are not shown; the bottom line counts them. Each queue collapses. | Three queues |
| T4 | A waiting item shows exactly its "For the person" section (input or output section by its label), the issue link and three buttons. An item without the section offers only Send back. | Summary |
| T5 | Bless writes one comment with the machine line and the right `body_sha256`, then removes the wait label and adds the new one. Bless with changes and Send back refuse an empty text. | A bless writes a label and a comment |
| T6 | The fake changes the body after the page shows it; Bless writes nothing and the new version shows. | Write once on a stale read |
| T7 | Twenty polls with nothing changed: every request carries `If-None-Match`, the fake answers 304, and the fake's rate count does not move. The fake answers `Cache-Control: max-age=60`, and it still sees every poll. | Unchanged poll costs no rate |
| T8 | A label change in the fake shows in the page within one poll; a close removes the item. | Live |
| T9 | A body with `<script>`, an `onerror` attribute and a `javascript:` link shows none of them and runs nothing. | Sanitizer |
| T10 | A 401 opens the help with "token refused"; a 403 with `Retry-After` stops polling for that time and says so; | Errors |
| T11 | `#api=https://example.com` is refused, and the token goes to no host but the API base. | Token stays home |
| T13 | Answered items in the fake: answers by the person, by the person through an app, and by a bot all count. Each shows its author and app. An answer that does not fit the state, and a missing answer, show under "Problems" as "no valid answer". | Who answered |
| T14 | A bot's token blesses an item, and GitHub marks the comment with an app; the item moves on and shows "by agent[bot] via claude". | Any token answers |
| T15 | A colleague's token answers an item; the comment carries the colleague's login, and the page shows it as their answer. | Any account |
| T12 | Read probe, not in the normal suite: the page, from `file://`, reads `mb-89/SE` twice with the head probe. The second read is a 304 and `X-RateLimit-Used` does not move. No write. | Real GitHub, read only |

## Findings for later packages

1. **Two buffers.** The person's "Buffer" is the agents' ready work. DEC-U27 counts the items that wait for the
   person, which is the cockpit's "Waiting for you". WQ3.2 must count `se:wait-input` and `se:wait-output`. The
   words in DEC-U27 and F57.c should follow the person's meaning (open point for WQ3.2).
2. **State in labels, not the assignee.** IF6.b asks for a label. All agents act through one
   GitHub login, so the assignee cannot tell a worker from the person. The protocol uses state labels; the assignee
   stays a hint. IS1.1 and WQ2.1 take this protocol.
3. **Who answered.** Agents write as the person's login through the Claude app (SP4). The person accepts this
   (change at bless 2): the cockpit only shows the author and the app.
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

T13 and T14 were rewritten, and T15 added, after the changes at bless. They were written before their code but not run red.

## Design output

**Bottom line:** built and green. The cockpit is `tools/cockpit/cockpit.html`, one file of about 103 KB. The 35
tests against the fake pass, three runs in a row after the last change from the person. The read probe against `mb-89/SE` held in part; see T12.

### For the person

1. **What you accept:** the file `tools/cockpit/cockpit.html`. Open it from disk; the help shows on first use.
2. **It does what you blessed:** three queues with counts, and the summary, the link and three buttons per waiting
   item. One comment and one label change per answer. Polling (every 10 seconds since part 3) costs no rate when
   nothing changed.
3. **Who answered, as you asked:** every answer counts, from any login, through an app or not. Each answered item
   shows its author and app, for example "by pat-person via claude". An answered state without a fitting answer
   shows under "Problems".
4. **Any repository, any person:** the repository is a setting (first use suggests `mb-89/SE`). A colleague with
   their own token works the same queue; their answers show as theirs.
5. **Not yet proven on GitHub:** a real write, and a real poll from the browser with a token. The tests used a
   fake. Your first use is the device check.
6. **One change from the design:** the first read also reads closed packages, for the done count. This costs one
   rate point per 100 packages, once per page start.

### Send back 1: changes after the person's first use

The person used the page on their machine: it works. Inside the Claude app's file preview it showed "No
connection", because that preview blocks the network. The person sent the output back with five changes.

**For the person:**

1. **Plan tab:** a second tab shows every package of the iteration, open and done, in plan order (group, then
   package id). Each row has its id, a link with the title, and its state, for example "blocked (2 open)" or
   "done". Tick boxes filter by state. It uses the data the queues already read, so it costs no extra rate.
2. **Help in chapters:** five chapters you pick from: first use and the token, a normal browser, GitHub Pages, the
   queues and the buttons, and problems. The token chapter now says "All repositories" or selected ones, Issues
   "Read and write", and that "Issue fields" and "Issue types" are not needed.
3. **"No connection" says why:** the message gives the browser's reason and a button to the chapter "Open it in a
   normal browser".
4. **Phone:** the page reads on a phone 412 px wide (DEC-U45): no sideways scroll, no text under 14 px. A test
   checks the queues, an open item, the plan, the menu and each help chapter.
5. **Wrong repository:** when the repository has no SE packages, the page says "No SE packages in owner/name. Is
   this the right repository?" with a button to the settings. Your 0 items most likely came from the setting
   `mb-89/SE`; the queue is in `mb-89/se-sandbox`.

Not done: the page is not published anywhere. Plan order takes the package id from the title's first word (IS1.1
must write `<id> <title>`), else from `id:` in the body's front matter.

Tests: T16 (plan), T17 (help chapters), T18 (no connection), T19 (phone, Playwright Pixel 7) and T20 (wrong
repository) were written first. Red reasons, in order: the Plan tab did not exist (`page.click: Timeout`); no
chapters (`got "[]"`); the banner had no cause ("No connection to GitHub. The page tries again."); text under 14 px
(`SPAN.tag 12px`, `DIV.info 13px`); no empty-repository line (`page.textContent: Timeout`). Now all 19 tests pass,
three runs in a row.

### Send back 1, part 2: several repositories, clearer problems, a chapter for agents

The person added three requests to the same send back.

**For the person:**

1. **Several repositories:** the setting is a list, one `owner/name` per line. Each repository is read with its own
   ETag; the items join one set of queues, and each row names its repository. The Plan tab has one group per
   repository. One token covers all of them. Each repository shows its own newest iteration.
2. **A failed repository stops only itself:** "not found (404)" or "refused (403)" shows one line for that
   repository, with a link to help. The other repositories still work, and the line goes once the repository answers.
3. **Clearer problems:** the list now says, for example, "state se:sent-back has no answer comment", or "does not
   fit the newest answer comment". The help chapter "Problems" explains each one and what to do.
4. **Help chapter "For agents":** the full issue format. It gives labels, the blocked rule, the title, the body
   sections, who writes what and the answer comment. It gives how an agent reads the comment and moves on, and one
   example each for an input and an output. It is marked as for agents, and it names no organisation.
5. **Where agents find it:** at the top of the HTML file, in `<script type="text/llms.txt" id="for-agents">`,
   with a pointer comment above it. The help chapter shows the same text.

**The convention, and why.** No standard exists for agent-readable content inside one HTML page.

- [llms.txt](https://llmstxt.org/) is the common convention: a Markdown file at a site's root, with an H1, a quote
  summary and sections. It is a separate file, so it does not fit a single page opened from disk.
- [Vercel's proposal for inline LLM instructions in HTML](https://vercel.com/blog/a-proposal-for-inline-llm-instructions-in-html)
  puts the same Markdown inline, in `<script type="text/llms.txt">`. Browsers ignore that script type, so the
  person does not see it; an agent that reads the raw HTML does. No standards body has adopted it.

The page follows that proposal, with the llms.txt shape. It adds `id="for-agents"` and a comment at the top of the
file, so that a plain search finds it. The chapter says so.

**Tests.** T21 (several repositories, a 404 and a 403 repository) was written first and failed for its reason: the
fake knew only one repository (`Cannot read properties of undefined (reading 'add')`). T22 (the agent block) was
written after the block and passed at once. It has no red run. T2, T13, T17 and T19 changed with the requirements.
Now the stored setting is a list, the problem texts are new, and there are seven chapters. All 21 tests pass in six
runs in a row.

### Send back 1, part 3: poll every 10 seconds, spread over the repositories

**For the person:**

1. **10 seconds:** the default poll interval is now 10 s, not 5 s (D4). The setting still allows 2 s or more.
2. **Spread, not in a burst:** with several repositories, each one is asked every 10 s, and the asks are spread
   evenly over those 10 s. With four repositories, the page asks one of them every 2.5 s, in turn.
3. **Start:** the first read at page start still reads every repository at once, one time.

Test T23 was written first and failed for its reason (`assert default 10 s: got null`). It checks the 10 s default
and, with four repositories, the round-robin order and the even spread. All 22 tests pass, three runs in a row.

### Send back 1, part 4: the Help label, and answers that move at once

**For the person:**

1. **"Help":** the menu button reads just "Help", on every screen and before the first use. The token chapter
   still opens by itself on the first use.
2. **An answer moves the item at once:** after Bless, Accept or Send back, the item leaves "Waiting for you" at
   once. It shows in the queue of its new state. A bless or a send back goes to the Buffer; an accept is done and
   is no longer shown. The page does not wait for a poll; the next poll confirms the new state.
3. **A failed write puts it back:** if GitHub refuses the write, or the issue changed in the meantime, the item
   returns to "Waiting for you". It is open, with the reason and with your typed text kept.

Tests: T2 now checks the "Help" label; it was red first (`got "Help: set up the token"`). T24 was red first
(`timeout waiting for moved to the buffer at once`). It checks the move within one second with a slow GitHub and no
poll. It also checks the put-back with the error and the text after a failed write. All 23 tests pass, three runs in a row.

### Send back 1, part 5: the ticket itself, bottom line first

The person asked to see the ticket itself, written BLUF with progressive disclosure.

**For the person:**

1. **The ticket, not only the summary:** an open item shows the issue body, rendered by GitHub. Open: the title,
   "For the person" and "Bottom line". Every other section is folded and opens on a tap.
2. **Output first:** for an output, "Output" comes first, with its "For the person" open and its other parts
   folded. The whole design input is folded below it.
3. **Safe:** the only raw HTML kept from a body is `<details>` and `<summary>`. No script runs, and no image loads:
   an image shows as a link. Wide tables scroll inside their own box, so the page does not scroll sideways on a phone.
4. **For agents:** the chapter now states the rule: write the body BLUF, with progressive disclosure; plain
   level-2 headings are enough, because the cockpit folds them.

**A flaw found and fixed on the way:** the first build moved parsed body nodes into the page before cleaning
them. An image then loaded and its `onerror` ran. T9 caught it; the nodes now stay in the inert parsed document until
they are cleaned.

Tests: T25 (the ticket: what is open, what is folded, the output order, the image link, `<details>` kept) was red
first (`assert: For the person open`). T26 (the open ticket at 412 px, every fold open) passed at once before the
build, because there was nothing to fold yet. After the build it checks the folds and the table. T22 now checks the
format rule. All 25 tests pass, three runs in a row.

### Bug: an item stayed in the wrong state after an answer

The person saw an item with an agent's state in "Waiting for you". Only `se:wait-input` and `se:wait-output` belong
there.

**Cause found:** after an answer, the page shows the new state label locally until a poll confirms it (part 4). The
page ended that local state only when a poll saw exactly that label. When an agent moved the item on before the next
poll (from `se:input-blessed` to `se:build`), the local label stayed and mixed with the real one.

**Fix:**

1. Any fresh read of the issue after the write ends the local state; GitHub's labels rule from then on.
2. Each queue now keeps exactly its own rows, in order. Before, only surplus rows at the end were removed. A row of
   another state can no longer stay behind.
3. An issue with no state label for one poll, between an agent's two label calls, shows as ready (Buffer), never as
   waiting.

Test T27 was red first (`assert refresh: se:build: got "none", want "working"`). It replays the timeline: bless,
then the two-step label changes from `se:input-blessed` to `se:build` and on to `se:wait-output`. Each step is
checked after a poll and after a full refresh, including the moment with no state label. All 26 tests pass, three
runs in a row.

### Part 6: one Bless button, built results apart, the worker limit (DEC-U48)

**For the person:**

1. **One Bless button:** "Bless with changes" is gone. Bless (Accept for a built result) with text in the changes
   box is a bless with changes; with an empty box, a plain bless. The answer comment still says
   `bless-with-changes` or `bless`, so agents read it as before.
2. **Built results apart:** "Waiting for you" has two parts: "Design inputs: bless the plan" and "Built: accept the
   result". A built item's tag reads "built". Its panel says "Built: accept the result" and shows the result's own
   "For the person" first. The design input you blessed before is folded below it, as "Design input (blessed before)".
3. **Worker limit:** at most 4 packages in `se:build` at once (a setting, default 4). The Buffer lists the blessed
   items that wait for a free worker, in plan order. The first is marked "next", and the heading shows "building 3
   of 4". Sent-back work and ready packages follow in their own parts.
4. **Plan order everywhere:** every queue is in plan order: repository, then group and package id.
5. **Help and "For agents":** both describe the one button, the two parts and the worker limit.

Tests: T28 (one button), T29 (built results apart) and T30 (worker limit) were red first. Red lines: `got
"[\"Accept\",\"Accept with changes\",\"Send back\"]"`, `design inputs part: got "[]"`, `blessed in plan order: got
"[]"`. T3, T4, T5, T17, T21 and T27 changed with the new layout. T19 now also checks an open built item at 412 px.
All 29 tests pass, three runs in a row.

### Part 7: replies in the cockpit, estimates with a hidden calibration (DEC-U49, DEC-U50)

**For the person:**

1. **Replies come to the cockpit:** when an agent answers your send back or your note, its comments show at the top
   of the item. They show as "Reply to your note", newest first, rendered like the body. The queue marks the item "reply". Only
   comments written after your latest answer count.
2. **Estimates:** each item shows its calibrated time, for example "about 30 min". The page measures each finished
   build from the issue events (`se:build` added to `se:wait-output` added). It reads them once per item and keeps
   the result in this browser.
3. **Calibration:** the factor is the median of real time over estimate. Until 3 builds are finished, it is 1 and the
   page says "not calibrated yet (n of 3)". The factor stays in the page; nothing is written to GitHub.
4. **Totals:** "Being worked on" shows what the builds still need. The Buffer shows "Buffer: about 40 min with 4
   workers": the blessed work plus what the builds still need, divided by the workers. Against the target (a
   setting, default 90 min) it says "meets the target", or "below target: bless about 50 min more". Items without
   an estimate are counted apart ("1 without estimate").
5. **For agents:** how to reply (an ordinary comment, never an `se:answer` comment, no plain confirmations, state
   back to the wait label). The chapter also has the `estimate_min` rule (always your own guess; you
   never see the calibration).

Rate: comments are read with ETags for waiting items too, only when the issue changed. Events cost one read per
finished item, ever, and one read per running build per page start.

Tests: T31 (replies), T32 (estimates, totals, target, cache after reload, nothing written) and T33 (not calibrated
yet) were red first. Red lines: `assert: queue marks the reply`, and two `timeout waiting for factor`. T17 and T22
check the new help and agent text. All 32 tests pass, three runs in a row.

### Part 8: versions list, flow tags, a cache for reloads (DEC-U51)

**For the person:**

1. **Versions at the top:** an open item starts with its versions list, open and never folded, newest first. Each
   row gives version, date, event and one sentence. Your own answers from the answer comments are merged in as "Your
   action" rows ("Sent back", "Blessed", "Accepted"), with the first sentence of your note. There is no diff view.
   The search for "For the person" skips the list.
2. **BUF and DEP tags:** at the right end of every row, in the queues and in the Plan tab. "BUF +n": when this item
   is done, n packages become free (it is their only open blocker). "DEP n": n open packages depend on it, directly
   or through others. A zero is dimmed. Links across repositories count.
3. **Cache:** the page keeps its last state in IndexedDB. A reload shows it at once ("from cache, checking…"), then
   asks one head probe per repository. Unchanged, that is 2 requests and 0 rate for two repositories. Only changed
   issues are read again, with their comments and links.
4. **Settings** shows the requests of this page load and of all page loads. **Clear cache** deletes the cache and
   reads everything again. "Read everything again" in the menu skips the cache. "Forget token" also clears it.
5. **Help:** a chapter "The cache". "The queues" explains Versions, BUF and DEP. "For agents" describes the Versions
   section: first in the body, four columns, one sentence per row, and the three events.

**Deviation:** the file is now about 103 KB. The design input set 100 KB (T1); the features you added since need
more. T1 now allows 150 KB.

Rate: dependency links are read only for issues that have blockers, and again only when such an issue changed.

The tests are T34 (versions), T35 (BUF and DEP, cross-repository, reads only where needed, 412 px) and T36.
T36 covers reload from cache, two head probes, counter, Clear cache and help. All three were red first. Red lines: `assert: versions first: fold`,
`timeout waiting for tags of #1`, `timeout waiting for cache saved`. T14 now waits for the poll that confirms the
app. All 35 tests pass, four runs in a row.

### Part 9: no buffer target

The person removed the buffer target: the 90 minutes was only an example, and the person keeps the target in mind.

**For the person:**

1. The target is gone: no setting, no "below target" or "meets the target" text. There is also no
   "bless about N min more", and nothing about it in the help.
2. Kept: the two calibrated durations. The Buffer says how long it is ("Buffer: about 40 min with 4 workers"), and
   "Being worked on" says how long the builds still need.

Tests: T32 now checks that no target shows in the buffer line, in the settings or in the help. It was red first
(`assert: no target in the buffer line`). The page now clears its "ready" mark when it starts again; T27's refresh
step had read the queues before a new start was done. All 35 tests pass, four runs in a row.

### CP1.2: connection first, then the queues fill one item at a time

Outcome: the person opens the cockpit and sees within about one second whether it is connected. Then the person
sees the queues fill one item at a time. **Reached.**

**For the person:**

1. **Saved state first (the core):** the last read stays in local storage, next to the token. A start draws it at
   once. Then each repository is asked with its ETag; a 304 keeps the saved data and costs no rate. Only what
   changed is read again. Only the fields the page uses are kept; rendered bodies are read when you open a row.
2. **Connection marks:** the round mark goes green when GitHub accepts the token. Each repository has its own mark
   next to its name: grey while asked, green when it answered, red on an error. Grey is the only sign of an old
   state; there is no banner and no text.
3. **The queues fill:** without a saved state, the page draws after each page of issues and after each item's
   details. Order: the waiting labels first, then all open packages, then details for "Waiting for you", "Being
   worked on" and the Buffer. Done work and the calibration come last. At most 5 detail requests run at once.
4. **One schedule for both times:** each package takes its estimate (calibrated silently). Builds go on first.
   Then blessed packages start in plan order when one of the workers is free, never before their dependencies.
   "Being worked on" shows when the last build ends, "Buffer" when the last blessed package ends. An empty set
   shows no time.
5. **Chips:** `BUF03 DEP31`: monospaced, label and two digits, 99 means 99 or more, on every row, also at 0.
6. **Help:** a close X stays at the top right while the help scrolls. Escape closes it too. The bottom Close button
   is gone.
7. **An error part-way:** what has loaded stays, the error shows at the top, and the bottom line says "Not read
   yet: n". The next poll reads the rest.

**Removed (DEC-U62), one line each:**

- "Nothing here." under an empty queue.
- "In plan order. Design inputs and built results are apart." under "Waiting for you".
- "Packages an agent holds now." and "Building: … left · n without estimate" under "Being worked on".
- "The agents have no work …", "n packages the agents can do without you", "Buffer: about … with n workers" and
  "n without estimate" under the Buffer.
- The calibration line ("Calibration: …", "not calibrated yet (n of 3)").
- The state word on rows under a part heading that already says it ("design input", "built", "input blessed",
  "sent back", "ready"). Rows under "Being worked on" keep "designing" or "building".
- "reading… n to check" and "from cache, checking…" next to the title.
- The menu's info line: token user, poll count, rate used.
- The request counter in Settings ("This page load: n requests …").
- "n of m packages shown." in the Plan tab.
- The help's Close button at the bottom (the X replaces it).
- The probe's timing mode (nobody reads the numbers).

**How it differs from part 9:** the IndexedDB cache is gone; the page deletes it once. The cache version is
`cp1-10`, so the first load after the update reads everything once. Open issues come in pages of 25, closed ones in
pages of 100. A blocker outside the schedule (not built, not blessed) does not hold an item back in the schedule.

The new tests are T39 (order), T40 (connection first, fill by page and by item) and T41 (error part-way). Also new
are T42 (help X) and T43 (the schedule with a small dependency tree, 4 and 2 workers). T36 now tests the saved state in local
storage. Each was red first against the page before it. Red lines: `assert: connection before the lists`,
`page.waitForSelector: Timeout 600ms exceeded.`, `assert what loaded stays: got "[]", want "[4,7]"`, `assert no close
button at the bottom: got 1, want 0`, a timeout on the queue time, `assert: no rendered bodies, no full bodies`. T19,
T26, T27, T29, T32, T33, T35 and T37 changed with the pruned texts and chips. The fake GitHub API takes a delay and a
failure per request.

### What was built

| File | What |
|---|---|
| `tools/cockpit/cockpit.html` | The page: plain JavaScript, inline CSS, light and dark. No resource from outside. |
| `tools/cockpit/test/fake-github.cjs` | The fake GitHub API: ETags (weak on 200, strong on 304), the rate count, CORS, `Cache-Control: max-age=60`, GitHub's heading wrapper in `body_html`, the app mark on comments. |
| `tools/cockpit/test/run.cjs` | T1 to T11, T13 to T43. |
| `tools/cockpit/test/probe.cjs` | T12, read only: it aborts every request but GET and the preflight. |
| `tools/cockpit/README.md` | How to use and test it. |

Test run: `node tools/cockpit/test/run.cjs` gives `all passed` (35 tests). Go: no Go code changed; `go test ./...`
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
3. **Summary (D6).** Besides the heading form, the page takes a paragraph that starts with "For the person:" and
   the list after it.

### Findings for later packages

1. **WQ5.2, WQ5.3 and IS1.2:** port the page's `judge()` rule to Go: the newest `se:answer` comment, its tab and act
   fit the state label, and `body_sha256` fits the body. Who wrote it is shown, not judged.
2. **IS1.1:** create the `se:` labels with colours and descriptions. A label that the cockpit adds is created by
   GitHub with a default colour.
3. **Rate on a shared address:** without a token, GitHub limits by address. The page handles it with a pause; the
   help says a token is needed.
4. **Device check:** the person's first use is the real browser test with a token. The queues fill, a poll gives
   304, and one bless on a test issue writes one comment and one label change.
