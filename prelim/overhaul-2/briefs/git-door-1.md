# git-door, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 83fe70dd3. Name the commit in your last commit.
- **Your folders:** `se/internal/io/vcs`, `se/internal/io/forge`, `se/internal/issues`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-git-door-1-<your letter>`. **Wave:** 5. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 6,468 | 3,234 |
| Reach: share of the code that a change here can break | 39.1 % | 20 % |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- kept answers (io/vcs/remembered.go, 227 lines): git rev-parse takes 1.4 ms here. Measure on Windows before you take it out. joins.go goes with checks/lost.go
- 31 of the 40 functions of io/forge are reached by no program, and the flow tool has a client for GitHub too
