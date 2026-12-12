# Derived DSM between the rows (hub structure)

A cell lists the message types the row puts that the column row takes; `log` is left out.
Function pairs joined inside a row: 12; across rows: 113.

| from \ to | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|
| 2 Person and pages |  | finding | item | request | item, request | finding, request | item, request | finding, item, request | request |
| 3 Agent binding |  |  | package, session | request | request | action, request, session | request | package, request | request, session |
| 4 Record and state | finding, item, state | finding |  |  | item, state | finding | item | finding, item, state |  |
| 5 Installation | answer, finding | answer, finding |  |  |  | finding |  | finding |  |
| 6 Process engine | answer | answer, step |  |  |  |  |  |  |  |
| 7 Settings and guards | item, settings | verdict | item |  | item, settings |  | item, settings | item, settings, verdict |  |
| 8 Checks, trace and tests | finding | finding | trace |  |  | finding |  | finding, result |  |
| 9 Landing and flow | answer, finding, item | answer, finding, package | item, package |  | item | finding | item |  |  |
| 10 Learning | answer, item | answer | item |  | item |  | item | item |  |

Reading: the rows are grouped by subject, not by coupling. Most joins run across rows, through the broad contracts
(`request`, `answer`, `item`, `settings`, `finding`). Without those, 7 joins stay inside rows and 21 cross them; those
21 are where the fit check of 4.4 looks for pairs that cannot combine.


Superseded as the grouping of the box: the rows of 4.4 are now the modules found by clustering with the bus taken out
(`clustering-study.md`). This table stays as the record of the subject grouping the searches ran under.
