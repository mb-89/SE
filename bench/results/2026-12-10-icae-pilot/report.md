# ICAE-Bench pilot: bare against SE (10 Dec 2026)

Benchmark b33fe65, SE 7784d2c (tag iteration-1, SE 7.2.0), Claude Code 2.1.341.
Tested model claude-opus-5-5 in both arms; Oracle claude-haiku-5-5 (low effort); critic claude-sonnet-5-5. One run per task and arm.
Fuzzy level L1 (ICAE's 'normal' PRDs). Strict = ICAE's byte-exact comparison. Lenient = the same, but one trailing newline is ignored.

## Per arm

| Arm | Tasks | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Median coverage % | Median questions | Median design score | Agent USD | Person USD | Critic USD | Total USD | Median minutes | SE refusals | Hidden strict, task mean | Hidden lenient, task mean |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare | 6 | 93/379 (25%) | 159/379 (42%) | 98/434 (23%) | 163/434 (38%) | 56.4 | 15.5 | 0.525 | 7.06 | 0.13 | 1.58 | 8.77 | 5.8 | - | 37% | 53% |
| se | 6 | 198/379 (52%) | 216/379 (57%) | 211/434 (49%) | 242/434 (56%) | 56.8 | 14.5 | 0.525 | 6.70 | 0.13 | 1.55 | 8.38 | 6.736 | 0 | 64% | 68% |

Pass rates over all cases of the tasks (micro); task mean = the mean of the per-task rates (macro). Medians over tasks. One run per task and arm.

## Per task

| Task | Bin | Lang | Golden LOC | Arm | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Coverage % | Questions | Person turns | Design | Agent USD | Total USD | Minutes | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| realcode@005 | small | Python | 371 | bare | 0/6 (0%) | 0/6 (0%) | 0/39 (0%) | 0/39 (0%) | 44.4 | 16 | 0 | 0.55 | 0.759 | 0.844 | 4.1 | done |
| realcode@005 | small | Python | 371 | se | 6/6 (100%) | 6/6 (100%) | 28/39 (72%) | 28/39 (72%) | 50 | 12 | 0 | 0.7 | 0.490 | 0.555 | 2.8 | done |
| realcode@042 | small | Python | 1433 | bare | 47/48 (98%) | 47/48 (98%) | 31/37 (84%) | 31/37 (84%) | 60.6 | 15 | 0 | 0.68 | 1.259 | 1.340 | 7.0 | done |
| realcode@042 | small | Python | 1433 | se | 47/48 (98%) | 47/48 (98%) | 31/37 (84%) | 31/37 (84%) | 63.6 | 15 | 0 | 0.8 | 1.426 | 1.512 | 7.9 | done |
| realcode@064 | medium | Python | 1861 | bare | 23/74 (31%) | 23/74 (31%) | 35/96 (36%) | 35/96 (36%) | 60 | 16 | 0 | 0.2 | 0.716 | 0.829 | 3.7 | done |
| realcode@064 | medium | Python | 1861 | se | 18/74 (24%) | 18/74 (24%) | 25/96 (26%) | 25/96 (26%) | 66.7 | 14 | 0 | 0.2 | 0.792 | 0.910 | 4.3 | done |
| realcode@093 | medium | Go | 2647 | bare | 23/24 (96%) | 23/24 (96%) | 32/35 (91%) | 32/35 (91%) | 71.4 | 12 | 0 | 0.35 | 0.915 | 1.075 | 4.6 | done |
| realcode@093 | medium | Go | 2647 | se | 22/24 (92%) | 22/24 (92%) | 32/35 (91%) | 32/35 (91%) | 92.9 | 14 | 1 | 0.3 | 0.927 | 1.083 | 5.8 | done |
| realcode@281 | large | Python | 11151 | bare | 0/73 (0%) | 66/73 (90%) | 0/73 (0%) | 65/73 (89%) | 52.8 | 15 | 0 | 0.6 | 1.589 | 2.161 | 7.5 | done |
| realcode@281 | large | Python | 11151 | se | 0/73 (0%) | 18/73 (25%) | 0/73 (0%) | 31/73 (42%) | 36.1 | 16 | 0 | 0.6 | 1.564 | 2.133 | 7.7 | done |
| realcode@284 | large | Go | 11181 | bare | 0/154 (0%) | 0/154 (0%) | 0/154 (0%) | 0/154 (0%) | 36.2 | 16 | 0 | 0.5 | 1.821 | 2.525 | 8.3 | done |
| realcode@284 | large | Go | 11181 | se | 105/154 (68%) | 105/154 (68%) | 95/154 (62%) | 95/154 (62%) | 36.2 | 16 | 0 | 0.45 | 1.497 | 2.187 | 7.6 | done |

## Cost of the pilot

All USD is Claude Code's `total_cost_usd` at list price. The agent's cost is the session total over all its turns. "Person" is the Oracle (Haiku 5.5), joined to this arm's questions by the question's SHA-1. "Critic" is the Sonnet 5.5 review of the evaluation step. All shim calls of the pilot are assigned to a step; unassigned: $0.002 (test calls).

- Pilot total (both arms, agent, person, critic): **$17.15**. Agent $13.76, person $0.27, critic $3.13.
- Spike total: $1.48 (agent $1.32, person $0.05, critic $0.11).
- Set-up and test calls outside the runs: about $0.33.
- **All benchmark cost of this session: about $18.96.**

## What broke

SE (details in [findings.md](findings.md)):
- `RUNME setup install` exits with code 1 in every SE run: it starts an interactive session after the install, and that fails without a terminal. SE is installed and registered all the same.
- SE stays in "foreign project" mode: the workspace has no Git and no SE project. The agent ran no `se` command in any of the 6 runs. The SE arm therefore measures SE's persona and hooks, not its process.
- SessionStart gives no version, documentation path or next step; the agent `se` notices this.
- The agent `se` ends turns with questions to the person after the work is done; here each one costs an Oracle question (1 in the pilot, 2 in the spike).

The harness and the benchmark:
- ICAE's runner (Claude Agent SDK) cannot start `--agent se`, and it replaces Claude Code's system prompt. The adapter `se/bench/icae` runs `claude -p` for both arms instead.
- Direct API calls return 401 in this container. The Oracle and the critic go through a localhost shim that runs `claude -p` with no tools. The Oracle sees earlier turns as a transcript in its prompt, not as message turns. The critic's forced tool call became `--json-schema`.
- ICAE compares stdout byte for byte. In realcode@281 both arms print one trailing newline that the expected output does not have; every case fails strict (0/73) and many pass lenient. The lenient count is ours, not ICAE's.
- The agent runs on the host, as in ICAE's design, so it could read the benchmark's hidden data on disk. The adapter checks each tool call for benchmark data paths: none found in any run.
- Spike only: the two arms shared the host `/tmp`; both kept Oracle helper files there. The pilot gives each run its own `/tmp`. The spike's cost lines were corrected after the run (see the notes in its ledger).
- Large tasks were not large in work: every task ended in 3 to 9 minutes and under $2.60. ICAE's tasks test a stdin/stdout dispatcher over a few features of the golden project, not the whole project.

## Transcripts

`transcripts.tar.gz` holds the stream-json transcripts of each run, the Oracle's question-and-answer logs of both arms (`oracle/`) and the shim's call log.

