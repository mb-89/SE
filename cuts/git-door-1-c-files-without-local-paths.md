# The kept list of files holds every path

- **What is different:** the list of the files of a commit was kept once for each set of local paths that a part leaves out. Now one list holds all, and each answer leaves out the local paths of who asks.
- **For whom:** nobody notices it. The answers are the same: 13 refs with six sets of local paths say the same before and after, in a real repository.
- **The harm that it prevents:** two parts with different local paths read the same tree twice.
- **The one rule:** keep what Git said, and leave out what the caller does not want at the end.
- **What is lost:** nothing. The list is kept for the ID of the commit, as before.
- **How it comes back:** put the local paths into the key of `facts.files` again.
