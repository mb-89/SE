---
id: PG1.2
title: Server first, own data second
group: PG1
serves: [DEC-2a]
in: [PG1.1, MSG1.2]
where: [se/internal/pages/data/]
---
# PG1.2 Server first, own data second

For the person:

- `se cockpit` (or `/se:cockpit`, or any page by name) opens the page in your browser at once; it does not hand
  you a link. While SE runs on that machine, the page is live: a change in the project shows on the open page within
  seconds, and your tab, scroll, filter and unsaved input stay.
- The same page as a file (sent by mail, opened later, opened with SE stopped) shows the data it was built with and
  says "standalone". Nothing else changes.
- The server listens only on your own machine and only answers a link that carries its secret token, so no other
  page or person can read it.
- In a cloud session SE cannot open a browser on your machine; it says so in one line. The person's cockpit
  itself is the GitHub page of DEC-U43, not this one. SP9 is dropped.
- Rejected: an SE web server of its own (obs-html already serves live pages); a page inside the harness.

## What the package does

It answers `pages/open` and opens the page in the person's browser: it keeps the page's vault in SE's state folder, starts `obs-html serve --live` on it when no
server runs for that page, and answers the page's link with its token. The page itself (obs-html) connects to the
server and falls back to its own data when none answers (obs-html O2).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `data.Open(ask)` in `se/internal/pages/data/`, answering `pages/open` as the instance `pages`. Args: `page` (default `cockpit`, the contract's default). | The card's names; the contract. | |
| D2 | The server is obs-html's `serve --live MANIFEST` (O2): it builds, watches the vault, and sends server-sent events (`rows`, `rebuilt`) behind the `obs-live` token. SE writes no server. | PG1.1 F1: obs and obs-html make every page; O2 is built and tested there. | A Go server in SE: the Go port's later work. |
| D3 | The vault of a live page stays in the state folder, `<state>/pages/<page>/`, written by PG1.1's `Vault` and refreshed when the page's data changes. The frame's temporary vault stays for file builds. | PG1.1's finding: `serve --live` needs a vault on disk while it runs. The state folder is outside the repository (F44.c). | Serve from the repository: derived files there. |
| D4 | One server per page per workspace, started through the programs module's detached start, with its URL (stdout of `serve --live`) kept in the state folder. A second `pages/open` gives the same link while the server answers; a dead server is started again. | Fast repeat opens; no duplicate servers. | A new server per open. |
| D5 | The link is the served URL, `http://127.0.0.1:<port>/<page>.html?obs-live=<token>&obs-answers=<token>` (same origin, so no cross-origin headers are needed). A page opened as a file has no token and stays standalone. | SP5: a file page needs CORS and a token to go live; serving the page avoids both. | Make file pages live: an open origin lets any page read the data (SP5 RAID). |
| D6 | `pages/open` opens the page in the person's default browser on the machine where SE runs (the browser door: `xdg-open`, `open`, `start`) and answers with a short text, "opened the cockpit"; the `link` field of the answer still carries the URL for the contract and the page test kit. Where no browser can be opened (a cloud session, no display), the answer is one line: "SE runs in a cloud session and cannot open a browser on your machine; open SE on your machine for its pages". | The person's change: open directly, do not hand out a link. DEC-U43: pages reach the person through their own machine. | Hand out a link: the person's change rejects it. Refuse in a cloud session: the agent must say why. |
| D7 | The data of the page come from the values the Pages element reads (its in-ports); which views a page shows is each page package's. PG1.2 serves whatever vault the page package builds. | The cards split them. | |

## Ports and message types

- Answers `pages/open` (`request` → `answer`, `link`) as the instance `pages`.
- Uses the browser door (open a URL), the programs module (detached start of `obs-html serve`), the state folder, and PG1.1's frame.
- Types: `msg.Request`, `msg.Answer`, `msg.Refusal`.

## Tests

Contract (`se/internal/pages/data/contract_test.go`): answers "se cockpit" and "/se:cockpit" with a link; refuses a
newer major version.

Element (`se/internal/pages/data/open_test.go`, programs fake):

- O-1 `TestStartsServerOnceAndReusesIt`.
- O-2 `TestDeadServerStartedAgain`.
- O-3 `TestLinkCarriesTokens`.
- O-4 `TestVaultKeptInStateFolder`.
- O-5 `TestOpensBrowserOnce` (browser door fake) and `TestCloudSessionSaysItCannotOpen`.

Real suite (`SE_REAL=1`, page test kit of PG1.5):

- O-6 `TestLiveWithSERunning` (the card): a page opened through the link shows a new value after a change in the
  vault, with no reload by the test.
- O-7 `TestOwnDataWithout` (the card): with the server stopped, the page shows its built data and "standalone".
