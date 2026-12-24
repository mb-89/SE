# A commit is read once, and kept once

- **The harm that it prevents:** each start of git costs, and the newest commit is asked at each prompt.
- **The one rule:** what a commit says never changes, so the process keeps it by its ID.
- **What is different:** there were two memories: `heads` by the name of the ref, and `objects` by the ID. The first one goes. A commit that only git can read (a trailer in an odd form) goes into the
  second one as git said it. So `Head` is `Tip` and one read.
- **Fewer starts of git:** `Head` of a ref that is not there, and of one such as `HEAD~1`, starts no `git log`. `SameContent` asks the kept process for the tree of the base and starts no `git rev-parse`.
- **For whom:** nobody notices it but by the time. The words of two errors change: `SameContent` for a base that is not there says "missing: <base>^{tree}" and no longer "exit status 1", and `Head` of a short ID that
  two commits share says the words of the kept process.
- **The head of a commit is read in one place** (`headed`): its parents and its tree. Before, `parent` and `childOf` were the same function twice.
- **What is lost:** nothing. In the test of the start, `lastTrailers` of the double reads with the rules of `plainTrailers`.
- **How it comes back:** the map `heads` in `facts`.
