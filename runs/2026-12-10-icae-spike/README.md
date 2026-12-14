# ICAE-Bench spike: bare against SE (foreign project)

## What ran

| Item | Version |
|---|---|
| Benchmark | ICAE-Bench, https://github.com/ALEX-nlp/ICAE-EVAL at `b33fe657bc813b0744def61d1fca9f5f3f9a1e9d`; PRD set `normal` (fuzzy level L1) |
| Benchmark data | zenodo records 21071802, 21076652, 21639512; images `python:3.11`, `golang:1.22` |
| SE | `7784d2c2a24bb14e7546f91351e6f79bf581726e` (tag `iteration-1`, SE 7.2.0) |
| Harness | `se/bench/icae` on branch `bench/icae-pilot` at `d110562d167dac9b07be4f4ad9e8ff1bcf0757ee` |
| Agent CLI | `claude` 2.1.341, `claude -p`, `--permission-mode bypassPermissions` |
| Model under test | `claude-opus-5-5`, default effort |
| Oracle (simulated person) | `claude-haiku-5-5`, low effort, through the harness shim; 16 questions at most |
| Critic (design score) | `claude-sonnet-5-5`, through the harness shim |
| Tools | Go (the module's version), `dockerd`, Python 3.11 or newer, `lz4`, `curl` |
| Limits | 40 USD and 100 minutes per run |

## Reproduce

Set-up (once, outside the repository). Follow "Set-up from nothing" in `se/bench/icae/README.md` at the harness commit:

```sh
mkdir -p /home/user/bench
git -C /home/user/SE fetch origin bench/icae-pilot && git -C /home/user/SE worktree add --detach /home/user/bench/harness d110562d167dac9b07be4f4ad9e8ff1bcf0757ee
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

Run (one task, two arms). At this harness commit the arm `se` is the arm `se-foreign` of the table: no Git, no `se new`.

```sh
for arm in bare se; do
  id=<a new Oracle append_id, minted as in harness/se/bench/icae/report/pilot-arm.sh at commit fa6312e>
  /home/user/bench/icae-bin run -task realcode@015 -arm $arm -append-id $id -out /home/user/bench/out/icae-spike -budget 40 -timeout 100m
done
python3 harness/se/bench/icae/report/lenient.py /home/user/bench/out/icae-spike/ledger.jsonl
```

## Results

Source: [`ledger.jsonl`](ledger.jsonl). One run per task and arm. Minutes and USD are sums; USD holds agent, Oracle and critic.

| Task | Arm | Runs | Hidden pass, strict | Hidden pass, lenient | Enhanced pass, strict | Agent tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| realcode@015 | bare | 1 | 20/20 (100%) | 20/20 (100%) | 45/50 (90%) | 494k / 13k | 3.7 | 0.63 |
| realcode@015 | se-foreign | 1 | 20/20 (100%) | 20/20 (100%) | 46/50 (92%) | 586k / 13k | 3.5 | 0.74 |
