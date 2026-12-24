# checks, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 83fe70dd3. Name the commit in your last commit.
- **Your folders:** `se/internal/checks`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-checks-1-<your letter>`. **Wave:** 2. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 10,069 | 5,034 |
| Reach: share of the code that a change here can break | 23.1 % | 12 % |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- a join that lost work (lost.go 406 lines, io/vcs/joins.go 155): git show --remerge-diff says what a hand changed against the merge of Git
- the rule chk-028 says that parts such as F54.e are not there, though they are
