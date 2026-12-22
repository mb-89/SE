# A gate as an issue

**Bottom line.** It works, with some 900 lines less code. The agents hand in a gate as one small issue. Your bless passes it, and the merge
brings the bless into the project. SE asks GitHub nothing. The spike is on `work/gate-issue` (SE) and `work/step-issue`
(se-flow), both unblessed.

The `.txt` files here are the whole new texts of the issues. They are no `.md` files, because SE would count each as a second
item with the same ID. Nothing here is on an issue.

| Issue | What the new text changes |
|---|---|
| The gate steps (#2515) | Two sentences: a gate passes by the bless of its issue |
| The verdict on a gate (#2516) | New: the form, the lines in the merge, what goes |
| The notes before a gate (#2517) | The issue asks for the backlog; the file with your answers goes |
| The review of a late change (#2518) | The base is the last review, so a repair before the bless is a small review too |
| The process followed, green points and open points (#2519, #2601, #2816) | No change: they do not touch who passes a gate |

## How it runs

1. `se gate-6` ends the gate and writes the text of the issue into `.se/issues/gate-6.md`.
2. The agent pushes the branch `work/gate-6` and runs `new step` of the flow tool. The issue waits for you at once.
3. You bless it, and the flow tool merges. The message of the merge has the lines `SE-Issue`, `SE-Blessed` and `SE-Step`.
4. SE reads them in Git, and the gate is passed.

I walked steps 1, 3 and 4 in a sandbox, with the built programs and real Git. The flow tool accepted the text of step 1.

## What the design carries

- **Backlog answers:** yes. Each item is a question in the issue. "Into the work" is a change of a file on the branch.
- **A gate whose chapter changed later:** yes. SE compares the history, as before.
- **A gate that failed twice:** yes. The gate stays open and the issue stays the same. After two send backs the flow gives it to
  a session and no more to a cheap run, as for every issue.
- **Green points (WQ7.2) and the check that the process was followed:** not touched.

## What does not fit

1. **"Passed with fixes" costs a second bless.** You bless with changes, the agent makes them, and you bless the result. The old
   design let the gate pass at once.
2. **A squash loses the gate.** SE then asks for it again. SE's own project merges with merge commits, so it is safe there.
3. **A gate that opens again needs a new issue** with a new ID, such as `gate-6.2`. The agent must change the ID by hand today.
4. **It is no proof that it was you.** An agent with your GitHub token can bless every issue. The guard stops an agent that
   writes the lines into a commit, and a script gets by. On `main` only the merges of the flow tool count, if a rule of
   the repository allows nothing else there.

## What the spike removes

- The question y or N of `se gate-6`.
- The request `gate/verdict` with its ports, and its place in `acts.reserved`.
- The commit of a verdict with four kinds of lines, and the check that each fix is named.
- The line "work on:" of `/se:next`, and the state `failed` of a gate.

Nobody calls `vc.PushGate` any more. An open issue wants to remove it (#2804), so it stands on the list of unreached parts again.

## Open

- **A project without GitHub:** no merge writes the lines there, so no gate passes. Proposed: you type y in your own terminal,
  and SE writes the same lines. It is the same question as for a release.
- **Not tried:** the flow tool has not merged a real step issue on GitHub yet. A test of its page reads and blesses one at the width of
  a phone.
