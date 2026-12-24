# What only one caller asks of the tests stands in a package of its own

- **What is different:** `testsel/byhand` judges a test command that somebody types (`ByHand`, `Instead`), for the sentinel. `testsel/edits` says what an edit opens
  and starts the runs in the background (`Kept`, `Background`), for the shell and the part. `testsel` keeps the runs. No user notices it: every text is the same.
- **For whom:** a developer. A change of these two parts no longer reaches the push and the release.
- **The harm** that one package did: a change of a rule for a typed command counted as a change of the test runner.
- **The one rule:** what only one caller needs stands with that caller's question.
- **What is lost:** nothing. The type `NoRunner` is gone, with its field `Remedy`: no program read it. Why se test cannot run is in the answer as before.
- **Two lists that only get shorter have one more line each,** for the package that was parted: `between.yaml` (shell, `internal/testsel/edits`) and `pending.yaml` (hook,
  `testsel/edits`). The shell asks for the same things of the same module as before; no command and no module came in.
- **The table of dropped errors,** `se/tests/silent.md`, names the new places with the reasons of the old ones, and its test now reads `testsel/byhand` and `testsel/edits` too.
- **Tests:** the tests of both parts went along, with worlds of their own. New is `TestAnEditReadsOnlyWhatChanged`: the memory of files between two edits had no test alone.
- **How it comes back:** move the files into `testsel` and drop the two lines.
