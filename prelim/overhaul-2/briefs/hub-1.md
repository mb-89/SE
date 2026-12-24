# hub, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 83fe70dd3. Name the commit in your last commit.
- **Your folders:** `se/internal/hub`, `se/internal/module`, `se/internal/toolfile`, `se/cmd/se-hub`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-hub-1-<your letter>`. **Wave:** 3. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 9,923 | 4,962 |
| Reach: share of the code that a change here can break | 22.7 % | 11 % |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- tool files (toolfile and io/programs/node.go, 1,171 lines): no project names one. Whether they go is no question for a contest, but they could be far smaller
