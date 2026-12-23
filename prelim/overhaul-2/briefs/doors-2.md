# doors, stage 2: half the tests

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the commit that the keeper names for this group; it holds the winner of stage 1. The numbers below are of 83fe70dd3, before stage 1. Name the commit in your last commit.
- **Your folders:** `se/internal/io` without `se/internal/io/vcs`, `se/internal/io/forge`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-doors-2-<your letter>`. **Wave:** 4. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Lines of tests | 7,081 | 3,540 |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Pure first: hand the content in, keep the doors at the edge, then make the tests small.
- **b:** Tests first: one table in place of many tests, one proof in place of three, then make pure what still needs a set-up.

**Seen by others, checked by nobody:**

- io.go is imported by nearly all: what changes often in it could stand apart
