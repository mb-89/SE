# May an agent release? For the talk with the owner

**Bottom line.** It is built and held back. An agent releases with `se release --yes` when you asked for it. SE refuses its yes when anything is red, and when
the release checks less than the last one did. It holds what a careless agent does. It does not hold an agent that means to cheat.

**What you decide:** whether an agent may release at all, and whether the ways below may stay open.

## What SE does

- Nothing red goes out: all checks and all tests run in a clean copy of the commit, with known environment variables.
- SE compares with the last release that is out: it runs the tests of that commit too. It names what is less now: a test that is gone, skipped, marked to fail or behind a build tag; a rule that is
  off or lower; another test command.
- With anything on that list the yes must be yours. The report shows you the same list.
- The first release is always yours, for there is nothing to compare with.

## What it costs

- The first time, a release can take twice as long, for the tests of the last release run too.
- A test with a new name or in another file counts as gone. So does each change of a test file that only your test command runs. Then you say yes.

## What stays open in it

| Way | Careless or meant | What would close it |
| --- | --- | --- |
| A test keeps its name and checks less | both | a person who reads the change |
| A new test that is red is left out of the commit | careless | a review of the work, not the release |
| A `conftest.py` in the commit drops a new test | meant | a count of the tests by their text |
| A `go` or `git` of the agent's own stands on the PATH | meant | programs by their full path |
| A push without the marks of the agent's session | meant | a rule at the remote |
| A kept result is forged for a release that a person makes | meant | each test runs again for a person too |
