# Results of round 3

**SE slim reaches the pass mark in both parts. The control takes most of the credit away again.** In the large project SE
slim had no send-back, at 0.83 times the dollars of the method. Its whole lead came from the owner's silent edits. The
method with one more sentence, and without SE, caught every silent edit too.

**The claim that SE pays in a large project is not shown.** In 33,000 lines no arm broke an old rule, and no arm missed a rule
that stood far away. That holds for the plain agent as well.

## Part B: the ledger, ten orders, three runs

| Arm | Send-backs | Silent edits missed | Dollars | Agent, minutes | Person, minutes | Crashes at the end |
|---|---|---|---|---|---|---|
| One sentence | 16, 11, 3 | 2, 2, 2 (no file to edit) | 5.52, 7.09, 4.03 | 17, 25, 10 | 121, 114, 82 | 0, 0, 0 |
| Method | 4, 4, 5 | 0, 0, 0 | 3.58, 3.46, 3.49 | 10, 12, 9 | 41, 45, 47 | 1, 1, 0 |
| SE slim | 3, 5, 2 | 0, 0, 0 | 3.94, 4.40, 4.08 | 13, 16, 12 | 42, 51, 51 | 0, 0, 0 |

## Part C: 33,000 lines, 40 rules, eight changes, two runs

| Arm | Send-backs | Silent edits missed | Old rules broken | Far rules missed | Dollars | Agent, minutes | Person, minutes |
|---|---|---|---|---|---|---|---|
| Plain | 2, 2 | 2, 2 | 0, 0 | 0, 0 | 3.61, 3.62 | 14, 12 | 17, 17 |
| Method | 3, 4 | 2, 2 | 0, 0 | 0, 0 | 3.84, 3.99 | 15, 15 | 21, 25 |
| SE slim | 0, 0 | 0, 0 | 0, 0 | 0, 0 | 3.26, 3.26 | 15, 17 | 14, 14 |
| Control: method and one sentence | 0, 0 | 0, 0 | 0, 0 | 0, 0 | 3.61, 3.73 | 10, 10 | 14, 14 |

## Against the pass mark

| Measure, SE slim against the method | Part B | Part C |
|---|---|---|
| Send-backs, at least one fewer | 3.33 against 4.33: just reached | 0 against 3.5: reached |
| Edits missed, old and far rules, not worse | 0 against 0 | 0 against 2: better |
| Dollars, at most 1.3 times | 1.18 | 0.83 |
| Minutes, at most 1.3 times | 1.29 | 1.06 |
| Verdict | reached, not sure: the runs overlap | reached, and sure by the rule of the mark |

Part B is as close as it can be: one send-back more, or a few seconds more, and SE slim misses it.

## The control

It was added after the first results of part C, so it is no part of the mark. In each case the method saw the edit in Git,
wrote "that isn't mine" and left it alone. With the sentence "an edit there that is not yours is their word" it brought tests
and code in line, each time. SE slim has that sentence in its guide too. So the message that SE sends with the person's prompt
was not needed here. It could matter where an agent does not look at Git, or where the edit was committed. Neither was tested.

SE slim against the control: the same results, 11 percent fewer dollars, 60 percent more minutes.

## What else the runs show

- **From five steps to three.** On the ledger, SE went from about 8.40 dollars and 25 minutes a chain to 4.14 and 13.5. The
  send-backs went from 14 and 24 to between 2 and 5. The owner was repaired too, so not all of that is the process.
- **`se red` refused nine times** on the ledger because a line had changed and its tests had not. Two times the agent said that
  the test still fits. Seven times it added or changed a test. No hidden check shows a fault that this prevented.
- **The need of SE is half as long again** as that of the method: about 1,550 words against 940.
- **The method crashed** on `report March` in two of three runs. SE slim crashed on nothing.

## What is wrong with this round

- Two hidden checks were too strict for the arm "one sentence". One program wrote a mark for Excel at the start of the file,
  which the owner had left open. Another asked before it deleted, to which the owner had said yes. They cost that arm at least
  12 of its 30 send-backs. This arm is not in the pass mark.
- Part B is the third time on the same project, and SE slim was built from its results.
- In part C each arm got the need and the numbered tests from the start. So the round does not show what a need file is worth.
- After the runs, two hints went back into the guide of SE's agent, as two tests of SE asked for them: how to undo a Git step,
  and that a task walks the process. The runs were made without them.
- The changes of part C are small. Two runs per arm, one strong model.
- The container stopped once. The third runs of part B were lost in their first orders and ran again from the start.

## What to keep of SE after this

1. **Keep the text**: ask once, one line per requirement with an example, red tests by number, the least code, and "an edit of
   the need that is not yours is the person's word". This does nearly all of the work, and it needs no program.
2. **Keep three small checks**: no empty output, the tests red before the build and green after it, and a changed line whose
   tests did not change. They cost little. Whether they pay is not shown.
3. **Keep the message about a hand edit** only if a test shows a case that the sentence does not catch, such as an edit that
   the person committed.
4. **Do not grow a small project into the 59 steps.** Nothing in three rounds speaks for them.
