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
3. You bless it, and the flow tool merges. The message of the merge says who blessed which issue, for which step, and
   for which evidence (two hashes).
4. SE reads them in Git, and the gate is passed.

I walked steps 1, 3 and 4 in a sandbox, with the built programs and real Git, once with squashes and once with merge commits.
The gate was passed, and a merge of another issue changed nothing. After a change of the chapter it opened again as `gate-6.2`, and
passed again. The flow tool accepted both texts.

## A squash

A squash drops the commits of a branch, and with them the end of each step. The flow tool writes the message of the squash. So it
copies the newest end of each step into it, with the hashes of what the step read and of what it wrote. SE counts a copy only
while the text is the one of its hash. So a report that somebody changed after its end is seen, and a card that brings in the
end of a gate blesses no gate.

## What the design carries

- **Backlog answers:** yes. Each item is a question in the issue. You forward "into the work" to a later issue.
- **A gate whose chapter changed later:** yes. SE compares the history, as before.
- **A gate that failed twice:** yes. The gate stays open and the issue stays the same. After two send backs the flow gives it to
  a session and no more to a cheap run, as for every issue.
- **Green points (WQ7.2) and the check that the process was followed:** not touched.

## What does not fit

1. **A squash by hand, or a rebase, loses the gate.** Only the flow tool writes the lines. After the button on the page of GitHub,
   and after a rebase, SE asks for the gate again.
2. **Steps that ended before this change** name no hash of what they wrote. A squash does not copy them, and they look undone after
   it. `se step done <step>` repairs that, as today.
3. **It is no proof that it was you.** An agent with your GitHub token can bless every issue. The guard stops an agent that
   writes the lines into a commit, and a script gets by. On `main` only the merges of the flow tool count, if a rule of
   the repository allows nothing else there.

Two points of the first report are gone. A bless with changes is a bless with a line `forward to #12: <fix>` (#2597), and the gate is
passed at once. `se gate-6` finds the next free ID itself.

## What the spike removes

- The question y or N of `se gate-6`.
- The request `gate/verdict` with its ports, and its place in `acts.reserved`.
- The commit of a verdict with four kinds of lines, and the check that each fix is named.
- The line "work on:" of `/se:next`, and the state `failed` of a gate.

Nobody calls `vc.PushGate` any more. An open issue wants to remove it (#2804), so it stands on the list of unreached parts again.

## Open

- **A project without GitHub:** no merge writes the lines there, so no gate passes. Proposed: you type y in your own terminal,
  and SE writes the same lines. It is the same question as for a release.
- **Not tried:** the flow tool has not merged a real step issue on GitHub yet. If GitHub adds a paragraph of its own below the message of a
  squash, Git does not read the lines above it. A test of its page reads and blesses one at the width of
  a phone.
