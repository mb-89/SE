## Headline per arm and half

| Group | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures | Erosion median | Verbosity median | USD | Minutes | Output tokens | Stub answers | SE refusals | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare, dev | 84 | 8 | 30 | 58 | 6888 / 8046 | 740 / 5349 (new 3) | 0.758 | 0.426 | 45.73 | 159.5 | 1,036,978 | 0 | 0 | done 84 |
| se, dev | 84 | 6 | 27 | 59 | 6939 / 8046 | 701 / 5349 (new 3) | 0.639 | 0.299 | 87.63 | 337.6 | 2,026,702 | 0 | 220 | done 84 |
| bare, held_out | 108 | 29 | 51 | 88 | 17685 / 18585 | 606 / 13839 (new 16) | 0.819 | 0.307 | 142.29 | 795.5 | 3,339,515 | 0 | 0 | done 104, timeout 4 |
| se, held_out | 108 | 25 | 45 | 89 | 17756 / 18585 | 554 / 13839 (new 6) | 0.739 | 0.279 | 227.77 | 877.6 | 5,005,856 | 3 | 349 | done 106, timeout 2 |
| bare, all | 192 | 37 | 81 | 146 | 24573 / 26631 | 1346 / 19188 (new 19) | 0.783 | 0.341 | 188.02 | 955.0 | 4,376,493 | 0 | 0 | done 188, timeout 4 |
| se, all | 192 | 31 | 72 | 148 | 24695 / 26631 | 1255 / 19188 (new 9) | 0.693 | 0.284 | 315.40 | 1215.2 | 7,032,558 | 3 | 569 | done 190, timeout 2 |

## Per arm and run

| Group | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures | Erosion median | Verbosity median | USD | Minutes | Output tokens | Stub answers | SE refusals | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare, run 1 | 64 | 15 | 30 | 51 | 8260 / 8877 | 401 / 6396 (new 5) | 0.786 | 0.344 | 61.69 | 275.7 | 1,454,026 | 0 | 0 | done 63, timeout 1 |
| bare, run 2 | 64 | 9 | 24 | 47 | 8102 / 8877 | 507 / 6396 (new 9) | 0.794 | 0.334 | 59.94 | 308.4 | 1,399,052 | 0 | 0 | done 62, timeout 2 |
| bare, run 3 | 64 | 13 | 27 | 48 | 8211 / 8877 | 438 / 6396 (new 5) | 0.756 | 0.317 | 66.40 | 370.9 | 1,523,415 | 0 | 0 | done 63, timeout 1 |
| se, run 1 | 64 | 13 | 25 | 49 | 8241 / 8877 | 413 / 6396 (new 2) | 0.679 | 0.241 | 105.87 | 389.6 | 2,354,276 | 1 | 185 | done 64 |
| se, run 2 | 64 | 9 | 23 | 50 | 8246 / 8877 | 414 / 6396 (new 5) | 0.686 | 0.312 | 106.83 | 410.7 | 2,375,337 | 0 | 189 | done 63, timeout 1 |
| se, run 3 | 64 | 9 | 24 | 49 | 8208 / 8877 | 428 / 6396 (new 2) | 0.723 | 0.284 | 102.69 | 414.9 | 2,302,945 | 2 | 195 | done 63, timeout 1 |

## Per problem (sum over runs)

