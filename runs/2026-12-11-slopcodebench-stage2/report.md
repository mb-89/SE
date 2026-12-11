# SlopCodeBench stage 2: bare vs se (11 Dec 2026)

Twelve problems, two arms, three runs each: 72 jobs, 192 checkpoints per arm.
Model: claude-opus-5-5 in both arms. SE: commit e82b02f (concept-research).
Six problems are dev and six are held out (split file `../stage2-split-scb.json`, seed 20261210).

## Headline

- **Correctness is the same.** Tests passed: bare 24573, se 24695 of 26631 (92.3 % and 92.7 %).
- **Solved checkpoints:** bare 37 strict, 81 isolated, 146 core; se 31 strict, 72 isolated, 148 core.
- **Regressions:** se has fewer. Regression failures: bare 1346, se 1255 of 19188; new regressions: bare 19, se 9.
- **Code quality is better in se.** Median erosion: bare 0.783, se 0.693. Median verbosity: bare 0.341, se 0.284.
- **Cost is higher in se.** se costs 1.7 times as much: bare $188.02 plus an estimated $35.03 for turns cut by the time limit, se $315.40.
- **se takes more time.** Agent minutes: bare 955, se 1215. Output tokens: bare 4.38 M, se 7.03 M.
- **By half:**
  - Dev: tests bare 6888, se 6939 of 8046; cost bare $45.73, se $87.63.
  - Held out: tests bare 17685, se 17756 of 18585; cost bare $142.29, se $227.77.
- **Per problem:** se is clearly better on circuit_eval (8478 vs 8374 tests, 16 vs 14 strict).
  It is worse on file_query_tool (2 vs 4 strict) and log_query (5 vs 8 strict).
  On the other problems the difference is within the spread between runs.
- **Spread between runs:** within one arm, bare strict solved varies 9 to 15 and se 9 to 13.
  So the strict-solved gap (37 vs 31) is not larger than the noise.

## Turns and stub answers

- Turns per checkpoint: bare mean 1.005 (1 checkpoint with 2 turns); se mean 1.026 (5 checkpoints with 2 turns).
- Stub answers in the counted runs:

| Arm | Questions | Background waits | Empty turns | Words to the person |
|---|---|---|---|---|
| bare | 0 | 0 | 0 | 0 |
| se | 2 (mocked_http r3 cp7, cp8) | 0 | 1 (dynamic_buffer r1 cp4) | 21 |

- Adapter 2 waited for open background tasks without a stub answer: bare 3 waits in 2 checkpoints, se 4 waits in 2 checkpoints.
- The faulted adapter-1 runs (ledger-harness-fault.jsonl) had 8 background waits, 6 empty turns and 0 questions (bare 6/3/0, se 2/3/0).
- The 2-turn checkpoints that have no stub answer are SCB retries (see "What broke").

## Isolation

- Every job ran in its own mount namespace with its own /tmp, HOME and workspace. No harness venv was on the agent's PATH (0 jobs).
- **First fix only:** 37 checkpoints ran before the second fix (21:57:02Z), field `isolation` = "first fix".
  They are: execution_server 12, etl_pipeline 10, database_migration 9, eve_route_planner 5, file_backup 1 (both arms together).
  In them, /root/.cache and /var/lib/docker were visible. The exposure scan found no tool call that opened a file there. So I did not re-run them.
- Tool calls that name a path outside the job's workspace and HOME, or search the whole disk:
  bare 15 calls in 7 of 36 jobs, se 21 calls in 13 of 36 jobs.
  None reads hidden data: after the first fix, the problems folder does not exist inside the job.
  Most se calls are a `find /` for a contracts template at checkpoint 1. Most bare calls look for docker or Kafka for mocked_http.
- Ports: 0 pairs of concurrent jobs shared a port. 6 pairs ran the same problem (the last 4 dynamic_buffer jobs); it uses no ports.

## Cost

| Part | USD |
|---|---|
| Counted runs, reported | 503.42 |
| Counted runs, turns cut by the time limit (estimate from session logs) | 35.03 |
| Faulted adapter-1 runs (circuit_eval, dynamic_buffer), reported | 80.48 |
| Faulted runs, estimate for cut turns | 8.49 |
| Lost runs (container restart, my kill, stopped job), at least | 32.52 |
| Gate (unhidden 4.98, re-run 3.71) and harness tests (0.25) | 8.94 |
| **All of stage 2** | **668.88** |

- usd is claude's own total_cost_usd. Where a checkpoint had more than one claude process, usd comes from the session logs.
  The reason: a resumed claude process can report the earlier process's cost again. This happened in 3 checkpoints and would have added about $15.
  On single-process checkpoints the session logs give total_cost_usd to the cent (382 of 384 rows).

## What broke

1. **Isolation gap 1** (gate): the agent could read /home/user/SE. Fixed before stage 2 (first fix).
2. **Isolation gap 2:** /root/.cache (MCP logs) and /var/lib/docker were visible. Fixed at 21:57:02Z. No file there was opened.
3. **Container restart** at 23:48Z cut 4 jobs. They ran again from scratch. Their cost is in "lost".
4. **dockerd start race:** after the restart, 4 lanes started dockerd at the same time and all failed. Fixed with a lock.
5. **Background-task fault (adapter 1):** adapter 1 stopped claude's process group 10 s after each result.
   That also stopped the agent's background tasks. Agents that ended a turn to wait for them got stub answers.
   This happened in 3 jobs; I stopped stage 2 (stop rule).
   Fix: adapter 2 for circuit_eval and dynamic_buffer; the old runs are in ledger-harness-fault.jsonl.
6. **My kill mistake:** I stopped a process group that all jobs shared. This cut se-r2-mocked_http and bare-r3-eve_route_planner.
   They ran again on adapter 1; their partial cost is in "lost". Fix: each job now has its own session and process group.
7. **Orphan shells:**
   - A background shell of bare-r1-dynamic_buffer ran for 3 hours after its job. I stopped it at 04:32Z.
   - Two mock servers (hmock.py) of se-r3-mocked_http ran for 5 hours after their job. I stopped them at 14:27Z.
   - The harness does not stop processes that the agent detaches with setsid.
8. **SCB timeout with adapter 2** (se-r1-dynamic_buffer cp4): adapter 2 waits for open background tasks and does not apply its own 40-minute limit while it waits.
   So SCB's 2700 s limit fired first. SCB killed the adapter and retried with `--continue`.
   The checkpoint ended done. 1 checkpoint only.
9. **Expired OAuth token (stop rule):** at 12:49-12:51Z the session token expired once. 3 running jobs got HTTP 401 in the same 2 minutes:
   bare-r3-dynamic_buffer cp2, se-r2-dynamic_buffer cp3 and se-r3-dynamic_buffer cp3.
   SCB retried each call with `--continue`, the new process authenticated, and all 3 checkpoints ended done.
   These are more than 2 jobs with the same harness error. All other jobs had already ended, so there was nothing left to stop.
   The work of the cut turns was kept, because the retry continued the same session.
10. **Cost double count** (found in the ledger, fixed before the hand-in): see "Cost".

## Notes on the method

- Adapter 1 ran on 10 problems and adapter 2 on 2 (field `adapter_version`). No adapter-1 checkpoint in the counted runs had an open background task at a turn end.
- bare-r2-dynamic_buffer was recorded by a waiter script, because I stopped its driver to start the last 3 dynamic_buffer jobs in parallel.
- Coverage and judged fields are empty: SCB gives no coverage, and no judge ran.

---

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
