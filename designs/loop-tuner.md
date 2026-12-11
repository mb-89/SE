# Loop Tuner: design (draft for the person, 11 Dec 2026; gate 1 notes added the same day)

Part 3 of `ch8/benchmark-proposal.md` (branch `concept-research`), changed by what stage 2 taught us (`LESSONS.md`) and by the gate 1 review of iteration 2 (`gate-reviews/i2-gate1/answers.md` on `concept-research`). Nothing is built or run yet. Spike after the weekly limit resets (Sunday 13 Dec, 00:00 UTC), and only when the person says go.

## 1. What it must test

SE's claim, which no benchmark so far could test:

- The start is raw words, not a spec. The design input must be developed with a person.
- The person holds facts that the words leave out, and has some ideas only later.
- The product is changed several times, each time by an agent with no memory of the earlier work. Only the code and the project's records carry over.
- So design input and records can pay off later, in fewer misses and easier changes.

ICAE-Bench has the person but one build. SlopCodeBench has the changes but a full spec each time. Loop Tuner has all four.

## 2. Source

- The person's 77 verbatim messages in `mb-89/ctrl`, in order, with dates.
- Messages 1 and 2 start the build. Selected later messages become the change requests.
- The complaints that the person made later without being asked (messages 06, 07, 12, 16, 17, 72 and 75 in the proposal) become hidden checks.
- To verify in the spike: the message numbers, which messages are change requests and which are complaints, and that each complaint can be checked from outside the code.

## 3. The simulated person: a persona, not a replay

A replay can only send fixed text; it cannot answer an arm's questions. So a model plays the person.

- **Knowledge gate.** At step *k*, the person model sees only messages 1 to *m(k)*, the messages the real person had written by then. It never sees later messages. So an idea that came to the real person later also comes later here.
- **Behaviour.** It answers only what it is asked, in the person's words and style, briefly, and volunteers nothing. Where its messages give no answer, it says so or decides as the person would ("your call" only where the messages show that attitude).
- **Strictness.** Simulated people are too kind (proposal section 2). The persona prompt is strict, and it is checked once against the real person: the person answers the same questions for one step, and we compare.
- **Model.** `claude-haiku-5-5`, low effort, as in the pilots. The prompt and the gate are code, so both arms get the same person.

## 4. The chain

| Step | Input to the agent | Agent |
|---|---|---|
| 0 | Messages 1 and 2, as the person sent them | Fresh session on an empty Git repository (se arm: `se new` first) |
| 1 to *n* | The next selected change message, as sent | Fresh session on the arm's own code and records from step *k*-1 |

- Each step is a new agent session: no context carries over, only the repository. This tests the records, not the agent's memory.
- Same prompt for both arms. Nothing tells either arm to ask; the person is reachable through one tool in both arms.
- Done marker and budget per step as in SlopCodeBench stage 2. Adapter 2 (waits for background tasks).

## 5. Measures: cost against quality, never cost alone

The headline is **cost against quality over the build and all changes** (gate 1, F1). Measures, product only, never SE's documents:

1. **Errors left**, per step and at the end: hidden checks that fail. The checks are the person's later complaints, as black-box checks of the running product (browser or CLI, as the product needs). Written once, before any run, from the messages alone.
2. **Correction rounds**: one round is one time the person sends delivered work back (gate 1, F5). The simulated person reviews each delivery against its gated messages and sends it back when it would have; the round count is a quality measure, not effort.
3. **The person's effort**, apart from correction rounds: questions answered and words written in those answers.
4. **New regressions per step**: checks that passed before and fail now. Carried misses are counted apart.
5. **Facts found**: for each fact in the gated messages, whether the arm asked for it or handled it.
6. **Cost**: tokens and minutes per arm, with SE's own steps apart (from the transcript; `LESSONS.md` L11). Also points of the weekly limit (L14).
7. **Code quality on program files only**; the agent's own tests counted as cost (L9).

Quality = errors left plus correction rounds (fewer is better).

