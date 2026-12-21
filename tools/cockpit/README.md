---
title: SE cockpit
---
# SE cockpit

One HTML file, `cockpit.html`. Open it from disk. It shows the person's three queues from the GitHub issues of one or more
repositories and writes the person's answers back. It needs no install and keeps no data of its own.
It works for any repository whose agents write their issues in the protocol; the repositories are a setting. Agents: the issue format is inside `cockpit.html`, in `<script type="text/llms.txt" id="for-agents">`.
Design input and output: [`ch7/i2/packages/CP1.md`](../../ch7/i2/packages/CP1.md). The issue protocol is there.

## Use

1. Open `cockpit.html` in a browser.
2. On first use, the help shows. Make a fine-grained token as it says, paste it with the repository, and save.
3. Open an item under "Waiting for you", read its summary, and click Bless, Bless with changes, or
   Send back.

The menu at the top right holds the help, the settings, "Read everything again" and "Forget token".

## Worker limit

The worker limit is the repository variable `SE_MAX_WORKERS`, one per repository; not set means 4, and so does a value that is not a whole number of at least 1 (the page then names the value; a save replaces it). The person sets
it in the cockpit's settings. The token needs the repository permission "Variables: read and write" for that.
Agents read it with `gh api repos/{owner}/{repo}/actions/variables/SE_MAX_WORKERS --jq .value` and start a build
only while fewer items than that are in `se:build`.

## Work items

A body with `template: work-item` in its front matter is a work item (PS2.10): four chapters of question rows,
and a Bottom line chapter the page generates. The template is `se/process/templates/work-item/work-item.cue`; the
page carries its export in the line `const TEMPLATE = ...` of `<script id="item-checks">`, and a Go test in
`se/internal/templates` keeps the two equal. Change the CUE file, then copy the JSON the failing test prints.
The work agent for such an item is `se/process/templates/work-item/work-agent.md`.

## Writer check

`node tools/cockpit/check.cjs <issue.json> [<comments.json>]` runs the cockpit's own item checks on one issue, as it
will be after a write. Every writer of issues runs it before it writes; on exit 1 it does not write. The checks are
the code in `<script id="item-checks">` of `cockpit.html`, so the page and the writers never differ. The agent block
in the page says how to call it.

## Tests

- `node tools/cockpit/test/run.cjs`: T1 to T11 and T13 to T79. Chromium headless (the pre-installed Playwright),
  the page from `file://`, against the fake GitHub API in `test/fake-github.cjs`. No network.
- `node tools/cockpit/test/workitem.cjs`: the work item template's checks, its Bottom line and its line answers
  (PS2.10), on the item checks alone, with no browser.
- `node tools/cockpit/test/probe.cjs [owner/name] [token]`: T12, the read probe against real GitHub. Every request but
  GET and the CORS preflight is aborted, so nothing is written. Not part of the normal suite.

Only for tests: `#api=http://127.0.0.1:<port>&poll=<ms>` in the page address points the page at a local fake.
The page refuses any other API address.
