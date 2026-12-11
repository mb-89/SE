# Bench manager handover

For the next bench manager session. Start here; you need no other context. Written 11 Dec 2026 by the first bench manager (`session_01HPuFoJB2tNQt7gLYJTWPLy`).

## 1. Your role

- **You own all benchmark work for SE** (`mb-89/SE`): design, preparation, running (directly or through pilot sessions you brief), checking, landing results, and learnings.
- **You report to the integrator session.** It holds the person's decisions and the SE code (branch `concept-research`). The integrator names the SE commit to test.
- **No run starts without the person's go.** Small spikes too. A "go" covers what it names, nothing more.
- **Results go to this branch, `bench-results`, only.** You push nothing else. Pilot sessions push their adapter code to their own branches (`bench/<name>`); you copy their result folders here unchanged.
- **After each run, write `learnings.md` in its folder**: what happened, why (with a transcript example), how sure (n, noise), and ranked change-request candidates for SE. Learnings and change requests use the **dev half only** (decision D4 in `index.md`). Then update `LESSONS.md` and `EXECUTIVE-SUMMARY.md`.
- **Never change landed results.** Add analysis in an `analysis/` folder beside them, and name defects in `index.md`.
- Commit with `git -c core.hooksPath=/dev/null commit`. Write in simple technical English (ASD-STE100).

## 2. Where things are

| What | Where |
|---|---|
| The answer in one page | `EXECUTIVE-SUMMARY.md` |
| Every lesson with its evidence, by id (L1 to L18) | `LESSONS.md`. Cite lessons by id. Mark a lesson contradicted; never delete one. |
| One row per run, defects, decisions D1 to D4, session overhead | `index.md` |
| Results | `runs/<date>-<benchmark>-<stage>/`: `run.json`, `ledger.jsonl`, `report.md`, `findings.md`, `learnings.md`, transcripts, `analysis/` |
| Pilot summary (stage 1) | `runs/PILOT-SUMMARY.md` |
| Next benchmark design | `designs/loop-tuner.md` |
| Layout and ledger fields | `README.md` |
| The original proposal and brief | `ch8/benchmark-proposal.md`, `ch8/bench-brief.md` on `concept-research` |
| Gate review that shaped the Loop Tuner | `gate-reviews/i2-gate1/answers.md` on `concept-research` |
| SlopCodeBench harness | `se/bench/scb/` on branch `bench/scb-pilot`; set-up and commands in its `README.md` |
| ICAE-Bench harness | `se/bench/icae/` on branch `bench/icae-pilot`; set-up and commands in its `README.md` |
| Dev / held-out splits | `runs/2026-12-11-slopcodebench-stage2/stage2-split-scb.json`, `runs/2026-12-10-icae-stage2/stage2-split-icae.json` |

**Agent isolation (do not run without it).** Agents in headless runs search the whole disk (`find /`). Both harnesses run the agent in its own mount namespace:

- SlopCodeBench: `se/bench/scb/lane-claude.sh`. It covers `/home/user`, `/root/.cache`, `/root/.config` and `/var/lib/docker` with empty file systems, binds back only the job's workspace and HOME, and replaces the Docker sockets with `/dev/null`. `scan_paths.py` checks every transcript for paths outside the workspace.
- ICAE-Bench: `se/bench/icae/sandbox.go`. Own mount and PID namespace, and a Docker socket filter that passes only exec, cp and inspect of the run's own container. `icae check-sandbox` proves it with probes.
- Why: `LESSONS.md` L12.

## 3. State

- **Ran:** stage 0 spikes and stage 1 pilots on SlopCodeBench and ICAE-Bench at SE `7784d2c2`; a SlopCodeBench diagnostic (`se-process`); stage 2 on both benchmarks at SE `e82b02f3`, 3 runs per arm, dev and held-out halves.
- **Numbers:** do not copy them. Their owners are each run's `report.md` and `ledger.jsonl`, the rows of `index.md`, and `EXECUTIVE-SUMMARY.md`.
- **The conclusion so far:**
  - SE's process now runs by itself.
  - Correctness and code quality are about equal to bare.
  - SE costs moderately more.
  - The installed process model has only four design steps (L1, L2, L5, L9).
  - Per the person's three-zone rule (L16), SE is in "the middle", as expected for a first result.
