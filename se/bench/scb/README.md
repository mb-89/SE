# se/bench/scb: SlopCodeBench adapter and harness

Benchmark code for SlopCodeBench (SCB), 10 to 11 Dec 2026: spike, pilot, diagnostic se-process, stage 2.
Results: `bench/results/2026-12-10-slopcodebench-*` and `bench/results/2026-12-11-slopcodebench-stage2/`.
Brief: `ch8/bench-brief.md`. Plan: `ch8/benchmark-proposal.md` (part 1).

All paths below are the ones the runs used. The cloud container is gone after the session, so a new run starts with "Set-up".

## Files

### The adapter (Go)

- `main.go`: the program `scb`. SCB's agent integration runs it in place of `claude`, with the same arguments.
  - It runs `claude -p` with stream-json output. When a turn ends without the done marker (`SCB-DONE`), a stub person answers "Your call. Decide, and note your decision." The adapter then resumes the session with `--resume`.
  - It stops at the done marker, the budget (USD), the cap of stub answers or the time limit.
  - The se arm first runs `RUNME setup install` from the SE copy, then starts each turn with `--agent se`.
  - Before the first turn it can make the workspace a Git repository with one commit (`SCB_GIT_INIT`), and run `se new` in the se arm (`SCB_SE_NEW`).
  - Each turn's own result event is renamed `adapter_turn_result`. One final `result` event carries the sums.
  - Settings come from environment variables. The list is in the comment at the top of `main.go`.
- `lane-claude.sh`: runs `claude` in the job's own view of the file system (see "Isolation").

### The harness (Python, `harness/`)

- `scb_adapter/__init__.py`, `scb_adapter/docker.j2`: the SCB agent integration (`type: scb_adapter`). It is SCB's Claude Code agent with `scb` as the program. The agent runs on the host, not in a container (see "Known faults and limits"). The config fields are in the class `ScbAdapterConfig`.
- `run_scb.py`: the launcher. It copies `scb_adapter` into the SCB checkout and registers it. It also replaces SCB's image build: images are built on the host network with the proxy's CA bundle. Then it calls `slop-code`.
- `configs/`:
  - `agent-bare.yaml`, `agent-se.yaml`, `agent-se-process.yaml`: the arms.
  - `env-host.yaml`: the evaluation environment (python3.12 uv image, host network, CA variables).
  - `opus-5.5.yaml`: model and list prices. Copy it to `configs/models/` of the SCB checkout.
  - `just-solve-done.jinja`: SCB's just-solve prompt plus the done-marker line.
  - `just-solve-process.jinja`: the prompt of the diagnostic arm.
- `stage2.py`: the stage 2 driver (lanes, jobs, isolation). See "Stage 2".
- Measures:
  - `measure.py`: one ledger line per checkpoint and arm (brief fields, cost, tokens, turns, stub answers).
  - `regressions.py`: new, carried and never-passed regressions from SCB's per-test results.
  - `se_steps.py`: SE steps, SE calls and refusals, and SE's share of minutes and tokens, from `.se/op.log` and the session logs.
  - `open_items.py`: where SE's known open items show (green start but steps walked again, owner refusals, `se trace` refusals).
  - `verbosity_parts.py`: SCB's verbosity split into scb-check's rules.
  - `quality_program_only.py`: erosion and verbosity without test files, plus test LOC and test functions.
  - `cost_check.py`: compares the ledger's cost with Claude Code's session logs.
- Checks:
  - `check_lanes.py`: what concurrent jobs shared (problem, folders, ports, harness venv on PATH).
  - `scan_paths.py`: tool calls that name a path outside the job, or search the whole disk.
  - `gate_check.py`: the bench manager's four gate conditions.
- Ledgers and reports:
  - `report.py`: numbers part of the pilot's report.md.
  - `stage2_ledger.py`: the stage 2 ledger. It runs `measure.py`, `regressions.py` and `se_steps.py` per job, and adds the fields `isolation`, `adapter_version` and `claude_processes`, plus cost estimates.
  - `stage2_report.py`: numbers part of stage 2's report.md.
  - `stage2_results.py`: builds a stage 2 results folder. It writes `ledger.jsonl`, `ledger-harness-fault.jsonl`, `lane_check.json`, `scan_paths.json`, `open_items.jsonl`, `costs.json` and `report-numbers.md`.

