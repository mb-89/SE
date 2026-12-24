# What we lose when we delete something

**Bottom line.** SE now says from the trace what a deletion loses, and a push to the default branch stops until a message names the loss.
Run on the commit that took the web server out, it says: "the part PG1.3 Save in place is gone. It served IF5.b, Fill in: a template form goes
out as one HTML file (no program and no test is left for it)". So it would have named the forms.
That commit went to a branch of work, the trial line. There SE warns and lets the push go. A push to the default branch would have stopped, for the
message does not name the forms.

It comes from the owner's words: "If we delete something, the system should tell us what we lose mechanically".

## What you see

One finding for each thing that went. It says what the thing did, what it was for, and which use cases, stories and values counted on it.

| Where | What happens |
|---|---|
| Push to the default branch, by hand or with `se push` | An error (chk-124, `trace.lost`). It stops the push until the thing is back, or a commit message names it |
| Push of a branch of work | A warning; the push goes |
| A loss that a message names | Told as a warning, with the commit; the push goes |
| `se check --trace` | The list, before anybody commits |
| The brief of the reviewer at a gate | The list, and the question whether the project can do without each |

The level is a setting, as for each rule: `rule.chk-124.level`.

These are losses: a part of the plan with its last program, a module or a folder with its last program, a command, the supplier of an output that
somebody still takes, a story, use case, requirement or facet, and the last test of one. Code that moved, a new text and one test of several are none.

## What it says of the real deletions

Each commit was compared with the one before it. "Named" means that the message of the commit names the loss, so SE tells it and does not stop.

| Deletion | What SE says | Stops |
|---|---|---|
| The web server (5e196a489) | The part PG1.3 Save in place served IF5.b, the form for a colleague: no program and no test is left for it. People need it for UC15 and UC17, Stories 11 and 15. The door to the browser went too, and the trace does not say what it was for | Yes: the first |
| 1, table of old refusals | Nothing | No |
| 2, scripts of the old plan | Three folders of scripts went; F54.e wants the scripts of a step kept | Yes: two of the three |
| 3, moving a project to a newer SE | The command `se cfg renew` | Named |
| 5, principles measured | The code that held SE to your principles; it served F22.g, the overhaul | Yes |
| 6, notes in an artifact | Two parts: AB7 served IF1.f, and LN1.2 served F54.b, the notes (UC9, Story 7) | Yes: both |
| 7, risks by a command | The command `se raid` | Named |
| 7, second part | Nothing | No |
| 8, late ideas by a command | The command `se change`, and nothing tests F37.b any more (UC11, Story 3.2) | Named |
| 10, named values | Three parts; nothing is left for F63.a to e, nor C11 (UC4, Stories 2 and 3) | Named |
| 11, benchmark | The module; nothing is left for F55 and IF7 (UC13, Story 9) | Named |
| 11, second part | Nothing | No |
| 12, smaller review of a late change | Nothing tests F37.e any more (UC11, Story 3.2) | Named |

## One loss that nobody named

The last 60 joins of the trial line gave 6 errors, in 2 of the joins. One is the big join of the features above. The other is new: 7a3d6cd5
deleted the part CK5.1, "Merge dev into the release branch locally while work goes on". It was the last program for F15.a, the merge of
a release in the background (UC7, Story 5). The requirement still says that SE does it, and only the page of its design is left.

**Proposal:** the owner decides whether F15.a goes, or the merge comes back.

## What the trace did not know

- **The server and the forms on your own computer.** The plan linked the server to the form for a colleague (IF5.b), and not to a person who fills
  in a form of their own step. No use case said that. So SE names the forms, and not that use. The branch of the web server adds the use case.
- **The door to the browser** named no requirement, and no part of the plan had its folder alone.
- **The tests of the server** had no line `serves:`. They named their part in plain words only.
- **A command** names no requirement. SE says what a person did with it, and which story still names it, but not which requirement it served.
- **The folders in the plan are old in places.** The parts of the benchmark stand at `tools/benchmark`, and the code was at `se/tools/benchmark`.
  SE found the module by its own manifest and its tests.

## Limits

- A function that goes out of a file that stays is seen only by its tests.
- A sentence of a requirement that no longer holds is not seen while another test serves the same facet. So number 3 does not name Q6, and number 5
  does not say that the chapter on the principles is gone.
- False alarms: of number 2, the old scripts named F54.e in a comment, and SE takes that as what they were for.
- In a clone that lacks the commit where the work began, SE says that it did not compare.
- The check took 0.1 to 5 seconds for each of the 60 joins. A push that deletes nothing pays for one list of changed files and the texts of these files.

## Provisional decisions

| Decision | Instead of | If you say no |
|---|---|---|
| A loss that nobody named stops a push to the default branch | A warning only | Set the level of chk-124 to warning in `se/internal/sentinel/module.yaml` |
| On a branch of work it is a warning | An error there too | The three lines in `checks.Lost` that lower it go |
| A message that names the thing is enough | A yes of the owner for each loss | The loss waits for a yes, as the open looks do (`se fits --yes`) |
| A named loss is still told at each push | Silence, as after a join | SE leaves the named ones out |
| The parts of the plan (`packages.yaml`) count as what code is for | Only the lines `serves:` in code | SE would have said nothing of the forms |
| F31 has a new facet h, "Loss" | A requirement of its own | The facet becomes a requirement, and its tests name that |
