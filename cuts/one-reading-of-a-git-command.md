# A git command and a gh option are read in one way each

- **What is different, for a developer:** `gitOf` reads the words of a command once, and says whether it is git. Nine places asked that again by themselves, each with the same four
  lines, and seven read the subcommand anew. What a git command does to files are methods of what `gitOf` gives. `ghOption` reads an option of `gh` with its value for both readers of `gh`.
- **For a user:** nothing. No command line is judged otherwise.
- **The harm it prevents:** two readers that see one command in two ways, so that one of them misses a push.
- **The one rule:** a command is read once, and each question asks what was read.
- **What is lost:** nothing.
- **The trace:** no requirement, story or use case loses a design or a test.
- **How it comes back:** revert this commit.
