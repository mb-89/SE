# ICAE-Bench stage 2: bare against SE, 24 tasks, 3 runs

## What ran

| Item | Version |
|---|---|
| Benchmark | ICAE-Bench, https://github.com/ALEX-nlp/ICAE-EVAL at `b33fe657bc813b0744def61d1fca9f5f3f9a1e9d`; PRD set `normal` (fuzzy level L1) |
| Benchmark data | zenodo records 21071802, 21076652, 21639512; images `python:3.11`, `golang:1.22` |
| SE | `e82b02f3218adc5c8d0112ab53aa8c440def0198` (branch `concept-research`) |
| Harness | `se/bench/icae` on branch `bench/icae-pilot` at `89f00d568e8430b62779aa94891c4ed52a604df4` |
| Agent CLI | `claude` 2.1.341, `claude -p`, `--permission-mode bypassPermissions` |
| Model under test | `claude-opus-5-5`, default effort |
| Oracle (simulated person) | `claude-haiku-5-5`, low effort, through the harness shim; 16 questions at most |
| Critic (design score) | `claude-sonnet-5-5`, through the harness shim |
| Tools | Go (the module's version), `dockerd`, Python 3.11 or newer, `lz4`, `curl` |
| Limits | 60 USD and 100 minutes per run; 3 person turns at most; 6 lanes |

## Reproduce

Set-up (once, outside the repository). Follow "Set-up from nothing" in `se/bench/icae/README.md` at the harness commit:

```sh
mkdir -p /home/user/bench
git -C /home/user/SE fetch origin bench/icae-pilot && git -C /home/user/SE worktree add --detach /home/user/bench/harness 89f00d568e8430b62779aa94891c4ed52a604df4
cd /home/user/bench
git clone https://github.com/ALEX-nlp/ICAE-EVAL && git -C ICAE-EVAL checkout b33fe657bc813b0744def61d1fca9f5f3f9a1e9d
(cd ICAE-EVAL && python3 -m venv .venv && .venv/bin/pip install -r requirements.txt)
# data: step 3 of the harness README (zenodo records 21071802, 21076652, 21639512; images python:3.11, golang:1.22)
cp harness/se/bench/icae/report/icae-model_list.json ICAE-EVAL/model_list.json
cp harness/se/bench/icae/report/icae-user_model.json ICAE-EVAL/user_agent/user_model.json
(cd harness/se && go build -o /home/user/bench/icae-bin ./bench/icae)
git -C /home/user/SE worktree add -f /home/user/bench/se-e82b02f e82b02f3218adc5c8d0112ab53aa8c440def0198
# services: step 7 of the harness README (Oracle on ports 50001-50003, shim on 127.0.0.1:50100)
```

Prove the sandbox, run the gate (one se run), then the 144 jobs. The split is [`stage2-split-icae.json`](stage2-split-icae.json).

```sh
/home/user/bench/icae-bin check-sandbox -out /home/user/bench/out/sandbox.json
/home/user/bench/icae-bin run -task realcode@005 -arm se -repeat 1 -out /home/user/bench/out/icae-stage2/gate -se-src /home/user/bench/se-e82b02f -budget 60 -timeout 100m
mkdir -p /home/user/SE/bench/results && cp /home/user/SE/runs/2026-12-10-icae-stage2/stage2-split-icae.json /home/user/SE/bench/results/
harness/se/bench/icae/report/stage2.sh /home/user/bench/out/icae-stage2 /home/user/bench/se-e82b02f 6
python3 harness/se/bench/icae/report/lenient.py /home/user/bench/out/icae-stage2/ledger.jsonl
python3 harness/se/bench/icae/report/report2.py /home/user/bench/out/icae-stage2
```

## Results

Source: the run ledger (254 KB, not kept; its numbers are in this table). Minutes and USD are sums over the 3 runs. USD holds agent, Oracle and critic. Cut runs and harness-fault runs are not in the table: see [`partial-runs-cost.json`](partial-runs-cost.json) and [`ledger-harness-fault.jsonl`](ledger-harness-fault.jsonl).

| Task | Arm | Runs | Hidden pass, strict | Hidden pass, lenient | Enhanced pass, strict | Agent tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| realcode@005 (dev, small) | bare | 3 | 12/18 (67%) | 12/18 (67%) | 56/117 (48%) | 1.27M / 34k | 7.9 | 1.72 |
| realcode@005 (dev, small) | se | 3 | 18/18 (100%) | 18/18 (100%) | 74/117 (63%) | 2.19M / 50k | 12.7 | 2.61 |
| realcode@015 (dev, small) | bare | 3 | 57/60 (95%) | 57/60 (95%) | 130/150 (87%) | 1.41M / 43k | 10.4 | 2.09 |
| realcode@015 (dev, small) | se | 3 | 60/60 (100%) | 60/60 (100%) | 133/150 (89%) | 3.08M / 65k | 14.9 | 3.22 |
| realcode@041 (held_out, small) | bare | 3 | 67/87 (77%) | 67/87 (77%) | 21/33 (64%) | 1.67M / 59k | 12.2 | 2.73 |
| realcode@041 (held_out, small) | se | 3 | 42/87 (48%) | 42/87 (48%) | 13/33 (39%) | 3.23M / 79k | 17.1 | 3.73 |
| realcode@042 (dev, small) | bare | 3 | 93/144 (65%) | 111/144 (77%) | 62/111 (56%) | 3.82M / 104k | 21.1 | 4.38 |
| realcode@042 (dev, small) | se | 3 | 141/144 (98%) | 141/144 (98%) | 93/111 (84%) | 6.35M / 127k | 27.1 | 7.51 |
| realcode@050 (held_out, medium) | bare | 3 | 53/63 (84%) | 53/63 (84%) | 17/30 (57%) | 3.77M / 159k | 25.9 | 8.11 |
| realcode@050 (held_out, medium) | se | 3 | 46/63 (73%) | 46/63 (73%) | 11/30 (37%) | 6.45M / 156k | 29.3 | 6.77 |
| realcode@064 (dev, medium) | bare | 3 | 75/222 (34%) | 75/222 (34%) | 104/288 (36%) | 2.01M / 64k | 12.3 | 2.90 |
| realcode@064 (dev, medium) | se | 3 | 53/222 (24%) | 53/222 (24%) | 66/288 (23%) | 5.17M / 95k | 20.1 | 4.86 |
| realcode@078 (dev, medium) | bare | 3 | 87/96 (91%) | 87/96 (91%) | 109/156 (70%) | 3.44M / 137k | 25.4 | 5.69 |
| realcode@078 (dev, medium) | se | 3 | 82/96 (85%) | 82/96 (85%) | 102/156 (65%) | 6.54M / 158k | 29.8 | 7.14 |
| realcode@093 (dev, medium) | bare | 3 | 69/72 (96%) | 69/72 (96%) | 100/105 (95%) | 2.23M / 68k | 14.1 | 3.15 |
| realcode@093 (dev, medium) | se | 3 | 68/72 (94%) | 68/72 (94%) | 97/105 (92%) | 3.45M / 83k | 18.1 | 4.10 |
| realcode@098 (held_out, medium) | bare | 3 | 303/306 (99%) | 303/306 (99%) | 243/255 (95%) | 2.27M / 61k | 14.3 | 3.08 |
| realcode@098 (held_out, medium) | se | 3 | 303/306 (99%) | 303/306 (99%) | 242/255 (95%) | 3.99M / 89k | 20.0 | 4.49 |
| realcode@129 (held_out, medium) | bare | 3 | 101/138 (73%) | 101/138 (73%) | 17/45 (38%) | 3.00M / 111k | 21.9 | 4.61 |
| realcode@129 (held_out, medium) | se | 3 | 71/138 (51%) | 71/138 (51%) | 15/45 (33%) | 4.58M / 135k | 24.7 | 5.51 |
| realcode@133 (held_out, medium) | bare | 3 | 300/312 (96%) | 300/312 (96%) | 237/276 (86%) | 3.50M / 109k | 20.4 | 4.80 |
| realcode@133 (held_out, medium) | se | 3 | 266/312 (85%) | 266/312 (85%) | 219/276 (79%) | 4.84M / 116k | 22.9 | 5.37 |
| realcode@152 (dev, medium) | bare | 3 | 121/192 (63%) | 121/192 (63%) | 134/228 (59%) | 3.22M / 123k | 22.3 | 5.15 |
| realcode@152 (dev, medium) | se | 3 | 139/192 (72%) | 139/192 (72%) | 159/228 (70%) | 6.22M / 159k | 32.3 | 7.46 |
| realcode@154 (held_out, medium) | bare | 3 | 69/69 (100%) | 69/69 (100%) | 64/87 (74%) | 2.28M / 77k | 16.2 | 5.64 |
| realcode@154 (held_out, medium) | se | 3 | 69/69 (100%) | 69/69 (100%) | 64/87 (74%) | 6.02M / 106k | 25.4 | 8.01 |
| realcode@198 (dev, medium) | bare | 3 | 52/66 (79%) | 52/66 (79%) | 65/87 (75%) | 1.87M / 76k | 13.6 | 3.54 |
| realcode@198 (dev, medium) | se | 3 | 49/66 (74%) | 49/66 (74%) | 64/87 (74%) | 3.71M / 93k | 16.6 | 4.53 |
| realcode@227 (held_out, medium) | bare | 3 | 27/66 (41%) | 27/66 (41%) | 54/132 (41%) | 1.82M / 52k | 10.6 | 2.78 |
| realcode@227 (held_out, medium) | se | 3 | 30/66 (45%) | 30/66 (45%) | 64/132 (48%) | 2.60M / 74k | 14.4 | 3.53 |
| realcode@281 (dev, large) | bare | 3 | 59/219 (27%) | 162/219 (74%) | 49/219 (22%) | 3.62M / 132k | 22.6 | 6.59 |
| realcode@281 (dev, large) | se | 3 | 0/219 (0%) | 173/219 (79%) | 0/219 (0%) | 6.02M / 161k | 28.8 | 8.22 |
| realcode@284 (dev, large) | bare | 3 | 439/462 (95%) | 439/462 (95%) | 442/462 (96%) | 3.92M / 133k | 26.3 | 7.17 |
| realcode@284 (dev, large) | se | 3 | 436/462 (94%) | 436/462 (94%) | 432/462 (94%) | 8.68M / 171k | 33.7 | 9.88 |
| realcode@315 (held_out, large) | bare | 3 | 87/114 (76%) | 87/114 (76%) | 127/183 (69%) | 3.05M / 102k | 19.3 | 5.30 |
| realcode@315 (held_out, large) | se | 3 | 88/114 (77%) | 88/114 (77%) | 126/183 (69%) | 5.73M / 117k | 27.1 | 7.05 |
| realcode@317 (held_out, large) | bare | 3 | 112/180 (62%) | 112/180 (62%) | 204/303 (67%) | 1.70M / 70k | 12.5 | 3.60 |
| realcode@317 (held_out, large) | se | 3 | 140/180 (78%) | 140/180 (78%) | 257/303 (85%) | 4.84M / 98k | 22.1 | 5.94 |
| realcode@319 (dev, large) | bare | 3 | 28/42 (67%) | 28/42 (67%) | 52/72 (72%) | 1.60M / 55k | 10.1 | 3.28 |
| realcode@319 (dev, large) | se | 3 | 29/42 (69%) | 29/42 (69%) | 46/72 (64%) | 3.89M / 83k | 17.4 | 4.94 |
| realcode@373 (held_out, large) | bare | 3 | 79/165 (48%) | 79/165 (48%) | 95/177 (54%) | 23.25M / 397k | 59.4 | 19.10 |
| realcode@373 (held_out, large) | se | 3 | 72/165 (44%) | 72/165 (44%) | 90/177 (51%) | 14.54M / 379k | 58.1 | 16.41 |
| realcode@405 (held_out, large) | bare | 3 | 69/69 (100%) | 69/69 (100%) | 47/57 (82%) | 1.13M / 31k | 6.8 | 3.14 |
| realcode@405 (held_out, large) | se | 3 | 69/69 (100%) | 69/69 (100%) | 48/57 (84%) | 1.98M / 41k | 9.1 | 3.56 |
| realcode@451 (held_out, large) | bare | 3 | 0/591 (0%) | 479/591 (81%) | 0/549 (0%) | 6.23M / 241k | 40.3 | 10.10 |
| realcode@451 (held_out, large) | se | 3 | 0/591 (0%) | 449/591 (76%) | 0/549 (0%) | 8.57M / 210k | 39.2 | 12.76 |
| realcode@478 (dev, large) | bare | 3 | 854/2439 (35%) | 854/2439 (35%) | 89/264 (34%) | 1.83M / 70k | 13.1 | 10.85 |
| realcode@478 (dev, large) | se | 3 | 681/2439 (28%) | 681/2439 (28%) | 65/264 (25%) | 5.08M / 111k | 21.1 | 12.71 |
| **all** | **bare** | 72 | 3213/6192 (52%) | 3813/6192 (62%) | 2518/4386 (57%) | 83.91M / 2.51M | 458.8 | 129.49 |
| **all** | **se** | 72 | 2952/6192 (48%) | 3574/6192 (58%) | 2480/4386 (57%) | 127.75M / 2.96M | 581.9 | 160.32 |

Gate run (not one of the 3 runs; source [`gate/ledger.jsonl`](gate/ledger.jsonl)):

| Task | Arm | Runs | Hidden pass, strict | Hidden pass, lenient | Enhanced pass, strict | Agent tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| realcode@005 | se | 1 | 6/6 (100%) | not kept | 23/39 (59%) | 908k / 16k | 3.2 | 0.81 |
