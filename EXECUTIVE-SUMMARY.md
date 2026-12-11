# Executive summary (11 Dec 2026)

Status: stage 2 done on both benchmarks. Learnings use the dev half only. Details: `index.md`, `runs/*/learnings.md`. Open: SlopCodeBench code quality on program files only.

## The answer in four lines

1. **SE's process now runs.** At `e82b02f` the agent walked kickoff, 6.1, 6.2 and 6.3 in every run, without help.
2. **It does not change the product.** Pass rates for bare and se are equal within run noise.
3. **It costs more, consistently.** ICAE-Bench +24%. SlopCodeBench +92% on dev (1.5× to 2.7× per problem).
4. **Why: the process adds no information, and nothing uses what it writes.** Kickoff restates the spec and asks the person nothing. No tool turns the goals or contracts into a check on the code.

## Numbers that matter

| | bare | se |
|---|---|---|
| ICAE-Bench, 12 dev tasks × 3 runs, hidden tests passed (mean over tasks) | 68% | 70% |
| ICAE-Bench, cost of all clean runs | $129 | $160 |
| ICAE-Bench, questions to the person (median, of 16) | 16 | 16 |
| SlopCodeBench, 6 dev problems × 3 runs, tests passed (of 8046) | 6888 | 6939 |
| SlopCodeBench, dev, new regressions | 3 | 3 |
| SlopCodeBench, dev, cost | $46 | $88 |

Run-to-run noise is larger than every arm difference. One task can swing from 35 to 784 of 813 cases between two runs of the same arm.

## What we learned

- **What decides a run is asking for exact examples, and both arms do it.** In ICAE-Bench, the runs that asked the person for the expected input and output scored about 71%. The 5 bare runs that did not scored 47%. The two complete failures (0 of N) were bare runs that guessed the input format.
- **SE's design input is a copy of the spec.** Kickoff wrote goals from the prompt text and asked nothing, in every run. Where the spec left a point open, SE wrote an assumption. Once that assumption was right; in the pilot, the same point decided without the process was wrong.
- **SE's outputs are not consumed.** Nothing turns goals, contracts or designs into tests or checks on the code. The tool named for this step (`se iface check`) does not exist. So the steps produce documents and commits, not a better product.
- **One real behaviour change: se writes tests, bare does not.** It did not change correctness: the tests check the agent's own reading, not the hidden behaviour. It also makes se's code-quality scores look better, because scb-check counts test files; the program-only scores are still to come.
- **On SlopCodeBench the steps are redone at every checkpoint** (156 of 156), although SE says "the work is done". SE has no way to take a new requirement into its steps. This is the largest single cost driver.
- **The friction is real but secondary.** Every se run hit the uncommitted `se new` files, plus ownership and trace refusals: 248 refusals in 72 ICAE runs. Fixing them cuts cost, not the gap in effect.

## Is "our design input phase does not make the code better" a fair statement?

Yes for SE as it is: its design input phase does not make the code better on these benchmarks. Three limits on how far it reaches:

1. **These benchmarks leave little for design input to add.** SlopCodeBench gives a full spec. In ICAE-Bench, both arms already ask the person 16 questions. A process that only restates the spec cannot win here; one that finds what the spec hides could.
2. **The work is small.** ICAE runs take 3 to 11 minutes. SlopCodeBench chains up to 8 short steps. The claim that SE wins on big, long-lived work is not tested yet.
3. **We judge only the product.** Traceable goals, contracts and decisions may have value for people who maintain the code. These benchmarks do not measure that.

## What would change the answer

1. **Make the steps produce something executable.** Kickoff and 6.1 get exact input and expected output per feature from the person, and write them as tests before the code. This is the one behaviour the data links to better results.
2. **Make kickoff ask.** It lists the open points of the spec and puts them to the person once, instead of assuming.
3. **Then test where design input can matter.** Use longer chains, larger work, and a person who holds facts that are not in the spec (Loop Tuner, part 3 of the proposal).
4. **Fix the friction in the same pass.** It is the cheap part.

If 1 and 2 do not move the pass rate on the dev half, the honest conclusion is that SE's value is not in the product, and SE should be built and sold on another value: traceability or guidance.
