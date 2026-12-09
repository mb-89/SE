# Chapter 8 prose review (8.5)

## Scope
This review reads all prose outputs of chapter 8 together, against the prose rules of F32. Every break is a warning for now.

What I read:
- `ch8/method8.md`, `ch8/worker.md`, `ch8/sources.md`
- `ch8/wave-notes.md`, `ch8/progress.md`, `ch8/review-w1.md` to `ch8/review-w5.md`
- `changes/CR-5.md` to `changes/CR-8.md`
- `se/tests/README.md`
- `HANDOVER.md`: only the chapter 7 and chapter 8 lines (20 to 22, 58)
- The text that SE shows to its readers. I built `se` and ran `se --help`, `se help`, `se -h`, `se --list`, `se new`, `se state`, `se land`, `se release`, `se bench`, `se retro`, the session start, the handover and the guard in a scratch repository. I also read the strings in `se/internal/` and `se/cmd/se/`.
- The notes of the manual, eval and ready cases in `se/tests/cases/*.json`.

The readers:
- **The person**: reads the change requests and the open questions, and decides.
- **The gate reviewer**: reads the method, the sources, the case notes and the gaps at gate 8.
- **The integrator**: the next session that runs the build. Reads the reviews, the wave notes and `HANDOVER.md`.
- **A worker agent**: builds one item. Reads `worker.md`, `progress.md` and the tests README.
- **A user of SE**: the person and the agent in the harness. They read the answers of `se` and the files `se` writes.

| Document | Reader | R1 | R2 | R3 | R4 | R5 | R6 | R7 | Total |
|---|---|---|---|---|---|---|---|---|---|
| `ch8/method8.md` | gate reviewer, person | 1 | 3 | 0 | 0 | 1 | 2 | 0 | 7 |
| `ch8/worker.md` | worker agent | 0 | 2 | 0 | 0 | 1 | 0 | 0 | 3 |
| `ch8/sources.md` | gate reviewer | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 1 |
| `ch8/wave-notes.md` | integrator, gate reviewer | 0 | 3 | 0 | 1 | 1 | 2 | 1 | 8 |
| `ch8/progress.md` | worker agent | 1 | 0 | 3 | 0 | 0 | 1 | 0 | 5 |
| `ch8/review-w1.md` to `review-w5.md` | integrator | 1 | 0 | 1 | 1 | 0 | 1 | 0 | 4 |
| `changes/CR-5.md` to `CR-8.md` | person, chapter owners | 1 | 1 | 1 | 0 | 0 | 3 | 0 | 6 |
| `se/tests/README.md` | case writer, worker, gate reviewer | 0 | 3 | 1 | 0 | 1 | 0 | 1 | 6 |
| `HANDOVER.md` (chapters 7 and 8) | integrator | 0 | 3 | 0 | 1 | 0 | 0 | 1 | 5 |
| Text of `se` (answers, help, written files) | user of SE | 0 | 1 | 3 | 2 | 4 | 3 | 0 | 13 |
| Case notes `se/tests/cases/*.json` | gate reviewer | 0 | 10 | 0 | 0 | 0 | 1 | 0 | 11 |
| **Total** | | 4 | 26 | 9 | 6 | 8 | 13 | 3 | 69 |

Rules: R1 bottom line up front; R2 each fact once; R3 simple technical English; R4 lists, tables, diagrams; R5 a named reader, only what the reader can use; R6 no inside baseball; R7 a reference says only "For details, see X".

## Findings

### ch8/method8.md

