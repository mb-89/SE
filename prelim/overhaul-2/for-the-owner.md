# For the owner, later

**Bottom line.** Nothing here stops the contests. Each line is decided provisionally, and a no takes it back.

| # | What | Decided for now | What a no means |
|---|---|---|---|
| 1 | The flow tool takes no part in the contests: its repository is only read here | Only SE plays | A contest of its own, later |
| 2 | One session leads the two or three entries of a group, in place of one session for each entry | Fewer sessions in the sidebar | More sessions at once |
| 3 | Two "still fits" looks, on the use cases UC2 and UC7 | Stay open: they need a word of a person | - |
| 4 | Decisions 2 and 3 of `unfinished.md`: the words for what is gone, and for what the flow tool does | Left alone, nothing changed | 9 of the 24 entries that no open issue holds leave the count with an answer |
| 5 | May a test press Bless and Send back, or type a setting for the project, on stand-ins only? | No such test was written | A yes closes 4 entries (`cards/unfinished-2.md` on contest-wins) |
| 6 | Five cases of story 15 rest on tests in `tools/call-listener`, and the check on GitHub runs only the tests in `se/` | `se test` runs them here; the workflow is not touched | One entry in `.github/checks.yaml` lets GitHub run them too |
| 7 | A push by hand (`se pre-push`) stops now at a join that lost something, also where the project set that rule to the level `block`. Before, `block` let it through without a word, and `se push` stopped at it | Repaired by the winner of the push and release (land) | One line goes back |
| 8 | Four things of the agent's part that nobody can see today, such as the start of a worker by SE, which says "not built" (`cuts/agent-for-the-owner.md` on contest-next) | They stay | Yes to a cut: about 300 lines go |
| 9 | The first push of the default branch does not ask for a look that waits for a yes, and it stops at a lost join also where the project made that rule a warning (`cuts/for-the-owner-land.md`) | As it was | The first push asks as every other one does |
| 10 | The sentinel has a few old gaps in how it reads wrapped command lines. They were there before the contests, and no entry touched them (`cuts/for-the-owner-sentinel.md` on the branch of the winner) | Left as they are, for each repair changes a verdict | One issue closes them, with a case for each |
| 11 | About 130 of the 278 places in the plan (`ch6/i2/packages.yaml`) name a file that was never built or was gone long ago. The places that the contests moved are corrected | The old ones stay | A tidy-up, then a test can hold the plan to the code |

## Finds beside the contests, not checked yet

No answer is needed. After the wave of its folder each one is checked and repaired, or dropped.

- `se/internal/cli/line.go`, `kinds()`: the count S sends the person to the cockpit for the trace. It may not be there; `se check --trace` gives it.
- `se/internal/pages/forms/kinds.go`, `stale()`: the refusal says "changed since the form went out". It may come only when the template differs.
- `se/internal/msg/contracts.cue`, the remark on fixes: "with no second review". The code in `work/state/verdict.go` may want a new reviewer after repairs.
- `se/internal/items/index`: when the folder of a project is replaced while asks run, the index can miss files of the new folder and stays wrong for seconds (21 of 224 rounds at the start of
  the contests, 26 with the winners). The likely cause: the watcher did not open while the folder was missing, and the next one keeps the old base.
- `se check --all` in a repository with no default branch and one ID in two files sometimes ends in a critical finding at the first run, and passes at the next.
- The first session of a project reads each document twice in about five of eight runs, and once in the others (4,100 reads for the day in place of 3,300, measured on 400 documents). Two
  looks in the background seem to meet. dev-next alone does it too. No test holds the number of reads there.
- `TestRealIdentity` is red in a clone that has a Git name of its own, for it asks Git inside the repository.
