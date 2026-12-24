# What the owner alone can let go, to make the files smaller

Each line names a record that stays, its size, and the question. No answer is needed before the end of the overhaul.

| What stays | KB | The question |
|---|---|---|
| `prelim/overhaul-2` | 445 | These are the pages, briefs and scripts of this overhaul. May the folder go when the overhaul is closed? |
| `.flow/flow.html` | 1,548 | A copy of the flow tool, so that a new clone starts with no network. Shall it stay? |
| `ch6/i2/trace65.json` | 133 | `trace.py` makes it, but the flow tool reads it from Git. It can go after a change in the flow tool. |
| `ch7/i2/research` | 98 | The plan to halve the code (RD1), which you hold until the end of the iteration. Does the overhaul replace it? |
| `prelim/plan.yaml`, `prelim/reuse.yaml` | 49 | The first plan and what it reuses. `ch6/i2/packages.yaml` replaced the plan, but step 6.4 still names it as its input. May both go? |
| `ch6/i2/packages.yaml` | 105 | The cut of the packages. The issues hold the plan now, but two tests and the green points read it. Its tables in `packages.md`, 51 KB, tell `se check --trace` which package serves a requirement. May that go? |
| `ch8/chapter8.md`, `ch8/review-cr9.md` | 34 | Records of iteration 1. `backlog.md` names one open point in each. Move the two points into `backlog.md`, and let the records go? |
| `ch7/board-retirement.md` | 9 | It asks for your decision on 9 views of the old board. |
| `ch5/i2/hub-faults.md` | 9 | It asks you whether a dangerous act may pass when the sentinel gives no answer. |
| `prelim/sentinel` | 13 | The design of one sentinel for every rule, with your words. It is built, but provisional. May the design go when you accept it? |
| `ch7/i2/packages/ER1.md`, `MOD1.12.md`, `prelim/design-input/TF2.md` | 11 | Their issues, #2719, #2760 and #2936, are open, and `se check --trace` names the records. May the records go when the issues close? |
| `ch6/i2/consistency.md`, `ch4/i2/open-questions.md` | 18 | Your decision records cite the findings and the questions in them by number. They stay as long as those records do. |
| `tools/prune-branches.sh`, `tools/prune-branches.ps1` | 6 | Nothing names them, and a workflow cleans the branches. Do you still run them by hand? |
