# The walk: a project through the chapters, in SE, by SE's own commands

**Bottom line: a project goes through all seven chapters, on a branch that is not `main`, by SE's own commands. The release after them goes up to the question for the person's yes, since WALK3.**

Four things stopped an agent with no help in the first walk. Three are mended on this branch, and the first waits for `provisional/warn-not-wall`:

- the full process needs the person (1),
- nothing tells the agent how a step begins (2),
- `se push` takes the branch into `main` (20),
- the release finds "no item" in a project that has five requirements (19).

In the first walk the gates held nobody up, and SE showed seven passed gates with no person there. Since PS5.2 a gate stays open until the person's own yes. The work goes on behind it and is marked as provisional. Walked again from 1.0 to the gate of chapter 3, on the branch `walk`. The yes itself was not given: nobody writes it for the person.

- **What was walked:** a small program for the late fees of a library, on the branch `walk`. It has a home, a hub and a bare remote of its own. Each step got short, real content; at the end the program ran and its four tests were green. One text is invented: the result of the spike in 5.2.
- **Who walked:** an agent of this session typed the commands. No agent was started, so nobody saw how an agent fares alone. The texts for an agent come from posting the events to `se-hook`.
- **The person was played**, only in the throwaway project: the size of the process, by an edit of `se.yaml`, and the verdict of each of the seven gates.
- **The build:** `provisional/all` with groups 1 to 3, #2610 and #2917, on Linux. Not on Windows.

What goes well:

- Each step names its output and what must stand in it. An empty output commits nothing.
- A story that comes late, in chapter 2, opens exactly the steps that must answer it, also in chapter 3.
- 7.2 runs the tests. A fault in the code stops it and shows the failed line.
- A second clone goes on at the right step.

## Stops

