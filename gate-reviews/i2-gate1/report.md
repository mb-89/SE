# Gate 1, iteration 2: review report

Scope: the changes in `changes.md` and what they touch. Evidence: branch `bench-results`, `EXECUTIVE-SUMMARY.md` and `LESSONS.md`.

## Proposed verdict

**Passed once the listed fixes are made.** The outputs exist and meet "Passes when". Two points block.

Blocking points:
- **F1 (H, L).** The bet got a new condition after a null result, but no refutation. The bet can no longer fail. Add the result that refutes it.
- **F2 (H, L).** Guidance walks every task through the full process by default. The bet says SE does not win on one-shot work. L7 shows that repeated steps are the largest cost. Make the default fit the process to the task.

All other findings are open points. Ratings and fixes are in round 7.

## Round 1: Form

- F10. I1 uses "Loop Tuner", "stage 2 of the benchmark" and "Gate 1" as its source. A newcomer cannot resolve these names in the work.
- F11. "Time counts with a low weight" is in the goal system and in Efficiency. State it once, in Efficiency.
- F12. The FAQ answer "Do benchmarks show..." repeats I1 and the bet's condition. It has five sentences. It should refer to I1.
- F13. "Goals (written after gate 1)" is history. The method says the kickoff writes the goals.

The form does not stop the review.

## Round 2: Verify

- Open points of the last review: `changes.md` does not list them. I cannot check that they are closed (F14).
- Every step has its outputs: yes. The changed cards (Guidance, Tools, Guardrails, Efficiency, goal system, bet, FAQ, big idea, pitch) are present.
- The problem is agreed: yes. The new Efficiency need ("a plain agent needs many corrections") has no evidence (F6).
- Each value proposition has a success measure without numbers: yes, with two gaps. Efficiency's measure is ambiguous (F5). The engineer as a new customer of Guidance and Tools has no measure (F7).
- Each risk is in the RAID register: yes. R1 and I1 are updated, and A2 is changed.

## Round 3: Validate (live prior-art scan)

Prior art that the changes can be checked against:
- ColBench (Meta, SWEET-RL paper, arXiv 2503.15478): an agent works with a simulated human over several turns. The human holds a hidden reference artifact. Tasks include backend programming. This is close to the planned Loop Tuner.
- MINT (ICLR 2024, arXiv 2309.10691): a simulated user gives language feedback, and the benchmark measures the gain per feedback turn. This is a correction-round measure that exists.
- τ-bench and Ambig-SWE: simulated users with hidden facts. Ambig-SWE is already cited in 1.4.
- "AI Agents That Matter" (Kapoor et al., arXiv 2407.01502): control every agent evaluation for cost. Measure dollars, not proxies. Show cost and accuracy as a Pareto front.

Findings:
- F8. The FAQ says the open benchmarks cannot test the bet. ICAE-Bench has a simulated person who holds facts, and SE did not win there. ColBench and MINT also hide facts behind a simulated person. The claim is too broad. Name the benchmarks that ran and say why each one does not test the bet.
- F9. I1 says that Loop Tuner is "designed, not built". The method rule "Existing solutions are alternatives" asks to weigh ColBench and MINT against building our own.
- F4. The FAQ gives "1.2 to 1.9 times the tokens". The evidence gives dollars ($160 against $129; $88 against $46), not tokens. Per problem, the factor is 1.5 to 2.7 (L2). The range hides the top value.
- Assumption to log: a plain agent needs many correction rounds on work with hidden requirements (F6). The benchmarks did not count correction rounds.

## Round 4: Goals and traces

| Goal | Met by | Verdict |
|---|---|---|
| The problem is named, with evidence | 1.2 As-is, 1.4 Prior art | Met; the new Efficiency need has no evidence (F6) |
| What SE is for and why: vision, goal system, the bet | 1.1 Vision | Met; the bet has no refutation (F1); the goal-system ruling contradicts the evidence (F3) |
| Each value proposition answers a need and has a success measure | 1.5 | Met; Efficiency measure is ambiguous (F5); engineer has no measure (F7) |
| Scope and non-goals clear; the pitch survives a hostile FAQ | 1.7, 1.9 | Met; the new FAQ answer is weak (F1, F4, F8) |

Traces that the change touches:
- F15. Q1 and F33 trace to the value proposition "Speed", which no longer exists. Q1 still asks for 80% of a plain agent's time. This contradicts "time counts with a low weight". A2 takes Q1 as its source, so A2 now points to a time measure.

## Round 5: Red team

