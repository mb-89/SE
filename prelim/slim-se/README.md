# The slim SE, ready for a merge

`slim.patch` is one change for the head of the overhaul (`claude/gifted-thompson-xl14bd`). It is no part of this branch's own
code, and nothing merged it. It waits for the owner's yes.

To take it: check out commit `ba56a051` in a new branch, then run `git apply --index slim.patch` and commit.

## What is in it

- The process of the installation has three steps in place of five: the need, the tests, the build.
- An empty output ends no step.
- The test command fails before the build and passes after it.
- A line of the need that changed needs a changed test.
- The guide of the agent is short and names these steps.
- Tests of what every process has bring their own process, `testkit/fivesteps`.

## What is left out

- The full process: chapters 5 to 8, the gates, their notes and the setting `process.size`.
- The message on edits by hand. In round 4 the text alone found those edits, also when they were committed or merged.
- The long test and its projects.

## What was checked

On `ba56a051`: `se test --all` has 1708 passed and none failed, 151 were not run. `se check --all` counts 3380 findings, with
a HOME of its own. In a fresh home, on a slightly older head, the built program went from `se new` to the build, and refused an empty need and a red build.
