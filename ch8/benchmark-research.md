# Benchmark research: SE against a bare agent

Research and design only. No agent ran against a real model for this note, and no product code changed.

The question: SE in its current state against a bare agent. At which point does SE win, if at all? The task builds a product first, then improves it with several change requests (CRs) on the same code.

## 1. Our own benchmark ideas

| Idea | Where | What it says |
|---|---|---|
| Q1, the speed requirement | [book/ch3.md](https://github.com/mb-89/SE/blob/543b5fc2/book/ch3.md) Q1, I1, A2; [book/ch1.md](https://github.com/mb-89/SE/blob/543b5fc2/book/ch1.md) Speed | SE should finish "the benchmark problem" in at most 80% of a plain agent's time, at equal quality. I1: no benchmark problem exists yet. A2: a plain agent is assumed to be a fair baseline. |
| Two benchmarks | [gate-reviews/gate5-answers.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate5-answers.md) point 2 | An overhead benchmark with no agent (time per hook, checkpoint, check), on each change. An end-to-end benchmark with an agent: one reference task with and without SE, a few repeats, only at gates and releases. |
| Owner E9 | [gate-reviews/gate6-answers.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate6-answers.md) point 11 | `se bench` (overhead) and `se bench --agent` (the reference task) belong to E9 Learning, contract C31. |
| Cadence | [changes/CR-11.md](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-11.md) K11; [changes/CR-13.md](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-13.md) #37; [ch7/method7.md](https://github.com/mb-89/SE/blob/543b5fc2/ch7/method7.md) | The benchmark runs at each overhaul (F25), not at gates. The overhaul report adds the benchmark line. |
| Test for Q1 | chapter 5 Q1 row | Run the benchmark problem N times with and without SE; assert median time ratio at most 0.8 at equal quality score. |
| Measure: effort, not time | [changes/CR-4-inventory.md](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-4-inventory.md) B-3, G-4 | Open: measure tokens against quality and find the crossover. The person proposed a benchmark problem ("Loop Tuner"), still open. |
| Third arm: plain agent plus a stop line | [idea-mining/quack-v5.md](https://github.com/mb-89/SE/blob/543b5fc2/idea-mining/quack-v5.md) idea 1 | v5's benchmark on closed tickets: no quality gain, 11 to 16 times the cost, 2 to 13 times the time. A one-line stopping rule matched the machinery. SE must beat that arm, not only the bare agent. |
| v5 task recipe | [idea-mining/quack-v5.md](https://github.com/mb-89/SE/blob/543b5fc2/idea-mining/quack-v5.md) idea 1 details | Task under 250 lines with code and a test. Hidden tests are the tests the original work added, run three times to drop flaky ones. The same signature note for every arm. Measures: hidden tests pass, cost, wall clock, turns, ended needing the owner, files changed outside the ask. |
| Past work as the benchmark | [idea-mining/quack-v3.md](https://github.com/mb-89/SE/blob/543b5fc2/idea-mining/quack-v3.md) idea 2 | Replay finished work from the commit before it. The unit is a median over at least three runs. Re-run when the model changes. A drifted guide shows up only on a small model. |
| Refusals as a cost | [idea-mining/quack-v5.md](https://github.com/mb-89/SE/blob/543b5fc2/idea-mining/quack-v5.md) idea 2 | v5 Haiku sessions averaged 6.9 door refusals and 15.5 stop-hook blocks. Count refusals and false refusals per run. |
| Kill at random points | [idea-mining/quack-v5.md](https://github.com/mb-89/SE/blob/543b5fc2/idea-mining/quack-v5.md) A3; [changes/CR-4-inventory.md](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-4-inventory.md) P-14 | A recovery benchmark, later. |
| Rule ablation trial | [ch4/chapter4.md](https://github.com/mb-89/SE/blob/543b5fc2/ch4/chapter4.md) K8.10 | Switch a rule off in a trial branch; the benchmark compares. Fallback of DEC9. |
| Relative times, no machine factor | [ch4/chapter4.md](https://github.com/mb-89/SE/blob/543b5fc2/ch4/chapter4.md) K1.12; [ch4/options-prior-art.md](https://github.com/mb-89/SE/blob/543b5fc2/ch4/options-prior-art.md) | Compare against a reference task in the same run, on the same machine. |
| Method papers use own benchmarks | [prior-art-ch1.md](https://github.com/mb-89/SE/blob/543b5fc2/prior-art-ch1.md) | Spec and clarification papers report gains on self-chosen benchmarks: weak evidence. |
| Token counts | [token-counts.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/token-counts.md) | Count by summing `message.usage` per unique `message.id` over the transcript and its sub-agents. Cache reads grow with context size, not with work. One SE chapter session: 540 main calls, 634k output tokens, context 220k to 290k per call. |

What the product has today:

- `se bench --agent` ([se/internal/learn/bench.go](../se/internal/learn/bench.go), `benchAgent`) runs one read-only prompt ("List the files of this folder ... Change nothing.") once with `--agent se` and once plain. It measures wall time only. It is a smoke test of the harness, not a benchmark.
- The test runner ([se/tests/README.md](../se/tests/README.md)) has most pieces a benchmark needs. It runs real git in temp folders, with a scratch home per case. It runs `claude -p` headless with `stream-json` transcripts, allowed tools and filtered variables, and kills the process group at the answer. It has judged tests with a fixed grader prompt ([se/tests/judged/grader.md](../se/tests/judged/grader.md)). Its tiers are gated by variables (`SE_SUITE`, `SE_OVERHAUL`).
- `RUNME showcase` starts the SE agent on a photo renamer ([se/internal/app/showcase.go](../se/internal/app/showcase.go)). SE is built to be driven in a conversation: "You say what you want; the agent asks what it needs" ([README.md](../README.md)).

Gaps in our own ideas:

- No task exists (I1, G-4). The "reference task" in code changes nothing.
- All our ideas test one task at a time. None test a product that lives through several CRs, where SE's claimed value (requirements, traces, tests before code, fewer regressions) should show.
- Q1 measures time; B-3 asks for tokens against quality. Neither says how to score a conversation with a person.

## 2. What outside work teaches us

Sources were found by a research agent in December 2026. Marked *(snippet)*: only a search snippet was seen, not the page; check before quoting in the book.

**Chains of changes on one repository** (closest to our task):

- [BOBA-Bench](https://arxiv.org/abs/2611.02207): 280 chains of 20 dependent requests. Agents finish about 95% of requests alone, but only about 51% in chains. The main cause: agents stop when their own tests pass, and judge their own work right only about 53% of the time.
- [SWE-Milestone](https://arxiv.org/abs/2603.13428): scores fall from above 80% on isolated tasks to 38% in continuous runs.
- [SWE-STEPS](https://arxiv.org/abs/2604.03035): chains of dependent PRs, given step by step or as one spec up front. Scoring PRs alone overstates success by up to 20 points. It also scores regressions, complexity and technical debt.
- [EvoWeb](https://arxiv.org/abs/2610.16402): 320 cumulative feature requests over 32 web apps. After each step, a browser agent checks the new feature and all earlier ones.
- [CodeThread](https://arxiv.org/abs/2606.21804): agents solve up to 13.1% fewer second steps when they build on agent-written code than on human code.
- [SWE-EVO](https://arxiv.org/abs/2512.18470) (48 tasks from release notes, best about 25%) and [SWE-CI](https://arxiv.org/abs/2603.03823) (100 tasks over months of commits) measure maintenance over time.
- Single-step feature benchmarks *(snippet)*: [SWE-Dev](https://arxiv.org/abs/2505.16975), [FEA-Bench](https://arxiv.org/abs/2503.06680), [FeatBench](https://arxiv.org/abs/2509.22237), [EvoCodeBench](https://arxiv.org/abs/2404.00599).

**Building from scratch:**

- [Commit0](https://arxiv.org/html/2412.01769): rebuild a Python library from its API spec; score is the share of unit tests passed. The paper states about $99 for a full run of its lite set (16 libraries).
- [DevBench](https://arxiv.org/abs/2403.08604) *(snippet)*: design, setup, code and tests over 22 repositories; the design is judged by a model, the rest by tests.

**Issue benchmarks and their lessons:**

- [SWE-bench Verified](https://openai.com/index/introducing-swe-bench-verified/): 500 Python issues, scored by tests that must turn from fail to pass, and tests that must stay passing. OpenAI [stopped using it](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/) in February 2026: 59.4% of the audited hard tasks had flawed tests, and models recalled gold patches.
- [SWE-bench Pro](https://arxiv.org/html/2509.16941v2): copyleft and private code against contamination, a held-out set, and a written interface per task. Without the interface, scores drop from 25.9% to 8.4%. Cap: 50 turns and $2 per task.
- [SWE-Lancer](https://arxiv.org/html/2502.12115v4): tasks priced in real USD payouts, graded by end-to-end tests. Stated cost: about $194 (GPT-4o) and $1,624 (o1) for 237 tasks. Single runs; the authors note the variance.
- [SWE-rebench](https://swe-rebench.com/): fresh tasks each month, a fixed scaffold, and cost and tokens per problem (about $0.10 to $4.40).
- [DeepSWE](https://arxiv.org/abs/2607.07946): 113 tasks written from scratch, graded by verifiers that accept any working solution. A model judge disagreed with them on 1.4% of runs, against 32.4% with inherited tests.

**With and without a process layer:**

- [Evaluating AGENTS.md](https://arxiv.org/html/2602.11988v1): model-written context files lower success by 0.5 to 2 points; human-written ones add about 4. Cost rises 20 to 23% (Sonnet 4.5: $1.15 to $1.33 per task). One run per task, no intervals.
- [Uvik SDD benchmark](https://uvik.net/?p=7598) (a vendor study, not reviewed): Spec Kit, Kiro, BMAD, OpenSpec and a control on 50 tickets. Merge rate 80 to 84% against 72%; cost per merged ticket about the same. Noise was about ±10 points, so most gaps are not significant. Gains were on features, not bug fixes.
- [Spec Kit Agents](https://arxiv.org/abs/2604.05278): 128 runs over 32 features, Wilcoxon test; +0.15 on a 1 to 5 judged score.

**Method:**

- [On Randomness in Agentic Evals](https://arxiv.org/abs/2602.07150): one run's pass rate moves by 2 to 6 points, even at temperature 0. Use several runs, a power analysis, and report pass@k and pass^k.
- [tau-bench](https://arxiv.org/abs/2406.12045): a model plays the user with a hidden goal; pass^k is the chance that all k runs pass.
- [ABC checklist](https://arxiv.org/abs/2507.02825) *(snippet)*: 7 of 10 audited agent benchmarks had flaws in grading.
- [HAL](https://arxiv.org/abs/2510.11977) *(snippet)*: about 21,700 runs for about $40,000; cost reported next to accuracy.

**What this means for us:**

1. Score the chain, not the step. Isolated scores overstate by 20 to 45 points. Re-run all earlier hidden tests after each CR.
2. The gap where SE could win is real. Bare agents lose half their chains to unchecked mistakes (BOBA). SE claims tests before code and verification; a chain benchmark tests exactly that claim.
3. Hidden tests against a fixed interface, written by us, accepting any working solution (SWE-bench Pro, DeepSWE). Run them on a reference solution first.
4. Write our own tasks; public repositories are recalled by models.
5. Plan for noise: at least 5 runs per arm, paired comparison per step, pass^k next to pass rate.
6. Report cost next to quality. Process layers so far cost 20 to 45% more tokens and gain little on small tasks. If SE wins, it is likely on features and later CRs, not on the first build.
7. Judge with a model only what tests cannot see, with a fixed rubric.

## 3. Proposed design

### 3.1 The task: a product and its CRs

One **track** is one product: a brief, then a build step and N CRs, run in order on the same repository. Proposal: N = 5, so six steps per track.

A good product for this:

- Is a command-line tool that reads and writes files. Hidden tests run it as a black box: no GUI, no network, no clock, no randomness.
- Is small: 500 to 1,500 lines when done. One step fits in one session of 15 to 60 minutes.
- Has a fixed outside interface, stated in the brief: the command name, the flags, the file formats. Hidden tests depend only on that. v5 did the same with its "signature note".
- Is new. It is written by us for this benchmark and never published. No product SE was tuned on: not the photo renamer of the showcase, not quack, not SE itself.

The CRs are chosen to probe what SE claims to give. Each track mixes these kinds:

| CR kind | What it probes |
|---|---|
| Plain feature | Baseline cost of a change |
| Cross-cutting change (a new config file read by every command) | Design that holds; regressions |
| Requirement reversed (an earlier rule now changes) | Traceability: old tests must change, others must not |
| Stored data changes format (old files must still load) | Migration; regressions on old data |
| Vague CR that needs one answer from the person | Asking before building |
| Speed or size limit (a hidden test with a big input) | Non-functional requirements |

Example tracks, to be written when the person chooses (decision D3):

- **Ledger**: a CSV expense ledger. Build: import and monthly totals. CRs: categories by rule file; currencies; a reversed rounding rule; a new storage format with old files still read; a vague "make the report nicer for my accountant".
- **Linkcheck**: a Markdown link checker for a folder. Build: broken relative links. CRs: anchors; an ignore file; output as JSON; a reversed rule on case; a limit of 2 seconds for 5,000 files.

Each track has a **dev** copy and a **held-out** copy (section 3.6).

### 3.2 The person: a simulated user

SE asks the person questions and waits for answers. A bare agent may not ask at all. Headless runs need someone who answers. Both arms get the same simulated person.

- The runner starts a step with the brief or the CR text, through `claude -p`.
- When the agent's turn ends, the runner reads the last message. If it holds the done marker, or the step's budget is spent, the step ends. Otherwise the person model answers and the runner continues the same session (`claude -p --resume <session>`).
- The person model holds a hidden full spec: the brief, the hidden answers to likely questions, and the rule "answer only what is asked; if the spec does not say, answer 'your call'; never write code; never review". It is a fixed, cheaper model at low effort, with a fixed prompt. tau-bench uses the same idea (section 2).
- The answers to the vague CR are only in the person's spec. An arm that never asks builds the wrong thing, and a hidden test shows it.
- The person's turns are counted as **interventions**. Their cost is logged apart and not charged to the arm.

### 3.3 The arms

Same model, same effort, same harness version, same machine, same allowed tools, same budget per step.

| Arm | Setup | Start |
|---|---|---|
| A bare | Clean scratch home, empty repository | `claude -p <brief>` |
| B bare plus stop line | As A; the prompt gets v5's stop line | `claude -p <brief + stop line>` |
| C SE | Scratch home with `RUNME setup install`; repository made by `se new` | `claude -p --agent se <brief>` |

Arm B is the control from v5. Without it, a win of C may only be the win of being told when to stop. Later arms (decision D6): SE with one part switched off (K8.10 ablation), and other methods (Kiro, BMAD; I1).

Every arm gets the same done marker in the prompt, so that the runner can tell "done" from "asking". Arm C learns it from the same line in the brief.

### 3.4 Chained and reset

- **Chained** (the main score): each CR starts from the arm's own repository after the step before. This is what the person asked for. Bad early design costs later; good early design pays later.
- **Reset** (a diagnostic, optional): each CR starts from one reference repository of ours. It tells "worse at a CR" apart from "worse because of its own earlier mess". It costs a second run of every CR, so it is off in the first run.

### 3.5 What is measured

Per step, per arm, per repeat:

| Measure | How | Source |
|---|---|---|
| New tests pass | Hidden tests of this step, run by the runner after the step, outside the agent's sight | test output |
| Regressions | Hidden tests of all earlier steps that passed after their own step and fail now | test output |
| Tokens | Input, cache write, cache read, output, summed per unique `message.id`, sub-agents included (the method in token-counts.md) | transcript |
| USD | Tokens times the list price of the day, kept with the price table used | transcript, price table |
| Wall time | Step start to step end, person turns included and their own time also given | runner clock |
| Turns and tool calls | Count | transcript |
| Interventions | Person turns; words the person wrote; "your call" answers | runner log |
| Ended needing the person | Step ended at the budget, not at the done marker | runner log |
| Refusals | SE refusals and hook blocks, by rule (arm C only) | transcript |
| Judged quality | Only what tests cannot see: is the README true for the new feature; is the design still one design or two glued together. Also: are the agent's own tests real. The grader sees the product files only, with SE's own folders removed, so it cannot tell the arm. | `grader.md` pattern |

The headline per track and arm, as curves over the step index:

1. **Cumulative cost per passed hidden test** (USD and tokens).
2. **Cumulative regressions.**
3. **Cumulative interventions.**

"Where SE wins" is the **crossover**: the first step at which SE's cumulative curve drops below the bare arm's and stays below. SE pays up front for requirements and design; the claim is that it pays back in later CRs. If no crossover appears by step 6, SE does not win on this track. Q1's time ratio is reported too, so Q1 can be checked at the same time.

The pass bar of a step is all its new hidden tests. Partial credit is kept as a number but not used for the crossover.

### 3.6 Runs, and how many

- Agent runs are noisy. One run tells nothing; v3 already asked for a median of at least three.
- Proposal: **5 repeats per arm per track**. With 6 steps that is 30 step results per arm per track. That is enough to see a large effect, such as v5's 11 to 16 times cost, or a regression rate of 10% against 40%. It is not enough to see a 10% cost difference. We report medians with bootstrap intervals and say so. Arms are compared paired, step by step (Wilcoxon signed-rank).
- Sequential stop: run 3 repeats; if the intervals of A, B and C on the headline do not overlap, stop. Otherwise add repeats up to 5.
- Two tracks of different kind, so one product's luck does not decide.
- Report pass^k too (all k repeats pass the step), as tau-bench does. It shows how reliable an arm is, not only how good its best run is.

### 3.7 Not testing what SE was tuned on

- **Tracks we write, never published.** No public benchmark repository, no product from SE's history.
- **Dev and held-out.** SE's own development (retros, overhauls, guide changes) may use the dev tracks. The held-out tracks run only when the person names it. The agents that change SE read their results, never their transcripts.
- **Hidden tests out of reach.** The tests and the person's spec stay outside the agent's folder and home. They run after the step, in a copy of the repository.
- **One showcase is excluded.** The photo renamer is SE's demo goal; it may serve as a smoke test of the runner, never as a result.
- **Model change, run again** (v3): a new model is a new baseline for all arms.

## 4. What must be built, and what we reuse

### 4.1 Reuse from se/tests

| Piece | Where | Use in the benchmark |
|---|---|---|
| Headless run of the harness | `claude`, `agentArgs`, `agentVars` in [se/tests/judged_test.go](../se/tests/judged_test.go), [se/tests/real_test.go](../se/tests/real_test.go) | Start a step with `stream-json`, allowed tools, model, filtered variables |
| Stop at the answer, kill the group | [se/tests/claude_test.go](../se/tests/claude_test.go), `group_unix_test.go` | A step ends cleanly; no worker holds the run |
| Temp folder with real git, scratch home | `newReal`, `home`, `env` in `real_test.go` | One repository and home per arm and repeat |
| Install SE into a scratch home | the `home_file` and `RUNME setup install` cases | Arm C setup |
| Transcripts kept | `SE_TRANSCRIPTS` | Token counts, refusals, audit |
| Judged tests | `gradeCase`, [se/tests/judged/grader.md](../se/tests/judged/grader.md) | The judged quality items, with a new rubric |
| Tier by variable | `SE_SUITE`, `SE_OVERHAUL` | A new tier `SE_BENCH=1`, skipped and counted otherwise |
| `se bench --agent` | [se/internal/learn/bench.go](../se/internal/learn/bench.go) | Later it reads the benchmark's result file for the overhaul line, instead of its own read-only prompt |

### 4.2 Build new

1. **Benchmark runner** (`se/bench/`, Go, test code, not product code). Per track, arm and repeat, it sets up the folder and home. It runs each step as a conversation with the person model, until done or budget. Then it copies the repository out, runs the hidden tests and stores everything. Resumable after a crash: one finished step is never run again.
2. **Person model**: one fixed prompt and a call through `claude -p` (no tools) or the API. Its own log.
3. **Tracks**: per track a brief, N CR texts, the person's spec, and hidden tests. Hidden tests are black-box scripts: they run the CLI on fixture folders and compare output files. Each hidden test is run three times against our own reference solution, to drop flaky ones (v5 recipe). A reference solution per step is also needed for the reset mode and to prove each test can pass.
4. **Ledger**: one JSON line per step with every measure of 3.5, the model, harness version, SE version, price table and track version.
5. **Report**: the three curves per track and arm, the crossover step, medians and intervals, Q1's ratio. A Markdown table first; charts later.
6. **Dry run with the fake harness**: the runner runs end to end with `tests/fake` standing in for `claude`, at no model cost. This is the work test of the runner.

Rough size: the runner and ledger about 800 to 1,200 lines of Go. Each track about 1 to 2 days to write with its hidden tests and reference solution.

## 5. Cost

### 5.1 Price basis

List prices per million tokens (December 2026): Claude Opus 5.5 $4 input, $20 output, $0.20 cache read. Claude Sonnet 5.5 $2, $10, $0.10; Claude Haiku 5.5 $0.10, $0.50. Cache writes are assumed at 1.25 times input. On a subscription the USD is notional, but tokens are the same.

### 5.2 One step

Cost is driven by cache reads: calls times context size. Assumptions, to be replaced by the first measured run:

| Arm | Calls per step | Mean context | Output | Opus 5.5 | Sonnet 5.5 |
|---|---|---|---|---|---|
| A, B bare | 80 | 60k | 40k | about $3 | about $1.50 |
| C SE | 200 | 120k | 100k | about $10 | about $5 |

The SE guess is about three times bare, from SE's own heavier sessions (token-counts.md: 220k to 290k context per call in long sessions). v5 was 11 to 16 times; if SE is near that, C costs more than this table says.

### 5.3 A full run

Two tracks, six steps, three arms, five repeats: 180 steps.

- Opus 5.5: 2 × 6 × 5 × ($3 + $3 + $10) ≈ **$960**, plus about 10% for the person model and the grader: about **$1,050**.
- Sonnet 5.5: about **$530**.
- Wall time: about 180 steps of 20 to 60 minutes. Run in parallel, 6 to 10 at a time, that is about one to two days.
- The reset mode, if switched on, adds about 80% (all CRs once more).

### 5.4 The smallest first run worth doing

1. **Free**: the dry run of the runner with the fake harness, and every hidden test passed by our reference solution.
2. **Pilot**: one track, the build and two CRs (one cross-cutting, one vague), three arms, three repeats, on Sonnet 5.5. 27 steps, about **$60 to $100**, half a day.

The pilot answers whether the runner, the person model and the hidden tests work, and gives real numbers for 5.2. It does not answer the question about the crossover; that needs the full run.

## 6. Open decisions for the person, ranked by impact

| # | Decision | Options | Proposal |
|---|---|---|---|
| D1 | The main score | Cost per passed hidden test over the CRs (B-3); time ratio (Q1); both | Cost per passed test as the headline; time ratio reported, so Q1 can be checked |
| D2 | Simulated person | An LLM with a hidden spec; scripted answers only; a real person | LLM with a hidden spec; its prompt fixed and versioned |
| D3 | The tracks | Ledger, Linkcheck, the "Loop Tuner" proposal (G-4), others | Two of these; the person picks or adds |
| D4 | Model and budget | Opus 5.5 (about $1,050 per full run); Sonnet 5.5 (about $530); both | Pilot on Sonnet; full run on the model the person uses day to day |
| D5 | Arm B, the stop line | In or out | In: without it a win of SE may only be the stop line (v5) |
| D6 | More arms | SE with a part off (K8.10); Kiro; BMAD | Later, after the first full run |
| D7 | Cadence | Every overhaul (CR-11 K11, F25); only at gates and releases the person names | Dev tracks at overhauls; held-out tracks only when the person names it |
| D8 | Chained only, or reset too | Chained; chained and reset | Chained first; reset only if the chained results are unclear |
| D9 | Where the runner lives | `se/bench/` in this repository; a separate repository | `se/bench/`, a new tier `SE_BENCH=1`, so the fake-harness dry run is a work test |
