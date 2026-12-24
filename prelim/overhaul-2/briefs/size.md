# size: half the size of the files

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: `play.md` in this folder's parent, then the part "7. Half the size" of `contests.md` beside it. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `2af93f6e3`.
- **Your branch:** `provisional/ovh-size-<your letter>`. **Time:** three hours.
- The biggest: `.flow/flow.html` 1.5 MB, which the flow tool writes and which stays; `ch4/i2/box/box.png` 1.3 MB, which goes; the folders `ch4` to `ch7`. The table in that part of `contests.md` says what goes and what comes first. That brings 1.7 MB: the rest is yours to find.

| Number | Today | Goal |
|---|---|---|
| All files that Git holds at the last commit | 15.4 MB | 7.7 MB |

**Measured with** `python3 prelim/overhaul-2/debt.py <your checkout> --flow <checkout of mb-89/se-flow>`, the line `size_mb`, in a clone of `provisional/overhaul-2`.
The history (`clone_mb`) may not grow by more than your commits.

**What nobody may touch**

- The requirements and the words of the user stories: `requirements/`, `stories/`, `use-cases/`. No requirement loses its last test.
- The walks: `se/tests/stories`, and each test whose name begins with `TestReal`. They may get faster, and they show the same.
- The faults that a test finds today: yours find them too. The judge has a secret list and puts them into your branch.
- What a person, an agent or a later developer can do today, with the same words. The list "Never cut these" in `play.md` has the rest.

**How the judge proves the winner**

1. `debt.py` again on your last commit.
2. Each file that went: no text, test or program names it any more, with and without its ending. The judge searches for each.
3. `se test --all` and `se check` are green, and a new clone starts a session without the network.
4. Each kind of file went in one commit that can be taken back alone.

**Ways:** each entry takes its own.

- **a:** Pictures and old records first. Keep each file that a text or a test names, or change the text.
