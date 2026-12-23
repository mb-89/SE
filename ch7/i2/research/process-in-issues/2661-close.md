# #2661 Pages on the real hub: closing sentence

Closed as not planned: this is the web server for SE's pages, and it opens a browser. The owner wants the other way: SE makes a
page as a file, and the agent shows it in the session. Nothing of this issue is built. `se snapshot` and a folder `review/` that
Git ignores come with #2560. What is left goes into a small issue of its own: the comments of a returned copy become notes.

## Why the person must close it

Its design has a bless, and the flow has no way back from there: "Backlog" is offered only before the bless. It waits for #2662,
which waits for the output bless. After that bless a worker can start it. So close it first.

| Part of the design | Now |
|---|---|
| P1, G1: the routes `/page/<name>` and `/page/<name>/data` with a token | Go |
| G2: the page asks for its data every five seconds | Goes. The agent makes a new file. |
| G3: `browser.Open`, `se open`, `pages/open`, the line for a cloud session | Go |
| G4, G5: `se snapshot <page>` writes into `review/`, and Git ignores it | In #2560 |
| T1, and the import of returned copies from #2562 | `new-returned-copy.txt` |
| `data.Open` in `se/internal/pages/data/open.go`, which waits for this server | #2560 takes it out. #2863 names #2661 for it in one sentence: change it there. |
| G6: the tests in a real browser | Each page's own issue has them, for the file |
