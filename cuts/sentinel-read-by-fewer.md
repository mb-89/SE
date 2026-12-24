# The checks and Learn import the reader of shell lines no more

**A user notices nothing.** This cut only narrows who hangs on `se/internal/sentinel/line` and `se/internal/sentinel/shell`.

- **What is different, for a developer:** `checks.LineTakes` and `checks.Views` get what the line names as a value, `checks.Named`: two questions and one list.
  Before, they got the whole `line.Reading`. `checks.Taken` is a type of its own with the rule, the cause and the remedy, and no other name of `line.Entry`.
  `IsScript` stands in `learn/retro`, beside the scripts. The sentinel never asked it.
- **The harm it prevents:** a change of the reader of shell lines reached 37 % of SE, because Learn asked one question of four lines there, and the checks took one type.
- **The one rule:** who needs an answer of the sentinel gets the answer, and not the reader.
- **What is lost:** nothing. No command line is judged otherwise.
- **The trace:** no requirement, story or use case loses a design or a test.
- **In a list that others share:** `se/tests/modules/testdata/between.yaml` is one line shorter: `learn` imports `internal/sentinel/shell` no more.
- **Files outside the folders:** `checks/handover.go`, `learn/scripts.go`, `learn/retro/scripts.go`. `IsScript` moved with its six lines, so these lines are no win.
- **How it comes back:** revert this commit.
