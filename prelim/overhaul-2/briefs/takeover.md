# Taking over the contests of the overhaul

**Bottom line.** All is prepared and no contest has started. They wait for one head of SE: the one that holds the work on Git's hooks and on the sentinel. Then: the
start (below), and press the lines of `start.md`. Do not start before the main session says so.

## The state

| What | Where it stands |
|---|---|
| The plan: seven measures, each to half | `debt.md` why these seven, `contests.md` the rules, `tournament.md` groups, waves, judge and stops |
| The rules for an entry | `play.md`; the first sentence of each page here |
| One page for each contest | this folder, with the numbers of `a515e3637`. They are written anew at the start |
| Features | gone before the contests, chosen in `features.md`. No contest takes one out |
| The count of the unfinished | `unfinished.md`, an answer for each entry. Its branch `provisional/unfinished` builds some of them already |
| Size | `size.md` on the same branch, and the table in part 7 of `contests.md` |
| Tests of pages, land and app | made stronger before the contests, and read by a second session |

## The start, in this order

You need a machine with 60 GB free, clean clones of mb-89/SE, mb-89/se-flow and of `provisional/overhaul-2`, and a build of `se` from the start commit in a home of its own:
install none. With an `se` before 021782f36 one small test takes minutes.

1. The main session names the commit of SE and of the flow tool. Fetch the issues of SE: all since 10 December, open and closed, one JSON object in a line with
   `number`, `state`, `title`, `labels` and `body`.
2. `python3 debt.py <SE> <se-flow> --flow <se-flow> --issues <file> --places > debt.yaml`. Name the first entry `SE`, and bring the numbers of `contests.md` up to date.
3. `python3 judge.py draw <SE> > <file outside the repository>`, then `python3 judge.py made <SE> <file> > <answer outside>`. Some hours. It empties its cache after each
   group and stops below 10 GB. With `--numbers` its answer goes into `seen.yaml`, without the names.
4. `python3 faults.py <SE with its history> > <file outside>`: old faults to put back. Read each piece once. Then `judge.py faults <SE> <file> --wide > <answer outside>`.
5. One full run with nothing else on the machine, and the times of three checks on GitHub: into `now.yaml`. Nothing on GitHub between 06:00 and 20:00 UTC.
6. `python3 start.py --se <SE> --flow <se-flow> --issues <file>` writes this folder anew, except for this page. Commit, push, and tell the main session.
7. Press the lines of `start.md` when it says go: the sweep and what runs beside, then wave 1.

**The two lists stay secret.** They go into no commit, no brief and no message to an entry. The judge of the contests takes part in none.

## What we learned on the way

- **Green tests prove little.** A loop went because no test missed it, and a reader found what it was for. So take each repair and each new test out once, and see red.
- **The number of the one who wrote the tests is too high.** On functions that the writer did not know, the tests caught 78 % of the made faults in pages, 88 % in land and 73 % in
  app. The writers had counted up to 93 %. Only the judge's number counts.
- **A test for a stop needs a stop that lasts.** One failing commit was no proof. A hook that says no to each one was.
- **The rehearsal:** about 2 % of the code went at no loss in an hour, once the features were gone. So a tenth is a good result.
- **The judge is no wall:** of three new tricks it named one. A second reader looks at the winner.
- One made fault runs up to all tests that reach it. Two such runs in one checkout wait for each other, and on a busy machine they end with "not tried".
- After the last small repair, run the whole suite and not only the folder: some rules look over the whole program.

## What is open

- The folder `se/internal/process/guards` is in no group. When the hooks are joined, give it one in `groups.yaml`, or leave it to its owner.
- The three decisions in `unfinished.md` are the owner's, and so is the door to GitHub. Until they answer, their entries stay.
- The flow tool has no command for made faults. There the judge puts them in by hand.
- `seen.yaml` does not exist yet, and `now.yaml` has no time of a run on a quiet machine.
- The names of the branches in `groups.yaml` under `after:` may be joined by then. Take them out, or their lines keep waiting.
- Five questions on features of the flow tool stand at the end of `features.md`. They are the owner's too.
