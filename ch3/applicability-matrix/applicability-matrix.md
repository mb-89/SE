# Chapter 3 · 3.1 Applicability matrix

Phases: 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Qualities from ISO/IEC 25010:2023.

| Use case or quality | 1 | 2 | 3 | 4 | 5a | 5b | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|---|---|
| UC1 Start SE |  |  |  | ✓ | ✓ |  | ✓ |  |  |
| UC2 Work on a project |  |  |  |  | ✓ |  | ✓ |  |  |
| UC3 Propose the next step |  |  |  |  | ✓ |  |  |  |  |
| UC4 Work through a step |  |  |  |  | ✓ |  | ✓ |  |  |
| UC5 Change how SE behaves |  |  |  |  | ✓ | ✓ |  |  |  |
| UC6 Work in a foreign project |  |  |  |  | ✓ |  |  |  |  |
| UC7 Release the project |  |  |  |  | ✓ | ✓ |  |  |  |
| UC8 Remove SE |  |  |  |  |  |  |  |  | ✓ |
| UC9 Improve SE from its own work |  |  |  |  | ✓ |  | ✓ |  |  |
| UC10 Read the work without SE |  |  |  |  | ✓ |  |  |  | ✓ |
| UC11 Feed forward a late idea |  |  |  |  | ✓ |  |  |  |  |
| UC12 Develop and release SE | ✓ |  |  |  |  |  | ✓ |  |  |
| UC13 Benchmark a version | ✓ |  |  |  |  |  | ✓ |  |  |
| UC14 Bless a work item |  |  |  |  | ✓ |  |  |  |  |
| UC15 Build on two fronts |  |  |  |  | ✓ |  |  |  |  |
| UC16 Run streams and backlog work |  |  |  |  | ✓ | ✓ |  |  |  |
| UC17 Share work for review |  |  |  |  | ✓ |  |  |  |  |
| Functional suitability |  |  |  |  | ✓ |  |  |  |  |
| Performance efficiency |  |  |  | ✓ | ✓ |  |  |  |  |
| Compatibility |  |  |  | ✓ | ✓ |  |  |  | ✓ |
| Interaction capability |  |  |  | ✓ | ✓ |  |  |  |  |
| Reliability |  |  |  |  | ✓ |  | ✓ |  |  |
| Security |  |  | ✓ | ✓ | ✓ | ✓ |  |  |  |
| Maintainability | ✓ |  |  |  | ✓ |  | ✓ |  |  |
| Flexibility |  |  |  | ✓ |  |  | ✓ |  |  |
| Safety |  |  |  |  |  |  |  |  |  |

A mark means that the use case or quality applies in that phase. Settled: phases 2 (manufacture) and 7 (refurbishment) never apply, because SE is software that is copied, and renewed by an update. Safety never applies, because SE harms no person, property or environment.

Numbers marked * are guesses (I2 in the RAID register). Times hold on the reference machine, the cloud box, where the reference task takes about 2 s*; on another machine they scale with the reference task. See "Timing budgets" on the Methods page.
