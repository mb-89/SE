# se/bench/icae: ICAE-Bench adapter (pilot and stage 2)

Pilot code of 10 and 11 Dec 2026. Results: `bench/results/2026-12-10-icae-spike`, `-pilot`, `-stage2` (with `gate/`), and the split `bench/results/stage2-split-icae.json`. Landed on branch `bench-results` by the bench manager.

The adapter runs ICAE-Bench (https://github.com/ALEX-nlp/ICAE-EVAL, Apache 2.0 by its README, commit `b33fe657bc813b0744def61d1fca9f5f3f9a1e9d`) with Claude Code as `claude -p`, in two arms: `bare` and `se` (SE installed by `RUNME setup install`, `--agent se`). ICAE's own runner (Claude Agent SDK) cannot start `--agent se` and replaces Claude Code's system prompt, so the adapter runs the agent itself and keeps ICAE's PRDs, Oracle, containers and evaluation.

## Files

| File | What it does |
|---|---|
| `main.go` | Subcommands: `run`, `shim`, `check-sandbox`; debug: `steps`, `docker-filter`. |
| `run.go` | `icae run`: one task, one arm, one run. Steps: fresh HOME (with a Git identity); for se, `RUNME setup install`; ICAE's PRD and container (`glue.py`, embedded); workspace set-up; the agent loop; Git and SE files moved out; ICAE's evaluation; one line in `ledger.jsonl`. |
| `glue.py` | Calls ICAE's Python harness: `prepare` (settings, PRD, container) and `finish` (run record). |
| `sandbox.go` | The agent's sandbox and Docker socket filter (below). |
| `check.go` | `icae check-sandbox`: 20 probes that prove the sandbox and the filter. |
| `steps.go` | `se_steps`: per SE step, minutes and tokens, from `.se/step.log` and from the transcript. |
| `shim.go` | `icae shim`: a localhost Messages API for ICAE's Oracle and critic; each call is one `claude -p` with no tools. |
| `report/stage2.sh` | Stage 2 driver: 144 jobs, 6 lanes, restart-safe. |
| `report/pilot-arm.sh` | Pilot driver: 6 tasks of one arm. |
| `report/*.py` | Run records and reports (below). |
| `report/icae-*.json` | ICAE's model files as configured (copy into the ICAE checkout). |

## Set-up from nothing

Everything below lives outside the repository, in `/home/user/bench/` (the paths are defaults of the adapter's flags).

1. Tools: Go (the module's version), Docker, Python 3.11 or newer, `lz4`, Claude Code (2.1.341 was used), curl. Start Docker with `dockerd &` when `/var/run/docker.sock` is missing.
2. ICAE:
   ```
   mkdir -p /home/user/bench && cd /home/user/bench
   git clone https://github.com/ALEX-nlp/ICAE-EVAL && cd ICAE-EVAL && git checkout b33fe657bc813b0744def61d1fca9f5f3f9a1e9d
   python3 -m venv .venv && .venv/bin/pip install -r requirements.txt
   ```
3. Data (Zenodo; this is what ICAE's `download_scaffold.sh` does, limited to Python and Go):
   ```
   mkdir -p docker_lang_official
   for im in python:3.11 golang:1.22; do docker pull $im; docker save -o docker_lang_official/$(echo $im | tr '/:' '_').tar $im; done
   curl -fL -o realcode_repos.tar.lz4  'https://zenodo.org/records/21071802/files/realcode_repos.tar.lz4?download=1'   # 1.4 GB
   curl -fL -o rcb_tests_repos.tar.gz  'https://zenodo.org/records/21076652/files/rcb_tests_repos.tar.gz?download=1'
   curl -fL -o icae_prd_bundle.tar.gz  'https://zenodo.org/records/21639512/files/icae_prd_bundle.tar.gz?download=1'
   tar -xzf rcb_tests_repos.tar.gz; tar -xzf icae_prd_bundle.tar.gz; lz4 -dc realcode_repos.tar.lz4 | tar -xf -
   ```
4. Models: copy `report/icae-model_list.json` to `ICAE-EVAL/model_list.json` and `report/icae-user_model.json` to `ICAE-EVAL/user_agent/user_model.json`. They point the Oracle (`Haiku-5.5` = claude-haiku-5-5, low effort) and the critic (`Sonnet-5.5` = claude-sonnet-5-5) at the shim on `127.0.0.1:50100`. The tested model (claude-opus-5-5) is a flag of `icae run`.
5. Build: `cd se && go build -o /home/user/bench/icae-bin ./bench/icae`.
6. SE under test: a worktree at the commit, for example `git worktree add -f /home/user/bench/se-e82b02f e82b02f3218adc5c8d0112ab53aa8c440def0198` (stage 2). Each se run installs from it into a fresh HOME: `RUNME setup install --git-name bench --git-email bench@example.invalid </dev/null`.
7. Services (the stage 2 driver starts them itself when they are down):
   ```
   cd /home/user/bench/ICAE-EVAL && nohup .venv/bin/python user_agent/main.py >> /home/user/bench/run/oracle.log 2>&1 &     # ports 50001-50003
   nohup /home/user/bench/icae-bin shim -addr 127.0.0.1:50100 -log /home/user/bench/run/shim-calls.jsonl -home /home/user/bench/homes/shim >> /home/user/bench/run/shim.log 2>&1 &
   ```
   Direct API calls return 401 in the cloud container; only Claude Code reaches the model. The shim is that route. It logs every call (role, model, tokens, USD, the question's SHA-1, the critic's task) to `shim-calls.jsonl`; the runner charges the calls to runs from it.
8. Prove the sandbox: `/home/user/bench/icae-bin check-sandbox -out <file>.json` (needs Docker, the Oracle and the model; costs one Haiku call).

## Running

One run (the gate of stage 2 was this, with `-out <folder>/gate`):
```
/home/user/bench/icae-bin run -task realcode@005 -arm se -repeat 1 -out <result folder> -se-src /home/user/bench/se-e82b02f -budget 60 -timeout 100m
```
Arms: `bare`, `se` (Git repository with the start files committed, then `se new` outside the agent, before the first turn), `se-foreign` (pilot only: no Git, no SE project). Without `-append-id`, each run mints its own Oracle append_id: ICAE's `orchestrator eval` removes every container of its append_id, so runs must never share one (the pilot's harness fault).

Stage 2 (24 tasks of the split × 2 arms × 3 runs = 144 jobs):
```
/home/user/SE/se/bench/icae/report/stage2.sh /home/user/SE/bench/results/<date>-icae-stage2 /home/user/bench/se-<commit> 6
```
The driver is restart-safe: it skips a job when `ledger.jsonl` has its row (it reads the ledger as JSON; a text match failed once because a script had re-serialized the ledger), and before each job it starts Docker, the Oracle and the shim when they are down, one lane at a time under a lock (parallel `dockerd` starts collide on stale pid files; it removes them first). Start it again after a machine restart; it runs only the missing jobs. A started run deletes its own old transcript, so never start a finished run again.

## Isolation

- Per run: its own HOME (`/home/user/bench/homes/<task>-<arm>-r<n>`), `/tmp`, workspace (ICAE's `results/<append_id>/<task>`), container and Oracle append_id.
- Sandbox (`sandbox.go`): `claude` and all its tools run in their own mount and PID namespaces (`unshare`). They see their workspace, HOME and `/tmp`; `/home/user` (the benchmark data, SE's checkouts, other runs), `/root` (this session's files; only the proxy CA in `/root/.ccr` stays), `/run` and `/var/lib/docker` are empty tmpfs; other processes are not visible. Network is unchanged (model proxy, Oracle on 127.0.0.1:50002).
- Docker filter: the agent's `/run/docker.sock` is a filter for its own container: ping, version, inspect, exec and cp pass; `docker run`, `ps`, `images` and everything else get 403. Each request is logged (`logs/*-docker.log`, ledger field `docker_denied`). This is a deviation from ICAE's set-up, which gives the agent the full socket; both arms have it.
- Evaluation: before ICAE's evaluation and the critic, `.git`, `.gitignore`, `se.toml`, `.se/`, `docs/` and SE's chapter folders (`ch<N>/`) move out of the tree (unless they were start files), into `<out>/se-files/<run>/`. One evaluation runs at a time (a file lock), so the critic's calls are charged to one run by their time window.

## Ledgers and reports

- `icae run` writes one line per run to `<out>/ledger.jsonl`: the brief's fields plus strict and lenient pass counts, `person_words` (all words of the Oracle's answers and stub answers), `person_turn_words`, `person_usd`/`person_tokens`, `critic_usd`/`critic_tokens`, `total_usd`, `append_id`, `docker_denied`, `permission_denials`, `se_refusals` (lines "refused:" or "critical:" in tool results and hook output), `se_steps` (`from_step_log`: SE's `.se/step.log`; `from_transcript`: windows between `se checkpoint` commits, tokens from the stream's `message_start` and `message_delta` events; the parts sum to Claude Code's totals). Agent USD is Claude Code's `total_cost_usd` (for a resumed session it is the session total so far).
- Transcripts: `<out>/transcripts/<run>.jsonl` (stream-json; text deltas dropped) with `<run>.jsonl.times` (arrival time per line, Unix ms).
- `report/lenient.py <ledger>`: adds `hidden_pass_lenient` and `enhanced_pass_lenient` (one trailing newline ignored) from ICAE's captured outputs.
- `report/personcost.py <ledger>...`: charges Oracle calls one to one (question SHA-1 and nearest start time).
- `report/report2.py <folder>`: stage 2 `report.md` (macro and micro per bin and half, realcode@478 apart, other measures, SE steps, per task, cost); it appends `<folder>/report-extra.md`.
- `report/sescan.py <folder>`: SE findings in the se transcripts (refusal kinds, the .gitignore refusal, plain-git commits of SE files, Docker denials).
- `report/watch.py`: status while stage 2 runs (rows, failed exits, lost containers, `critical:` lines, denials, runs without SE steps, cost so far).
- `report/runjson.py`, `report.py`, `personwords.py`: the pilot's run record, report and person-words fix.

## Known faults and limits

- The cloud machine restarts without warning; background processes die. Start the services and the driver again (see Running).
- ICAE's eval removes all containers of its append_id: one append_id per run (fixed).
- `total_cost_usd` of a resumed session is cumulative: take the last value, not the sum (fixed).
- One argument may not pass 128 KB: the shim passes prompts on stdin and the system prompt as a file (fixed).
- A text match on the ledger broke after a re-serialization: the driver reads JSON now (fixed). Scripts that rewrite `ledger.jsonl` write sorted keys with `", "` separators.
- ICAE compares stdout byte for byte; a trailing newline fails every case of a task (realcode@281). The lenient count is ours.
- The Oracle sees its earlier turns as a transcript in one prompt (the shim cannot pass assistant turns to `claude -p`); the critic's forced tool call becomes `--json-schema`.
- Claude Code's own permission check refuses some scripts (an `rm` it cannot check), in both arms (`permission_denials`).
- SE's `.se/step.log` has one line per agent turn; a headless run is one turn, so per-step figures come from the transcript.
- Partial runs (cut off or killed) have no ledger row; their agent cost is estimated from their transcripts at list price (`partial-runs-cost.json`).
