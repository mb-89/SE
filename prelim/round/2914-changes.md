# What #2914 needs to take in the work of #2521 and #2579

Only on this branch. #2914 (the agent does its own work and owns its output) is built and waits for the person. #2521 (ask, and lead with the point) changes the same files, and the person gave most of its rules on 24 December. So its work goes in with #2914, and one yes closes both. The new text of #2521 says so.

The same holds for #2579 (each answer of `se next` ends with what waits for the person): one line, built, with nothing to ask. Part 5 has its steps. Where a part below says "this issue and #2521", #2579 is the third.

Bottom line: an agent joins two branches, adds three sentences and two rules by hand, runs the tests that cost nothing, and hands #2914 in again.

## If their yes comes before the join

Then #2914 goes in as the person read it, with nothing of this list. Nobody slips these rules in after the yes. #2521 stays open and gets a text of its own. Its branch `work/PS7` still joins `main`. So put the new text on #2914 only when the joined branch has its tests green. Look for a yes once more just before.

## 1. Join the branches

- Start from `provisional/2914-repair` (`222c08d62`). It is ahead of `work/PS7.1`.
- Merge `work/PS7` (`0b3caa622`). A dry join (`git merge-tree`, 27 December) has no conflict, but both branches bring a judged case with the ID `F8.vh`. The one of `provisional/2914-repair` keeps it, for the text of #2914 names it. The one of `work/PS7` (the page from a vague brief) becomes `F8.vk`. That ID is free on `main` and on both branches. `F8.vi` and `F8.vj` stay.
- `prelim/round/2914-repaired.md` on that branch is the newest text of #2914, version v6. The changes below go into that one. It leaves the branch before the hand-in.

## 2. Add by hand, from `34464426` on `provisional/answers-24`

That commit stands on newer work and does not merge. Take these sentences.

In `se/internal/agent/agents/se.md`, "How you work, in every project":

- Behind "not your steps, your reasons or how SE works.": "Explain more when they ask."
- Behind the line "When the person corrects you, follow it for the rest of the session.", a new line:

~~~~
- Finish the work in hand, unless the person says otherwise. What a remark asks of you depends on what it says. A correction
  or a stop counts at once. A remark for the notes you keep: "noted" is answer enough, and you act on it when they say so.
~~~~

In the part "How you work in an SE project", behind "the next retro reads it." of the line on `se note`: "A remark for the notes goes there too."

In `se/internal/agent/start/identify_test.go`, `TestTheAgentLeadsWithThePoint`, the four sentences of that commit, first and red:

~~~~
"Explain more when they ask",
"Finish the work in hand, unless the person says otherwise",
"A correction or a stop counts at once",
"A remark for the notes you keep: \"noted\" is answer enough",
~~~~

In `RULES.md`, at the end of the first rule ("End every turn with the one thing."): "Give the point, and explain more when they ask." And one new rule, for `main` does not have the rule that the commit changes there:

~~~~
- **Finish the work in hand,** unless the person says otherwise: a correction or a stop counts at once. A remark for the notes is kept, "noted" is
  answer enough, and nobody acts on it until they say so.
~~~~

In `ch6/i2/trace65.json`, the texts of F8.e and F8.h, as that commit has them. `requirements/F8.md`, which it changes too, is not on `main`.

## 3. The text of #2914

- `where`: add `RULES.md` and `ch6/i2/trace65.json`.
- `refs`: "#2521, closed: ask, and lead with the point" is wrong, for #2521 is open. New: "#2521: ask, and lead with the point; its work goes in here, and the yes closes it".
- Versions, new row: `| v7 | 2026-12-27 | Rework | | Takes in the work of #2521 |`
- Deviations, new row:

~~~~
| DV9 | The rules of #2521 are in: ask for an example where the wish is unclear, do not ask what a file answers or what the agent can decide, explain more only when asked, finish the work in hand before a side remark, and put the question last. With three more judged cases (F8.vi, F8.vj, F8.vk) and two sentences in `RULES.md`. | They stand in the same files and serve the same thing. The person gave the rules on a point first and on side remarks on 24 December (q31 and q32, as the record sums them up). The others are an agent's, and the person has not read them. |
~~~~

- "For the builder", new point: "The yes to this issue closes #2521 and #2579 too: the agent that merges this one closes them as "not planned", with a comment that quotes the yes."
- M1 and "What was checked": say that the text as a whole ran with no real agent. Five cases of #2914 and three of #2521 passed on a real agent, each set with its own older text (for #2521 the message of `f3ddd2507` says so).
- That the agent notes a word that you prefer (DV3) leaves the opening for want of room. DV3 keeps it.

The new opening, for the Overview and for the Implementation (120 words):

~~~~
**What it is.** New rules for your agent in every project.

**What changes for you.**

- The first sentence answers your question; more when you ask. After failures: cause, repair or need. `/se:next` ends with what waits for you.
- It does what its tools can do, and finishes before side remarks, unless you correct it. It asks when your wish is unclear, rules differ or undoing is hard.
- Not tried yet: the whole together, looking facts up, hard-to-undo acts, side remarks, resuming work, starting nothing unasked.

**What you decide.** An agent approved part of the plan; you have read none. Your yes takes all and closes "Ask and lead with the point" and "The one thing". Nothing else to decide.
~~~~

## 4. Tests

- `se test` on `se/internal/agent/start/identify_test.go` and `se/internal/install/install_test.go` (`TestAgentFileNamesUndo` reads sentences of `se.md`), and on the tests that read the tables of the cases in `se/tests/`.
- Then what `se test` chooses. For `se.md` that can be over 1400 tests: say in the text what ran and what did not.
- No paid run: never set `SE_REAL`, `SE_PAID` or `SE_SUITE`. The judged cases run only when somebody switches them on (q40), in a release or an overhaul (passed on by the integrator).

## 5. The line of #2579

- Merge `work/WQ1.4` (`1741041ea`) into the joined branch. A dry join with `provisional/2914-repair` (27 December) stops in one file, `se/internal/msg/kit/fixtures/item/manifests-built-into-se.yaml`: `main` deleted it, so it stays deleted.
- In `onething.go`, take the newer sentence of `provisional/dev-next`, "need: none known, for this repository has no cards of se-flow", only where se-flow does not manage the project (`m.flow()` is false). Where it does and this machine has no saved list, keep "need: not known: SE has no queue of se-flow for this repository": SE never says "none" when it does not know. `notKnown` in the tests gets both cases.
- Add, first as a red test `TestTheNeedNamesAnOpenGate`: with no list of se-flow, the first open gate of `work/state` is the need: "need: bless gate-2 or send it back", and `needs_person` is true. With a list of se-flow the list alone counts.
- Tests: `se test` on `se/internal/work/`.
- In the text of #2914: `where` gets `se/internal/work/`; `serves` gets `F7.e`; `refs` gets "#2579: what waits for the person ends each answer of se next; it goes in here, and the yes closes it". Deviations, new row:

~~~~
| DV10 | Each answer of `se next` ends with `need:` and what waits for the person, or "none" (#2579). With more than one issue it gives the number, and how to ask which one is worth most. | It is one line, it asks nothing, and it is about the same thing: how an answer ends for the person. |
~~~~

- "No apology" and "stop" (beside "correct") left the opening for want of room. The point of #2914 on failures and DV9 keep them.
