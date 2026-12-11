# SlopCodeBench stage 2: preparation (10 Dec 2026)

Prepared on branch `bench/scb-pilot`; no stage 2 run has started. The runs wait for the SE commit from the bench manager.

## Split

[stage2-split-scb.json](stage2-split-scb.json): seed 20261210, 18 dev and 18 held-out problems, the 4 pilot problems forced into dev. Stage 2 runs 12 of them:

| Half | Problems (checkpoints) | Checkpoints |
|---|---|---|
| dev | database_migration (5), etl_pipeline (5), eve_route_planner (3), execution_server (6), file_backup (4), pwd_manager (5) | 28 |
| held-out | circuit_eval (8), dynamic_buffer (4), file_query_tool (5), log_query (5), mocked_http (8), mvvault (6) | 36 |

Rule: learnings and change requests may use dev results only; held-out results go into numbers only. Arms `bare` and `se`, 3 runs each: 384 checkpoint runs.

## Harness

- Driver: `se/bench/scb/harness/stage2.py`. One job = one arm, one run, one problem (all its checkpoints), saved under `<out>/<arm>/run<k>/<problem>/`. Up to 4 lanes at once; run 1 of every job first, then run 2, then run 3. Docker is checked before each job and dockerd started when it is down.
- Same for both arms: SlopCodeBench's just-solve prompt plus the SCB-DONE line only (no process sentence, no PATH help for `se`); claude-opus-5-5; acceptEdits with the pilot's allowed tools; budget 15 USD and time limit 2400 s per checkpoint; stub person, cap 8 answers per checkpoint.
- Workspace: a Git repository with a start commit and a Git identity in both arms; in the se arm `RUNME setup install` from the SE commit, then `se new` and the runner's commit, as in the pilot. If the fixed installer takes the identity from an environment variable or a flag, the se arm uses it and run.json says so.

## Isolation per job

| What | How | Checked by |
|---|---|---|
| /tmp | claude runs in a private mount namespace with the job's own folder bound over /tmp (`se/bench/scb/lane-claude.sh`); TMPDIR=/tmp. Tested: the agent's `touch /tmp/x` lands in the lane folder, not in the host's /tmp. | `check_lanes.py`: one lane folder per job |
| HOME | its own folder per job, kept after the run (`home_root`) | `check_lanes.py`: no shared folder between jobs running at the same time |
| Workspace | SlopCodeBench's temporary folder, under the job's own TMPDIR of the harness process | same |
| PATH | the harness's virtual environment removed (`clean_path`); nothing added for `se` | `check_lanes.py`: `command -v se` and `command -v python` of every job (event `adapter_path_check`) |
| Ports | not separated: a network namespace would cut the agent off from the session's proxy and the API. Instead, two lanes never run the same problem at once (the pilot's clashes were the same problem's habit ports). | `check_lanes.py`: the ports that jobs running at the same time named in their commands |

The result of `check_lanes.py` goes into run.json as `lane_check`.

## Ledger

`stage2_ledger.py` writes one line per task, checkpoint, arm and run: every field of the brief; `repeat`; `half` (dev or held_out); cost and tokens of every `claude -p` call, subagents included (`modelUsage`); person tokens and USD (0, stub); `questions` and `person_words` (stub answers); new / carried / never-passed regressions with test ids; for the se arm the SE steps that ran, SE calls and refusals, minutes and tokens of SE work, and per step its minutes and tokens (from SE's `.se/op.log` and Claude Code's session logs in the kept HOME). A checkpoint that SlopCodeBench did not reach gets a line with `ended_by: error`.

## Gate

When the SE commit arrives: one job only, dev problem `file_backup`, se arm, run 1. Then the transcripts are checked for `se` running (`command -v se`, `se` calls and their answers in op.log) and SE's steps running (`se state`, step starts and checkpoints), and the evidence goes to the bench manager. The rest waits for the go.

## Cost estimate

From the pilot (bare $0.57 per checkpoint) and the se-process diagnostic ($1.14 per checkpoint): about 64 × 3 × ($0.57 + $1.14) ≈ $330, if SE's process runs in every se checkpoint. Wall time with 4 lanes: about 5 to 7 hours.

Preparation cost so far: $0.06 (one `claude -p` call to test the private /tmp).
