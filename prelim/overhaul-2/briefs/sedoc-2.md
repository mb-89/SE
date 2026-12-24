# sedoc, stage 2: half the functions that are not pure, half the tests

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the commit that the keeper names for this group; it holds the winner of stage 1. The numbers below are of a515e3637, before stage 1. Name the commit in your last commit.
- **Your folders:** `se/internal/sedoc`, `se/internal/derived`, `se/internal/pages/forms`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-sedoc-2-<your letter>`. **Wave:** 4. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Functions that are not pure | 33 | 16 |
| Lines of tests | 5,360 | 2,680 |

**Measured with** `python3 prelim/overhaul-2/judge.py measure <checkout of the start> <your checkout> --flow <checkout of mb-89/se-flow> --group sedoc --stage 2`,
in a clone of `provisional/overhaul-2` of mb-89/SE. It also says when another measure got worse. Commit first: it reads the last commit.

**What nobody may touch**

- The requirements and the words of the user stories: `requirements/`, `stories/`, `use-cases/`. No requirement loses its last test.
- The walks: `se/tests/stories`, and each test whose name begins with `TestReal`. They may get faster, and they show the same.
- The faults that a test finds today: yours find them too. The judge has a secret list and puts them into your branch.
- What a person, an agent or a later developer can do today, with the same words. The list "Never cut these" in `play.md` has the rest.

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Pure first: hand the content in, keep the doors at the edge, then make the tests small.
- **b:** Tests first: one table in place of many tests, one proof in place of three, then make pure what still needs a set-up.

**Seen by others, checked by nobody:**

- pages/forms/widgets/shape.go reads a CUE field, and so do gate.go, choices.go and template.go of sedoc: one description of a field in sedoc is enough
- html.go, form.go and formviews.go draw by hand, beside obs-html: SE could write notes and obs-html build the page
- home.go stands beside frontmatter.go; before one goes, the gate must keep a person's own text
- freeze.go serves old versions of templates: does any project need one?
- six parts each make a sedoc.Service with its own cache

**How the judge proves the winner**

1. The table above, measured again by the judge with the same command. A number of your own does not count.
2. **The same made faults, in the start and in your branch.** A smaller share caught: out. A set of tests that is smaller or faster must catch as many.
3. The tests of the start run on your branch: each red one is a loss until you show where its case went.
4. `se test --all` (`npm test` in the flow tool) is green at your last commit, and `SE_REAL=1 se test se/cmd/se/costs_real_test.go` shows no more starts and reads than before.
5. One reader who took no part goes through your changes against `cuts/`. What is not named there counts as hidden.
