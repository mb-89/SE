# What we lose when we delete something

**Bottom line.** SE now says from the trace what a deletion loses, and a push to the default branch stops until a message names the loss.
Run on the commit that took the web server out, it says: "the part PG1.3 (Save in place: ...) is gone; people need it for UC15 Build on two fronts, UC17
Share work for review; no program and no test names any more IF5.b Fill in: a template form goes out as one HTML file". So it would have named the forms.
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

These are losses: a part of the plan with its last program, a module or a folder with its last program, a command, an output of a module that
another one asked for, a story, use case, requirement or facet, and the last test of one. A move, a copy that goes, a new ID and a new text are none.

A message counts from the commit that deletes the thing on. The head of a merge names a branch and does not count, and neither do the trailers. A
folder is named by its path with a slash. A folder that nobody asked for and that names no requirement is only told.

**A thing with a customer and no reason.** Where somebody asked for the thing and nothing names what it was for, SE says so: "The trace does
not say what it was for". It names who asked for it. For the web server this is the door to the browser: "the module se/internal/io/browser is gone, which
se/internal/pages/data, se/internal/pages/save asked for; the trace does not say what it was for".

## What it says of the real deletions

Each commit was compared with the one before it. "Named" means that the message of the commit names the loss, so SE tells it and does not stop.

| Deletion | What SE says | Stops |
|---|---|---|
| The web server (5e196a489) | The part PG1.3 Save in place served IF5.b, the form for a colleague: no program and no test names it any more. People need it for UC15 and UC17, Stories 11 and 15. The module browser went too, which two folders of the pages asked for, and the trace does not say what it was for | Yes: the first. The message names the second |
| 1, table of old refusals | Nothing | No |
| 2, scripts of the old plan | Nothing: other tests still serve what the scripts named, and nobody asked for them | No |
| 3, moving a project to a newer SE | The command `se cfg renew`, named. The request doc/move, which the settings asked for: no part of the plan names it | Yes: the request |
| 5, principles measured | The code that held SE to your principles; it served F22.g, the overhaul | Yes |
| 6, notes in an artifact | Two parts: AB7 served IF1.f, and LN1.2 served F54.b, the notes (UC9, Story 7). Two requests: notes/artifact and notes/mirror | Yes: the four |
| 7, risks by a command | The command `se raid` | Named |
| 7, second part | Nothing | No |
| 8, late ideas by a command | The command `se change`, and nothing tests F37.b any more. | Named |
| 10, named values | Three parts; nothing is left for F63.a to e, nor C11 (UC4, Stories 2 and 3) | Named |
| 11, benchmark | The module, and its three requests; nothing is left for F55 and IF7 (UC13, Story 9) | Named |
| 11, second part | Nothing | No |
| 12, smaller review of a late change | Nothing tests F37.e any more (UC11, Story 3.2) | Named |

## One loss that nobody named

The last 150 joins of the trial line gave 11 errors, in 3 of the joins, and the last 60 of main gave none. One of the three is the big join of the
features above. One replaced the templates by another system (7520ba101): three parts of the plan went, and the plan still names their old folder. The
third is new: 7a3d6cd5 deleted the part CK5.1, "Merge dev into the release branch locally while work goes on". It was the last program for F15.a, the
merge of a release in the background (UC7, Story 5). The requirement still says that SE does it.

**Proposal:** the owner decides whether F15.a goes, or the merge comes back.

## What the trace did not know

- **The server and the forms on your own computer.** The plan linked the server to the form for a colleague (IF5.b), and not to a person who fills
  in a form of their own step. No use case said that. So SE names the forms, and not that use. The branch of the web server adds the use case.
- **The door to the browser** named no requirement, and no part of the plan had its folder alone. SE says this now by itself.
- **The contracts** do not say what a request is for. Only the parts of the plan name some of them, in `names`.
- **The tests of the server** had no line `serves:`. They named their part in plain words only.
- **A command** names no requirement. SE says what a person did with it, and which story still names it, but not which requirement it served.
- **The folders in the plan are old in places.** The parts of the benchmark stand at `tools/benchmark`, and the code was at `se/tools/benchmark`.
  SE found the module by its own manifest and its tests.

## The script `lost.py` can go

The branch `provisional/overhaul-2` has a script with the same aim, `prelim/overhaul-2/lost.py`. On these thirteen commits the two were compared. The
script says nothing of the web server and of numbers 3, 5, 6 and 7, for it reads only the lines "serves:" and "traces:". It lists two things that SE does
not: an item that keeps some of its tests, and a line of a story or use case that no test walks any more. SE told both for a while. They never stop
a push, and they went for the size. The script was left alone here.

## What went for the size

The rule is 642 new lines now, and was 971. These went, and SE no longer says them:

- a public function that another program asked for;
- a wanted item that has fewer tests than before, and a line of a story that no test walks any more;
- a piece of a part whose rest stays;
- an output that nobody takes any more, and the first words of a package.

## Limits

- A function or a file that goes out of a folder that stays is seen only by its tests. So nothing is said of 8dc34fccd (`guards/line/where.go`, 703 lines, and
  `shell/pwsh.go`, 559), ce7949a98 (`cli/closest.go`), 8710e2861 (`io/programs/redial.go`) and 3bb4db2a7 (`cut64.py`).
- Nothing is said of a program in the top folder, and of files that are no code for SE, such as `.sh` and `.html`.
- A text that loses its meaning is no loss for this rule, such as a facet that says "nothing." now. The open looks ask about it.
- A sentence of a requirement that no longer holds is not seen while another test serves the same facet. So number 3 does not name Q6.
- A message that names the thing counts whatever it says of it, also "G1.1 stays".
- A part that was built anew at another place is a loss until the plan names the new place, or a message names the part.
- On a branch of work, what the default branch never had is not told when it goes.
- In a clone that lacks the commit where the work began, SE says that it did not compare.
- The check alone took at most 1.8 seconds for each of the 150 joins, and 1.3 seconds for the largest, bd54107c5. A push that deletes nothing reads only
  the changed files.

## Provisional decisions

| Decision | Instead of | If you say no |
|---|---|---|
| A loss that nobody named stops a push to the default branch | A warning only | Set the level of chk-124 to warning in `se/internal/sentinel/module.yaml` |
| On a branch of work it is a warning | An error there too | The three lines in `checks.Lost` that lower it go |
| An ID in a comment of the code counts as a use, beside the lines "serves:" | Only these lines | SE says "no program names it" of items that the code names |
| A message that names the thing is enough | A yes of the owner for each loss | The loss waits for a yes, as the open looks do (`se fits --yes`) |
| A named loss is still told at each push | Silence, as after a join | SE leaves the named ones out |
| The parts of the plan (`packages.yaml`) count as what code is for | Only the lines `serves:` in code | SE would have said nothing of the forms |
| F31 has a new facet h, "Loss" | A requirement of its own | The facet becomes a requirement, and its tests name that |
