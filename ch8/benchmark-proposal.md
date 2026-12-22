# Benchmark proposal: a bare agent, then SE as it is

This proposal builds on [benchmark-research.md](benchmark-research.md) and replaces its section 3 (own tracks only). The person's brief: two arms first, a bare agent and SE in its current state, even half broken. Prefer an open benchmark. Test what SE bets on: design input and architecture, over a life cycle. Find the crossover. Judge the quality.

## 1. What the benchmark must show

The bet: agents implement well enough. They fail before the code, at design input and architecture. So:

- **Raw words in, never design input.** Both arms get only what a person would say at the start: a short, vague request. If we hand an arm the design input, we do its work for it. The bare agent then wins, as sebot's labtool run showed (Benchmark page, section 3).
- **A simulated person holds the rest.** The person cannot sit in every run. A model plays the person. It holds the hidden facts, answers only what it is asked, and never volunteers. Both arms get the same person. An arm that does not ask builds the wrong thing, and hidden tests show it.
- **A life cycle, not one shot.** The product is built, then changed several times, on the arm's own code. Early design costs show later.
- **Size and length are the two axes.** The claim is a crossover: SE loses on small, one-shot work and wins on big, long-lived work. So we measure across sizes and along the chain of changes.

## 2. Open benchmarks: what exists

No single open benchmark has all four points. Two of them together cover most.

