# The build of #2516: the gate at the end of a chapter

Bottom line: a chapter ends only with the person's own yes. Work behind an open gate goes on and says that it is provisional. A project with no GitHub gives that yes in the chat or in a terminal. Two parts of the design are not built yet; they do not touch such a project's way through the chapters.

Branch `provisional/2516-now`, from `33c1ed365`. It holds `provisional/gates-on-main` up to `1eaa925ff`, without the commit `e1a080d83`. The design is `prelim/round/2516.md` on `provisional/sweep`.

## What is in it

| Part | Issue | Commit |
| --- | --- | --- |
| An open gate holds up no work. The next step is that of the next chapter | #2516 | df905bfcc |
| Only the person's own yes counts (`SE-Blessed-By: person` or `words`). The text that they read opens with what it is | #2516 | fe235d71c |
| Each kickoff has the gate before it as input. The mark "on a provisional gate" stands in `se next`, `se state` and `se status` | #2516 | d917cc640, a245347be |
| The yes in the chat: SE finds the typed "yes" and the number in the record of the session itself | #2516 | a245347be, f8178a9e5 |
| An agent closes a note with its reason, or leaves it to the next retro. SE writes whose answer it is | #2518 | ede552455 |
| A gate whose review failed goes to the person as it is (`--as-it-is`). After two failed reviews SE tells the agent to ask | #2516 | 239cc13b2, f8178a9e5 |
| The rules for the reviewer and for the agent | #2515, #2517, #2519 | fb7e82a26 |

## The stops of the walk

| Stop | Now |
| --- | --- |
| 6: "Verdict: passed" in the file was enough | it is a proposal. The gate stays open until the person's yes |
| 7: `se step done gate-2` passed a gate | refused, prc-010 |
| 8: 2.0 and 3.0 began without the gate | the gate is their input. A step that ends before its inputs is committed, with a warning that names them |
| 9: a failed review was refused | it is committed. The answer says "repair the chapter, and end the gate preparation again" |
| 22: gate 7 passed while 7.1 was out of date | refused: the preparation is not done then, and the gate needs it |

Tried with built programs in a project with no GitHub, on a branch that is not `main`: chapters 1 to 5 with their gates before the last repairs; stops 6 to 9 and a yes in the chat after them. The record of the chat was made up for the trial. Stop 22 was tried at gate 2, with a changed chapter 1.

## Not built yet

- **Two gates of a project with GitHub:** the look for a merge that left no difference, and the next name after a merge with no yes (`issueID`). There a gate can hang after a merge with GitHub's own button. It matters only with the flow tool of #3029.
- **The yes that stands after a small review** (q18). Until then the person is asked again after each change of a requirement. No yes is lost by it; there is one more question.
- **`se next` names no step** in a project that the flow manages. The order says: after the gate.
- **"Passes when":** the lists come from another worker. The text of a gate reads nothing of them yet.
- **The words of F61.g** in `board-export/work.md` do not name the answer `retro`. No requirement was changed.

## What waits for #3029

Only the press on GitHub. An issue carries the yes when the flow tool writes `SE-Blessed-By`. An older tool, or none, or no GitHub: the chat or the terminal.

## Where it differs from the design

| Design | Build | Why |
| --- | --- | --- |
| the chat comes with #2985, by `se gate-6 --yes "<message>"` | `se gate-6` looks for the yes itself, with a number | the order of today: such a project has to work now. #2985 is large and has open finds |
| an open gate stops the next chapter | the work goes on, marked | the decision of the dispatcher |
| `--as-it-is` at any time after "failed" | refused once the chapter changed after that review | else a yes passes a text that nobody read |

## The second reader

One agent read the code and the design, and tried its own build. It found no ordinary command by which an agent passes a gate. Ten finds:

- Repaired, with tests: 1 (two gates in one chat lost the first yes), 2 (a yes died in silence when the text changed), 3 and 6 (`--as-it-is` on a changed chapter), 7 (a reminder spoiled the yes), 8 (`se state` hid what stands on the last gate), 9 (a remedy that SE refuses; no test of its own).
- Open: 4 and 5, both under "Not built yet".
- Open: 10. Whether `claude -p --resume`, started by an agent, looks like a typed message in the record. Nobody tried it, for that is a paid run. The marks of a typed message are those that `provisional/settings-by-word` found. No typed row was at hand here.

## Tests

By `se test`, folder by folder, with `claude` off the PATH, on the last code or on the code before the repairs that do not touch the folder: every folder with a changed file and those that build on it (state, work, app, process, learn, agent, guard, checks, items, cli, msg, vc, settings, pages, release, install, land, help, sedoc, resolve, errid, api, `se/cmd`, `se/tests`). No test is red. Two were red on the way, both from the join with `gates-on-main`, and are repaired.

With SE_REAL=1 and `claude` off the PATH: `io/vcs`, `io/harness`, `vc`, `work/state` and the test that gives the text of a gate to the flow tool of se-flow: green.

Not run: every paid run and the suites; the real daemon and the built programs in `se/cmd` (SE_REAL=1); the walks on the installed program; macOS and Windows; a real press on GitHub; a real person who types the yes.

`TestGuardToolsOfGitHub` came with `gates-on-main` and wanted a warning for a push to main by hand. The package makes that a refusal, so the test wants the refusal now. It got stricter. The test of the old collector of notes went with `gates-on-main`.

## Joining

`git merge-tree` with `provisional/all` at `c0cf1d4cb`: nine files. `contracts.md` and `verification.md` in `ch6/i2/`, `guard/forms_test.go`, `learn/notes/collect_test.go` (deleted here, changed there), `msg/contracts.cue`, `process/module.yaml`, and three made files: `all-defaults-from-manifests.yaml`, `owns_golden_test.go`, `same-values.json`. The branch uses no hook of #3030.

## Message for provisional/all

```
Provisional PS5.2 #2516

What the person sees: At the end of each chapter you get a short text and say yes in the chat; until then the work goes on and is marked as provisional.

Provisional decisions:
- The work goes on while a chapter waits for your yes; instead of a stop at each chapter; why: nobody waits for you; if no: the next chapter begins only after your yes
- You say yes in the chat with the number that stands under the text; instead of a yes in any words; why: the number shows which text you mean, and no agent can say it for you; if no: only your own terminal counts, or the page of the issue
- A yes stands when you write something else after it, unless your words could take it back; instead of only your very last message; why: two chapters can wait at the same time; if no: you answer again after each other message
- An agent closes the notes that it knows, and writes down why; instead of you reading each one; why: most notes come from agents; if no: you read each dropped note first
- A note that nobody can judge stays open for the next look back at the work; instead of a stop of the chapter; why: a note must not hold up a chapter; if no: each note needs an answer first
- A chapter whose review failed comes to you only when you ask for it; instead of never; why: you can decide to live with a fault; if no: it has to be repaired and reviewed again
- After a changed requirement you are asked again, also when a second agent found nothing wrong; instead of your old yes that stands; why: the shorter way is not built yet; if no: it is the next thing to build
```

Before it: nothing. Beside it: #3029 for the yes on GitHub. It brings #2515, #2517, #2518, #2519 and #2816.