1. **R1.** Where: `ch8/method8.md:3`. Text: "Steps after the implementation and integration processes of ISO/IEC/IEEE 15288 ... Sources: `ch8/sources.md`. Draft, 8 Dec. The build makes the tests of chapter 7 pass". The first sentences name sources. What the chapter does comes third. Rewrite: "The build makes the ready tests of chapter 7 pass, wave by wave, in the order of 7.3. The tests and the tools decide what is done, so the build can run for hours without the person. There is no separate plan. For the sources, see `ch8/sources.md`."
2. **R2.** Where: `ch8/method8.md:1` and `:3`. Text: "(draft, 8 Dec 2026; ...)" and "Draft, 8 Dec." Keep it in the title only.
3. **R2.** Where: `ch8/method8.md:11-15` (Goals) and `:17-26` (Passes when). Text: "Every ready test of chapter 7 passes" and "every ready test passes on the default branch"; "one review by an agent that did not build it" is in both lists. Owner: "Passes when" (it is the check). Action: keep in Goals only the aim that "Passes when" does not show. Or drop the Goals list for this chapter.
4. **R2.** Where: `ch8/method8.md:82` and `HANDOVER.md:58`. Text: "until SE's own landing (E8) has landed, a short build script does steps 1 to 4; from then on, SE lands its own items" against "land with `ch8/build.py land build/<item>`". `se land` was built in wave 1, but every item up to wave 5 landed with `build.py`. Owner: `method8.md` 8.2 step 5. Action: say in step 5 when the switch happens (for example "at the gate"). Or record in the gate preparation that this run did not switch, and why.
5. **R5.** Where: `ch8/method8.md:8`. Text: "8.5 Gate preparation: one review agent reads all prose outputs together ...". 8.5 has no section with suppliers, inputs, process and outputs, but line 18 asks for "every step above has its inputs and its outputs". The gate reviewer cannot check 8.5. Action: add the 8.5 section. Inputs: the list of prose outputs. Output: `ch8/prose-review.md`. Customer: the gate review.
6. **R6.** Where: `ch8/method8.md:58`. Text: "Done means stop (v5)". The reader does not know "v5". Rewrite: "Stop when the item's tests pass (source: ...)", with the real source.
7. **R6.** Where: `ch8/method8.md:126`. Text: "The gate review method (goldfish reviewer)". A nickname. Rewrite: "The gate review method: a reviewer that knows nothing of the build and reads only the code, the designs and the contracts."

### ch8/worker.md

8. **R2.** Where: `ch8/worker.md:15-16`. Text: "Every answer follows C43: result on stdout, exit 0; refusal `se: refused: <cause>; remedy: <remedy>` on stderr, exit 2 ..." and "Every file SE writes carries its format line (C41)". Line 7 already tells the worker to read C41 and C43. Owner: C43 and C41 in `ch6/contracts.json`. Rewrite: "Answers follow C43. Stored files follow C41."
9. **R2.** Where: `ch8/worker.md:12`. Text: "SE is one binary: `se/cmd/se` builds the real I/O modules and calls `app.Run`; tests call `app.Run` with the fakes." Owner: `se/tests/README.md:92-93` (Stand-ins), which line 8 tells the worker to read. Rewrite: "For how the tests call SE, see `se/tests/README.md`."
10. **R5.** Where: `ch8/worker.md:6`. Text: "`ch8/progress.md` (what earlier workers learned)". The file has 609 lines. Most "Next worker" notes were closed by later items (finding 20). The worker cannot tell which notes still hold. Action: tell the worker to read only an "Open notes" part of `progress.md` (finding 20), or the notes of its element.

### ch8/sources.md

11. **R4.** Where: `ch8/sources.md:14`. Text: "Four failure modes and their fixes. The agent does too much at once: ... It marks a feature done without a real test: test as a user would." One table cell holds eight sentences. Action: a sub-table with the columns "failure mode" and "fix", or four short lines.

### ch8/wave-notes.md

