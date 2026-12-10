# se/bench/icae: ICAE-Bench pilot adapter

Pilot code (10 Dec 2026). Results: `bench/results/2026-12-10-icae-*`.

- `main.go`, `run.go`: `icae run` runs one task in one arm: `bare` and `se` start in a Git repository with the start files committed, `se` also runs `se new` before the first turn, `se-foreign` starts as ICAE does (no Git). Before the evaluation, Git's and SE's files move out of the tree. ICAE's own Python harness makes the PRD and the container (`glue.py`, embedded) and evaluates the result (`python -m harness.orchestrator eval`). The agent runs as `claude -p` (stream-json), with `--agent se` in the SE arm, in its own HOME and its own `/tmp`. When a turn ends with a question, ICAE's Oracle answers and the session resumes (at most 3 times). One line per run goes to `ledger.jsonl`.
- `sandbox.go`: the agent's sandbox (own mount and PID namespace: only its workspace, HOME and /tmp are visible) and its Docker socket filter (only exec, cp and inspect of its own container). `check.go`: `icae check-sandbox` proves both with probes.
- `steps.go`: per SE step (from `.se/step.log`) the minutes and the tokens of the API messages in the step's windows.
- `shim.go`: `icae shim`, a localhost Messages API for ICAE's Oracle and critic. Each call is one `claude -p` with no tools. Needed because direct API calls return 401 in the cloud container; only Claude Code reaches the model.
- `report/`: the Python helpers that wrote `run.json`, `report.md` and the lenient counts; ICAE's model files as configured; the pilot's lane script (`pilot-arm.sh`: one Oracle append_id per task and arm, because ICAE's eval removes every container of its append_id).

Set-up: clone ICAE-EVAL to `/home/user/bench/ICAE-EVAL`, run its `setup.sh` steps (only the python:3.11 and golang:1.22 images are needed), put `report/icae-*.json` in place, start `icae shim` and `python user_agent/main.py`, then run `report/pilot-arm.sh <arm> <result folder>` (pilot) or `report/stage2.sh <result folder> <SE checkout>` (stage 2). Each run mints its own Oracle append_id when `-append-id` is not given.
