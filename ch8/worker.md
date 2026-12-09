# Worker brief (8.1 Build an item)

You build one item of SE in your own cloud session: your own clone of `mb-89/SE`. Work on a branch `ch8/<item id>` made from `concept-research`. The item brief (`python3 ch8/build.py brief <item id>`, items in `ch8/items.json`) names its cases, the elements they cross, the paths you may write and the command that runs its cases. Other workers build other items at the same time, in their own sessions. Read this whole page first.

## Start
1. Read `HANDOVER.md` (only "Where things are" and "The person's standing rules"), `ch8/progress.md` and `ch8/progress/` (what earlier workers learned), and `git log --oneline -15`.
2. Read the element's design (`ch6/designs.json`, its key; or the page `ch6/pages/<E>.html`) and every contract the item uses or offers (`ch6/contracts.json`), C41 (stored formats) and C43 (answers and refusals) included.
3. Read the item's cases (in `se/tests/cases/*.json`, by id) and `se/tests/README.md`, and `changes/CR-14.md` (lean cases).
4. Run the item's cases with the command of the brief, once more with `SE_RED=1`. A case is red because it is not built, or because the code of round 1 answers against words that changed since (`se land` became `se push dev`, the shell door adds the chat ID instead of `CLAUDE_ENV_FILE`, ...). A case that looks wrong against its words: report it (8.4), do not build around it.

## Build
- Test-first, in two layers (CR-14). The item's cases are the acceptance tests. Edge cases, error paths and remedy texts of the contract lines your code serves are Go tests in the package you change: write each Go test first, see it fail, then the code. The contract lines are in `ch6/contracts.json`; the cases deleted by CR-14 (`git show 0b9bbe4:se/tests/cases/<C..>.json`) are a source of such edge cases: copy only what your code needs. Lean: no test for what merely could happen.
- The least Go code that turns the item's cases and your Go tests green, inside the paths you may write. Old code that the new words replace (`se land`, `se release`, the `CLAUDE_ENV_FILE` route) is removed, not kept beside the new. For how the tests call SE, see `se/tests/README.md`.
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
2. Write `ch8/progress/<item id>.md` (in the same commit): what you built in two or three lines, and what the next worker should know. Do not edit `ch8/progress.md` or `ch8/items.json`: parallel workers would collide there.
3. Land it: `git checkout concept-research`, then `python3 ch8/build.py land ch8/<item id>`. It fetches the remote, merges, checks and pushes, or refuses with a remedy. "Another worker landed first": run it again. A merge conflict: merge `origin/concept-research` into your branch, fix, commit, land again.
4. Report in under 200 words with the claude-code-remote tool `send_message` to the integrator session named in your item brief (if you do not have that tool, end your last message with the report): the landed commit, the cases now green, anything stuck, anything the reviewer should look at.

## This round (9 Dec, night)
- Several items run at the same time; the person is away. Never wait for an answer: report what is stuck, park it, finish the rest.
- Do not use sub-agents. Commit with a plain `git commit` (no hooks are installed).
- If `build.py land` refuses because a case that passed now fails, and that case contradicts your item's cases, report both ids; do not weaken either.