12. **R5.** Where: `ch8/wave-notes.md` (all notes). A note has no state. `:4` (E9.b6) was closed by CR-5 D17. `:27` (no Copilot deny answer) is still open. `:16` ("the step tags wait for C25") is not followed up anywhere. At the gate the reader cannot find what is still open. Action: one table per wave with the columns note, contract, state ("CR-5 D17", "fixed in fix-A", "open: gate").
13. **R2.** Where: `ch8/wave-notes.md` and `ch8/progress.md`. Most notes copy a "Gaps" or "Next worker" line of `progress.md`. Examples: `:7` = `progress.md:27-28`; `:12-13` = `progress.md:77-79`; `:14` = `progress.md:93-94`; `:19-30` = `progress.md:189-220`; `:35` = `progress.md:275`; `:41` = `progress.md:375-380`; `:57` = `progress.md:596-605`. Owner: `wave-notes.md`, because it is the input of the change request. Action: in `progress.md`, write "Gaps: see `ch8/wave-notes.md`, wave N".
14. **R2.** Where: `ch8/wave-notes.md:10` and `:47`. Text: "`se land` (w1-C18) runs no Vale prose check. This agrees with the landing rule" against "Landings now run the prose check too (the worker's choice)". Two facts for one thing, and the first is no longer true. Owner: `:47` (the later fact), with CR-5 D15 as the rule. Action: mark `:10` as replaced by `:47`.
15. **R2.** Where: `ch8/wave-notes.md:40` and `:42`. Text: "C19.u1, C19.u2 and E8.b3 pass in real mode only" and "C19.u1, C19.u2 and E8.b3 are real-only". The same fact is in one wave twice. Keep `:42`.
16. **R7.** Where: `ch8/wave-notes.md:53`. Text: "Review `ch8/review-w5.md` (covers fix-J, fix-K and the wave 5 cases): 1 critical, 1 error, 4 warnings, 2 info." The reference repeats the scope and the counts of the review. Owner: `ch8/review-w5.md:36-49`. Rewrite: "For the review, see `ch8/review-w5.md`." Keep only what the review does not say (the integrator fixed UC5.v2 and UC5.f3).
17. **R6.** Where: `ch8/wave-notes.md:31` and `:43`. Text: "Correction to the wave 2 checkpoint commit: the time was ..." and "Next time take the time from `date -u` before writing the commit." This is history and a lesson for the integrator. The gate reader cannot use it. Action: put the time and the tokens of every wave in one table (wave, start, end, tokens). Move the lesson to "Lessons of this run" in `HANDOVER.md`.
18. **R6.** Where: `ch8/wave-notes.md:39-41`, `:48`, `:57`. Text: "w3-A:", "w3-B:", "w3-C:", "w4-A:", "w5-B". No document defines these names. `progress.md` headings name the items ("w3-C08, w3-C14, ..."). Rewrite: name the items or the element ("w3-C08 to w3-C27 (E3 Guidance)").
19. **R4.** Where: `ch8/wave-notes.md:39`, `:40`, `:55`, `:57`. Each bullet holds 6 to 9 facts of different kinds: gaps, choices, parts not built, test defects. Action: one bullet per fact, under the headings "Gap for a change request", "Choice to confirm", "Not built", "Test defect".

### ch8/progress.md

20. **R1.** Where: `ch8/progress.md:1` ("newest last") and the whole file. The open notes are spread over 18 entries, and most were closed later. Examples: `:12-13` (C29.u7 fails), `:27` (no cwd), `:43` (`/se-config reset` not built), `:75-79` (no prose check, fixed names). The next worker reads 609 lines to find a few open notes. Action: add an "Open notes" section at the top. The integrator keeps it at each wave close. The closed entries stay below, or go to the commit messages only.
21. **R3.** Where: `ch8/progress.md:4-10`, `:280-295`, `:409-422`. One bullet runs 7 to 16 lines. Sentences have more than 40 words, with many code names. Example `:280`: "Built: reads stay reads (16): `state.Read`, `state.ReadStatus` and `learn.Log` write no finding; they give `api.Finding` values (no severity = close), the command adds them ...". Action: a sub-list with one line for each built part and its path.
22. **R3.** Where: `ch8/progress.md:239`, `:399`, `:606`. Text: "133/4/29 before, 135/2/29 after" (no names), "(pass/fail/skip)", then "(pass/not built/fail)" for the same form. The reader cannot read the numbers the same way each time. Action: use one fixed form every time: "pass 135, fail 2, skip 29".
23. **R6.** Where: `ch8/progress.md:223` ("runner R1, R2"), `:315` ("(the brief said 29)"), `:309` ("DEC4 tripwire"), and the bare numbers `(1)`, `(13)`, `(f5)` in `:224-233`, `:253`. They point to review findings but do not name the review. Rewrite: "review-w2 finding 1". Define R1 and R2 or drop them.
24. **R3.** Where: `ch8/progress.md:300`, `:475`. Text: "The calls registry rides in `sio.IO.Calls`", "It rides in the op-log line of the run". An idiom. Rewrite: "is in", "is kept in".

### ch8/review-w1.md to review-w5.md

