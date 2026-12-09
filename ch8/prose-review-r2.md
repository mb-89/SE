# Chapter 8 prose review, round 2 (8.5)

## Scope
This review reads the prose outputs of round 2 together, against the prose rules of F32 (`ch4/ch3.json`). A break is a warning. A break that misleads a reader (a wrong fact, a stale claim) is an error. I fixed nothing.

What I read, at `c4e3da1` (`concept-research`):
- `ch8/chapter8.md`, lines 1 to 43 (the round 2 part)
- `changes/CR-13.md` part 7 (rows 801 to 818), `changes/CR-14.md`, `changes/CR-15.md`
- `ch8/progress/*.md`, `ch8/review-r2.md`
- `se/tests/README.md`
- `se/internal/install/release/agents/se.md` and the headers of `se/internal/install/release/checks/*.toml`
- The text that `se` shows. I built `se` and ran commands in a scratch git repository. The commands: `se --help`, `se help`, `se new`, `se state`, `se push dev`, `se push release`, `se explain`, `se findings`, `se bench`, `se retro`, `se config show`, `se <tool> --help`, every tool with no arguments, and an unknown command. I also read the user-facing strings in `se/internal/` and `se/cmd/se/`.
- The notes of the 154 cases that have one, in `se/tests/cases/*.json`

The readers:
- **The person** decides. Reads the change requests and the open points.
- **The gate reviewer** reads the chapter, the review and the case notes at gate 8.
- **The integrator** is the next session that runs the build. Reads the progress notes, the review and the tests README.
- **A worker agent** builds one item. Reads the tests README and the progress notes.
- **A user of SE** is the person and the agent in the harness. Reads the answers of `se`, the agent file and the installed lists.

The rules:
- **S**: a sentence has more than 25 words (SE.Sentences in `se/internal/checks/vale.go`).
- **W**: a word of the SE.Words list.
- **R1** bottom line up front. **R2** each fact once. **R5** a named reader, only what the reader can use. **R6** no inside baseball. **R7** a reference says only "For details, see X".

How I counted: S and W come from a script that works like the SE style. It splits sentences at ".", "!" and "?" and counts a code span as one word. It reads table cells one by one, and joins wrapped lines. The judgment rules (R1 to R7) come from my reading. In the table, an error counts only in the Errors column, not in a rule column. R3 (other than S and W) and R4 gave no break worth a line.

## Counts

| Document | Reader | S | W | R1 | R2 | R5 | R6 | R7 | Errors | Warnings |
|---|---|---|---|---|---|---|---|---|---|---|
| `ch8/chapter8.md` (round 2) | person, gate reviewer | 4 | 0 | 1 | 1 | 1 | 1 | 2 | 1 | 9 |
| `changes/CR-13.md` part 7 | person | 8 | 0 | 0 | 0 | 0 | 1 | 0 | 1 | 9 |
| `changes/CR-14.md` | person | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 4 |
| `changes/CR-15.md` | person, next iteration | 5 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 6 |
| `ch8/progress/*.md` (12 files) | integrator, worker | 41 | 0 | 0 | 0 | 0 | 1 | 0 | 7 | 42 |
| `ch8/review-r2.md` | integrator, gate reviewer | 13 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 14 |
| `se/tests/README.md` | worker, gate reviewer | 23 | 0 | 0 | 0 | 0 | 1 | 0 | 6 | 24 |
| `agents/se.md` | the agent | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 1 |
| `checks/*.toml` headers | the person | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 5 |
| Text of `se` (answers, help) | user of SE | 0 | 0 | 0 | 0 | 5 | 0 | 0 | 4 | 5 |
| Case notes `se/tests/cases/*.json` | gate reviewer | 18 | 0 | 0 | 0 | 0 | 0 | 0 | 3 | 18 |
| **Total** | | **122** | **0** | **1** | **1** | **7** | **5** | **2** | **23** | **137** |

The script found 2 W hits in `ch8/review-r2.md:27` ("utilize", "in order to"). They quote the test input of the Vale style, so they are not breaks. The Go strings with the word list (`se/internal/checks/vale.go:182-183`) are the list itself.

