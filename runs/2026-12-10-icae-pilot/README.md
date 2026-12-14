# ICAE-Bench pilot: bare, se and se-foreign

## What ran

| Item | Version |
|---|---|
| Benchmark | ICAE-Bench, https://github.com/ALEX-nlp/ICAE-EVAL at `b33fe657bc813b0744def61d1fca9f5f3f9a1e9d`; PRD set `normal` (fuzzy level L1) |
| Benchmark data | zenodo records 21071802, 21076652, 21639512; images `python:3.11`, `golang:1.22` |
| SE | `7784d2c2a24bb14e7546f91351e6f79bf581726e` (tag `iteration-1`, SE 7.2.0) |
| Harness | `se/bench/icae` on branch `bench/icae-pilot` at `fa6312ede8a5f5197093e98b9017e23a8c6b9195` |
| Agent CLI | `claude` 2.1.341, `claude -p`, `--permission-mode bypassPermissions` |
| Model under test | `claude-opus-5-5`, default effort |
| Oracle (simulated person) | `claude-haiku-5-5`, low effort, through the harness shim; 16 questions at most |
| Critic (design score) | `claude-sonnet-5-5`, through the harness shim |
| Tools | Go (the module's version), `dockerd`, Python 3.11 or newer, `lz4`, `curl` |
| Limits | 60 USD and 100 minutes per run; 3 person turns at most |

## Reproduce

Set-up (once, outside the repository). Follow "Set-up from nothing" in `se/bench/icae/README.md` at the harness commit:

```sh
mkdir -p /home/user/bench
git -C /home/user/SE fetch origin bench/icae-pilot && git -C /home/user/SE worktree add --detach /home/user/bench/harness fa6312ede8a5f5197093e98b9017e23a8c6b9195
cd /home/user/bench
git clone https://github.com/ALEX-nlp/ICAE-EVAL && git -C ICAE-EVAL checkout b33fe657bc813b0744def61d1fca9f5f3f9a1e9d
(cd ICAE-EVAL && python3 -m venv .venv && .venv/bin/pip install -r requirements.txt)
# data: step 3 of the harness README (zenodo records 21071802, 21076652, 21639512; images python:3.11, golang:1.22)
cp harness/se/bench/icae/report/icae-model_list.json ICAE-EVAL/model_list.json
cp harness/se/bench/icae/report/icae-user_model.json ICAE-EVAL/user_agent/user_model.json
(cd harness/se && go build -o /home/user/bench/icae-bin ./bench/icae)
git -C /home/user/SE worktree add -f /home/user/bench/se-frozen 7784d2c2a24bb14e7546f91351e6f79bf581726e
# services: step 7 of the harness README (Oracle on ports 50001-50003, shim on 127.0.0.1:50100)
```

Run (6 tasks, one lane per task, one Oracle append_id per lane):

```sh
for arm in bare se se-foreign; do harness/se/bench/icae/report/pilot-arm.sh $arm /home/user/bench/out/icae-pilot; done
python3 harness/se/bench/icae/report/lenient.py /home/user/bench/out/icae-pilot/ledger.jsonl
python3 harness/se/bench/icae/report/personcost.py /home/user/bench/out/icae-pilot/ledger.jsonl
```

## Results

Source: [`ledger.jsonl`](ledger.jsonl). One run per task and arm. Minutes and USD are sums; USD holds agent, Oracle and critic. The first 18 runs had a harness fault (one shared append_id per arm). They are not in this table; their rows are in [`ledger-harness-fault.jsonl`](ledger-harness-fault.jsonl).

| Task | Arm | Runs | Hidden pass, strict | Hidden pass, lenient | Enhanced pass, strict | Agent tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| realcode@005 | bare | 1 | 5/6 (83%) | 5/6 (83%) | 25/39 (64%) | 636k / 19k | 3.8 | 0.83 |
| realcode@005 | se | 1 | 6/6 (100%) | 6/6 (100%) | 26/39 (67%) | 486k / 11k | 3.3 | 0.57 |
| realcode@005 | se-foreign | 1 | 6/6 (100%) | 6/6 (100%) | 28/39 (72%) | 379k / 11k | 3.7 | 0.57 |
| realcode@042 | bare | 1 | 45/48 (94%) | 45/48 (94%) | 25/37 (68%) | 1.67M / 45k | 9.1 | 1.84 |
| realcode@042 | se | 1 | 47/48 (98%) | 47/48 (98%) | 31/37 (84%) | 1.34M / 39k | 8.3 | 1.59 |
| realcode@042 | se-foreign | 1 | 48/48 (100%) | 48/48 (100%) | 31/37 (84%) | 1.20M / 32k | 7.9 | 1.37 |
| realcode@064 | bare | 1 | 18/74 (24%) | 18/74 (24%) | 26/96 (27%) | 557k / 14k | 3.4 | 0.70 |
| realcode@064 | se | 1 | 25/74 (34%) | 25/74 (34%) | 34/96 (35%) | 1.10M / 31k | 6.6 | 1.36 |
| realcode@064 | se-foreign | 1 | 13/74 (18%) | 13/74 (18%) | 19/96 (20%) | 541k / 20k | 4.8 | 0.87 |
| realcode@093 | bare | 1 | 22/24 (92%) | 22/24 (92%) | 32/35 (91%) | 892k / 25k | 5.3 | 1.14 |
| realcode@093 | se | 1 | 22/24 (92%) | 22/24 (92%) | 32/35 (91%) | 1.27M / 24k | 6.2 | 1.32 |
| realcode@093 | se-foreign | 1 | 24/24 (100%) | 24/24 (100%) | 33/35 (94%) | 1.44M / 44k | 8.5 | 1.82 |
| realcode@281 | bare | 1 | 0/73 (0%) | 2/73 (3%) | 0/73 (0%) | 1.11M / 40k | 7.2 | 2.04 |
| realcode@281 | se | 1 | 0/73 (0%) | 66/73 (90%) | 0/73 (0%) | 754k / 36k | 7.3 | 1.85 |
| realcode@281 | se-foreign | 1 | 0/73 (0%) | 1/73 (1%) | 0/73 (0%) | 1.39M / 48k | 9.4 | 2.35 |
| realcode@284 | bare | 1 | 50/154 (32%) | 50/154 (32%) | 45/154 (29%) | 899k / 43k | 7.4 | 2.17 |
| realcode@284 | se | 1 | 141/154 (92%) | 141/154 (92%) | 144/154 (94%) | 1.14M / 45k | 9.0 | 2.34 |
| realcode@284 | se-foreign | 1 | 151/154 (98%) | 151/154 (98%) | 148/154 (96%) | 1.42M / 55k | 10.2 | 2.69 |
| **all** | **bare** | 6 | 140/379 (37%) | 142/379 (37%) | 153/434 (35%) | 5.77M / 185k | 36.1 | 8.72 |
| **all** | **se** | 6 | 241/379 (64%) | 307/379 (81%) | 267/434 (62%) | 6.09M / 186k | 40.7 | 9.03 |
| **all** | **se-foreign** | 6 | 242/379 (64%) | 243/379 (64%) | 259/434 (60%) | 6.37M / 211k | 44.6 | 9.66 |