25. **R6.** Where: `ch8/review-w1.md:179-183`. Text: "fix-1 ... fix-2 ... fix-3 ... fix-4 ... fix-5". The build used "fix-1 with fix-2", then "fix-A", "fix-B" and "fix-C" (`progress.md:96`, `:119`, `:134`, `:153`; CR-5 D18, D19). "fix-3" to "fix-5" are in no other document. The reader cannot map them. Action: add "Built as: ..." under the routing, or name fix items by review and finding ("w1 f1, f6, f12").
26. **R3.** Where: `ch8/review-w1.md:172`, `review-w2.md:154`, `review-w3.md:65`, `review-w4.md:51` ("note") against `review-w5.md:30`, `:32`, `:41` ("info"). Two words for one severity. C05 uses info, warning, error and critical. Use "info" everywhere.
27. **R1.** Where: `ch8/review-w4.md:5-7` and `ch8/review-w5.md:5-14`. "Checked and found right" comes before the findings. In review-w5 the critical finding starts at line 18. Action: findings first, then the counts, then "Checked and found right".
28. **R4.** Where: `ch8/review-w2.md:10-146` and `ch8/review-w3.md:9-57`. Each finding is one paragraph of 80 to 170 words. Where, Reference, What the code does, Repro and Route run together. `review-w1.md` puts them in sub-items. Use the review-w1 form in every review.

### changes/CR-5.md to CR-8.md

29. **R6.** Where: `changes/CR-6.md:6-18`, and its uses in `ch8/wave-notes.md:37` and in the note of C21.u3. Text: "| E3 | f18 | C05 |", "| E4 | f19 | E2 design | E2 owns `.gitignore`. |", "CR-6 E3 ripple". The decision ids E1 to E11 look like the element ids E1 to E10, so the reader reads "E3" as the Guidance element. Rewrite the ids as "CR6-1" to "CR6-11". Do the same for D, G and H in CR-5, CR-7 and CR-8.
30. **R6.** Where: `changes/CR-5.md:28-29`, `CR-6.md:18`, `CR-7.md:19`. The Source column says "fix-1", "fix-A", "fix-D", "fix-H", "notes", "review". Only the review routing and `progress.md` define the fix names, and "notes" does not say which notes. Rewrite: "review-w1 f12", "wave-notes wave 1", "progress fix-A".
31. **R1.** Where: `changes/CR-7.md:28-29` and `changes/CR-8.md:14-15`. The one question for the person is last in CR-7. In CR-8 it is between the decisions and the ripple. The person must act on these first. Action: put "Question for the person" right under the State line.
32. **R2.** Where: `changes/CR-8.md:12` (H5) against `ch8/wave-notes.md:55` and `ch8/progress.md:563-565`. Text: "A component manifest is TOML 1.0" against "read with BurntSushi/toml v1.6.0 (TOML 1.1 ...)". `se config show` also answers "<p> is no TOML 1.0". The decision and the code differ, and the CR does not say so. Owner: CR-8 H5. Action: add a line to CR-8 (or a new change request): the reader is TOML 1.1, a superset of 1.0, because no maintained Go library reads 1.0 only.
33. **R6.** Where: `changes/CR-7.md:10` (G3). Text: "Corrected after fix-H: the first text said a foreign project allows all writes, against the E6 design." This is history. Keep the correct text. Put the correction in the commit message.
34. **R3.** Where: `changes/CR-5.md:15` (D5). Text: "Copilot: wave 0, Copilot half." This is not a sentence, and the reader cannot tell what is decided. Rewrite: "Copilot: not decided. It waits for the Copilot recordings of wave 0 (`ch7/wave0.md`)."

### se/tests/README.md

35. **R2.** Where: `se/tests/README.md:92-94`. Text: "Each command answers `se: not implemented: <args>` and exit code 3." and "Each call answers `not implemented`." This was true only before the build. The code owns the state. Rewrite: "Before the build, each command answered `se: not implemented` (exit 3). A part that is not built yet still does."
36. **R5.** Where: `se/tests/README.md:72-73`. Text: "`se config get finding.level`" and "`/se-config set finding.level warn`". `se config` has no `get` verb, and `finding.level` is no key. A case writer who copies the example gets a refusal. Use real ones: `se config show`, `/se-config set rule.tst-002.level warning`.
37. **R2.** Where: `se/tests/README.md:18-19` and `:102`. The red-mode rule ("every case must fail, and only with 'not implemented'") is written twice. Keep `:18-19`.
38. **R7.** Where: `se/tests/README.md:37-39`. Text: "(below)" three times. Drop the words. The headings "Setup steps", "Run" and "Want" follow.
39. **R3.** Where: `se/tests/README.md:62-66`. One line of 180 characters holds three rules. The `chat` step is also explained in the table at `:56-57`. Action: short sentences, one rule each. Keep the `chat` facts only in the table.
40. **R2.** Where: `se/tests/README.md:99`. Text: "hook events recorded from the real harnesses in wave 0". Only Claude Code recordings exist (`se/tests/events/claude/`). Owner: `ch7/wave0.md`. Rewrite: "hook events recorded from Claude Code in wave 0. For the Copilot recordings, see `ch7/wave0.md`."