| Benchmark | Date | Raw words and a simulated person | Life cycle | Quality beyond tests | Open | Fit |
|---|---|---|---|---|---|---|
| [ICAE-Bench](https://arxiv.org/abs/2607.21217) | Jul 2026 | Yes: a fuzzy request of about 250 words; a user agent answers from hidden records, at most 16 questions | No: one build | A judge rates design (agreement with people r = 0.47) | Yes, [ICAE-EVAL](https://github.com/ALEX-nlp/ICAE-EVAL); license not checked | **Design input** |
| [SlopCodeBench](https://arxiv.org/abs/2603.24755) | v2 May 2026, NeurIPS 2026 | No: a full spec per step | Yes: 36 problems, 3 to 8 checkpoints, on the agent's own code, regressions count | Yes, deterministic: erosion and verbosity | Yes, [MIT](https://github.com/SprocketLab/slop-code-bench); problems in [scb-problems](https://github.com/gabeorlanski/scb-problems) | **Life cycle, lean output** |
| [ReqElicitGym](https://github.com/jdm4pku/ReqElicitBench) | 2026 | Yes: 101 website requests; an oracle user with hidden requirements | No code at all | Share of hidden requirements found | Yes | Interview skill only |
| [ClarEval](https://arxiv.org/abs/2603.00187), [Asuka-Bench](https://arxiv.org/abs/2606.05920), [SWE-DIVE](https://arxiv.org/abs/2610.30047), [SpecBench](https://arxiv.org/abs/2606.20585) | 2026 | Yes, in different forms | No | ClarEval penalizes too many questions | Not checked | Ideas for the person model |
| [SLR-Eval](https://arxiv.org/abs/2605.30314) | May 2026 | No: it reviews written design proposals | No | 1,726 rubric criteria from maintainers | Not checked | Later: design review |
| [SWE-CI](https://arxiv.org/abs/2603.03823), [SWE-EVO](https://arxiv.org/abs/2512.18470), BOBA, SWE-STEPS | 2025 to 2026 | No | Yes, on human repositories | Little | Partly | Maintenance, not design input |

Findings that matter for us:

- **ICAE-Bench:** the agents found more of the hidden constraints when they could ask more, but pass rates did not follow. The authors name the bottleneck: "preserving clarified requirements and turning them into coherent implementations". That is exactly SE's claim: record what was learned, trace it, test it before the code. It also has a size range built in: golden solutions from 318 lines to millions, 979 lines on average in its Lite set of 50.
- **SlopCodeBench:** no agent solved a problem end to end; the best strict checkpoint rate is 14.8%. Erosion rose in 77% of runs and verbosity in 75.5%. Agent code was 2.3 times as verbose and 2.0 times as eroded as human code, and the gap grew at each step. Quality prompts ("anti-slop", "plan first") lowered the start values but not the decay, and cost 12% more. SE claims structure that a prompt cannot give. This benchmark tests that claim directly. It runs Claude Code headless and has a guide for new agents. Cost on Opus 4.5: about $2.53 and 7 minutes per checkpoint.
- **Simulated people are too kind.** In the largest human comparison (451 people against τ-bench's simulator). There, simulators were more cooperative than people and lifted success rates ([On Evaluating User Simulators](https://arxiv.org/abs/2611.24892), [Measuring the gap](https://arxiv.org/abs/2605.07847)). A kind person helps the arm that asks. So the person model must be strict, and we check it once against the real person (section 5).

## 3. The arms

| Arm | What it is |
|---|---|
| **A, bare** | Claude Code with the same model and effort, no CLAUDE.md, no plugins, default settings, a scratch home. It may ask the person if it wants; nothing tells it to. |
| **C, SE as it is** | The same, plus SE installed by `RUNME setup install` at the frozen commit (`7784d2c2`, or its tag), started with `--agent se`. Broken parts stay broken. We record breakage; we do not fix it during the run. |

Both arms get the same container, harness version, budget per step, tools, done marker and simulated person. Later arms, not now: bare plus a stop line (B), bare with the full spec as a ceiling (ICAE's "GroundPRD"), SE with one part off.

## 4. Three parts, in order

### Part 1: SlopCodeBench (life cycle, architecture, lean output)
- Take a subset of problems, split into a **dev** half and a **held-out** half. SE's own work may look at dev results only.
- SlopCodeBench has no person. SE asks and waits, so both arms get the same stub person: it answers every question with "your call, decide and note it". This is ClarEval's and SWE-DIVE's "vague requester".
- One small adapter (Go) is SlopCodeBench's "agent" for both arms. It runs `claude -p`, and while the turn ends without the done marker, it lets the stub person answer and resumes the session. The SE arm's container image runs `RUNME setup install` first.
- Measures: strict and core solve rate per checkpoint, regressions, erosion, verbosity, tokens, USD, time.

### Part 2: ICAE-Bench (design input under a vague request, across sizes)
- Take tasks in three size bins by their golden solution: small (under 1,500 lines, the Lite set), medium (1,500 to 10,000). The third is large (over 10,000). Python and Go first.
- Its user agent is the person, unchanged: hidden records and a "strict tech lead" persona. It gives at most 3 points per answer, a fallback for what is not in the records. Both arms reach it through the same tool.
- Its harness drives Claude Code through the Claude Agent SDK. A spike checks that the SDK loads SE's agent, hooks and project settings. If it cannot, our adapter from part 1 replaces the SDK runner and keeps ICAE's tasks, user agent and tests.
- Measures: hidden-test pass rate, constraint coverage (hidden facts found), questions asked, the design judge's score (reported, not decisive), cost.

### Part 3: Loop Tuner, our own track (the full claim, later)
Only if parts 1 and 2 show no crossover within their sizes, or as a held-out test the open benchmarks cannot be tuned on. The plan from the Benchmark page, section 6, with one change:
- The person's 77 verbatim messages in `mb-89/ctrl` are the best simulated person we can have: real words, in order, with dates. The person model answers only with the text of messages not yet given.
- Messages 1 and 2 start the build. Selected later messages are the change requests, run **chained** on the arm's own code (not on the real repository, as tier 2 there proposed).
- Hidden checks: the complaints the person made later without being asked (messages 06, 07, 12, 16, 17, 72, 75), as black-box browser checks. They must be written; the repository's own tests reach into its code and do not fit another arm's code.
- Risk: `mb-89/ctrl` is public, so later models may have read it. One track also means one product's luck.

## 5. Judging quality

Order: a gate, then measures, then cost. Deterministic first; a model judge last and never alone.

| # | Measure | How | Value proposition it checks |
|---|---|---|---|
| 1 | Hidden tests pass, per step | Black-box, run by the runner after the step, out of the agent's sight | Guardrails |
| 2 | Regressions | All earlier steps' hidden tests, at every step | Guardrails, design that holds |
| 3 | Hidden facts found | ICAE's constraint coverage: asked for, or handled without asking | The bet: design input |
| 4 | The person's effort | Questions, words the person wrote, answers of "your call" | The person is the bottleneck (flow direction) |
| 5 | Erosion and verbosity | SlopCodeBench's tools: complexity mass in complex functions; duplicate and flagged lines over all lines | Lean output |
| 6 | Cost | Tokens per unique message, USD at the day's list price, wall time | Speed, Q1 |
| 7 | Judged design | ICAE's critic, blind to the arm, SE's own folders removed | Reported only: its agreement with people is moderate |

We judge the product, never SE's documents. A requirements file is not a result; its effect on items 1 to 5 is.

**The crossover.** The headline is the ratio SE / bare of **cost per passed hidden test**, cumulative along the chain. We draw it as a map: size bin against step index. SE wins in a cell where the ratio is below 1 and items 1 to 3 are not worse. The crossover is the border of that region. If no cell wins, we say so.

**Check the simulated person once.** The person plays the stakeholder for one Loop Tuner run, or for two ICAE tasks, against both arms. If arm ranks or the asked-for share differ much from the simulator's, the simulator gets stricter before we trust its numbers.

## 6. Runs and cost

- Noise: one run moves 2 to 6 points ([randomness](https://arxiv.org/abs/2602.07150)). At least 3 runs a cell, paired by task, with bootstrap intervals. Harness failures are counted apart from build failures.
- Prices: Sonnet 5.5 at $2 input and $10 output per million tokens; SE assumed at 3 times a bare run (to replace by the pilot). On the subscription the USD is notional; tokens are real.

| Stage | Content | Estimate |
|---|---|---|
| 0 Spike | SE runs headless inside both harnesses, 1 task each, stub person | 2 to 4 h, under $10 |
| 1 Pilot | SlopCodeBench: 4 problems (about 22 checkpoints). ICAE: 6 tasks, 2 per size bin. Both arms, 1 run, Sonnet 5.5 | about $150 to $200, about 1 day |
| 2 First result | SlopCodeBench: 12 problems. ICAE: 24 tasks over 3 bins. Both arms, 3 runs | about $1,500 to $2,000, 2 to 3 days in parallel |
| 3 Loop Tuner | Only if needed (part 3) | to estimate after stage 2 |

Stage 1 answers whether SE as it is can run there at all, and gives the real cost factor. Stage 2 gives the first crossover map, the baseline we improve SE against. Each later SE version is a new row on the same held-out tasks.

## 7. Not tuning SE on the benchmark
- Dev and held-out halves for each benchmark. Retros and overhauls may read dev results; held-out results run only when the person says so.
- SlopCodeBench's problems carry a canary GUID; ICAE's come from real open-source repositories, so models may know some of them. Both risks go into the report.
- A new model means a new baseline for both arms.

## 8. What we build
- The adapter is a Go program. It runs a headless Claude Code session as a conversation with a person model (stub, ICAE's user agent, or the Loop Tuner messages). The session runs until done or the budget is spent. One adapter for both arms and both benchmarks.
- The SE container image layer: `RUNME setup install` at the frozen commit.
- The ledger: one JSON line per step with every measure of section 5, the versions and the price table.
- The report: the crossover map and the curves per measure, in Markdown.
- Where it lives: `se/bench/`, tier `SE_BENCH=1` (decision D9 of the research note).

## 9. Decisions for the person
| # | Decision | Proposal |
|---|---|---|
| E1 | Run stages 0 and 1 (about $200, about one day) | Yes |
| E2 | Model | Sonnet 5.5 for the pilot; the day-to-day model for stage 2 |
| E3 | Loop Tuner | Later, only if stage 2 needs it |
| E4 | Arms after the first result | The ceiling arm (full spec) next: it says what design input is worth at all |