## Set-up from nothing

Tools in the container: Go, Docker (`dockerd`), `uv`, Python 3, Claude Code 2.1.341, `unshare` (util-linux). The session's proxy CA is at `/root/.ccr/ca-bundle.crt`.

1. Benchmark checkouts, outside the repository:

   ```sh
   mkdir -p /home/user/bench && cd /home/user/bench
   git clone https://github.com/SprocketLab/slop-code-bench && git -C slop-code-bench checkout de70a479acce7b565d2d0c772f48d7c881c15510
   git clone https://github.com/gabeorlanski/scb-problems && git -C scb-problems checkout 9cd9ca3a51c3d3e2a99d2488a25baf73a2204451
   cd slop-code-bench && uv sync
   cp /home/user/SE/se/bench/scb/harness/configs/opus-5.5.yaml configs/models/
   ```

   Read the harness code before you run it (brief rule).
2. SE copies (Git worktrees of this repository):
   - Pilot and diagnostic: tag `iteration-1` = 7784d2c at `/home/user/bench/se-frozen`, with prebuilt `bin/runme` and `bin/se`:

     ```sh
     git -C /home/user/SE worktree add --detach /home/user/bench/se-frozen 7784d2c2a24bb14e7546f91351e6f79bf581726e
     cd /home/user/bench/se-frozen/se && CGO_ENABLED=0 GOTOOLCHAIN=auto go build -buildvcs=false -o ../bin/ ./cmd/runme ./cmd/se
     ```

   - Stage 2: e82b02f3218adc5c8d0112ab53aa8c440def0198 (branch concept-research) at `/home/user/bench/se-stage2`. Its `RUNME setup install --git-name --git-email` works headless and puts `~/.se/bin` on the agent's PATH.
3. The adapter program. Adapter 1 is the state before commit 0638d9e; adapter 2 is 0638d9e and later:

   ```sh
   cd /home/user/SE/se
   git worktree add --detach /tmp/scb-v1 0638d9e~1 && (cd /tmp/scb-v1/se && CGO_ENABLED=0 go build -o /home/user/bench/bin/scb ./bench/scb)
   CGO_ENABLED=0 go build -o /home/user/bench/bin-v2/scb ./bench/scb
   ```

   The agent configs name the folder with `adapter_dir`.
4. Docker: start `dockerd` once, detached: `setsid nohup dockerd > /tmp/dockerd.log 2>&1 < /dev/null &`, then wait for `docker info`.
   - `run_scb.py` builds SCB's images on the host network and adds the proxy CA in the first layer. It also sets `NODE_EXTRA_CA_CERTS`.
   - `env-host.yaml` sets `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`, `PIP_CERT` and `UV_NATIVE_TLS` for the evaluation.
   - `stage2.py` starts `dockerd` itself when it is down. A lock (`DOCKER_LOCK`) lets only one lane start it: four parallel starts all failed once.
5. Every SCB command runs from the SCB checkout, with these variables:

   ```sh
   cd /home/user/bench/slop-code-bench
   export SCBENCH_PROBLEMS_PATH=/home/user/bench/scb-problems SCB_DUMMY=unused SCB_BUILD_LOG=/home/user/bench/runs/build.log
   C=/home/user/SE/se/bench/scb/harness/configs
   ```

## How to start the runs

- **Pilot** (4 problems, arms bare and se in parallel, SE 7784d2c):

  ```sh
  for arm in bare se; do (uv run python /home/user/SE/se/bench/scb/harness/run_scb.py run --agent $C/agent-$arm.yaml \
    --environment $C/env-host.yaml --prompt $C/just-solve-done.jinja --model anthropic/opus-5.5 -key SCB_DUMMY \
    --problem file_backup --problem execution_server --problem database_migration --problem eve_route_planner \
    -n 2 --no-live-progress save_dir=/home/user/bench/runs/pilot-$arm > /home/user/bench/runs/pilot-$arm.log 2>&1 &); done
  ```

  Ledger: `python3 harness/measure.py <ledger.jsonl> bare=<run dir> se=<run dir>`. Numbers: `python3 harness/report.py <ledger.jsonl>`.
