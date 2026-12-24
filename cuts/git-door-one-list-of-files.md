# The list of files of a commit is kept whole

- **The harm that it prevents:** each list of a big project walks all its folders.
- **The one rule:** keep the list as Git has it, and leave out the local paths when somebody asks.
- **What is different:** the memory had one list for each set of local paths, and three rules for when one list tells of another one. Now all parts of a process share one list for each question.
- **For whom:** nobody notices it. Two parts with other local paths start git once and no longer twice.
- **What is lost:** nothing. Each ask compares each path with the local paths, a handful, in memory.
- **How it comes back:** `listKey` and `about` in `shared.go`.
