# The readers of a shell line, the same with less

- **What is different, for a developer:**
  - The end of `$(...)` and the end of a double quote are found by one function (`closes`), not by two that called each other.
  - The options of `env`, `sudo` and the like are left out by `unprefixed`, with one place that takes the value of an option.
  - `wget`, `tar` and `unzip` give the files that they write, and the folder that they fill is one of them.
  - A line that breaks several rules: the refusals are sorted by the level of their rule in one table.
  - Who may do a reserved act is asked in one function (`Permit`), not in one with two helpers that it called again.
  - The look after a call goes over the guarded files once, not over those from before and those from after.
  - The part of the sentinel starts it with the rules of the project by itself, with no function between.
- **For a user:** nothing. No command line is judged otherwise, and the lines of the log stand in the same order.
- **The harm it prevents:** a command hides behind a prefix, a quote or a substitution. Each check stays.
- **The one rule:** what closes a part of a line is found in one way.
- **What is lost:** nothing.
- **The trace:** no requirement, story or use case loses a design or a test.
- **How it comes back:** revert this commit.