- **Diagnostic se-process** (file_backup, SE's process switched on):

  ```sh
  uv run python /home/user/SE/se/bench/scb/harness/run_scb.py run --agent $C/agent-se-process.yaml --environment $C/env-host.yaml \
    --prompt $C/just-solve-process.jinja --model anthropic/opus-5.5 -key SCB_DUMMY --problem file_backup -n 1 \
    --no-live-progress save_dir=/home/user/bench/runs/diag-se-process
  ```

- **Stage 2**: run the driver from `harness/` with the system Python, detached. It calls `uv run` in the SCB checkout itself.

  ```sh
  cd /home/user/SE/se/bench/scb/harness
  setsid nohup python3 stage2.py --out /home/user/bench/stage2 --se-dir /home/user/bench/se-stage2 --lanes 4 \
    --adapter2-problems circuit_eval,dynamic_buffer >> /home/user/bench/stage2/stage2.out 2>&1 < /dev/null &
  ```

  - Problems come from `bench/results/stage2-split-scb.json` (key `stage2`: dev plus held_out), or from `--problems a,b`. Use `--arms` and `--runs` to choose arms and runs.
  - One job is one arm, one run and one problem, saved under `<out>/<arm>/run<k>/<problem>/`. A finished job writes `DONE`; a restart skips done jobs. `<out>/jobs.jsonl` and `<out>/driver.log` record each job.
  - Each job runs in its own session and process group (`start_new_session`). To stop one job, stop its process group only.
  - Never are two jobs of the same problem in lanes at the same time, because agents use the same ports. `--allow-same-problem` turns this off; use it only for problems with no network ports.
  - `--skip arm-rK-problem,...` leaves jobs out, for example a job that is still running under an earlier driver.
  - `--lane-offset N` numbers the lanes from N+1, so a second driver gets new lane folders.
  - `--adapter-dir` and `--adapter2-dir` name the adapter folders. `--adapter2-problems` lists the problems that run on adapter 2. `--dry-run` only lists the jobs.
  - Gate (one se job, then the check):

    ```sh
    python3 stage2.py --out /home/user/bench/stage2-gate2 --se-dir /home/user/bench/se-stage2 --problems file_backup --arms se --runs 1 --lanes 1
    python3 stage2_ledger.py /home/user/bench/stage2-gate2 /home/user/bench/stage2-gate2/gate-ledger.jsonl
    python3 gate_check.py /home/user/bench/stage2-gate2 /home/user/bench/stage2-gate2/gate-ledger.jsonl
    ```

  - Results folder: `python3 stage2_results.py <dest>` reads `/home/user/bench/stage2`, `stage2-fault` and `stage2-lost`. `run.json`, `findings.md` and the text of `report.md` are written by hand.
  - Checks after the run:
    - `python3 cost_check.py /home/user/bench/stage2 <dest>/ledger.jsonl`
    - `uvx --from scb-check==0.1.3 python quality_program_only.py <dest>/ledger.jsonl /home/user/bench/stage2 <dest>/analysis/quality-program-only.jsonl`

## Isolation (stage 2)

`lane-claude.sh` replaces `claude` (`SCB_CLAUDE`) when the agent config sets `lane_tmp`. It runs claude in a private mount namespace (`unshare --mount`):

- The lane's folder is bound over `/tmp`.
- `/home/user` is covered with an empty tmpfs. It holds the SE repository, the problems with their hidden tests, the harness and the other jobs.
- `/root/.claude`, `/root/.cache` and `/root/.config` are covered too. They hold the host session's files and logs.
- `/var/lib/docker` is covered. It holds the evaluation containers, which hold the hidden tests.
- `/run/docker.sock` and `/var/run/docker.sock` are covered with `/dev/null`.
- Only the job's workspace and HOME are bound back, at their own paths.

So the workspace and HOME must not be under `/tmp`; the driver puts them under `<out>/lanes/lane<n>/`. The job's HOME is kept, with Claude Code's session logs, for the measures.

History: the first fix covered `/home/user` and `/root/.claude` only. The rest came at 2026-12-10T21:57:02Z (ledger field `isolation`).

How to check:
- `scan_paths.py <out>` lists every tool call that names a path outside the job's workspace and HOME, a Docker command, or a whole-disk search, per arm.
- `check_lanes.py <out>` shows what concurrent jobs shared, and whether the harness venv was on the agent's PATH.
- `gate_check.py` makes condition 4 of the gate from `scan_paths.py`.

## Adapter 1 and adapter 2

- **Adapter 1** stops claude's process group 10 s after each result. That also stops background tasks the agent started (for example a long test run). An agent that ended a turn to wait for one then got a stub answer. This was a systematic fault in circuit_eval and dynamic_buffer.
- **Adapter 2** (`adapterVersion = "2"`) tracks the agent's background tasks (`task_started`, `task_notification`). It does not stop claude while one is open, and it stops claude 120 s after the last one ends. claude continues by itself after the task notification.
  - Its own time limit does not apply while a task is open. So SCB's per-call `timeout` (2700 s) can fire first.
  - The final result names the version (`adapter_version`, `background_waits`).
- Stage 2 used adapter 2 for circuit_eval and dynamic_buffer, and adapter 1 for the other 10 problems.

## Ledgers and cost

- `usd` is claude's own `total_cost_usd`.
- Where a checkpoint has more than one claude process (`claude_processes` > 1), `stage2_ledger.py` takes cost and tokens from the session logs. The reported values stay in `usd_reported` and `tokens_reported`.
- A turn cut by the time limit reports no cost. `usd_unreported_estimate` gives it from the session logs at list prices.
- The results folder also holds `run-data.tar.gz`: snapshots, SCB evaluation results and logs of the counted runs, so the ledger can be made again without the container. The session logs were not kept (80 MB).
- `costs.json` splits the cost into counted, faulted (adapter-1 runs that were replaced), lost (cut jobs, at least) and estimates.

## Known faults and limits

- **scb-check and U+2028 or U+2029:** scb-check 0.1.3 splits a file with `str.splitlines()` before it tokenizes it. A string literal that holds U+2028, U+2029, U+0085 or U+001C to U+001E then makes it fail. SCB stores no erosion or verbosity for that checkpoint (18 bare checkpoints in stage 2). `quality_program_only.py` analyses an escaped copy and flags the row.
- **Resumed claude counts cost twice:** a resumed claude process (SCB's `--continue` retry, or the adapter's `--resume`) can report the earlier processes' cost again in `total_cost_usd`. In stage 2 this added about $15 in 3 checkpoints before the ledger fix. Check with `cost_check.py`.
- **Orphan processes:** the harness does not stop processes that the agent detaches with `setsid`. Examples: a background shell ran 3 h, and two `hmock.py` mock servers ran 5 h. After each run, look for processes under `<out>/lanes/` and stop them.
- **Token expiry:** the session's OAuth token expired once during stage 2. All running jobs got HTTP 401 within the same 2 minutes. SCB retried each call with `--continue` and the work went on in the same session. Each such checkpoint has 2 adapter runs (field `adapter_runs`).
- **SCB retries:** when the adapter exits with an error or SCB's timeout fires, SCB runs the adapter again with `--continue` and "Continue from where you left off."
- **The agent runs on the host:** no credential reaches a container in this cloud session, so the agent cannot run in SCB's container. Evaluation runs in Docker.
- **Permission mode:** claude refuses `bypassPermissions` as root. The configs use `acceptEdits` with a list of allowed tools.
- **Container restart:** a restart of the cloud container stops `dockerd` and all jobs. Start the driver again: it skips done jobs. Move the folders of cut jobs away first (stage 2 used `stage2-lost`).
