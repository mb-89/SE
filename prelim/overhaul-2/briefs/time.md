# time: half the time of the check

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: `play.md` in this folder's parent, then the part "6. Half the time of the check" of `contests.md` beside it. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `2af93f6e3`.
- **Your branch:** `provisional/ovh-time-<your letter>`. **Time:** until the end of the first day.
- Change how tests run, not what they test: the groups change that at the same time.

| Number | Today, at `a515e3637` | Goal |
|---|---|---|
| The check on GitHub, from its start to its last job | 9 min | 4 min |
| One full run on 4 cores with nothing kept, and nothing else running | not measured yet: the judge does it before the start | half |

**Measured with** `gh api repos/mb-89/SE/actions/runs/<run>/jobs` (the first start, the last end; the median of three runs), and with `time se test --all` in a new clone with an empty
folder `.se/results`. The requirement Q11.a asks for 2 minutes, so half is a first step.

**What nobody may touch**

- The requirements and the words of the user stories: `requirements/`, `stories/`, `use-cases/`. No requirement loses its last test.
- The walks: `se/tests/stories`, and each test whose name begins with `TestReal`. They may get faster, and they show the same.
- The faults that a test finds today: yours find them too. The judge has a secret list and puts them into your branch.
- What a person, an agent or a later developer can do today, with the same words. The list "Never cut these" in `play.md` has the rest.

**How the judge proves the winner**

1. **The same made faults, in the start and in your branch, in all groups.** A faster set of tests must catch as many. A group that catches a smaller share: out.
2. The list of the tests that ran, before and after: none is switched off, left out or skipped with a new reason. A test that is gone needs its line in `cuts/`.
3. Ten runs in a row are green. One that is red by chance: out.
4. Whatever is kept within a run has a check that it follows each of its inputs. The judge changes each input once.
5. No longer time limit, no bigger machine, no result of an earlier run.

**Ways:** each entry takes its own.

- **a:** The workflow on GitHub: what runs side by side, what is built once, what runs only when its door changed.
- **b:** The run itself, here and there: the longest tests first, one start in place of many, memory in place of a program.
