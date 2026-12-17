---
id: BD1.3
title: Board views covered
group: BD1
kind: tool
serves: [Q20]
in: [BD1.1, BD1.2, PG5]
where: [ch7/board-retirement.md, tools/board_coverage.py]
estimate_min: 60
---
# BD1.3 Board views covered

Outcome: the person sees, for every view of the concept-book board, the page or file of the repository that now
holds it, and can retire the board knowing nothing is lost.

Bottom line: a small tool reads the board's export (the same elements file `tools/export_board.py` reads), lists
every view (each container and each table of the board), and maps it to its new home: a page, an item folder or a
file. It checks that each home exists and is not empty. Its output is `ch7/board-retirement.md`: one row per view,
with its home and the check's result. A view with no home is an open row, and the person decides on each before
the board is retired.

## For the person

1. **What you get:** one list, "board view → where it lives now", with a mark per row: covered, empty, or missing.
   You retire the board when every row is covered or you accepted its loss.
2. **The mapping (decision P1):** the table of view to home is data in the tool, written once, from what BD1.1
   (requirements), BD1.2 (RAID), PG5 (pages) and the exports already give. Today's known homes: the chapters and
   step models → `board-export/work.md`; the Methods page → `board-export/method.md`; the requirements →
   `requirements/` (BD1.1); the RAID register → `raid/` (BD1.2); the gate reviews → the cockpit's records (PG5).
   Rejected: guess the home from the view's title.
3. **Retiring the board is your act:** the tool never deletes or changes the board. The last row of the list is
   yours: "board retired on <date> by <you>".

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | `tools/board_coverage.py <elements-file>` lists the board's containers and tables, as `export_board.py` finds them, and writes `ch7/board-retirement.md`. | Reuse the export's reading; a side tool (TL1). | A Go command: the board export is Python today. |
| B2 | Each view's home is one row of a table in the tool: a path (file or folder) or a page name; "none" needs a reason. | P1. | Guessing. |
| B3 | A home is "covered" when it exists and holds at least one item or one section of the view's title; "empty" when it exists without; "missing" when it does not exist. | The card: "each board view maps to a page or a file". | Existence only: an empty folder would pass. |
| B4 | The tool reads only. It needs no network: the elements file is saved by the agent beforehand, as for `export_board.py`. | The board is the person's; DEC-U9 (private). | Read the board itself. |

## Interfaces

| Way | Who | Through what | What |
|---|---|---|---|
| Coverage list | the agent runs, the person reads | `python3 -I tools/board_coverage.py <elements-file>` | `ch7/board-retirement.md` |
| Retirement | the person | the last row of the list | date and name |

## Tests

- T1 `test_each_view_has_a_home` (card): on a sample elements file with five views, each view gets one row with its
  home and mark.
- T2 `test_missing_home`: a view whose home does not exist is marked missing.
- T3 `test_empty_home`: an existing folder with no item of the view is marked empty.
- T4 `test_reads_only`: the tool opens the elements file read-only and writes only the list.

## Open

- P1: the view-to-home table. → mb-89/SE#2637
- Built after BD1.1 (mb-89/SE#2635), BD1.2 (mb-89/SE#2636) and PG5. → mb-89/SE#2637
