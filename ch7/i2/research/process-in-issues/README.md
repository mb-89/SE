# New texts for the open designs

These texts belong to the draft [every process step as an issue](../process-in-issues.md), sections 2 and 6. Its question 1
and the pages are answered. The texts on a release and a benchmark hold only if the owner says yes to questions 2 and 3.
Nothing here is on an issue yet.

- A `.txt` file is the whole new text of the issue with that number, front matter included. It is no `.md` file, because SE
  would count it as a second item with the same ID.
- A `-close.md` file holds the closing sentence. The `-note.md` file changes nothing on its issue.
- Each text starts from the issue as it stood on 22 December. Compare again before you replace one.

| Issue | What the new text changes | Code on a branch must follow |
|---|---|---|
| #2512 Reserved acts | A note only: which acts go later, and by which issue | no |
| #2526 Backlog clip | The bless of an issue moves the mark; both backlog requests go | done as a spike, `work/CK2.4-issue` |
| #2527 Suspects and pruning | A removal is part of the issue that made it unneeded | done as a spike, `work/CK2.5-issue` |
| #2528 Late ideas | A late idea is an issue, and the next gate waits for it | no |
| #2559 Returned form is read | A form comes back as a file only | no: `work/PG2.2` fits |
| #2560 Form page | A file only: no server, no `se open`, no "Send" | yes, `work/PG2.3`: parts go |
| #2563 Confirm on a page | Closing sentence | `work/PG4` is not merged |
| #2564 Cockpit frame | No menu. Only the test that all filters read the same | no |
| #2568 Process view | A file to read, with no button | no |
| #2570 Settings view | Closing sentence | no |
| #2572 Retro page | The report in the session, numbered decisions, and the way of an answer from the chat | yes: start again when #2614 is in `main` |
| #2573 Benchmark page | Closing sentence | no |
| #2574 Release page | Closing sentence | no |
| #2593 Input bless | SE's own requests for a bless go; both open points are answered | no |
| #2617 Scripts at the retro | The decisions of the retro carry the answers, given in the chat | no |
| #2661 Pages on the real hub | Closing sentence, and why only the person can stop it | no |
| #2714 Change request template | The decision leaves the template | yes, `work/TPL1-spike` |
| #2962 Requirements of the flow | The slider, the pages as files, nine more requirements, two records | no |

**Agreed with the session of the gates.** The small form of an issue is called `step`: one hand-in, one bless, and `step:` in
the front matter names the step. The merge message gets `SE-Issue: <owner/name>#<number>` and
`SE-Blessed: <login> <time>`, only for the yes of a person. Both are built on the
branch `work/step-issue` of se-flow and not in its `main` yet. SE's side of the gates is on `work/gate-issue`.

**No new text:** #2558 stays as it is. #2614 is started and stays as it is; #2572 brings what the pages rule means for it.

**Questions that stay in the texts.**

- #2528: when you send a result back, do the issues that wait for it go back too? Recommended: no, they are named and wait.
- #2568: do you want the process view at all? Recommended: yes, but build it last.
- #2714: `se change add` writes an older form until the item templates have their Markdown home (#2768). It needs no decision.

**Six new issues.** They have no number yet. Write them before #2573 and #2574 are closed, for they hold the open finds of
both:

- `new-release.txt`, a release by an issue. It holds question 3 of the draft as its open point: is the bless the release?
- `new-agent-start.txt`, SE starts an agent session. The runner of the flow tool starts an agent already, so it is the one
  place, and SE's own plan for it goes. One question for the owner: do the live tests of the overhaul (#2906) use it too?
- `new-benchmark.txt`, a benchmark run by an issue. It waits for the one above. One question for the owner: which tasks are the
  suite?
- `new-returned-copy.txt`, the comments of a returned copy become notes. It is what is left of #2661.

- `new-step-before-its-result.txt`, for mb-89/se-flow: a step stands before its result, and one without a decision goes in when
  green. It goes on top of `work/step-issue`.
- `new-steps-with-the-person.txt`, the slider in SE. It waits for the one above and for #2516.

**The change for #2714, with no code yet.** On `work/TPL1-spike`, in `se/std/step/change-request/`:

- `content.cue`: `decision!` and `decision_reason!` go. `enters?: =~"^[0-9]+\\.[0-9]+$"` and `dropped?: #Text` come, each with a
  comment line that is its help text. `enters` is optional in the code, for an idea that touches no item yet.
- the version in `template:` becomes 2.0.0.
- `examples/valid/example.json`: the two old fields go, `"enters": "3.1"` comes.
- `examples/broken.json`: the entry "a decision of its own" becomes a patch that adds `/decision`, and it must be refused as an
  unknown field. A new entry sets `/enters` to `later`.

