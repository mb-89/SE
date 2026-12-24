# A push asks testsel once

**What is different:** nothing that a user sees. `land` read 39 names of `testsel`; it reads 9 now, and `app` 7 in place of 10.

- `testsel.OnPush` holds what `land.tested` held: the test command, the selected tests, the checks of the project, the green point, and what each says.
- A release asks its suite three things: `Refuse`, `Report` and `InPlaceOf`. The words of the answers are the same.
- `cli.Brief` names the first three of a list. It is no part of the tests, and `land` used it in five files.
- `InShell` says itself how a command of the project ended. Three callers worked that out, each in its own way.
- `testsel.Calls` gives the calls of E7, as `checks.Calls` does. `E7.results_for` is gone: no program called it.

**One word is new:** a command of the project that ends with 126 or 127 and prints nothing gets the reason "exit 127". The reason was
empty. It counts as not run or red, as before: `TestACommandThatEndsInSilenceIsNoPass` holds that for `InShell`, a check and the test command.

**The harm** of the wide way: a change of a run of the tests changed `land` too. **The one rule:** who knows a run says what it means.
**What is lost:** nothing. The warnings of a green point stand before the note of a moved file, as before.

**How it comes back:** revert the commit.
