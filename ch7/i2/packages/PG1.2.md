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

- `se cockpit` (or `/se:cockpit`) opens your cockpit: the GitHub page of DEC-U43. It is one HTML file that reads
  GitHub itself. SE starts no server for it and gives it no data.
- Any other page by name opens in your browser at once; SE does not hand you a link. While SE runs on that machine,
  the page is live: a change in the project shows on the open page within seconds, and your tab, scroll, filter and
  unsaved input stay.
- The same page as a file (sent by mail, opened later, opened with SE stopped) shows the data it was built with and
  says "standalone". Nothing else changes.
- The server listens only on your own machine and only answers a link that carries its secret token, so no other
  page or person can read it.
- A page server runs while a project of yours has the page open. When the last one goes, SE stops the server.
- Every page reads on a phone about 412 px wide (DEC-U45): no sideways scroll, text at least 14 px, wide tables
  scroll inside their own box. This holds live and standalone.
- In a cloud session SE cannot open a browser on your machine; it says so in one line. SP9 is dropped.
- Rejected: an SE web server of its own (obs-html already serves live pages); a page inside the harness.

## Hub decision

Changed by DEC-U46, DEC-U43 and DEC-U45. Pages is a module process shared by the workspaces, with no state. The
server's link and token live in the sidecar of the workspace and Pages, not in the state folder (D4). The workspace
claims its page server; the server stops at zero claims, not when Pages stops (D4). The vault is a declared output
that the hub writes (D3). `cockpit` opens the GitHub page of DEC-U43, with no server (D8). Every page passes the
phone width (D9). Tests O-8 to O-11 are new.

## What the package does

It answers `pages/open` and opens the page in the person's browser. For the cockpit it opens the GitHub page of
DEC-U43. For any other page, the page's vault is kept in SE's state folder, `obs-html serve --live` runs on it when
no server runs for that page, and the answer carries the page's link with its token. The page itself (obs-html) connects to the
server and falls back to its own data when none answers (obs-html O2).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `data.Open(ask)` in `se/internal/pages/data/`, answering `pages/open` as the instance `pages`. Args: `page` (default `cockpit`, the contract's default; see D8). | The card's names; the contract. | |
| D2 | The server is obs-html's `serve --live MANIFEST` (O2): it builds, watches the vault, and sends server-sent events (`rows`, `rebuilt`) behind the `obs-live` token. SE writes no server. | PG1.1 F1: obs and obs-html make every page; O2 is built and tested there. | A Go server in SE: the Go port's later work. |
| D3 | The vault of a live page stays in the state folder, `<state>/pages/<workspace>/<page>/`. PG1.1's `Vault` builds it as the declared output of the ask, and the hub writes it (DEC-U46); it is refreshed when the page's data changes. The frame's temporary vault stays for file builds. | PG1.1's finding: `serve --live` needs a vault on disk while it runs. The state folder is outside the repository (F44.c). | Serve from the repository: derived files there. |
| D4 | One server per page per workspace, started through the programs module's detached start. Its URL (stdout of `serve --live`) and token are kept in the sidecar of the workspace and Pages (DEC-U46). The workspace claims the server as `page:<workspace>:<page>`; at zero claims, when the workspace goes, the hub stops it. A restart or idle stop of Pages does not stop it. On Windows the server is in the hub's job object. A second `pages/open` gives the same link while the server answers; a dead server is started again. | Fast repeat opens; no duplicate servers. DEC-U46: no state in a module; claims die with their claimer. | A new server per open. The URL in the state folder: state kept by a module. A claim by Pages: an idle stop of Pages would stop open pages. |
| D5 | The link is the served URL, `http://127.0.0.1:<port>/<page>.html?obs-live=<token>&obs-answers=<token>` (same origin, so no cross-origin headers are needed). A page opened as a file has no token and stays standalone. | SP5: a file page needs CORS and a token to go live; serving the page avoids both. | Make file pages live: an open origin lets any page read the data (SP5 RAID). |
| D6 | `pages/open` opens the page in the person's default browser on the machine where SE runs (the browser door: `xdg-open`, `open`, `start`) and answers with a short text, "opened the cockpit"; the `link` field of the answer still carries the URL for the contract and the page test kit. Where no browser can be opened (a cloud session, no display), the answer is one line: "SE runs in a cloud session and cannot open a browser on your machine; open SE on your machine for its pages". | The person's change: open directly, do not hand out a link. DEC-U43: pages reach the person through their own machine. | Hand out a link: the person's change rejects it. Refuse in a cloud session: the agent must say why. |
| D7 | The data of the page come from the values the hub pushes to Pages as declared inputs (its in-ports); which views a page shows is each page package's. PG1.2 serves whatever vault the page package builds. | The cards split them. DEC-U46. | |
| D8 | `page: cockpit` opens the cockpit of DEC-U43: the one HTML file that CP1 ships with SE, opened as a file in the person's browser. No vault, no obs-html server, no SE token; the page reads GitHub with the person's own token and explains how to make one. The answer's `link` is the file's URL. In a cloud session, the one line says to open the cockpit page on the person's machine. | DEC-U43: the cockpit is a standalone page on GitHub; agents and the cockpit never talk to each other. | Serve the cockpit live from SE: a second cockpit beside DEC-U43's. |
| D9 | Every page that `pages/open` opens passes PG1.5's page kit at 412 px wide and on a desktop width, live and standalone: no sideways scroll of the page, text at least 14 px, wide tables scroll inside their own box. PG1.2 adds nothing to a page but the live and standalone marks of obs-html, so a failure is a finding for the page package or obs-html. | DEC-U45: the person reads from a phone. | Check only the desktop width. |

## Ports and message types

- Answers `pages/open` (`request` → `answer`, `link`) as the instance `pages`.
- Uses the browser door (open a URL), the programs module (detached start of `obs-html serve`), PG1.1's frame, and
  the hub's sidecar and claims (DEC-U46). The vault is a declared output; the hub writes it to the state folder.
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
- O-8 `TestCockpitOpensGitHubPage` (DEC-U43): `cockpit` opens CP1's file; no vault is built and no server starts.
- O-9 `TestServerFollowsWorkspaceClaim` (DEC-U46): the workspace's claim goes, so the server is stopped; Pages
  restarted, the server stays and the next open gives the same link from the sidecar.
- O-10 `TestSameAnswerAfterRestart`: the same open, with Pages restarted between, gives the same answer; two
  workspaces get two servers and two links.

Real suite (`SE_REAL=1`, page test kit of PG1.5):

- O-6 `TestLiveWithSERunning` (the card): a page opened through the link shows a new value after a change in the
  vault, with no reload by the test.
- O-7 `TestOwnDataWithout` (the card): with the server stopped, the page shows its built data and "standalone".
- O-11 `TestPagesReadAt412` (DEC-U45): O-6's and O-7's page at 412 px wide: no sideways scroll, text at least 14 px.
