# Report on the sixteen texts

The texts are those of the commit a2b702e30, from main 35419b6. Nothing was put on an issue.

## Checks

Each text passes `check <file>` with SE's copy, with 56fe1c9, and with 56fe1c9 `--was` the issue as it is, with no warning. `check --card` could not
run: it refuses issues in a waiting state. Each issue had a fresh writer and a fresh reader. The last edits came after the readers; no reader has seen the
final wording.

Also changed, for the check: the front matter `group` and `in` went to "For the builder". New files in `where` got "(new)". Old labels of the Versions were cut to
6 words, with the full words under "For the builder". (The tool's text says to leave old rows as they are, but a plain `check` refuses the long ones.) "The owner" is now
"the person" in 2634, 2717 and 2834.

## Each issue

| Issue | Words | What is the person's |
| --- | --- | --- |
| 2618 | 120 | 1 question: does the install bring Claude Code? It counts for #2619 too. |
| 2541 | 120 | 1 question: may SE make GitHub's download page? It waits for #2902, which is sent back. |
| 2834 | 120 | 1 question: a model reads the issues at each overhaul, about 3 dollars each time (a guess). If the person's word of 27 December covers this reading, the question can go. |
| 2610 | 119 | No question any more: F54.e and F22.i settle it. Hardly theirs. It waits for #2902. |
| 2627 | 117 | 1 question: the new code or their own file? It counts for #2626 and #2628. On GitHub #2626 still asks it as its OP1. |
| 2717 | 120 | No question row. The yes means no release document; the opening says so, with the way to object. |
| 2712 | 120 | No question row. The four questions stand in the opening, and the yes takes them. "Who answers in chapters 1 to 4" is settled as together, by the person's words on the first four chapters. It has se:parked. |
| 2564 | 103 | The example, word for word. Only the yes that closes it. |
| 2918 | 107, and 36 in the Implementation | Send back "close" closes it, "keep" saves a part, Bless would put the old build in. |
| 2985 | 120 | The example was not taken as it stands. "You say yes only to the start and end of each, and to five real choices" is untrue: the rules of chapter 7 (`se/process/chapters/5-8/ch7.cue`) still ask the person to bless what touches the product. It also had 134 words. |
| 2906 | 115 | Content kept, no question. q41 allows it already, so the design perhaps need not come to them. |
| 2903 | 120 | No question row. It says no private page, and how to object. |
| 2634 | 120 | No question. The yes covers paid runs with no amount set. |
| 2622 | 120 | No question. Its blocker #2619 is in the backlog, so a yes starts nothing now: perhaps do not show it yet. |
| 2560 | 116 | No question. It reads "Bring the server back in" as forms only. |
| 2559 | 119 | Nothing to decide; perhaps not theirs, or one yes together with 2560. |

## What the readers found that mattered

These stand in the openings now:

- 2541: each release also publishes the pages of the unfinished version.
- 2622: after a no, SE refuses the old documents, and each session reminds the person.
- 2906: it runs in each project that uses SE, and the build itself includes one paid overhaul.
- 2834: a yes is standing consent.
- 2559: a colleague's answers go in at once.
- 2627: the speaker can echo without end.
- 2712: SE does not notice a forgotten item.
- 2610: nothing clears the folder yet.
- 2918: the "keep" way was lost.

## To act on

1. The private page for retros: 2903 closes it as no, while #2572 on GitHub asks it (OP4) and recommends yes. One of the two should ask.
2. #2617 went to the backlog because 2610 asks its question. It no longer does, so somebody must bring #2617 back.
3. #2568, #2573 and #2574 are in the backlog with the note that #2564 asks their question. It does not, so its closing brings none of them back.
4. The last part of q30, "SE says what is lost when something is deleted", has no issue. Nor has the clean-up of the history (q12; its text is
   `new-history-clean-up` on `provisional/sweep`).
5. 2906 starts its agents in its own way; 2985 (CH7) wants the common one. Its limit of one second for a hook may clash with the two seconds of #3030.
6. 2622: there is no way out for a document whose old answer no longer fits. SE also writes the settings file itself, which may clash with q45.
7. 2618: no check on a real Windows is planned.
8. 2634: somebody must name an amount in dollars. Its Design is out of date in two places (#2633 is done).
9. 2985: its Design still says of #2564 that a test is left there; #2564 gives it to #2560.

The points 5 to 8 also stand under "For the builder" of their issues.

## The ten issues whose text 2985 changes

One helper read them on GitHub on 27 December. The quotes were not checked a second time.

- **2526:** the mark is moved by the bless of an issue, not by a button or a request. Wrong: the Overview ("The button "Backlog" asks for the reason"), Design 7, and
  Design 8 (it refuses every agent). The person's words on confirming the backlog at the gate are missing.
- **2527:** a removal belongs to the issue that made it unneeded, and that bless is the yes. Wrong: "It removes them only on your yes", Design 4, CH1, CH6.
- **2528:** the next gate has to wait for the idea; the Overview and Design 3 only name it. From q18, not from 2985: "the issue goes back to `wait-input`" is wrong.
- **2564:** fits; written here.
- **2568:** becomes a page only to read, and the last one. Out: the serving, the buttons Bless and Fail, `Verdict`, F61.d, OP1 to OP3. It waits for #2560, not for PG5.
- **2573:** becomes the issue of a benchmark. Out: the title "Benchmark ask page", the button, OP1. Keep OP2 and OP3. Add the question of the six small tasks.
- **2574:** becomes the issue of a release with one yes. Out: "on its own page", the button, OP1, OP3, OP4. Keep the exact version and tree, and the second check before the push.
- **2593:** SE's own bless requests go. Wrong: OP2, D1 "In SE: none", D2 "stays as it is", the bottom line. `where` needs SE's files.
- **2617:** uses the decisions of the retro, with no list of its own. Out: the `decided` map and rule 1.
- **2714:** the decision leaves the template (the field, section 4, CR3, CR4). It waits for #2528. Its send-back of 27 December asks for more.

## Refusals

- The first command (clone and build of se-flow, fetch of the branches) was denied by the permission check. Repeated once, unchanged, as the refusal said, it was allowed.
- The guard shell.inline-code stopped `node -e` or `python3 -c` for the worker and some helpers, and `gh issue view` was refused once. Each time the
  named remedy was used, or the command was left out.
