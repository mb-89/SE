# learn, stage 1: half the code, half the reach

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of a515e3637. Name the commit in your last commit.
- **Your folders:** `se/internal/learn`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-learn-1-<your letter>`. **Wave:** 4. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 7,314 | 3,657 |
| Reach: share of the code that a change here can break | 30.6 % | 15 % |

**Measured with** `python3 prelim/overhaul-2/judge.py measure <checkout of the start> <your checkout> --flow <checkout of mb-89/se-flow> --group learn --stage 1`,
in a clone of `provisional/overhaul-2` of mb-89/SE. It also says when another measure got worse. Commit first: it reads the last commit.

**What nobody may touch**

- The requirements and the words of the user stories: `requirements/`, `stories/`, `use-cases/`. No requirement loses its last test.
- The walks: `se/tests/stories`, and each test whose name begins with `TestReal`. They may get faster, and they show the same.
- The faults that a test finds today: yours find them too. The judge has a secret list and puts them into your branch.
- What a person, an agent or a later developer can do today, with the same words. The list "Never cut these" in `play.md` has the rest.

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** An empty page: what would the simplest design of the retro and the overhaul be that passes these tests? Read the tests, the cases and the callers first, and the old code last. Write the design down in half a page, build it beside the old code, and take the old code away when the tests are green.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- the retro and the overhaul are most of these lines, the second biggest place in SE

**How the judge proves the winner**

1. The table above, measured again by the judge with the same command. A number of your own does not count.
2. **The same made faults, in the start and in your branch.** A smaller share caught: out. The judge puts them into new code by hand where yours is written anew.
3. The tests of the start run on your branch: each red one is a loss until you show where its case went.
4. `se test --all` (`npm test` in the flow tool) is green at your last commit, and `SE_REAL=1 se test se/cmd/se/costs_real_test.go` shows no more starts and reads than before.
5. One reader who took no part goes through your changes against `cuts/`. What is not named there counts as hidden.