- **Nothing is running.** The pilot sessions are archived. Check that `index.md` has no open item before you start.

## 4. Next and pending

In the order the design proposes. Each needs the person's go.

1. **The small `se next` test.** `designs/loop-tuner.md` section 10. On the SlopCodeBench diagnostic set-up: `file_backup`, one run, `se` arm, no extra prompt sentence. Question: does the agent follow `se next` (or `se state`) by itself, and does the cost per change fall? It needs an SE commit that has the "what's next" guidance; ask the integrator. Cost: about one diagnostic run (see `runs/2026-12-10-slopcodebench-diag-se-process/`).
2. **The ColBench backend test bed.** `designs/loop-tuner.md` section 7. First check its licence, task count, and whether Claude Code can be its agent. Read its code before you run it. It is a cheap place to test the `ask` arm and `se next`.
3. **The third arm `ask`.** A plain agent plus one line: "Ask the person for exact examples of input and expected output." Run it in every comparison from now on (L17).
4. **The Loop Tuner spike.** `designs/loop-tuner.md`: steps 0 and 1, one run per arm, three arms. Verify the source messages in `mb-89/ctrl` first (section 2), build the gated person model (section 3), and write the hidden checks before any run. The full run needs what section 9 lists in SE.

## 5. Cost and the weekly limit

- **The person pays a flat fee.** What counts is the share of the person's **weekly limit**, not dollars. Every run uses the person's login, so every run counts.
- **Scale:** stage 2 took about $976 at list price, about 45 to 50 points of the weekly limit (L14). So 1 point is roughly $20 of list-price work. This is a rough estimate.
- **Before you ask for a go, give an estimate:**
  1. Take the cost per step from the nearest landed run's ledger (`usd` or `total_usd` per row).
  2. Multiply by steps × arms × runs. Add about 30% for harness faults, gates and re-runs; stage 2 lost about 20% to them.
  3. Convert to limit points (about $20 per point), and say which day the limit resets.
- **Read session costs** with `get_session` (`usage.cost_usd`) and record them in `index.md` under Overhead.
- **Plan to fit one week:** dev half first, fewer runs where noise allows, spikes before stages.

## 6. Lessons for running pilots

1. **Gate first.** Run one task in the se arm and read its transcript before you spend more. Check that `se` runs (no "command not found", no `critical:` line), which SE steps ran (from `.se/op.log` and `se state`), and that no tool call left the workspace.
2. **Read which SE steps ran before you read any score.** In the pilot, SE's process ran in no run, and the scores compared bare with SE's persona only (L5, L7).
3. **One harness version per problem.** If you fix the adapter mid-run, re-run every job of the affected problems, and mark `adapter_version` per row.
4. **Isolate everything per job:** run id, /tmp, HOME, workspace, ports, process group, file system (L12). Never share a process group: one stop killed three jobs.
5. **Headless agents start background tasks.** The adapter must wait for open tasks before it stops `claude`; SlopCodeBench's adapter 2 does (L13).
6. **Stop rule:** stop when more than 2 jobs show the same harness fault. Fix, test small, then continue.
7. **Restarts happen.** The container restarted three times overnight. Drivers must be restart-safe: the skip check reads the ledger as JSON, dockerd starts under a lock, and partial runs are kept and their cost is counted as lost.
8. **Count cost from session logs** when one step has several `claude` processes; a resumed process reports the earlier cost again.
9. **Score code quality on program files only.** The agent's own tests count as cost (L9). scb-check 0.1.3 fails on U+2028 and U+2029 (L15).
10. **Simulated people:** the stub must not count background waits or empty turns as questions. Report stub answers split into questions, waits and empty turns.
11. **The session token can expire during a long run** (stage 2: about 12:50 UTC on day 2). Plan runs to end before that, or check that retries recover.
12. **Brief pilots fully.** A pilot session knows only its brief. Give the arms, the SE commit, the isolation, the ledger fields, the gate, the stop rule, and what to hand in: branch, commit, folder, headline, cost, what broke.

## 7. What is not on any branch

See `index.md`, section "Not kept", for what lived only in the pilot containers and was lost when the sessions were archived, and whether any of it matters.