### HANDOVER.md (chapter 7 and chapter 8 lines)

41. **R2.** Where: `HANDOVER.md:1` and `:22`. Text: "state on 8 Dec 2026, late evening UTC", "Waves 1 to 4 closed", "Reviews `ch8/review-w1.md` to `review-w4.md`", "Wave 5: ... Then 8.5 gate preparation." Wave 5 closed on 9 Dec at 03:28 UTC (`wave-notes.md:58`). The wave state is owned by the checkpoint commits (`SE-Wave`) and `wave-notes.md`. Rewrite: "Wave state: `git log --grep SE-Wave`. For details, see `ch8/wave-notes.md`." Update the date in the title when you change the file.
42. **R4.** Where: `HANDOVER.md:22`. One paragraph of about 230 words holds tools, the worktree rule, the wave state, the steps after a review and the next step. Action: a list with the items Tools, Workers, Wave state, After each review, Next.
43. **R2.** Where: `HANDOVER.md:21`. Text: "Steps: 8.1 Build an item, 8.2 Land an item, 8.3 Close a wave ..." Owner: `ch8/method8.md:4-9`. Rewrite: "Method: `ch8/method8.md` (board container e1020)."
44. **R2.** Where: `HANDOVER.md:22` and `:58`. Text: "`git worktree add -b build/<item> /home/user/wt/<item> concept-research`" twice. Owner: `:58` (Lessons). In `:22`, write "Workers: one at a time, each in its own worktree (see Lessons)".
45. **R7.** Where: `HANDOVER.md:22`. Text: "Reviews `ch8/review-w1.md` to `review-w4.md`, each with its routing at the end." Rewrite: "Reviews: `ch8/review-w1.md` to `ch8/review-w5.md`."

### Text of the se program (reader: user of SE)

