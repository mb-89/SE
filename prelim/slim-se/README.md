# The slim SE, ready to try

`slim.patch` is one change for commit `0a23acfc` of the overhaul (`claude/gifted-thompson-xl14bd`). It is a proposal: nothing
merged it, and it waits for the owner's yes. The branch is meant to be called `claude/overhaul-slim`.

To make that branch, from the top of this repository on `claude/overhaul-process-chapters`:

```sh
cp prelim/slim-se/slim.patch /tmp/slim.patch
git switch -c claude/overhaul-slim 0a23acfc && git apply --index /tmp/slim.patch
git commit -m "The process of the installation: need, red, build"
```

## What is in it

- Three steps in place of five: the need, the tests, the build.
- Three checks. An empty need or empty tests end no step. The tests fail before the build and pass after it. A line of the
  need that changed needs a changed test.
- The build owns the code wherever it lies, so an existing project keeps its places.
- The help, the README, the stories and the guide of the agent name the three steps.
- The chapters 1 to 4, which no program read, are gone.

## What was checked

`se test --all`: 1748 passed, none failed, 171 not run. `se check --all`: 6 findings, and the limit is 6. The trial with
agents is in `prelim/long-test/RESULTS-5.md`.

## What is open

- `se push` does not run the test command of the need. It relies on the build step, which did.
- The tests of a project must lie in `tests/`. A project with other places needs a process of its own in `process/`.
- A long line with several examples in `docs/need.md` gets a warning about long sentences.
- Four stories (3.2, 10, 11, 12) tell of chapters, gates, blessings and plans. They now say that they need a process of
  the project's own.
