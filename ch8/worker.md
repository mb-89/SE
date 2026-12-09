# Worker brief (8.1 Build an item)

You build one item of SE in your own cloud session: your own clone of `mb-89/SE`. Work on a branch `ch8/<item id>` made from `concept-research`. The item brief below names its cases, its element, the contracts and the paths you may write. Other workers build other items at the same time, in their own sessions. Read this whole page first.

## Start
1. Read `HANDOVER.md` (only "Where things are" and "The person's standing rules"), `ch8/progress.md` and `ch8/progress/` (what earlier workers learned), and `git log --oneline -15`.
2. Read the element's design (`ch6/designs.json`, its key; or the page `ch6/pages/<E>.html`) and every contract the item uses or offers (`ch6/contracts.json`), C41 (stored formats) and C43 (answers and refusals) included.
3. Read the case files of the item (`se/tests/cases/<source>.json`) and `se/tests/README.md`.
4. Run the item's cases: `cd se && SE_RED=1 SE_CASES=<source> go test ./tests/ -run TestCases -count=1 -v`. They must be red for the right reason. If one is red for another reason, stop and report it (a test or fake defect).

## Build
- The least Go code that turns the item's cases green, inside the paths you may write. For how the tests call SE, see `se/tests/README.md`.
- Reach the outside only through the I/O modules in `se/internal/io/` (C8). A new need of the outside world is an I/O module change: report it, do not work around it.
- Each element is a Go package under its folder (E2 `se/internal/state/`, E4 `se/internal/cli/` and `se/internal/app/`, E6 `se/internal/checks/`, and so on, as the item brief says). An element talks to another only through the contract's Go interface or function, never through its files.
- Answers follow C43. Stored files follow C41.
- Then improve the code with the cases green: simpler, shorter, no dead code. Run `go vet ./...`, `gofmt -l .`, `go test ./...` and the item's cases after each change.
- Comments: simple technical English, short. No model names anywhere.

## Never
- Download anything into a repository folder or the main checkout. Downloads (wheels, archives) go to a new empty folder under your scratch directory.
- Change a case file, an event recording, a contract or a design (`se/tests/cases/`, `se/tests/events/`, `ch6/`). The landing refuses it.
- Skip, weaken or special-case a test. Detect the test runner. Write outside your paths.
- Start the next item. When your cases pass, you are done.

## Stuck (8.4)
If a case looks wrong, a contract lacks something, a design does not say, or the outside world does not answer as assumed: stop, and report it with the evidence (the case id, what you expected, what you found, what you tried). Do not guess.

## Hand in
1. Commit on your branch: `<item id>: <what>` and the trailer `SE-Item: <item id>`. End the message with the session's two attribution lines given to you.
2. Write `ch8/progress/<item id>.md` (in the same commit): what you built in two or three lines, and what the next worker should know. Do not edit `ch8/progress.md`: parallel workers would collide there.
3. Land it: `git checkout concept-research`, then `python3 ch8/build.py land ch8/<item id>`. It fetches the remote, merges, checks and pushes, or refuses with a remedy. "Another worker landed first": run it again. A merge conflict: merge `origin/concept-research` into your branch, fix, commit, land again.
4. Report in under 200 words with the claude-code-remote tool `send_message` to the integrator session named in your item brief (if you do not have that tool, end your last message with the report): the landed commit, the cases now green, anything stuck, anything the reviewer should look at.