- F1. The bet failed to show an effect, and then got a condition: "it pays off where the person holds specific requirements". No result is named that would refute the conditioned bet. This makes the bet safe from every test. L3 supports the bet's core (exact examples from the person decide a run). L8 shows that SE's design input asked the person nothing. The FAQ says neither.
- F2. Guidance walks each task through the process by default, and counts each skipped step against SE. The bet says SE does not win on one-shot work. L7: steps walked again at each change took 329 of 1215 SE minutes. The default drives effort up on exactly the work where SE does not win. The press release ("a small change lands in minutes") also conflicts.
- F3. The goal-system ruling says "no trade-off: better output with no more tokens". The evidence shows equal output at more cost. L2 expects more cost when the full process runs. The ruling states a hope as a fact. R1 (P4, I5) already says it may fail.
- F5. Efficiency counts tokens and correction rounds, but gives no rule when one rises and the other falls. "Correction round" has no definition. An agent can trade corrections for questions: the person still works, but the measure falls. Count the person's turns (answers and corrections).
- F16. R1 is already happening for SE as installed (L2). Its source does not cite the evidence. I1 has impact 3 (days), but while the bet cannot be tested, DEC1 stays unverified: impact 4.

Kill criterion: SE, with its full installed process, does not need fewer person turns than a plain agent, at no more cost, on a benchmark with hidden requirements. Then the bet fails for SE. The executive summary already names the next value to test: traceability or guidance.

## Round 6: Steelman the opposite

Do not add the condition; accept the result. On both benchmarks SE cost 1.2 to 1.9 times more for equal correctness. The one behaviour that helped (L3) was to ask the person for exact input and output examples. A plain agent does this in 31 of 36 runs. One line of guidance, "ask for exact examples before you code", may give most of the gain at almost no cost. Then a process, tools and guardrails are cost with no shown benefit. The test of the bet should be against this cheap baseline, not only against a plain agent.

## Round 7: Ratings and fixes

| ID | Finding | Impact | Difficulty | Fix | Place |
|---|---|---|---|---|---|
| F1 | Conditioned bet has no refutation | H | L | Add the kill criterion of round 5 as the refutation; cite L3 and L8 in the FAQ answer | 1.1 The bet; 1.9 Hostile FAQ |
| F2 | Default walks every task through the full process | H | L | "By default, the process fits the task; one-shot work takes a short path; the person can override." Measure: steps skipped without the person's word where the process applies | 1.5 Guidance |
| F3 | "No trade-off" ruling contradicts the evidence | M | M | State it as a target; allow more tokens when person turns fall; show cost against result as a Pareto front | 1.1 Goal system |
| F5 | Efficiency measure ambiguous and open to gaming | M | L | Define a correction round; count all person turns; name which quantity leads | 1.5 Efficiency |
| F7 | Engineer as a customer has no measure | M | L | Add a measure, for example steps the engineer does alone after the agent showed them once | 1.5 Guidance, Tools |
| F15 | Q1 and F33 trace to "Speed"; Q1 measures time | M | L | Trace F33 to Efficiency; restate Q1 in tokens and person turns, or remove it; correct A2's source | 3.3 Q1, F33; RAID A2 |
| F6 | Efficiency need has no evidence | M | L | Log it as an assumption in the RAID register | RAID |
| F8 | "Open benchmarks cannot test the bet" too broad | M | L | Name the benchmarks that ran and why each does not test the bet | 1.9 Hostile FAQ |
| F9 | Loop Tuner not weighed against ColBench, MINT | M | M | Weigh them before Loop Tuner is built | RAID I1; benchmark set (chapter 2) |
| F14 | Open points of the last review not listed | M | L | List them, with their state, in `changes.md` | gate-reviews |
| F4 | Token factor is a dollar factor; range hides 2.7 | L | L | Say "cost"; give "1.2 to 1.9 in total, up to 2.7 per problem"; cite L2 | 1.9 Hostile FAQ |
| F16 | R1 cites no evidence; I1 impact too low | L | L | Cite L2 in R1's source; set I1 impact to 4 | RAID R1, I1 |
| F10 | Undefined names in I1 | L | L | Name the design file and the benchmark stage, or remove them | RAID I1 |
| F11 | "Time with a low weight" stated twice | L | L | Keep it in Efficiency only | 1.1 Goal system |
| F12 | FAQ answer repeats I1 | L | L | Shorten; refer to I1 | 1.9 Hostile FAQ |
| F13 | Goals heading carries history | L | L | Remove "(written after gate 1)" | Chapter 1 Goals |

Blocking: F1 and F2. The rest are open points.
