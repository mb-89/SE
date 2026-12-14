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
3. Open an item under "Waiting for you", read its summary, and click Bless (or Accept), Bless with changes, or
   Send back.

The menu at the top right holds the help, the settings, "Read everything again" and "Forget token".

## Tests

- `node tools/cockpit/test/run.cjs`: T1 to T11 and T13 to T41. Chromium headless (the pre-installed Playwright),
  the page from `file://`, against the fake GitHub API in `test/fake-github.cjs`. No network.
- `node tools/cockpit/test/probe.cjs [owner/name] [token]`: T12, the read probe against real GitHub. Every request but
  GET and the CORS preflight is aborted, so nothing is written. Not part of the normal suite.
- `node tools/cockpit/test/probe.cjs --time [owner/name ...]`: the start times against real GitHub, read only: the
  green mark, the first item drawn and the full read, from a fresh browser. In a cloud session, curl answers the
  page's GET requests, because only the shell gets credentials from the session's proxy.

Only for tests: `#api=http://127.0.0.1:<port>&poll=<ms>` in the page address points the page at a local fake.
The page refuses any other API address.
