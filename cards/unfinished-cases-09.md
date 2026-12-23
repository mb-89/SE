# Story 9: nine cases wait

One of ten cases runs now (S9.u1.e1, editable SE). Eight wait for one build, and one waits for a word of the owner.

## SE starts its own benchmark (S9.u2.e1, S9.u3.e1 to e4, S9.u4.e1 to e3)

**No issue yet.** The owner decides first whether the benchmark stays.

**What:** a new card. No program starts the benchmark, so `se benchmark` is an unknown command. The package
`se/tools/benchmark/run` can ask, run, advise and list the history, but only its tests call it. Its manifest says why
it has no command.

**For whom:** the developer of SE, who wants numbers of a release against a plain agent.

**No open card owns it:** #2632 has only the stop on a fault and the run with the hub off. #2573 has only the page. It names this
gap as its open points OP2 and OP3, and proposes one card for the start.

**What is missing:**

1. The hub starts the benchmark, only in a clone of SE. The manifest gets `benchmark run`, `benchmark history` and the skill `/se:benchmark`.
2. A start of a session with SE and without it, and a reader of the result and the tokens. #2632 has a note on the start.
3. The tasks: the folder `tools/benchmark/suite/` does not exist.
4. The command warns that a run is expensive. Today the text is only the question.
5. A run answers at its start. The hub waits 5 seconds, and a run takes longer (OP3 of #2573).
6. `se release` asks for the benchmark after its checks. Today nothing in the release names it.
7. The history shows the exact cost. A record has tokens and seconds, and no price.
8. A release sets the record to released. Today each record says `unreleased`, so the filter `status: released` finds nothing.

**How big:** large, about two days for a person. Points 1, 4 and 6 to 8 are small. Points 2 and 3 are the work, and a real run costs money.

**Proposal:** the owner says first whether the benchmark stays: `features.yaml` of the overhaul has it as a feature that may go.
If yes, make two cards. The first has points 1 and 4 to 8, with a stand-in for the session; it turns the eight cases green in memory. The
second has points 2 and 3. If no, the package, its contracts and rows 2 to 4 of story 9 go together.

## The status bar in SE's own repository (S9.u1.e2)

**Issue:** Story 9 says what the status bar shows in the repository of SE (#3015)

**What:** the line wants the project "se" and the step in work in the status bar. SE's repository has the flow tool, so
the bar says "the flow has the next step" and shows no step. That is intended (`se/internal/agent/statusbar/statusbar.go`).
The name is also "SE", from `se.yaml`. In a project without the flow the bar shows the step: S3.u1.e1 proves it.

**For whom:** the developer of SE, who reads the bar at the start of a session.

**How big:** one line of the story and one case, less than an hour. No open card has it.

**Proposal:** the owner changes the line to: the status bar shows the project "SE" and says that the flow has the next step. A
case in memory then proves it. The other way is a bar that shows the card in work; that is a feature of its own.
