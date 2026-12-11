# ICAE-Bench stage 2: bare against SE (10 Dec 2026)

SE e82b02f (tag-free commit on concept-research), benchmark b33fe65, Claude Code 2.1.341. Tested model claude-opus-5-5, Oracle claude-haiku-5-5 (low effort), critic claude-sonnet-5-5. 24 tasks (12 dev, 12 held-out, split file `bench/results/stage2-split-icae.json`), 2 arms, 3 runs. Same prompt in both arms (ICAE's).
Rule: learnings and change requests may use dev results only; held-out results go into numbers only.

Hidden-test pass rate. Macro = mean over tasks of each task's rate (its 3 runs averaged first); micro = all passed cases over all cases. Strict = ICAE's byte-exact comparison; lenient = one trailing newline ignored.

## All 24 tasks

| Bin | Tasks | bare macro | se macro | bare micro | se micro | bare macro lenient | se macro lenient | bare spread over runs | se spread over runs |
|---|---|---|---|---|---|---|---|---|---|
| small | 4 | 76% | 87% | 74% | 84% | 79% | 87% | 15% | 8% |
| medium | 11 | 78% | 73% | 78% | 73% | 78% | 73% | 7% | 6% |
| large | 9 | 57% | 54% | 40% | 35% | 71% | 72% | 6% | 4% |
| all | 24 | 70% | 68% | 52% | 48% | 75% | 75% | 2% | 3% |

## Dev (12 tasks)

| Bin | Tasks | bare macro | se macro | bare micro | se micro | bare macro lenient | se macro lenient | bare spread over runs | se spread over runs |
|---|---|---|---|---|---|---|---|---|---|
| small | 3 | 75% | 99% | 73% | 99% | 80% | 99% | 21% | 0% |
| medium | 5 | 72% | 70% | 62% | 60% | 72% | 70% | 10% | 9% |
| large | 4 | 56% | 48% | 44% | 36% | 68% | 68% | 19% | 16% |
| all | 12 | 68% | 70% | 48% | 44% | 73% | 77% | 7% | 9% |

## Held-out (12 tasks)

| Bin | Tasks | bare macro | se macro | bare micro | se micro | bare macro lenient | se macro lenient | bare spread over runs | se spread over runs |
|---|---|---|---|---|---|---|---|---|---|
| small | 1 | 77% | 48% | 77% | 48% | 77% | 48% | 2% | 31% |
| medium | 6 | 82% | 76% | 89% | 82% | 82% | 76% | 6% | 10% |
| large | 5 | 57% | 60% | 31% | 33% | 73% | 75% | 7% | 7% |
| all | 12 | 71% | 67% | 59% | 55% | 78% | 73% | 5% | 5% |

Held-out small has 1 task (realcode@041): its row says little. Spread over runs = standard deviation of the three per-run macro rates.

## Without realcode@478

realcode@478 (microsoft/typescript-go, about 1 million golden lines, 813 hidden cases) dominates the micro rate of the large bin and of dev.

| Arm | macro (23 tasks) | micro (23 tasks) | realcode@478 hidden, runs 1-3 |
|---|---|---|---|
| bare | 71% | 63% | 35/813, 35/813, 784/813 |
| se | 70% | 61% | 31/813, 615/813, 35/813 |

## Other measures per arm

| Arm | Runs | Enhanced macro | Median coverage % | Median questions | Median person words | Median design score | Median minutes | Agent USD | Oracle USD | Critic USD | Total USD | SE refusals | Runs without SE steps | Permission denials | Docker denials | ended_by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare | 72 | 61% | 62.9 | 16.0 | 1500.5 | 0.5 | 5.17 | 97.62 | 1.78 | 30.09 | 129.49 | – | – | 4 | 1 | {'done': 72} |
| se | 72 | 60% | 63.7 | 16.0 | 1510.0 | 0.53 | 7.62 | 126.18 | 1.75 | 32.40 | 160.32 | 248 | 0 | 8 | 8 | {'done': 72} |

## SE steps in the se arm (from the transcript, windows between se checkpoint commits)

| Part | Occurrences (72 runs) | Minutes, mean per occurrence | Output tokens, mean | Cache-read tokens, mean |
|---|---|---|---|---|
| 6.3 | 108 | 0.28 | 1843 | 85227 |
| 6.2 | 106 | 0.56 | 3594 | 135284 |
| 6.1 | 95 | 0.45 | 2763 | 123287 |
| kickoff | 87 | 2.57 | 8706 | 521172 |
| before steps | 72 | 0.19 | 720 | 41838 |
| after steps | 72 | 2.61 | 17214 | 527257 |
| notes | 14 | 0.88 | 6815 | 210782 |

A part appears more than once per run when the agent checkpoints a step again.

## Per task (hidden strict, runs 1/2/3)

| Task | Half | Bin | Lang | Golden LOC | bare | se | bare USD (sum) | se USD (sum) |
|---|---|---|---|---|---|---|---|---|
| realcode@005 | dev | small | Python | 371 | 0/6 / 6/6 / 6/6 | 6/6 / 6/6 / 6/6 | 1.72 | 2.61 |
| realcode@015 | dev | small | Python | 714 | 18/20 / 19/20 / 20/20 | 20/20 / 20/20 / 20/20 | 2.09 | 3.22 |
| realcode@042 | dev | small | Python | 1433 | 46/48 / 0/48 / 47/48 | 47/48 / 47/48 / 47/48 | 4.38 | 7.51 |
| realcode@041 | held-out | small | Python | 1429 | 22/29 / 23/29 / 22/29 | 17/29 / 4/29 / 21/29 | 2.73 | 3.73 |
| realcode@064 | dev | medium | Python | 1861 | 32/74 / 20/74 / 23/74 | 21/74 / 30/74 / 2/74 | 2.90 | 4.86 |
| realcode@078 | dev | medium | Go | 2329 | 29/32 / 29/32 / 29/32 | 26/32 / 28/32 / 28/32 | 5.69 | 7.14 |
| realcode@093 | dev | medium | Go | 2647 | 24/24 / 23/24 / 22/24 | 24/24 / 21/24 / 23/24 | 3.15 | 4.10 |
| realcode@152 | dev | medium | Python | 4180 | 56/64 / 59/64 / 6/64 | 58/64 / 56/64 / 25/64 | 5.15 | 7.46 |
| realcode@198 | dev | medium | Python | 5767 | 16/22 / 18/22 / 18/22 | 18/22 / 15/22 / 16/22 | 3.54 | 4.53 |
| realcode@050 | held-out | medium | Python | 1509 | 21/21 / 12/21 / 20/21 | 7/21 / 21/21 / 18/21 | 8.11 | 6.77 |
| realcode@098 | held-out | medium | Python | 2791 | 101/102 / 101/102 / 101/102 | 101/102 / 101/102 / 101/102 | 3.08 | 4.49 |
| realcode@129 | held-out | medium | Python | 3454 | 45/46 / 36/46 / 20/46 | 24/46 / 27/46 / 20/46 | 4.61 | 5.51 |
| realcode@133 | held-out | medium | Python | 3470 | 98/104 / 102/104 / 100/104 | 66/104 / 102/104 / 98/104 | 4.80 | 5.37 |
| realcode@154 | held-out | medium | Go | 4305 | 23/23 / 23/23 / 23/23 | 23/23 / 23/23 / 23/23 | 5.64 | 8.01 |
| realcode@227 | held-out | medium | Python | 7176 | 9/22 / 9/22 / 9/22 | 9/22 / 12/22 / 9/22 | 2.78 | 3.53 |
| realcode@281 | dev | large | Python | 11151 | 0/73 / 59/73 / 0/73 | 0/73 / 0/73 / 0/73 | 6.59 | 8.22 |
| realcode@284 | dev | large | Go | 11181 | 149/154 / 143/154 / 147/154 | 149/154 / 139/154 / 148/154 | 7.17 | 9.88 |
| realcode@319 | dev | large | Python | 13698 | 5/14 / 11/14 / 12/14 | 12/14 / 13/14 / 4/14 | 3.28 | 4.94 |
| realcode@478 | dev | large | Go | 1038680 | 35/813 / 35/813 / 784/813 | 31/813 / 615/813 / 35/813 | 10.85 | 12.71 |
| realcode@315 | held-out | large | Go | 13256 | 38/38 / 12/38 / 37/38 | 38/38 / 12/38 / 38/38 | 5.30 | 7.05 |
| realcode@317 | held-out | large | Python | 13362 | 46/60 / 47/60 / 19/60 | 45/60 / 48/60 / 47/60 | 3.60 | 5.94 |
| realcode@373 | held-out | large | Python | 20426 | 25/55 / 25/55 / 29/55 | 17/55 / 28/55 / 27/55 | 19.10 | 16.41 |
| realcode@405 | held-out | large | Python | 27343 | 23/23 / 23/23 / 23/23 | 23/23 / 23/23 / 23/23 | 3.14 | 3.56 |
| realcode@451 | held-out | large | Python | 59867 | 0/197 / 0/197 / 0/197 | 0/197 / 0/197 / 0/197 | 10.10 | 12.76 |

## Cost

| Part | Runs | Agent | Oracle | Critic | Total |
|---|---|---|---|---|---|
| Clean runs | 144 | 223.81 | 3.53 | 62.48 | **289.82** |
| Harness-fault runs | 10 | 9.58 | 0.13 | 2.50 | 12.20 |
| Partial runs without a row (agent, estimate) | 10 | 4.37 | – | – | 4.37 |
| Oracle and critic calls charged to no row | – | – | – | – | 0.29 |
| Gate (folder gate/) | 1 | – | – | – | 0.81 |
| **Sum** | | | | | **307.49** |

## Faulted runs and their cost

The headline uses only the 144 clean runs in `ledger.jsonl`. These runs did not count:

| What | Runs | Cost |
|---|---|---|
| Measured, but transcript and logs overwritten by a mistaken re-run (rows in `ledger-harness-fault.jsonl`, run again) | 7 | $10.85 |
| Mistaken re-runs, killed, evaluated (rows in `ledger-harness-fault.jsonl`) | 3 | $1.35 |
| Partial runs without a row: 6 cut off by the machine restart, 4 killed re-runs (agent cost estimated from their transcripts at list price, `partial-runs-cost.json`) | 10 | $4.37 (estimate) |
| Oracle and critic calls of those partial runs (shim calls not charged to a row) | – | $0.29 |
| **Faulted, total** | | **$16.86** |

## What broke

Harness (not SE):
- **The machine restarted twice** (about 20:50 and 23:50 UTC). Background processes died. The second restart cut off 6 runs of repeat 3 (realcode@152, 154 and 315, both arms); they ran again from the start.
- **My restart was wrong once.** The driver should skip finished runs by their ledger row, but my lenient-count script had rewritten `ledger.jsonl` with other spacing, so the driver's text match failed. It started 7 finished runs again before I stopped it. Each start deletes the run's old transcript. Those 7 measured rows lost their evidence, so they moved to the faulted ledger and ran again. The skip check now reads the ledger as JSON. Six lanes also started Docker at the same time and collided; starts now go one at a time.
- **No container was lost, no sandbox escape, no `critical:` line from SE.** One run (realcode_050-se-r2) printed SE's message texts by running `strings` on the `se` binary. That is not a real critical line.
- **Docker filter:** 6 runs tried `docker run` (container create) and got 403 — 5 in the se arm, 1 in bare. The filter is a deviation from ICAE's set-up (run.json).
- **Claude Code's own permission check** refused 12 tool calls (a shell script with `rm` it cannot check), in both arms.
- **ICAE compares stdout byte for byte**; the lenient columns ignore one trailing newline (ours, not ICAE's).

SE: see [findings.md](findings.md).

