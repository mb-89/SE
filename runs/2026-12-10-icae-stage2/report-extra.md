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
