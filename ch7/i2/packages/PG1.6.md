---
id: PG1.6
title: Pages on the real hub
group: PG1
kind: feature
serves: [IF4.c, DEC-U46, DEC-U64, DEC-U55]
in: [PG1.2, HUB1.7, AT1.5, AB1.5]
where: [se/internal/pages/data/, se/internal/io/browser/, se/internal/io/vcs/, se/cmd/se/]
estimate_min: 180
---
# PG1.6 Pages on the real hub

Outcome: the person runs `se cockpit` or `se snapshot <page>` in a real session, the page opens in the browser and
shows live data, a snapshot lands in `review/`, and the comments of a returned snapshot become notes.

Bottom line: PG1.2 built the page logic in memory behind small interfaces; none of its doors existed. This package
gives them real parts and runs the pages module live, as a daemon part. One change to PG1.2's blessed design needs
a decision: the pages are served by SE's local door (AB1.5), not by an `obs-html serve` process per page. That
removes the sidecar, a port per page and the dependency on OBS, which retires at the end of the iteration.

## For the person

1. **What you get:** `se cockpit` opens the cockpit in your browser; a change in the data shows in the open page
   within seconds. `se snapshot cockpit` writes `review/cockpit-<ID>.html`, outside Git. A snapshot that comes back
   with comments turns each comment into a note, marked "From outside, unverified".
2. **Decision P1, the server:** pages are routes of the local door, `GET /page/<name>`, on its loopback port with
   the page's own token. Rejected: PG1.2 D4's `obs-html serve --live` process per page and workspace. It needs a
   sidecar, a claim per page and a port per page, and it ties the pages to OBS, which retires at the end of the
   iteration (SE templates, decision 3). "Live" becomes the page asking for its data again every 5 seconds.
3. **In a cloud session** the browser door answers with PG1.2's line: SE runs in the cloud and cannot open a
   browser on your machine.
4. **Order:** the read-back of comments needs the notes module running live (LN1.6).

## What the package does

| PG1.2's missing part | Real part here |
|---|---|
| A server per page, its sidecar, its claim (D4) | a route `/page/<name>` of the local door (P1); `browser.FileServer` already exists |
| The browser door (D6) | `browser.Open(url)`: `xdg-open`, `open` or `start` through the programs door (AT1.5); no display or a cloud session gives the cloud line |
| The Git door's `Exclude` (D16) | `vcs.Exclude(pattern)`: adds a line to `.git/info/exclude` once |
| The declared output (D16, DEC-U46) | the pages part writes `review/<page>-<ID>.html` through the workspace's files door with the owner `Pages`; MOD1.12 makes it a declared output of a module program |
| The module in the running SE | a `pages` part answers `pages/open` and `pages/snapshot` per SE workspace through `hub.Host.Each` |
| The real suite | O-6, O-7, O-11, S-R1 with the pre-installed Chromium (Playwright), `SE_REAL=1` |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | Pages are routes of the local door: `GET /page/<name>?t=<page token>` serves the page's file, `GET /page/<name>/data?t=...` its data. The page token is per page and workspace, kept in memory by the part; the door's own token stays for hooks. | P1. One port, one token store (AB1.5's door owns SE's local ports). | `obs-html serve` per page (PG1.2 D4). |
| G2 | Live (O-6): the page fetches its data route every 5 seconds and redraws on a change. With no answer it keeps its own data and says so (O-7, PG1.2's fallback). | No server push to build; the file stays standalone. | Server-sent events: one more path to keep open. |
| G3 | `browser.Open(url)` runs the system's opener through `programs.Process.Detached`; with `CLAUDE_CODE_REMOTE` set or no display it gives the cloud line. | AT1.5: only the programs door starts processes. | `exec` in the browser package. |
| G4 | `vcs.Exclude(pattern)` reads `.git/info/exclude`, adds the line if it is missing, and writes it back. | D16. | `.gitignore`: a tracked change. |
| G5 | The pages part writes the snapshot through the workspace's files door, owner `Pages`; `files.Default` gains `review/` for `Pages`. | The part runs in the daemon process; a declared output is for module programs (MOD1.12). | Build declared outputs now. |
| G6 | The real suite drives Chromium with Playwright from Go's test through a small Node script in `testdata/`, as the cockpit tests do. | The browser is pre-installed; the cockpit already tests this way. | A Go browser library: a new dependency. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Open a page | the person, an agent | `se cockpit`, `se open <page>`, `pages/open` | `{page}` | "opened <page>", or the cloud line |
| A page | the browser | `GET http://127.0.0.1:<port>/page/<name>?t=<token>` | - | the page's HTML |
| Its data | the open page, every 5 s | `GET .../page/<name>/data?t=<token>` | - | the data block's JSON |
| Snapshot | the person, an agent | `se snapshot <page>`, `pages/snapshot` | as PG1.2 | `review/<page>-<ID>.html` |
| Read back | the pages part | files door on a returned snapshot; `notes/add` per comment | as PG1.2 | notes |

## Tests

- PG1.2's real suite, now built (`SE_REAL=1`): O-6 `TestLiveWithSERunning` (card), O-7 `TestOwnDataWithout`
  (card), O-11 `TestPagesReadAt412` (card), S-R1 `TestSnapshotCanBeChanged` (card).
- T1 `TestReturnedCommentsBecomeNotes` (card): a returned snapshot with two comments gives two notes through
  `notes/add`, each starting "From outside, unverified:".
- T2 `TestPageRouteNeedsItsToken`: a page route without its token, or with the door's hook token, is 401.
- T3 `TestExcludeOnce`: two snapshots add `review/` to `.git/info/exclude` once.
- T4 `TestCloudLine`: with `CLAUDE_CODE_REMOTE` set, `pages/open` answers the cloud line and starts nothing.

## Open

- P1: the local door serves the pages, not `obs-html serve` (changes PG1.2 D4). → mb-89/SE#2661
- Needs the notes module live for the read-back. → mb-89/SE#2662
- MOD1.12 moves the pages part into a module program with a declared output. → mb-89/SE#2760
