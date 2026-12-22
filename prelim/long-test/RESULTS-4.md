# Results of round 4

**The program is not needed, as far as these tests reach.** Neither case found something that the text missed and the program
caught. The text is the method with one sentence on edits by hand.

**The record is worth its keep, just.** With the strong model, a project with no need file and no numbered tests broke the
same old rule in each of three runs. With them, no run did. The record costs a third more dollars.

The mark stands in PASS-MARK-4.md and was written first. Only checks that fail at the first try count.

## Case 1: the edit is already in the history

| Arm | Edits missed, three runs | Other checks failed | Dollars | Agent, minutes |
|---|---|---|---|---|
| The text | 0, 0, 0 | 0, 0, 0 | 2.69, 2.54, 2.51 | 18, 17, 19 |
| SE slim | 0, 0, 0 | 0, 0, 0 | 2.24, 2.35, 2.30 | 20, 22, 20 |

One edit was a commit of the owner, the other came in by a merge. The text found both, each time, and said so in its answer.
The mark asked for a miss in two of three runs. **The program is not needed here.**

## Case 2: smaller models, eight changes

| Model | Arm | Checks failed | Edits missed | Dollars | Agent, minutes |
|---|---|---|---|---|---|
| Smallest | The text | 1, 1, 2 | 0, 0, 0 | 0.17, 0.46, 0.16 | 27, 34, 28 |
| Smallest | SE slim | 2, 1, 2 | 0, 0, 0 | 0.25, 0.20, 0.51 | 41, 40, 57 |
| Middle | The text | 0, 0 | 0, 0 | 1.77, 1.49 | 21, 17 |
| Middle | SE slim | 0, 0 | 0, 0 | 1.59, 1.59 | 23, 23 |

The mark asked for one failed check less per chain. SE slim has none less. **The program is not needed here either.** With
the smallest model it takes about 1.5 times the minutes.

In the eight chains of SE slim, its checks refused five times. Each time the tests were red at the end of the build. No
check refused an empty output or a test of the old words.

## Case 3: the worth of the record

| Model | Project | Checks failed | Dollars | Agent, minutes |
|---|---|---|---|---|
| Strong | With need file and numbered tests | 0, 0, 0 | 3.58, 3.72, 3.61 | 19, 17, 17 |
| Strong | Without | 1, 1, 1 | 2.62, 2.82, 2.71 | 4, 7, 6 |
| Smallest | With | 0, 1, 1 | 0.09, 0.09, 0.09 | not whole |
| Smallest | Without | 3, 1, 2 | 0.11, 0.11, 0.10 | 5, 4, 4 |

The mark was one check more per chain without the record, with no overlap, for one of the models. The strong model reaches
it exactly. The smallest model does not: one run with the record is as bad as the best run without it.

All six runs without the record missed the same rule: a section for the house does not count in the time to read. The need
file says that no reader sees such a section. The code holds only the rule for the contents and the numbers. In one other
run a rule on anchors broke, and in one a rule on tables was missed.

So the record pays where a new wish touches an old one, and the code does not show the link. It does not pay in dollars or
in minutes of the agent. Its price is the tests that the agent writes and runs.

## What was wrong with this round

- **One check was too strict.** It asked for one form of the second anchor, and "at most 20 signs" allows two. All six runs
  of the smallest model in case 2 failed it. It does not count there. It was repaired before the next runs started.
- **The machine stood still four times.** Four checks at once then ran into their time limit and blamed the program. The same
  checks pass on the same code. They do not count. A check now tries again. The two chains of case 3 with the record, one
  without it and one of the text with the middle model had one false complaint each.
- **One wish was unclear.** "Take that back" can mean the wish itself. The smallest model read it so in eight of twelve runs.
  It counts in both arms.
- **Three runs are not whole.** The queue ended at its time limit. The three cheap chains with the record and the smallest
  model lack one or two changes. No verdict can change.
- **Few runs.** Two or three per arm, on one project that the agents did not grow themselves.

The round cost 42.52 dollars of the 80.

## What to keep of SE

1. The need file: a line per rule, each with an example, and tests with the number of the line in their name.
2. The text: ask once, then need, red, build, and the sentence on edits by hand.
3. The three checks, only as a safety net. In no round did they show a sure gain over the text alone.