## After the owner's yes

**One word is not enough for the flow tool.** These designs wait for the owner's bless, and no agent may replace the text of one
that waits: the moves from there are the person's. So part 1 is the owner's, in the cockpit. All the rest an agent can do
without a question. `D` stands for `ch7/i2/research/process-in-issues`, and the commands run in the top folder of SE.

**0. The lead, first.** Merge `work/process-in-issues` into `main`, so that the texts have a place that stays. It changes
only files below `ch7/i2/research/`.

**1. The owner, in the cockpit.** The page takes a bless with words as a bless with changes, and the worker then works by
these words. For a design that is one bless. The result comes back later for its own bless, as always.

- **First, close #2661** on GitHub as not planned, with the sentence of `D/2661-close.md`. The cockpit has no button for it. Do
  it before you bless the result of #2662.
- #2563 and #2570: press "Backlog" with the sentence of `D/2563-close.md` and `D/2570-close.md`.
- Bless #2527, #2526, #2593, #2559, #2560, #2564, #2572, #2528 and #2617, each with this line and its own number: "Take
  the text of `D/2527.txt` in `main` in place of this design, and build that."
- #2573 and #2574: press "Backlog" with the sentence of `D/2573-close.md` and `D/2574-close.md`, after step 2 is done.
- Do nothing yet with #2568 and #2714: they come last (step 6).

**2. An agent: the new issues, in this order.**

1. `node .flow/flow.html new work-item D/new-agent-start.txt`
2. In `D/new-benchmark.txt`, add the number of the first one to `blocked_by`. Then
   `node .flow/flow.html new work-item D/new-benchmark.txt`
3. `node .flow/flow.html new work-item D/new-release.txt`
4. `node .flow/flow.html new work-item D/new-returned-copy.txt`
5. In a session of se-flow: `new work-item` with `D/new-step-before-its-result.txt`
6. In `D/new-steps-with-the-person.txt`, add that issue to `blocked_by`, as `mb-89/se-flow#<number>`. Then
   `node .flow/flow.html new work-item D/new-steps-with-the-person.txt`

Each command takes `--dry-run` first. An agent's new issue goes into the backlog. The owner takes it into the plan there. Then a
worker pulls it, hands the same text in as the design, and it waits for the bless.

**3. A worker for each of the two spikes, #2527 first.** Its issue must have the bless of step 1.

1. `node .flow/flow.html claim 2527`
2. `git push origin origin/work/CK2.5-issue:refs/heads/work/CK2.5`. It is a plain step forward. When Git refuses it, somebody
   pushed there: merge that first, never force.
3. Put the new text into the issue: `D/2527.txt` with the chapters Implementation and Field report, from
   `node .flow/flow.html template work-item`. The heads and the tests of the spike are in its commit.
4. `node .flow/flow.html push 2527 <file>`
5. The same for #2526, once #2527 is in `main`: `work/CK2.4-issue` onto `work/CK2.4`. Merge `main` into it before. One conflict
   is known, in `se/internal/agent/agents/se.md`: keep the new rules of both.

**4. Workers for the rest:** #2593, #2559, #2560, #2572, #2564, #2528, #2617, each by the integrator's round.

- #2558, #2559 and #2560 are on `work/PG2.1`, `work/PG2.2` and `work/PG2.3`. They go in this order. The new text of #2560
  takes parts out (part 8 of its design).
- #2572 starts from `main` once #2614 is in it, not from `work/PG12`: that branch holds the code of #2563.
- #2593 and #2528 are in two repositories: the pull request in se-flow comes first.
- After #2526, these branches conflict in the lists that tests compare: `unreached.yaml`, `finding_test.go`,
  `manifests-built-into-se.yaml`, `owns_golden_test.go`. Take both sides, then `se test --update se/internal/resolve`.

**5. An agent: the requirements.** #2962 has no design yet, so an agent may hand its text in:
`node .flow/flow.html claim 2962`, write the Design chapter below `D/2962.txt`, then `push 2962 <file>`. The claim passes
today in a dry run. The round of the integrator would not start it by itself while more than 10 issues wait for the owner.

**6. Last.**

- #2714, once #2528 is in `main`: the owner blesses it with the line of step 1. The change of the code is written above.
- #2568, once a chapter has gone through issues: the owner says whether they still want the page. Yes: bless with the line of
  step 1. No: "Backlog".
- #2512: nothing. Its note only tells which issue changes it.

**What this list does not hold:** the gates (#2515 to #2519) and the form `step` in the flow tool (`work/step-issue`). Their
texts are in `ch7/i2/research/gate-as-issue` on `work/gate-issue`. Until the form is in `main` of se-flow, a late idea or a move of the backlog is a normal work item, with two blesses.
