# Loop Tuner: design (draft for the person, 11 Dec 2026)

Part 3 of `ch8/benchmark-proposal.md` (branch `concept-research`), changed by what stage 2 taught us (`LESSONS.md`). Nothing is built or run yet. Spike after the weekly limit resets (Sunday 13 Dec, 00:00 UTC), and only when the person says go.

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

## 5. Measures (product only, never SE's documents)

1. **Hidden checks pass**, per step: the complaints, as black-box checks of the running product (browser or CLI, as the product needs). Written once, before any run, from the messages alone.
2. **New regressions per step**: checks that passed before and fail now. Carried misses are counted apart.
3. **Questions and person words**, per step and arm.
4. **Facts found**: for each fact in the gated messages, whether the arm asked for it or handled it.
5. **Cost**: tokens and minutes, with SE's own steps apart (from the transcript; see `LESSONS.md` L11).
6. **Code quality on program files only**; the agent's own tests counted apart, as part of cost (`LESSONS.md` L9).

## 6. Arms and size

- **bare** and **se** (SE at the commit that the person names). One product.
- Spike: steps 0 and 1, one run per arm, to check the person model, the gate and the checks. Estimate: about $15 to $30 of list price.
- Run: all steps, 3 runs per arm. Estimate after the spike. Stage 2 used about 45 to 50 points of the weekly limit; this should be much less, but the spike decides.

## 7. Risks

- `mb-89/ctrl` is public, so a model may have read it. We report it.
- One product: one product's luck. Results say "on this product".
- The hidden checks are ours, not a third party's. They are written before any run and are not changed after.
- The persona can leak later ideas if the gate fails. The spike tests the gate with questions about later facts.

## 8. What SE must have before the run

If SE still runs only kickoff and 6.1 to 6.3, this benchmark would test those four steps again (`LESSONS.md` L5). Before the full run:

- The installed process model has the steps that the person counts on (stories or requirements, trace, verification), or the person decides to test the four design steps on purpose.
- A change enters SE as a change and marks only the affected steps out of date (`LESSONS.md` L7).
- The "what's next" guidance of section 9 is in place.

## 9. Proposal: guide by "what's next", enforce little

The person's direction: less enforcement than earlier SE versions. The agent does not need to know the whole process. It asks SE what to do next, all the time, and SE answers right.

- **One tool, always first.** `se next` (or `se state`) answers: the next step, what to read, what to write, when to ask the person, and how to finish the step. Its answer is complete enough that the agent needs nothing else.
- **Strong bias, not walls.** The agent file and SessionStart tell the agent to call `se next` at the start, after each step and whenever unsure. Few refusals: perhaps only push to the default branch (so the work stays reviewable). Ownership and trace refusals become hints.
- **The answer must be right.** Stage 2 shows the danger: SE said "green, the work is done" at a new change, and the agent walked all steps again (156 of 156). `se next` must take the new request as a change and name only the steps it touches.
- **Ask the person where a step finds a gap.** A step's review, not kickoff alone, lists what is open and asks the person, instead of writing a low-confidence assumption (`LESSONS.md` L4).
- **Measure adherence from the logs.** Per run: share of steps entered through `se next`, steps skipped, steps redone, questions asked by SE's guidance against by the agent, refusals. This becomes a ledger field set in every benchmark.
- **Test it small first.** On the SlopCodeBench diagnostic set-up (`file_backup`, about $4 per run), before Loop Tuner: does the agent follow `se next` without the extra prompt sentence, and does the cost per change fall?