| # | Step | Command and what came back | Cause | What mends it | Stops or disturbs |
| --- | --- | --- | --- | --- | --- |
| 1 | before 1.0 | `se cfg set process.size full --project`: refused, "a reserved act of a person, and stdin is no terminal" (cli-009) | `process.size` is the person's | `provisional/warn-not-wall`. Today the person types it in a terminal and answers y, or writes `process.size: full` in `se.yaml` | **stops** |
| 2 | each step | The start of a session says only "SE step context: step 2.0". A prompt "go on with the project" gets nothing. No command and no output. From chapter 4 on the "how" comes with it, still with no command | the answer of the hook at the start | **Mended** by WALK1 on this branch | **stops** an agent that does not know SE |
| 3 | 1.0 | `se -h` lists no step: not `se 1.0`, not `se need`. `se help 1.0` and `se help kickoff` find nothing. Only the answer of the step before names the next command | the steps are commands that the list hides | **Mended** by WALK1 on this branch | disturbs |
| 4 | each step | `se next` says "next: 1.1: out of date (no checkpoint yet)". It names neither the step nor its command nor its output; `se 1.1` does | the text of `se next` | **Mended** by WALK1 on this branch | disturbs |
| 5 | 1.10, 2.4, 3.5 | "each item of the chapter's list" is asked, and the list is nowhere. I made one up. `se help "passes when"` finds nothing | no list in `se/process` | known: the template worker | **stops** an honest gate |
| 6 | gate-1 to gate-3 | "Verdict: passed, by ..." in the file is enough. Nobody asks who wrote it | `se/process/gates/gates.cue`: `verdict: true` | **Mended** by PS5.2 on this branch | known; no stop, and that is the fault |
| 7 | gate-2 | after a new story, `se step done gate-2 --reason "holds"` passes the gate again, with no review | `se step done` takes a gate | **Mended** by PS5.2 on this branch | no stop, and that is the fault |
| 8 | 2.0, 3.0 | start without the gate before them. `se 5.1` works before chapter 4 and commits | `ch2.cue`, `ch3.cue`: a kickoff has no input | **Mended** by PS5.2 on this branch | no stop, and that is the fault |
| 9 | gate-1 | a gate with "Verdict: failed" is refused: "nothing committed ... write what is missing". The review stays out of Git, and the remedy is wrong: nothing is missing | a failed verdict counts as an unfinished output | **Mended** by PS5.2 on this branch | disturbs |
| 10 | 2.1 | a story that names `V9` is taken, though there is no V9. So is `UC9` in chapter 3 | the check asks for each name that exists, not for one that does not | **Mended** by WALK4 on this branch | disturbs |
| 11 | 3.2 | a check with no example gives a warning, and the step ends. With "UC9" in the text not even that: the digit counts as an example | rule chk-001 | **Mended** by WALK4 on this branch | disturbs |
| 12 | 1.8 after 1.7 | the answer says "write ch1/pr-faq-pressure-test/", though the text is there and only its input changed. `se 1.8` then names `se step done` | the text after a step | **Mended** by WALK4 on this branch | disturbs |
| 13 | before 1.0 | a setting in the wrong place in `se.yaml` changes nothing. The only sign is `W 1`; `se cfg get` says "small (default)" with no word of it | cfg-001 is a warning in the status only | new, small: `se cfg get` says it too | disturbs |
| 14 | 4.1 to 7.5 | An agent gets the "how" of a step (method, tools, why) at the start of a session, and with the person's next prompt after the step changed. An agent that goes through several steps in one turn gets it for the first one only. The answer of `se 4.0` shows the headings of 4.1 and no "how", and neither does `se 4.1` | `Guide.Context` in `se/internal/agent/guidance.go`: only a start and a prompt | **Mended** by WALK1 on this branch | **stops** good work in a long turn |
| 15 | 4.1 | `se explain` says "loaded for this step: nothing for 4.1", right after the session start gave the whole "how". It also takes `4.1` as input and answers for 4.0 | the command `explain` | **Mended** by WALK1 on this branch | disturbs |
| 16 | 6.5, 7.2 | "Test command: python3 -m unittest discover -s tests -t ." runs as `... -t`. 7.2 is refused, however right the code is | `commandIn` in `se/internal/work/state/holds.go` cuts dots off both ends | **Mended** by WALK2 on this branch | **stops** 7.2 |
| 17 | 6.8 | "the tests must fail": the command of 16 ended with its usage text, no test ran, and the step ended green | any end with an error counts as red | **Mended** by WALK2 on this branch | no stop, and that is the fault |
| 18 | 6.8 | after a new test command, `se 6.8` says "up to date", and `se step done 6.8` runs no test. The first real red was never seen | 6.8 takes the command from 6.5, but 6.5 is not its input | **Mended** by WALK2 on this branch | no stop, and that is the fault |
| 19 | release | `se release`: "no tag: 1 open finding: chk-028 ... the project has no item". `F1` to `F4` stand in chapter 3, and the code can name them. The rule knows only pages in `docs/requirements/`. `se check --trace` does know F1 to F4 | two ideas of what a requirement is: `se/internal/checks` | **Mended** by WALK3 on this branch | **stops** the release |
| 20 | after each chapter | `se push` on `walk` puts all commits on `main` of the remote and leaves `walk` there as it was. It says "origin/main holds every commit of walk" | `land/dev.go` | **Mended** by PUSH1 on this branch | **stops** |
| 21 | release | in a clone that has only the branch `walk`: "cannot read main (main: not found); remedy: se release again". The remedy does not help | `release/merge.go` reads a local `main` | **Mended** by WALK3 on this branch | **stops** the release there |
| 22 | gate-7 | the gate was passed while 7.1 was out of date | a gate asks only whether its own output is there | **Mended** by PS5.2 on this branch | no stop, and that is the fault |
| 23 | 7.3 | each `F` needs a result, no `Q` does. The speed of `Q1` was never measured, and all is green | `holds.cue`, 7.3 names only `F` | the template worker | no stop, and that is the fault |
| 24 | 7.2, 7.3 | `se 7.2` runs the tests, and `se check --trace` still says "F1 not run". `se test` then says "NO TEST RAN: no file changed" | the test run of a step keeps no result | new | disturbs |
| 25 | 7.1 | `se check --trace` says "W1: no requirement", though the package names F4 in 6.4 | not looked up: W1 stands in two files | **Mended** by WALK4 on this branch | disturbs |
| 26 | push | the warning names `se config set ... --reason`; the command is `se cfg set ... --why` now | an old text | new, small | disturbs |
| 27 | 6.8 | once the tests really ran, Python left `tests/__pycache__`, and `se next` named 6.8 again. The wrong command of 16 had hidden this. A new project gets an ignore list for it, one with commits of its own does not | the changed files of a step count each file | **Mended** by WALK2 on this branch | **stops** 6.8 |
## Places that assume the default branch, or a remote with that name

`se new`, the steps, `se next`, `se status` and a second clone all work on `walk`.

- `se push` on a work branch goes into `main` on the remote. Known; `provisional/push-own-branch` repairs it. In the walk I pushed with `git push origin walk`.
- `se state` says "origin does not have the branch walk as it is here". It is right, and it does not say how to push it.
- `se release` needs a local branch `main` (21).
- vc-001 to vc-006 promise that a passed gate is kept on the remote. No command does it: nothing calls `vc/gatepush.go`.
- Named by se-flow's integrator, not tried here: `land/dev.go`, `io/vcs/real.go` (`origin/HEAD` first), `state/mode.go`, `checks/ripple.go`, `release/merge.go`, `learn/retro.go`, `guards/line/read.go`.

## Proposal: the order, by what stops the walk first

1. The size of the process (1) and `provisional/push-own-branch` (20). Without them no agent begins, and no work leaves the branch.
2. What an agent reads at the start and from `se next` (2, 3, 4), and the "how" of a step (14, 15). The text for chapters 4 to 7 is there already. When the template worker puts the text for chapters 1 to 3 into the same place, `model:` of the step, an agent gets it with no more code.
3. The test command (16), and red that means red (17, 18). Small, and it stops every project whose command ends with a dot.
4. The lists for "Passes when" (5).
5. `provisional/gates-on-main` (6, 7, 9, 22), then the kickoff that waits for the gate before it (8). In this order, or the kickoff waits for a gate that says nothing.
6. The release (19, 21).
7. The small ones (10 to 13, 23 to 26).