46. **R5.** Where: `se/internal/app/app.go:155`. Run: `se --help` gives "se: refused: unknown command --help; remedy: use check or step". `se -h` gives "remedy: use mcp or new or 6.1 or 6.2 or 6.3". `se land --help` gives "se: not implemented: land --help" (exit 3). A new user cannot get help, and the remedy names random commands. Action: `se help`, `se -h` and `se --help` answer the `se --list` text. An unknown option of a known command gives the command's usage.
47. **R5.** Where: `se/internal/app/app.go:246-257`, `se/internal/app/registry/{trace,upgrade,install,change,version}.toml`. `se --list` offers `trace`, `upgrade`, `install`, `change` and `version`. Each answers "se: not implemented" (exit 3). Action: mark them in the list ("not built yet"), or leave them out until they are built.
48. **R5.** Where: `se/internal/state/config.go:59`. Run: `se config show --help` gives "se: refused: unknown verb show; remedy: set <key> <value>, show or reset". The cause says `show` is unknown, and the remedy offers `show`. Action: name the word that is wrong ("unknown option --help for show").
49. **R6.** Where: `se/internal/checks/guard.go:773` "(C04)", `:838` "(A8)", `:173` "(F28)"; `se/internal/state/config.go:303` "(F13)", `:339` "(C41)"; `se/internal/app/registry/bench.toml:6` and `se/internal/learn/bench.go:89` "(Q1)"; `se/internal/checks/formats.go:40` and `se/internal/api/format.go:45` "(C41 ...)"; `se/internal/app/app.go:261` "(C41)". Example of an answer: "se: refused: a write to se.toml changes the settings outside se config (C04)". The agent and the person do not know the ids of the concept book. Action: drop the ids from the answers. The op log keeps `rule=<id>`.
50. **R6.** Where: `se/internal/state/new.go:112` and `se/internal/checks/vale.go:169`. The files `se new` writes for the person contain "# machine-local files of SE (C41)" and "# Vale settings of this SE project (E6 Checks; Vale 3)". Rewrite: "# files SE keeps on this machine only; do not commit them" and "# Vale settings of this SE project".
51. **R6.** Where: `se/internal/state/model.toml:6`, `:8`, `:33`, `:42`. A new project shows "next: kickoff Kickoff", "6.3  Chapter 6", "notes  Notes", and "write ch6/goals.md". These are the chapters of this book, not steps of the user's project. Action: until the installed model comes (C01), name the steps in words the user knows. Also, do not write a step's id and name when they are the same word ("next: kickoff").
52. **R5.** Where: `se/internal/learn/bench.go:78` ("remedy: none until it is built"), `se/internal/learn/retro.go:154` and `:161` ("none yet"), `se/internal/guidance/explain.go:98` ("remedy: explain works from the next step on; run se explain again then"). A remedy that names no action. Action: when there is no action, give only the warning and no remedy. For explain, write "remedy: start the next step (se <step>), then run se explain".
53. **R3.** Where: `se/internal/state/config.go:342-343`. Answer: "se: warning: the agent's shell calls do not name this chat (CLAUDE_ENV_FILE is not set, so the agent's shell calls count as the person's); remedy: start the chat again; until then the guard still refuses se config set from the agent". 45 words. "the agent's shell calls" comes twice, and the remedy has a second clause. Rewrite: "se: warning: CLAUDE_ENV_FILE is not set, so SE counts the agent's shell calls as the person's; remedy: start the chat again".
54. **R2.** Where: `se/internal/state/config.go:312` and `se/internal/state/handover.go:76`. The session start shows "done: kickoff; next: 6.1 Interfaces". Then it shows "last handover (docs/handover.md): Open step: none. Done: kickoff. Next: 6.1 Interfaces." The handover note holds only what `se state` already gives. Owner: the state (C03). Action: the handover keeps what the state cannot show (what the last chat left open or learned), or the session start leaves it out when it says the same as the state.
55. **R3.** Where: `se/internal/land/land.go:163-169`. Answer: "landed 8a2b64 on main: checks 0 error, 1 warning, tests 0/0 (selected), no error finding; no remote: the landing stays local". "0 error" and "no error finding" say the same thing, and the warning is not named. Rewrite: "landed 8a2b64 on main; tests 0 of 0; 1 warning (se-001 in ch6/goals.md); not pushed: no remote".
56. **R3.** Where: `se/internal/checks/check.go:229`. Answer: "se-001 warning in ch6/goals.md (vale did not run (vale is not installed; run se install --repair)); remedy: se install --repair; then se release". Two levels of brackets, and the remedy comes twice. Rewrite the cause as "Vale is not installed".
57. **R4.** Where: `se/internal/land/release.go:113` and `:300`. The release report is one line of seven clauses ("0.1.0 (first release): 0 landings; passes: ...; high risks: none. Tag? [y/N]"). Action: one line for each part, then "Tag? [y/N]" on its own line.
58. **R5.** Where: `se/internal/checks/check.go:55`. Run: `se check nofile.md` gives "se: refused: no file nofile.md; remedy: se check .vale.ini". The nearest name by spelling is not a file the user wants. Action: name a nearest file only when it is close. Otherwise give the usage.
59. **R4.** Where: `se/internal/app/app.go:248`, `:257`. In `se --list` the help text starts at a different column on each line ("bench  time ...", "house-rules  add ..."). Action: pad the names to one width, so the list reads as a table.

### Case notes (se/tests/cases/*.json; reader: gate reviewer)

