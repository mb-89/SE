# What the second reader found on the gate pieces and the call pieces

Of 24 December, on `provisional/TL2.3-on-main` 39ccd5b41 and `provisional/gates-on-main` f7e55e9db. "run": played with the built program in a toy project. "read": seen in the code only.
Each repair has a test that was red first. The reader plays the steps again before a piece goes to main.


## CALLS (TL2.3-on-main 39ccd5b41, paths in tools/call-listener/)
- C1 run, control/map.go namedItem (about 222): items in the order "3","1"; said "Comment 1. Anna takes that from now on. Comment 3. Make it blue please." Came: all to item 3, item 1 silent. Items 2626, 2627, said "Now 2627. ... Issue 2626. ...": nothing mapped. An ID of one letter is never found. Should: after a reference word an exact ID wins over the place; a bare number of 3 or more digits that is an ID counts.
- C2 run, map.go 220-235: "RC1 stays blue. That was RC1, now RC2. Anna takes that from now on." Came: the draft at RC1, RC2 silent. Should: the ID named last.
- C3 run, map.go draft: "RC1 now. Blue is hard to see at night. Red." Came: "Blue is hard to see at night.". The answer "Red." is lost; state the rule in the text at least.
- C4 run: "At this point one could also ask Bob." is taken as named item 1.
- C5 run, tee.go plan: call on "Headphones (Realtek)", Stereo Mix route: your voice plays on "Speakers (Realtek)" beside the microphone. Prefer the call's own device on that card, and let start speak of an echo.
- C6 run, plan and route: cables A and B, --into CABLE-B: taken as a loop cable, CABLE-B Output is not named; with --mic CABLE-B too it is accepted, an endless loop. Should: --into on a cable takes the recording device of that card, and the loop is refused.
- C7 run, routes.go 50-88: CABLE Output on, CABLE Input off: check says ready, exit 0; start refuses with no-route, also with Stereo Mix ready, and its remedy --into takes only devices that are on.
- C8 run in memory, se/internal/install/install.go 235 rebuilt: delete one file of a side tool in the clone, install: the old file stays until another file of SE changes. Should: rebuilt also counts files in the lock below tools/ that are gone. TestSideToolsAreInstalled changes both at once and hides it.
- C9 run: "Mixagem estéreo (Realtek)", switched on: "not on this computer", exit 1. Should say that SE knows no such name.
- C10 read, station_windows.go 53: the named event has no rights of its own; start as administrator and stop in a normal window probably do not meet.
- C11 read: the smoke test of the tools needs map and tasks; the range of #2628 changes nothing in se/tests. Texts of the errors: call-listener.items-bad and so on with a dot, a fourth map-usage; the word tasks is missing in the remedy.


## GATES (gates-on-main f7e55e9db)

#2515 (fdd4936db)
- G1 run, Brief.Text(): the brief lacks the headings and the form "Verdict: passed, by <who>" that SE demands (holds.go section); "Read only these files" lists only the chapter, rounds 2 and 4 need the old report and the kickoff. Add holdText and the files.
- G2 read, process/gates.go 149: BriefOf drops files at the root, so gate 7 does not name main.py, go.mod.

#2516 (8ff3e01df)
- G3 run, work/state/verdict.go judge and Judged: report "failed"; take `verdict: true` out of process/p.cue; `se state`: gate green, before any commit. Should: each step of kind gate is judged, or the load refuses.
- G4 run, judge, default case (about 208): "passed with fixes", repair, preparation again, gate again: always "repair the chapter, and end the gate preparation again"; with Fix: and Done: lines the same. 55e30e20e (branch lector) holds the repair and is in no piece; its tests TestLoggedFixesGoToThePerson and TestFixesAreLoggedAndNotReviewedAgain too.
- G5 run: after "failed" only the report is overwritten with "passed", `se gate-5`: "waits for the bless of the person". Should: a newer preparation is needed first.
- G6 run: ch5/gate/a.md passed and r.md failed with a point for person: "passed", the point is not named. Should: two verdicts in the folder are a fault.
- G7 run: `script -qec "env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID se gate-5" /dev/null` with a y: blessed. io/harness/harness.go caller asks the environment alone; dev-next looks at the programs above too.
- G8 run: a high point to "#999" under "passed" is taken. The three points under "Still to build here" are missing.
- G9 read, record.go messages: not seen are `git commit -m "$(cat f)"`, `-aF f`, a message from a pipe, GIT_EDITOR, `gh pr create|merge --body`, and message or body of the GitHub tools (hook.go drops them).
- G10 run, state/status.go Status.Lines: with .flow/flow.html only "out of date: gate-5", no reason.

#2517 (149561785, played alone)
- G11 run: open note, `se 3.5` refuses, `se step done 3.5 --reason x` passes; then "dropped" for a note nobody read: "1 note settled", its text gone. The repair is in 918473bac (gateprep.go, its test, app.go, module.yaml, owns_golden_test.go): move it into #2517.
- G12 the seven points: nothing of them is in the branch. gateprep.go 328 asks only strings.Contains(report, id).
- G13 run, handin.go backlogged: requirements/f12.md with state backlogged is missing in the issue, docs/f13.md is there. UC18 and UC19 of SE are such.
- G14 run, Render: my line above the list of notes is gone after the second preparation.

#2518 (918473bac)
- G15 run, state/review.go Base 93-103: one branch with the review of gate-3, then a change of F1, then the preparation; squashed with the trailers of outputs.Squashed: "no new review". Should: the whole chapter when the mark of the gate and a newer SE-Review stand in one commit.
- G16 run, app/review.go 54: D1 changed, 5.4 ended, three words added to the old report, `se gate-5` committed; `se 5.7`: "no new review"; gate ready. Should: no end of a gate while its preparation is not green.
- G17 run, ReviewOf 116: failed, repair of F1, preparation; brief for the whole chapter; new report "passed" refused: "has no part Change since ...". Should: read the word at the base.
- G18 run, edits 256: F1 changed and one sentence outside the items added: the brief shows F1 only. Should: one more edit for the page.

#2519 (47ce39b37)
- G19 gate-prep.md step 3 does not say that the agent asks the person before it removes an item.

#2712 (f7e55e9db)
- G20 se/std/step/gate-preparation instead of se/std/form/gate-preparation; source of the text: 5a5633845 and 6d54199a6. Extra required fields id, bottom_line, overview, step; eight broken copies instead of seven.
- G21 run: `se doc create` without output, without, done makes a draft, and `se 5.7` ends the step with it. Should refuse a draft.
