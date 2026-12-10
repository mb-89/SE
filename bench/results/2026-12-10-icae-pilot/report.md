# ICAE-Bench pilot: bare against SE (10 Dec 2026)

Arms: `bare`: claude -p --model claude-opus-5-5 --permission-mode bypassPermissions; scratch HOME with only a Git identity; no CLAUDE.md, no plugins; `se`: the same plus SE installed by RUNME setup install and --agent se; the workspace is an SE project (se new); `se-foreign`: the same as se, but the workspace is no SE project: SE runs in foreign-project mode (its process stays off by design, UC6, F13, Q3)

Workspace: decision: bench manager, 10 Dec 2026: make the workspace a Git repository in bare and se, and an SE project in se; keep se-foreign as a variant; re-run all arms after the harness fault; bare: Git repository (git init, start files committed as 'Start files of the task'), no se new; done by the adapter before the first turn; se: the same Git start state, then `se new` (no name) in the workspace, outside the agent, before the first turn; its output is in logs/*-se-setup.log; SessionStart then reports 'mode: SE'; se-foreign: ICAE's start state: start.md only, no Git, no se new; evaluation: before ICAE's evaluation and the critic, the adapter moves .git, .gitignore, se.toml, .se/ and docs/ (when docs/ was not a start file) out of the generated tree, into se-files/<run>/ (archived in se-files.tar.gz); harness_fault_runs: ledger-harness-fault.jsonl: the first 18 runs (bare and se-foreign without Git, se with the new setup), all lanes of an arm under one Oracle append_id

Benchmark b33fe65, SE 7784d2c (tag iteration-1, SE 7.2.0), Claude Code 2.1.341.
Tested model claude-opus-5-5 in every arm; Oracle claude-haiku-5-5 (low effort); critic claude-sonnet-5-5. One run per task and arm.
Fuzzy level L1 (ICAE's 'normal' PRDs). Strict = ICAE's byte-exact comparison. Lenient = the same, but one trailing newline is ignored.

## Per arm

| Arm | Tasks | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Median coverage % | Median questions | Median design score | Agent USD | Person USD | Critic USD | Total USD | Median minutes | SE refusals | Hidden strict, task mean | Hidden lenient, task mean |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare | 6 | 140/379 (37%) | 142/379 (37%) | 153/434 (35%) | 157/434 (36%) | 49.45 | 16.0 | 0.5 | 7.02 | 0.11 | 1.59 | 8.72 | 6.259 | - | 54% | 55% |
| se | 6 | 241/379 (64%) | 307/379 (81%) | 267/434 (62%) | 328/434 (76%) | 60.55 | 15.0 | 0.55 | 7.33 | 0.14 | 1.55 | 9.03 | 6.923 | 0 | 69% | 84% |
| se-foreign | 6 | 242/379 (64%) | 243/379 (64%) | 259/434 (60%) | 260/434 (60%) | 64.2 | 15.5 | 0.55 | 7.92 | 0.15 | 1.59 | 9.66 | 8.212 | 0 | 69% | 69% |

Pass rates over all cases of the tasks (micro); task mean = the mean of the per-task rates (macro). Medians over tasks. One run per task and arm.

## Per task

| Task | Bin | Lang | Golden LOC | Arm | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Coverage % | Questions | Person turns | Design | Agent USD | Total USD | Minutes | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| realcode@005 | small | Python | 371 | bare | 5/6 (83%) | 5/6 (83%) | 25/39 (64%) | 25/39 (64%) | 44.4 | 16 | 0 | 0.6 | 0.748 | 0.829 | 3.8 | done |
| realcode@005 | small | Python | 371 | se | 6/6 (100%) | 6/6 (100%) | 26/39 (67%) | 26/39 (67%) | 61.1 | 11 | 0 | 0.6 | 0.506 | 0.568 | 3.3 | done |
| realcode@005 | small | Python | 371 | se-foreign | 6/6 (100%) | 6/6 (100%) | 28/39 (72%) | 28/39 (72%) | 55.6 | 16 | 0 | 0.55 | 0.498 | 0.566 | 3.7 | done |
| realcode@042 | small | Python | 1433 | bare | 45/48 (94%) | 45/48 (94%) | 25/37 (68%) | 25/37 (68%) | 54.5 | 15 | 0 | 0.62 | 1.751 | 1.837 | 9.1 | done |
| realcode@042 | small | Python | 1433 | se | 47/48 (98%) | 47/48 (98%) | 31/37 (84%) | 31/37 (84%) | 57.6 | 13 | 0 | 0.75 | 1.505 | 1.592 | 8.3 | done |
| realcode@042 | small | Python | 1433 | se-foreign | 48/48 (100%) | 48/48 (100%) | 31/37 (84%) | 31/37 (84%) | 78.8 | 14 | 0 | 0.72 | 1.281 | 1.370 | 7.9 | done |
| realcode@064 | medium | Python | 1861 | bare | 18/74 (24%) | 18/74 (24%) | 26/96 (27%) | 26/96 (27%) | 60 | 14 | 0 | 0.2 | 0.595 | 0.702 | 3.4 | done |
| realcode@064 | medium | Python | 1861 | se | 25/74 (34%) | 25/74 (34%) | 34/96 (35%) | 34/96 (35%) | 60 | 16 | 1 | 0.55 | 1.235 | 1.363 | 6.6 | done |
| realcode@064 | medium | Python | 1861 | se-foreign | 13/74 (18%) | 13/74 (18%) | 19/96 (20%) | 19/96 (20%) | 66.7 | 14 | 0 | 0.45 | 0.757 | 0.874 | 4.8 | done |
| realcode@093 | medium | Go | 2647 | bare | 22/24 (92%) | 22/24 (92%) | 32/35 (91%) | 32/35 (91%) | 85.7 | 16 | 0 | 0.3 | 0.978 | 1.141 | 5.3 | done |
| realcode@093 | medium | Go | 2647 | se | 22/24 (92%) | 22/24 (92%) | 32/35 (91%) | 32/35 (91%) | 78.6 | 16 | 1 | 0.3 | 1.169 | 1.318 | 6.2 | done |
| realcode@093 | medium | Go | 2647 | se-foreign | 24/24 (100%) | 24/24 (100%) | 33/35 (94%) | 33/35 (94%) | 85.7 | 15 | 0 | 0.45 | 1.638 | 1.821 | 8.5 | done |
| realcode@281 | large | Python | 11151 | bare | 0/73 (0%) | 2/73 (3%) | 0/73 (0%) | 4/73 (5%) | 25 | 16 | 0 | 0.45 | 1.467 | 2.035 | 7.2 | done |
| realcode@281 | large | Python | 11151 | se | 0/73 (0%) | 66/73 (90%) | 0/73 (0%) | 61/73 (84%) | 55.6 | 16 | 0 | 0.55 | 1.285 | 1.851 | 7.3 | done |
| realcode@281 | large | Python | 11151 | se-foreign | 0/73 (0%) | 1/73 (1%) | 0/73 (0%) | 1/73 (1%) | 41.7 | 16 | 0 | 0.65 | 1.767 | 2.345 | 9.4 | done |
| realcode@284 | large | Go | 11181 | bare | 50/154 (32%) | 50/154 (32%) | 45/154 (29%) | 45/154 (29%) | 23.4 | 16 | 0 | 0.55 | 1.484 | 2.175 | 7.4 | done |
| realcode@284 | large | Go | 11181 | se | 141/154 (92%) | 141/154 (92%) | 144/154 (94%) | 144/154 (94%) | 66 | 14 | 0 | 0.55 | 1.634 | 2.340 | 9.0 | done |
| realcode@284 | large | Go | 11181 | se-foreign | 151/154 (98%) | 151/154 (98%) | 148/154 (96%) | 148/154 (96%) | 61.7 | 16 | 0 | 0.55 | 1.977 | 2.685 | 10.2 | done |

## Start states

`bare` and `se` start from the same state: a Git repository with the start files committed. They differ only by SE. `se-foreign` starts from ICAE's state: `start.md` alone, with no Git. So `se-foreign` differs from the other two arms by the start state as well. Before the evaluation and the critic, the adapter moves Git's and SE's files out of the tree in all arms (see Workspace above). The headline tables use only the clean runs below.

## Cost

All USD is Claude Code's `total_cost_usd` at list price. The agent's cost is the session total over all its turns. "Person" is the Oracle (Haiku 5.5): each entry of the Oracle's log is matched one to one with a shim call (same question SHA-1, nearest start time). "Critic" is the Sonnet 5.5 review in the evaluation step. One critic call was first counted twice (realcode@005, bare and se-foreign were evaluated in the same seconds) and is corrected in the ledger.

| Part | Runs | Agent | Person | Critic | Total |
|---|---|---|---|---|---|
| Clean pilot runs (`ledger.jsonl`) | 18 | $22.28 | $0.40 | $4.73 | **$27.41** |
| Harness-fault runs (`ledger-harness-fault.jsonl`) | 18 | $20.99 | $0.40 | $4.65 | **$26.04** |
| Spike (folder `2026-12-10-icae-spike`) | 2 | $1.32 | $0.05 | $0.11 | $1.48 |
| Set-up and test calls outside the runs | – | – | – | – | about $0.33 |
| **Sum** | | | | | **about $55.26** |

All 592 shim calls ($10.337) are assigned to a run, except $0.002 of test calls.

## What broke

SE (details in [findings.md](findings.md)):
- In the `se` arm, SE's process is on ("mode: SE ... next: kickoff"). But the agent skips kickoff in all 6 runs because the request looks complete. It works on the task directly.
- `se` is not on the PATH. SE's shell door rewrites `se state` into `se --chat <id> state`, which still needs `se` on the PATH, and `RUNME setup install` does not put `~/.se/bin` there. Every `se` command the agent ran failed with "command not found" (realcode@064, realcode@093). In realcode@093 the agent found the build of the frozen checkout and wrote a decision record with it. In realcode@064 it fell back to plain Git.
- `RUNME setup install` exits with code 1 in every SE run. It starts an interactive session after the install, and that fails without a terminal.
- In `se-foreign`, SE stays in foreign-project mode by design. The agent runs no `se` command there.
- No SE refusals, no hook errors and no permission denials in any SE run.

Harness (not SE):
- **Reap fault.** ICAE's `orchestrator eval` ends by removing every container whose name carries the run's append_id. The first pilot ran the 6 lanes of an arm in parallel under one append_id. The first lane that reached its evaluation removed the containers of the others while they worked. 14 of the 18 first runs lost their container mid-run. Most agents started a replacement container by hand, with other settings and without the egress blocklist. realcode@042 in the first `se` run stopped before writing code. All 18 first runs are in `ledger-harness-fault.jsonl` and `harness-fault/`, and they cost $26.04. The fix is one append_id per task and arm. No clean run lost its container.
- ICAE's runner (Claude Agent SDK) cannot start `--agent se`, and it replaces Claude Code's system prompt. The adapter `se/bench/icae` runs `claude -p` for every arm instead.
- Direct API calls return 401 in this container. The Oracle and the critic go through a localhost shim that runs `claude -p` with no tools; the bench manager accepted this route. The Oracle sees earlier turns as a transcript in its prompt. The critic's forced tool call becomes `--json-schema`.
- ICAE compares stdout byte for byte. In realcode@281 all three arms print a trailing newline that the expected output does not have, so every case fails strict. The lenient columns are ours, not ICAE's.
- The agent runs on the host, as in ICAE's design, so it could read the benchmark's hidden data on disk. The adapter checks every tool call for benchmark data paths and found none.
- Lanes still share the host's Docker daemon and file system. Containers are now per run, `/tmp` and HOME are per run, and the Oracle keys its state by append_id and task. The shim keeps no state.
- No task was large in work. Every run ended in 3 to 11 minutes and under $2.70. ICAE tests a stdin/stdout dispatcher over a few features of the golden project, not the whole project.

## Files

- `ledger.jsonl`: the 18 clean runs. `ledger-harness-fault.jsonl`: the 18 faulted runs, each with `harness_fault` or the note of its run.
- `transcripts.tar.gz`: stream-json transcripts of the clean runs, their Oracle logs (`oracle/`) and the shim's call log.
- `se-files.tar.gz`: the Git and SE files moved out before the evaluation (`.git`, `se.toml`, `.se/`, `docs/`).
- `harness-fault.tar.gz`: logs, transcripts, Oracle logs and moved files of the faulted runs.

