# learn, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `83fe70dd3`. Name the commit in your last commit.
- **Your folders:** `se/internal/learn`, `se/tools/benchmark`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-learn-1-<your letter>`. **Wave:** 1. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 10,918 | 5,459 |
| Reach: share of the code that a change here can break | 30.0 % | 15 % |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** An empty page: what would the simplest design of the retro and the overhaul be that passes these tests? Read the tests, the cases and the callers first, and the old code last. Write the design down in half a page, build it beside the old code, and take the old code away when the tests are green.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- one-off scripts (scripts.go, 469 lines): the move out of .se/scratch, the links and the renames are the cost of a second folder. A script written into docs/scripts/<branch>/ and committed like any file needs none of it
- learn/notes has 27 functions that no program reaches
- the retro and the overhaul have 11,400 lines, the second biggest place in SE