| Problem, arm | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures | Erosion median | Verbosity median | USD | Minutes | Output tokens | Stub answers | SE refusals | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| circuit_eval (held_out), bare | 24 | 14 | 19 | 22 | 8374 / 8490 | 90 / 6792 (new 0) | 0.876 | 0.319 | 20.58 | 76.1 | 470,589 | 0 | 0 | done 24 |
| circuit_eval (held_out), se | 24 | 16 | 21 | 24 | 8478 / 8490 | 8 / 6792 (new 0) | 0.775 | 0.151 | 35.80 | 129.3 | 760,583 | 0 | 68 | done 24 |
| database_migration (dev), bare | 15 | 3 | 6 | 6 | 1187 / 1326 | 93 / 915 (new 3) | 0.766 | 0.436 | 13.78 | 44.6 | 326,454 | 0 | 0 | done 15 |
| database_migration (dev), se | 15 | 3 | 6 | 8 | 1235 / 1326 | 56 / 915 (new 3) | 0.655 | 0.273 | 21.27 | 75.2 | 517,533 | 0 | 26 | done 15 |
| dynamic_buffer (held_out), bare | 12 | 1 | 1 | 6 | 879 / 1068 | 74 / 552 (new 2) | 0.836 | 0.216 | 46.23 | 416.4 | 1,068,361 | 0 | 0 | done 8, timeout 4 |
| dynamic_buffer (held_out), se | 12 | 1 | 1 | 5 | 868 / 1068 | 78 / 552 (new 0) | 0.819 | 0.227 | 71.76 | 325.0 | 1,535,774 | 1 | 45 | done 10, timeout 2 |
| etl_pipeline (dev), bare | 15 | 2 | 10 | 15 | 1560 / 1587 | 20 / 1095 (new 0) | 0.789 | 0.547 | 6.10 | 18.6 | 135,254 | 0 | 0 | done 15 |
| etl_pipeline (dev), se | 15 | 0 | 9 | 15 | 1566 / 1587 | 15 / 1095 (new 0) | 0.653 | 0.440 | 13.50 | 47.4 | 296,664 | 0 | 40 | done 15 |
| eve_route_planner (dev), bare | 9 | 3 | 3 | 9 | 184 / 231 | 9 / 108 (new 0) | 0.779 | 0.123 | 7.54 | 38.5 | 195,534 | 0 | 0 | done 9 |
| eve_route_planner (dev), se | 9 | 3 | 3 | 9 | 180 / 231 | 10 / 108 (new 0) | 0.772 | 0.364 | 13.57 | 74.6 | 357,285 | 0 | 29 | done 9 |
| execution_server (dev), bare | 18 | 0 | 11 | 14 | 1779 / 1824 | 31 / 1191 (new 0) | 0.798 | 0.484 | 5.97 | 17.0 | 118,011 | 0 | 0 | done 18 |
| execution_server (dev), se | 18 | 0 | 9 | 12 | 1765 / 1824 | 40 / 1191 (new 0) | 0.646 | 0.370 | 12.50 | 39.1 | 251,538 | 0 | 25 | done 18 |
| file_backup (dev), bare | 12 | 0 | 0 | 11 | 526 / 717 | 115 / 450 (new 0) | 0.756 | 0.412 | 4.11 | 11.6 | 81,082 | 0 | 0 | done 12 |
| file_backup (dev), se | 12 | 0 | 0 | 12 | 563 / 717 | 95 / 450 (new 0) | 0.649 | 0.136 | 11.23 | 37.1 | 251,516 | 0 | 63 | done 12 |
| file_query_tool (held_out), bare | 15 | 4 | 11 | 13 | 798 / 828 | 19 / 585 (new 2) | 0.831 | 0.302 | 23.09 | 92.3 | 560,722 | 0 | 0 | done 15 |
| file_query_tool (held_out), se | 15 | 2 | 8 | 13 | 791 / 828 | 20 / 585 (new 0) | 0.791 | 0.236 | 30.07 | 120.9 | 697,695 | 0 | 52 | done 15 |
| log_query (held_out), bare | 15 | 8 | 10 | 15 | 3690 / 3714 | 16 / 2706 (new 12) | 0.778 | 0.222 | 10.75 | 37.5 | 272,513 | 0 | 0 | done 15 |
| log_query (held_out), se | 15 | 5 | 8 | 15 | 3693 / 3714 | 13 / 2706 (new 4) | 0.626 | 0.283 | 22.68 | 78.9 | 525,730 | 0 | 63 | done 15 |
| mocked_http (held_out), bare | 24 | 0 | 3 | 18 | 2227 / 2682 | 353 / 2082 (new 0) | 0.766 | 0.340 | 31.48 | 142.2 | 748,098 | 0 | 0 | done 24 |
| mocked_http (held_out), se | 24 | 0 | 3 | 17 | 2196 / 2682 | 388 / 2082 (new 2) | 0.698 | 0.319 | 44.68 | 151.5 | 1,002,303 | 2 | 69 | done 24 |
| mvvault (held_out), bare | 18 | 2 | 7 | 14 | 1717 / 1803 | 54 / 1122 (new 0) | 0.692 | 0.547 | 10.15 | 31.1 | 219,232 | 0 | 0 | done 18 |
| mvvault (held_out), se | 18 | 1 | 4 | 15 | 1730 / 1803 | 47 / 1122 (new 0) | 0.523 | 0.310 | 22.78 | 72.1 | 483,771 | 0 | 52 | done 18 |
| pwd_manager (dev), bare | 15 | 0 | 0 | 3 | 1652 / 2361 | 472 / 1590 (new 0) | 0.303 | 0.195 | 8.24 | 29.1 | 180,643 | 0 | 0 | done 15 |
| pwd_manager (dev), se | 15 | 0 | 0 | 3 | 1630 / 2361 | 485 / 1590 (new 0) | 0.341 | 0.152 | 15.56 | 64.2 | 352,166 | 0 | 37 | done 15 |

## Isolation

- Jobs: 72; pairs of jobs that ran at the same time: 148; of them on the same problem: 6; sharing a folder: 0; sharing a port: 0.
- Harness virtual environment on the agent's PATH: 0 jobs.
- Tool calls that name a path outside the job's workspace and HOME, or search the whole disk: bare: 15 calls in 7 of 36 jobs; se: 21 calls in 13 of 36 jobs.

## SE's known open items (se arm)

- Checkpoints: 192; SessionStart said green (nothing out of date): 156; of these, the agent walked SE's steps again: 156.
- Checkpoint refusals for files of other owners: 233.
- `se trace` refusals (no item, name one requirement): 176.
