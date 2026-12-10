# ICAE-Bench spike: bare against SE (10 Dec 2026)

Benchmark b33fe65, SE 7784d2c (tag iteration-1, SE 7.2.0), Claude Code 2.1.341.
Tested model claude-opus-5-5 in both arms; Oracle claude-haiku-5-5 (low effort); critic claude-sonnet-5-5. One run per task and arm.
Fuzzy level L1 (ICAE's 'normal' PRDs). Strict = ICAE's byte-exact comparison. Lenient = the same, but one trailing newline is ignored.

## Per arm

| Arm | Tasks | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Median coverage % | Median questions | Median design score | Agent USD | Person USD | Critic USD | Total USD | Median minutes | SE refusals | Hidden strict, task mean | Hidden lenient, task mean |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare | 1 | 20/20 (100%) | 20/20 (100%) | 45/50 (90%) | 45/50 (90%) | 84 | 12 | 0.45 | 0.60 | 0.02 | 0.00 | 0.63 | 3.719 | - | 100% | 100% |
| se | 1 | 20/20 (100%) | 20/20 (100%) | 46/50 (92%) | 46/50 (92%) | 76 | 13 | 0.5 | 0.72 | 0.02 | 0.00 | 0.74 | 3.537 | 0 | 100% | 100% |

Pass rates over all cases of the tasks (micro); task mean = the mean of the per-task rates (macro). Medians over tasks. One run per task and arm.

## Per task

| Task | Bin | Lang | Golden LOC | Arm | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Coverage % | Questions | Person turns | Design | Agent USD | Total USD | Minutes | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| realcode@015 | small | Python | 714 | bare | 20/20 (100%) | 20/20 (100%) | 45/50 (90%) | 45/50 (90%) | 84 | 12 | 0 | 0.45 | 0.604 | 0.628 | 3.7 | done |
| realcode@015 | small | Python | 714 | se | 20/20 (100%) | 20/20 (100%) | 46/50 (92%) | 46/50 (92%) | 76 | 13 | 2 | 0.5 | 0.720 | 0.743 | 3.5 | done |

## Cost of the spike

Agent $1.32, person (Oracle) $0.05, critic $0.11 (two calls in the same second, not split by arm): **$1.48**.

## What broke

See [findings.md](findings.md) for SE. Harness: the agent's cost was first summed over resumed turns, but `total_cost_usd` of a resumed session is already the session total. The ledger was corrected after the run from the transcripts. Both arms shared the host `/tmp` (the pilot fixes this). ICAE's runner cannot start `--agent se`, so the adapter runs `claude -p` for both arms.

## Transcripts

`transcripts.tar.gz` holds the stream-json transcripts and the Oracle logs (`oracle/`).