**Reading the result: three zones, not pass marks** (gate 1; the person's correction). Quality, style and vision are hard to measure, so the result is read as a zone, not scored against exact limits.

| Zone | What it looks like |
|---|---|
| **Clear failure** | Far more cost, and no clear gain in quality. |
| **Clear win** | The same quality at clearly lower cost, or much better quality at a cost in proportion to the gain. |
| **The middle** | Neither is clear. |

- SE is expected to start in the middle. A result there is the expected first outcome, not a failure. Iterations should move SE toward the win.
- Rough markers of scale only, not limits: "clearly lower cost" is of the order of 25% cheaper; "much better quality at a cost in proportion" is of the order of half the errors for about 5× the cost; "far more cost" is of the order of 20×. They show what size of difference the zones mean.
- The report states the zone and the numbers behind it, with the run noise.

## 6. Arms and size

Three arms, same person model, same prompt, same tools:

| Arm | What it is |
|---|---|
| **bare** | Plain agent, no guidance. |
| **ask** | Plain agent plus one line: "Ask the person for exact examples of input and expected output." The reviewer's steelman (gate 1): it tests whether L3's one behaviour gives SE's gain at almost no cost. |
| **se** | SE at the commit that the person names. |

- If **ask** matches **se** on quality, SE's process adds nothing beyond that line.
- One product.
- Spike: steps 0 and 1, one run per arm (three arms), to check the person model, the gate and the checks. Estimate: about $15 to $30 of list price.
- Run: all steps, 3 runs per arm. Estimate after the spike. Stage 2 used about 45 to 50 points of the weekly limit; this should be much less, but the spike decides.

## 7. Prior art: ColBench and MINT (gate 1, F9)

Both hide facts behind a simulated person. Searched 11 Dec 2026; details to verify by reading the code before use.

| | [ColBench](https://arxiv.org/abs/2503.15478) | [MINT](https://arxiv.org/abs/2309.10691) |
|---|---|---|
| Date | March 2025 (Zhou et al., Meta FAIR and UC Berkeley; with the SWEET-RL method) | September 2023, ICLR 2024 (Wang et al.) |
| Task | Backend programming (Python functions) and frontend design, with a human collaborator over several turns | 586 reasoning and coding problems, chosen to need several turns |
| Simulated person | An LLM that holds the reference artifact and answers the agent's questions | GPT-4 gives natural-language feedback; the authors report it as helpful as human feedback |
| Scoring | Against the reference artifact (hidden tests for backend) | Success rate per number of turns; gain per turn of tool use and of feedback |
| Code | [facebookresearch/sweet_rl](https://github.com/facebookresearch/sweet_rl); data on Hugging Face | [xingyaoww.github.io/mint-bench](https://xingyaoww.github.io/mint-bench) |
| Changes on the agent's own code | No: one artifact per task | No |
| Fresh agent per change | No | No |
| Raw words with later ideas | No: the facts are fixed from the start | No |

**Weighing.** Neither tests what Loop Tuner must test (section 1): chained changes, a fresh agent each time, and ideas that come later. Both are single artifacts with short turns, like ICAE-Bench. So: build Loop Tuner, and take three things from them:

1. **From ColBench:** the person-simulator pattern (it holds a reference and answers only what is asked) and a turn cap. ColBench's backend set is also a cheap test bed for the **ask** arm and for `se next`, before Loop Tuner: small tasks with hidden facts and hidden tests. To check: licence, task count, and whether Claude Code can be the agent.
2. **From MINT:** report quality per round of person interaction, not only the final score; and validate the simulated person against a human once, as MINT did for its feedback (our section 3 already plans this).
3. **From both:** published numbers to compare our person model's kindness with (simulated people are too kind; proposal section 2).

## 8. Risks

- `mb-89/ctrl` is public, so a model may have read it. We report it.
- One product: one product's luck. Results say "on this product".
- The hidden checks are ours, not a third party's. They are written before any run and are not changed after.
- The persona can leak later ideas if the gate fails. The spike tests the gate with questions about later facts.

## 9. What SE must have before the run

If SE still runs only kickoff and 6.1 to 6.3, this benchmark would test those four steps again (`LESSONS.md` L5). Before the full run:

- The installed process model has the steps that the person counts on (stories or requirements, trace, verification), or the person decides to test the four design steps on purpose.
- A change enters SE as a change and marks only the affected steps out of date (`LESSONS.md` L7).
- The "what's next" guidance of section 10 is in place.

## 10. Proposal: guide by "what's next", enforce little

The person's direction: less enforcement than earlier SE versions. The agent does not need to know the whole process. It asks SE what to do next, all the time, and SE answers right.

- **One tool, always first.** `se next` (or `se state`) answers: the next step, what to read, what to write, when to ask the person, and how to finish the step. Its answer is complete enough that the agent needs nothing else.
- **Strong bias, not walls.** The agent file and SessionStart tell the agent to call `se next` at the start, after each step and whenever unsure. Few refusals: perhaps only push to the default branch (so the work stays reviewable). Ownership and trace refusals become hints.
- **The answer must be right.** Stage 2 shows the danger: SE said "green, the work is done" at a new change, and the agent walked all steps again (156 of 156). `se next` must take the new request as a change and name only the steps it touches.
- **Ask the person where a step finds a gap.** A step's review, not kickoff alone, lists what is open and asks the person, instead of writing a low-confidence assumption (`LESSONS.md` L4).
- **Measure adherence from the logs.** Per run: share of steps entered through `se next`, steps skipped, steps redone, questions asked by SE's guidance against by the agent, refusals. This becomes a ledger field set in every benchmark.
- **Test it small first.** On the SlopCodeBench diagnostic set-up (`file_backup`, about $4 per run), before Loop Tuner: does the agent follow `se next` without the extra prompt sentence, and does the cost per change fall?