## Findings
40 findings below, errors first, each group worst first. The rest are counted in the table: they are long sentences of the same kind.

### Errors

1. **R1, wrong fact.** `ch8/chapter8.md:6-7` and `:19`. Text: "Every ready test passes" and "The release suite ...: see "Release suite" below." There is no "Release suite" part, so the result of the 25 suite cases is nowhere. `ch8/progress/i9-suite.md:24-26` names suite cases that do not pass. Q11.v and Q4.vb need a `release` branch on the remote. Q15.v gives no progress line. F32.vb needs the `se-prose-review` agent. Fix: add the release suite result, with the cases that fail. Say "Every ready work test passes" in the bottom line, and name the suite cases that do not pass.
2. **R5, wrong fact.** The text of `se push release`. Text: "passes: all checks", then "se: refused: no tag: 1 open finding: se-001 ...". `se/internal/land/release.go:368` writes "passes: all checks" every time. Fix: write the check result, for example "checks: 1 open finding (se-001, warning)".
3. **R5, wrong fact.** The text of `se push dev` with no remote. Text: "pushed 64f228 to main: ...; no remote: the merge stays local" (`se/internal/land/dev.go:123`). Nothing was pushed. review-r2 finding 4 fixed this for a refused push, but not for a missing remote. Fix: "merged 64f228 into main: ...; no remote, so nothing is pushed".
4. **R5, wrong fact.** The text of `se findings`. `se --help` lists "findings  list the open findings" as built. `se findings` answers "se: not implemented: findings", exit 3. `se findings --open` works. Fix: refuse with the remedy `se findings --open`, or make `--open` the default.
5. **R5, wrong fact.** `se/internal/install/release/agents/se.md:20`. Text: "(`se config` shows the keys)". `se config` refuses ("no verb"). `se config show` gives "Every setting is at its default" and no keys. The agent cannot find a key to offer the person. Fix: name a command that lists the keys, or make `se config show` list them.
6. **R5, stale claim.** The text of `se bench`. Text: "trace not built yet (2)". `se/internal/app/app.go:78` has the comment "the trace check is not built yet". But i5-checks built `se trace` and trc-001. Fix: "trace not timed: the bench has no run for it yet".
7. **Stale claim.** `se/tests/README.md:94` (the `cli` row) and `:97` (the `api` row). Text: "the runner runs the command the door gives back (`updatedInput`), with the variables its rewrite sets (`export K=V; ...`)" and "the call has the variables the door gives an agent's `se` call". Since CR-13 #815 the door adds `--chat <id>` to each `se` call and sets no variables. `ch8/progress/fix-r1.md:22-23` says that an `api` call by the agent now runs as the person's. Fix: describe the `--chat` rewrite. Say that an `api` call by the agent runs as the person's until the runner reads `--chat`.
8. **Stale claim.** `se/tests/README.md:190-192`. Text: "The OS door ... is a stand-in: each of its suite cases skips with "not implemented"" and "The release source ... has a fake only; its real source answers "not implemented"". i8-os built `osdoor.Real`, and i9-suite built `releases.Real`. Fix: delete both sentences. Name what is still missing (the GitHub release listing).
9. **Stale claim.** `changes/CR-13.md:184` (#805). Text: "(built by i2-runme; the real `list` answers not implemented yet)". i9-suite built `osdoor.Real.Packages` (`se/internal/io/osdoor/real.go:107`). Fix: "(built by i2-runme; the real list by i9-suite)".
10. **Stale claim.** `se/tests/cases/S3.json` S3.r3c, note. Text: "That a worker starts is read in the transcript (the Task tool call, a want)". The want reads `"name":"Agent"`, as CR-13 #810 says. Fix: "the Agent tool call".
11. **Stale claim.** `se/tests/cases/RF.json` F5.vb, `se/tests/cases/S7.json` S7.r1, and `se/tests/README.md:197`. Text: "its recording is a wave 0 task" and "hook events recorded from the real harnesses in wave 0". Round 2 had no waves. `se/tests/events/claude/` has no `Stop.json` and no `PreCompact.json`. Fix: "not recorded yet (open, chapter 9)", and list it in the open points of `ch8/chapter8.md`.
12. **Stale claims, 7 places.** `ch8/progress/`: notes at hand-in time that later items changed. A worker who reads "Next worker", "Stuck" or "Still red" acts on them.
    - `i5-checks.md:10-12`: the door puts `export SE_CHAT=<chat>; ` in front of the command. Since fix-r1 it adds `--chat <id>`.
    - `i9-suite.md:18-20`: "Waiting for CR-13 #815 (fix-r1)". fix-r1 built it.
    - `i1-push.md:23-24`: "Pushes with uncommitted changes ... are not built". fix-r2 #3 built them.
    - `i1-push.md:18-21`: the "Still red" list. The chapter says every ready test passes.
    - `i2-runme.md:13`: "the real release source, the OS door's real package operations ... are not built". i9-suite built them.
    - `i3-state.md:12-14`: "Stuck: F35.v needs the shell door". i5-checks built it.
    - `i8-os.md:21`: "F40.vd fails until `se push release` says "tested on"". i1-push built it.

    Fix: in `ch8/progress/README.md`, say that each note is the state at its item's landing. After each superseded line, add "(done by <item>)". Or keep one list of the notes that are still open.
13. **Wrong example.** `se/tests/README.md:26`. Text: "`SE_CASES=C04,E2` | Only these case files." CR-14 deleted `C04.json` and `E2.json`, so the example selects nothing. Fix: `SE_CASES=S1,UC1`.

### Warnings

14. **R5.** `ch8/chapter8.md:13`. Text: "199 in 24 files (CR-14 cut the manual and eval cases)". CR-14 L3 deleted 423 cases that served only contract lines or design behaviours. Fix: "(CR-14 cut the contract and design cases: 423)".
15. **R7.** `ch8/chapter8.md:25`. Text: "The prose review and the gate review: see below." Nothing follows in round 2. Fix: "For details, see `ch8/prose-review-r2.md` and the gate review."
16. **R1.** `ch8/chapter8.md:3`. The first paragraph gives the history: the rework, gate 7, round 1, the method change and the CR list. The bottom line comes after it. Fix: start with the bottom line. Move the CR list to the end.
17. **R2.** `ch8/chapter8.md:6` and `:19`. The test counts (157, 145, 4 reference-machine cases) are written twice. Fix: keep the counts in 8.5. Keep only the verdict in the bottom line.
18. **R6.** `ch8/chapter8.md:15`. Text: "fix-r1 and fix-r2 fixed findings, the integrator fixed others". The gate reviewer does not know these sessions. Fix: "Two fix items (`progress/fix-r1.md`, `fix-r2.md`) fixed findings 1 to 5 and 8; ...".
19. **S, 53 words.** `ch8/chapter8.md:8`. Text: "Built in round 2, absent in round 1: the installer for real (...), push to dev and to release, ...". Fix: a list, one line per part.
20. **S, 36 words.** `ch8/chapter8.md:34`. Text: "Choices the workers made beyond the words (in their progress notes): these rule ids: mod-001 ...". Fix: a list, one line per choice.
21. **R5.** The text of `se push --help`. Text: "usage: se push". The command needs `dev` or `release`. Fix: "usage: se push dev | se push release".
22. **R5.** The text of an unknown command. Text: "se: refused: unknown command nosuch; remedy: use bench or push or notes". The nearest names by spelling do not help. Fix: when no name is near, give "se help lists the commands".
23. **R5.** The text of `se bench`. Text: "se: warning: checkpoint not timed (Author identity unknown; remedy: repair it, then se bench again". "repair it" names no action. Fix: "set git's user.name and user.email, then se bench again".
24. **R5.** The text of `se retro`. Text: "harness versions: " with nothing after it when no chat is read. Fix: "harness versions: none".
25. **R5.** The text of `se help`. Some steps have a title and some have none: "kickoff  writes ch6/goals.md", "6.1  Interfaces: writes ch6/contracts.json". Fix: give every step a title, or none.
26. **R5, dated claim.** `ch8/review-r2.md:24`. Text: "an agent's Bash call gets `updatedInput` with `export SE_CHAT=<chat>; ` in front". This was true at `ed24a1a`, but CR-13 #815 changed it. Fix: add "(changed by CR-13 #815: `se --chat <id>`)".
27. **S, 51 words.** `changes/CR-13.md:194` (#815). Text: "The door rewrote every Bash command to ...; Claude Code checks permissions again on the rewritten line and asks approval for the `export` part, so ...". Fix: three sentences: what the door did, what Claude Code does, what broke.
28. **S, 42 words.** `changes/CR-13.md:192` (#813). Text: "The real source offers only the release this binary carries (listing and downloading releases from GitHub waits for a published release); ...". Fix: one sentence per part: releases, package versions, "installed".
29. **R6.** `changes/CR-13.md:189-197`. Text: "(i9's probe)", "(built by i9)", "(i9, real run)". The person does not know the items. Fix: "found in a real agent run (`ch8/progress/i9-suite.md`)".
30. **S, 54 words.** `ch8/progress/fix-r2.md:12-15`. Text: "It needs E7's `se test --suite os --background` (not built; ...) and a programs fake whose Detach runs ...". Fix: split into "what it needs" and "why it is not built".
31. **S, 81 words.** `ch8/progress/i1-push.md:18-21`. Text: "Still red: F15.v and F15.vb (...), F15.vb and F15.vg (...), S5.r3 and S5.r3b (...), Q9.v (...), F15.vh (...)". Fix: a list. It is also stale (finding 12).
32. **R6.** `ch8/progress/*.md`. Text, for example: "Git port (integrator's go)" (`i1-push.md:15`), "fail before and after this item (same set on the base)" (`fix-r2.md:17`), "red before" (`i7-change.md:13`). Fix: name the commit or the session.
33. **S, 50 and 44 words.** `se/tests/README.md:24` (`SE_WRONG=1`). Text: "Can fail (7.4 step 3): each passing case is checked twice more, (a) ... and (b) ...". Fix: a short list under the table.
34. **S, 53 words.** `se/tests/README.md:80`. Text: "The operating system the OS door's fake plays, the package operations it fails, ...". Fix: one line per thing the step sets.
35. **R6.** `se/tests/README.md:185`. Text: "Before the build each command answers `se: not implemented: <args>`, exit 3." This is the state before chapter 8. Fix: "A command that is not built answers ..., exit 3 (C43 use 6)."
36. **S, 44 words.** `se/internal/install/release/agents/se.md:16-18`. Text: "Do the work of a step or tool through it: `se new` starts a project (...), `se decide` writes ..., `se checkpoint` commits ...". The agent reads this at every session start. Fix: a list, one command per line.
37. **S, 35 words.** `se/internal/install/release/checks/git.toml:3-5`. Text: "A word is found as it is, case aside; `*` is any word that is no option; a long option also matches a start of it longer than half of it, as git takes one." Fix: one line per match rule.
38. **S, 38 words.** `se/internal/install/release/checks/files.toml:3-4`. Text: "The door's code keeps what a path cannot say (Q16): a write outside the repository, ... is refused, and so is a link ...". Fix: two sentences.
39. **S, 36 and 35 words.** Case notes `RF.json` F40.ve ("se findings --open waits for the background suite and names ...") and `S3.1.json` S3.1.r4b ("Two steps in the runner (by: agent): ..."). Fix: split each one into what the case does and why.
40. **S, 38 and 35 words.** `changes/CR-14.md:9` (L2) and `changes/CR-15.md:14` (H4). Text: "Each package checks its own contract lines and edge cases in its own Go tests, next to the code, written test-first by ..." and "Chapter 6 of the next iteration starts from what SE did before: ...". Fix: split each one at the semicolon or the comma.

The other 106 breaks are long sentences of the same kind:
- `ch8/progress/`: 39
- `se/tests/README.md`: 20
- case notes: 16
- `ch8/review-r2.md`: 13
- `changes/CR-14.md` and `CR-15.md`: 7
- `changes/CR-13.md` part 7: 6
- `checks/*.toml`: 3
- `ch8/chapter8.md`: 2