60. **R2.** Where: `C04.json:502` (C04.a1), `C04.json:556` (C04.a2), `C29.json:499` (C29.a1), `C43.json:354` (C43.a1). Text: "The runner does not replace {root} yet (CR-6 E10); until it does, the path is not inside the repository." The runner replaces it (`se/tests/runner_test.go:327`; README `:74`). Owner: the runner. Action: delete the sentence.
61. **R2.** Where: `C37.json:140` (C37.u6), `:157` (C37.u7), `:211` (C37.u8), `:469` (C37.e2). Text: "Commit takes a map of trailers and no paths yet", "a Commit has no date or author yet", "the Git interface has no default_branch yet", "the Git interface has no merge yet, so the C37 suite has no conflict case". All of these are built: `se/internal/io/io.go:84`, `:101`, `:109`; `se/internal/io/git/contract_test.go:57`, `:367`. Owner: the interface and the C37 suite. Action: delete the "Finding: ..." parts, or name the suite case.
62. **R2.** Where: `C39.json:101` (C39.u3). Text: "The runner has no setup step that gives a chat a transcript". The `transcript` step exists (`se/tests/README.md:58`). Action: delete the sentence. C31.u1 and UC9.f1 show it from `se`.
63. **R2.** Where: `C38.json:51` (C38.u3). Text: "Finding: the list names cog (cocogitto), which CR-4 replaced by git-cliff, and has no git-cliff." `se/internal/io/programs/programs.go:19` names git-cliff and no cog. Action: delete the finding.
64. **R2.** Where: `E6.json:492` (E6.b11). Text: "Guard refusals have no rule id yet (C29.u7)." The guard logs `rule=<id>` (`se/internal/checks/guard.go:121`). Action: delete the sentence.
65. **R2.** Where: `C41.json:157` (C41.e1). Text: "Which check reports it (a rule id) is not fixed". CR-6 E3 names it: se-002. Action: "se-002 reports it (CR-6 E3)", and let the case check the rule id.
66. **R2.** Where: `C31.json:206` (C31.e2). Text: "Red until se retro is built." The case passes. Action: delete.
67. **R2.** Where: `C37.json:352` (C37.u14) and `C38.json:85` (C38.u5). Text: "these operations are already built, so a case through se would pass before wave 4" and "so a ready case would pass before wave 4". Wave 4 is closed, so the reason for "manual" no longer holds. Action: make them ready cases, or give the reason that holds now.
68. **R2.** Where: `C41.json:174` (C41.e2). Text: "ch6/iface.py checks one contract and one owner per flow, but does not compare the owned paths ..., so two owners for one path are not reported yet." `ch6/check62.py` checks that no path has two owners (`HANDOVER.md:36`). Owner: `ch6/check62.py`. Rewrite: "For two owners of one path, see `ch6/check62.py`."
69. **R2.** Where: 34 notes with "`se` has no door to the module itself; only the I/O suite can check it.", 44 notes with "against the fake always and the real module with SE_REAL=1", and 15 notes with "Assumes des-004 flags a contract with an empty users list, as the C17 example shows". Owner: `se/tests/README.md`. Action: add a short section on manual cases that an I/O suite checks, and one on the fixture rule of des-004. Each note then gives only the suite case name.
70. **R6.** Where: `C42.json:86` (C42.u2) and `C19.json:154` (C19.u3). Text: "Written after the runner learned to check a list answer (wave 5 gate preparation)." and "The runner now checks a list answer". This is history. Delete it. For C19.u3: the case can now be a ready case with `real_only` (testmon installed) and need not be manual.

## The set

1. **No owner for what the person must decide (R2, R5).** The open questions and gaps for the gate are in many places: `changes/CR-7.md:29` (foreign project), `changes/CR-8.md:15` (plain folder names), `ch8/wave-notes.md:49`, `:50`, `:55`, `:56`, `ch8/progress.md` ("Readings to confirm", "Choice to review": `:170`, `:427`, `:508`), and 29 case notes that start "Underspecified". 8.4 lists "Questions for the person" as an output, but no file holds them. Action: one file (for example `ch8/open-points.md`) owns every open question and gap, each with an id, its source, the options and a recommendation. The other documents refer to it.
2. **One fact travels through four documents (R2).** A gap goes from `progress.md` (the worker) to `wave-notes.md` (a copy), to the review routing, and then to a CR decision. Counts and times are in `progress.md`, `wave-notes.md`, the reviews and `HANDOVER.md`. When the fact changes, the copies go stale (findings 14, 32, 41). Action: one owner for each kind. The gap is in `wave-notes.md`. The decision is in the CR. Counts, time and tokens are in one wave table in `wave-notes.md`. The other documents refer to them.
3. **Private names that the reader must decode across files (R6).** fix-1 to fix-L, w3-A to w5-B, "f2", "notes", and the decision ids D, E, G and H (E collides with the elements). "Wave 0 Copilot half" is also one. No document defines them. Action: define the names of items once, in `method8.md` 8.3. Name findings as "review-wN fM". Give decisions ids such as "CR6-3".
4. **Text that restates the state of the code goes stale (R2).** 11 case notes, the Stand-ins of the README, the wave state in `HANDOVER.md` and CR-8 H5 say what the code does not have, or no longer has. Action: at each wave close, the reviewer searches the notes for "yet", "not built", "until" and "now". Better still, a note names the test or suite case that shows the fact, and does not restate the fact.
5. **The worker must read too much (R5).** `worker.md` sends the worker to two `HANDOVER.md` sections, all of `progress.md` (609 lines), the design, the contracts, the case files and the tests README. Action: let `ch8/build.py brief` add the open notes of the item's element to the brief. Then `worker.md` needs no link to the whole of `progress.md`.
