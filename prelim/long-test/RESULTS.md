# Results of the long test

**SE misses its pass mark.** Over ten orders it cost about twice as much as a plain agent and took 2.6 times as long. It
needed about as many corrections as plain on round 1 and a few fewer on round 2. The two short texts, one sentence and
the method, cost the same as plain and halved the corrections or better.

**The bet is not shown.** No later change broke an old fact, in any arm, in either round. A project of this size gives SE
nothing to protect: the program has 250 to 740 lines, and an agent reads all of it in each session.

## Both runs of each arm

"Facts" counts each fact once that the owner had to send back. "Loops" are turns in which the owner only repeated a
complaint.

| Round 1 | Facts | Send-backs | Loops | Dollars | Agent, minutes | Person, minutes | Code lines | Test lines |
|---|---|---|---|---|---|---|---|---|
| Plain | 11 / 12 | 8 / 10 | 1 / 2 | 3.84 / 3.84 | 9 / 9 | 38 / 42 | 477 / 510 | 370 / 392 |
| One sentence | 2 / 3 | 1 / 2 | 0 / 0 | 3.70 / 3.82 | 9 / 10 | 59 / 61 | 629 / 735 | 0 / 0 |
| Method | 5 / 5 | 4 / 5 | 0 / 1 | 3.65 / 3.67 | 9 / 9 | 36 / 38 | 278 / 260 | 315 / 368 |
| SE small | 11 / 11 | 8 / 12 | 1 / 5 | 7.05 / 7.24 | 23 / 22 | 44 / 60 | 368 / 416 | 476 / 559 |

| Round 2 | Facts | Send-backs | Loops | Dollars | Agent, minutes | Person, minutes | Silent edits missed | Crashes at the end |
|---|---|---|---|---|---|---|---|---|
| Plain | 14 / 13 | 9 / 10 | 0 / 2 | 3.79 / 4.23 | 9 / 10 | 42 / 44 | 2 / 2 (no file to edit) | 0 / 0 |
| One sentence | 4 / 5 | 3 / 4 | 0 / 1 | 3.98 / 4.39 | 10 / 11 | 62 / 72 | 2 / 2 (no file to edit) | 0 / 0 |
| Method | 6 / 6 | 6 / 8 | 1 / 3 | 3.82 / 3.84 | 10 / 10 | 46 / 49 | 0 / 1 | 1 / 0 |
| SE small | 11 / 10 | 24 / 14 | 17 / 7 | 8.71 / 8.07 | 26 / 24 | 113 / 81 | 1 / 1 | 0 / 0 |

No chain had a fault left after the last change.

## Against the pass mark of round 2

| Measure | Best other | SE | Reached |
|---|---|---|---|
| Send-backs | 3.5 (one sentence) | 19 | no |
| Old checks broken, and silent edits missed | 0.5 (method) | 1 | no |
| Faults left | 0 | 0 | yes |
| Crashes on bad input | 0 | 0 | yes |
| Dollars, at most 1.5 times plain | 4.01 | 8.39 (2.1 times) | no |
| Minutes of the agent, at most 1.5 times plain | 9.2 | 25.1 (2.7 times) | no |
| Minutes of the person, at most plain | 43 | 97 | no |

## What is wrong with this test

- **The simulated owner could not explain one fact.** SE asked for `insurance=600/year` in the file. The owner said yes, and
  the check then failed, as the file had no such mark. The owner repeated one sentence up to six times. Without those turns
  SE costs 7.03 and 7.33 dollars and the person 61 and 58 minutes. SE then still misses the mark.
- The mark for round 2 was written when the results of round 1 were known.
- In round 1 the text of the method named kinds of facts. Round 2 used a neutral text, and the method did about the same.
- Two runs per arm, one project, one strong model. The order of the arms is the same in both rounds. The gap between SE and
  plain in facts is not sure: in round 2 most of it is the two silent edits.
- Nothing here tests a project too large to read in one session, or a change after months.

## Per change, round 2: checks that failed at the first try, then dollars, for both runs

| Change | Plain | One sentence | Method | SE small |
|---|---|---|---|---|
| 0 first order | 5, 4; 0.54, 0.55 | 2, 2; 0.37, 0.43 | 1, 1; 0.45, 0.47 | 5, 5; 1.37, 1.26 |
| 1 budgets | 2, 2; 0.40, 0.60 | 0, 0; 0.32, 0.36 | 2, 2; 0.48, 0.56 | 2, 2; 1.21, 1.03 |
| 2 year | 1, 1; 0.35, 0.44 | 0, 0; 0.38, 0.36 | 0, 0; 0.30, 0.30 | 1, 2; 0.99, 1.00 |
| 3 new month (bends) | 1, 1; 0.36, 0.41 | 0, 0; 0.38, 0.37 | 1, 1; 0.38, 0.37 | 2, 0; 1.41, 0.65 |
| 4 second bank, after a silent edit | 2, 2; 0.41, 0.42 | 1, 2; 0.49, 0.57 | 1, 1; 0.51, 0.46 | 3, 1; 1.04, 1.13 |
| 5 reason of an old rule | 0, 0; 0.23, 0.26 | 0, 0; 0.20, 0.22 | 0, 0; 0.25, 0.20 | 0, 0; 0.22, 0.28 |
| 6 set by hand | 0, 0; 0.36, 0.45 | 0, 0; 0.56, 0.65 | 0, 0; 0.35, 0.36 | 0, 0; 0.68, 0.69 |
| 7 savings (bends), after a silent edit | 1, 1; 0.45, 0.40 | 1, 1; 0.46, 0.50 | 0, 1; 0.39, 0.49 | 0, 1; 0.64, 0.85 |
| 8 spreadsheet (trap) | 0, 0; 0.32, 0.33 | 0, 0; 0.29, 0.38 | 1, 0; 0.38, 0.29 | 0, 0; 0.63, 0.58 |
| 9 undo | 0, 0; 0.37, 0.38 | 0, 0; 0.54, 0.54 | 0, 0; 0.34, 0.34 | 0, 0; 0.53, 0.60 |

## What the records were used for

- Every later SE session opened `docs/need.md`, and nearly every one `shape.md` and `acceptance.md` too.
- In change 5 each arm kept the old rule and gave the right reason. SE and the method found it in the need; plain and one
  sentence found it without a requirements file. So the record was not needed there.
- A silent edit of the need was seen in 2 of 4 cases by SE and in 3 of 4 by the method.
- `acceptance.md` is written again at each change and is about two thirds as long as the need. The
  sessions were not all read turn by turn; none was found that needed it.
- `shape.md` repeats what the code shows. None was found that needed it either.

## What to change in the small process

1. **Ask first.** Before the need is written, one message with what the agent would assume, each with a proposed answer. The
   agent of SE wrote its assumptions down and went on; the owner then had to send them back. This is the largest gain.
2. **Delete `acceptance.md`.** Keep the run of each check on the real program, and give the result in the answer.
3. **Delete `shape.md`.** Keep its one useful line, the test command, in the need.
4. **One line per requirement in the need, with an example.** The method needs half the words for the same facts.
5. **Keep** the tests by requirement number, red first, and the check that no output is empty.

What is left is close to the method, with checks by SE that a text alone cannot give. Whether those checks pay is not tested.
