# The tournament: how the contests run in two days

**In one line:** the contests are cut into 21 groups of folders, 14 entries play at once, and the next group starts while the last one is
judged. It takes about 24 hours. `briefs/start.md` has each start as one line to press. Nothing starts before the main session says so.

Why not one contest after the other: that takes five days, and the time for it ends in two. Tokens have no limit, time has.

## The shape

| Part | What | Who at once | How long |
|---|---|---|---|
| 0. Start | One commit, the briefs written anew, the judge tries the faults | the judge | 1 to 2 h |
| 1. The sweep | What is unfinished: 19 lines, one worker each, no contest. It finishes work, so it may start before all else | as many as are free | 1.5 h with joining |
| 2. The waves | 5 waves. Stage 1 of a group: code and reach. Stage 2, on its winner: not pure and tests | 13 in stage 1, and up to 10 in stage 2 | 3 h 15 for each wave, second rounds beside the next |
| 3. The tests that belong to no group | `cases` and `suite` | 4 | 1.5 h |
| 4. The end | One full run on both systems, all numbers again, the report | the keeper, the judge | 2 h |
| Beside it from the start | Time of the check (2 entries), size (1), the look (4) | 7 | to the end of the first day |

- **Waves:** the groups in one wave import each other as little as possible. `start.py` works them out.
- **A hot group has 3 entries and two hours, a small one 2 entries and one hour.** Hot is from 6,000 lines of code on.
- **A second round** on the winner, where the first one brought less than a third. After wave 1 we look whether that pays: in the rehearsal
  one hour brought 15 %, with half of the time spent on waiting for tests, and 40 % with the fast ones.
- **Each session needs the fast se** before it starts: a build with 021782f36. With 7.3.0 one small test took 8 minutes here, and with the
  fast one 17 seconds.
- **How many at once: 14 is safe.** So many sessions worked side by side today, with one keeper. Up to 24 is my guess, when stage 2 of one
  wave meets stage 1 of the next. The entries are not the limit. The judge and the keeper are: each full run takes 11 to 18 minutes.
  Start stage 2 only when fewer than 5 entries wait for the judge.
- **The times are worked out, not tried.** The first wave shows them. Then plan the rest anew.

## The first evening

1. The start, and the faults (part 0).
2. The sweep, joined. With it the number "unfinished" is done, except for the paragraphs that wait for the owner.
3. The size of SE, joined: pictures and old records.
4. Two entries for the time of the check, handed in. The four looks have their first pages.
5. Wave 1, stage 1: learn, items, testsel, settings, land. Judged in the night.

If only one thing can be done, it is the sweep: it makes all later work smaller.

## The start

1. **The commit.** `provisional/dev-tested` of SE as it stands then, and `provisional/dev` of the flow tool when its check is green. Nothing
   else joins until the end. What is ready later waits, or goes to the keeper as a change of one group.
2. `python3 prelim/overhaul-2/start.py --se <checkout> --flow <checkout> --issues <file>` writes the briefs with the numbers of that day.
3. The judge makes the list of the faults, outside the repository: `faults.py`, then `se test --mutate` for the groups that have none:
   guard, items, pages, agent, settings, app, words and the flow tool. 60 in all. `judge.py faults` says which ones are found at the start.
   Then `judge.py made <start> <list of functions>`: functions drawn by chance, 6 to 40 in each group of SE. With `--numbers` its answer goes into `seen.yaml`, and the briefs name the
   share. The names stay with the judge. The flow tool has no such command yet, so there the judge puts faults in by hand.
4. **The features go first,** once and by one agent, each in a commit of its own (`features.md`). In the rehearsal more than nine tenths of the 40 % were
   features. If three entries for each group cut the same ones, that is work done three times. The start commit is taken after that, and the numbers too.
5. Press the lines of `briefs/start.md` from the top. Each line is a whole prompt. The brief has the rest: commit, folders, goals, way, time.

## The judge

One session that took no part decides. Two more machines may run its program. For each group, when all its entries are in or the time is over:

1. `python3 judge.py measure <start> <entry> --flow <flow tool> --group <name> --stage <n>` for each entry. The start is
   the commit where the branch of the entry begins: `git merge-base`.
2. The best score first. An entry that breaks the rule is out: the program says why.
3. `python3 tricks.py look <start> <entry> --group <name>` for the best two. **One more agent reads,** for a big entry has hundreds of lines there. No feature goes
   in a contest, so each sentence that the program no longer says, and each old test that is red, is a loss until the entry shows where it went. It lists nine kinds of places where a loss can hide. Read each
   place against the folder `cuts/`: what is not named there counts as hidden. Then `tricks.py old-tests`, which runs the tests of the start
   on the entry. Take tricks out of the number.
   **How good is that?** In a first trial the judge's own list named all of nine tricks, but it was written with the answers known. Then a
   fresh agent invented three new ones. The judge named one, pointed at one without saying why, and missed one: a test whose input no longer
   met its case. The list has a place for that kind now. So expect that 1 trick in 3 gets through, and read the changed tests of a winner
   yourself: put a fault into the code that each of them holds, and look whether it still turns red.
4. `python3 judge.py faults <entry> <list> --group <name> --seen <answers of the start>`. One that was found and is unseen now: out, or
   repaired in the one review. **A big entry has written the code anew, so most old faults no longer fit** (2 of 3 in the rehearsal). Then the judge
   puts the same fault into the new code by hand, or takes a made one there. Else an entry looks safe only because nothing was tried.
   Then `judge.py made <entry> <list> --group <name> --seen <answer of the start>`: a smaller share caught is out. This one counts most in stage 2.
5. No entry counts without a green full run at its last commit. The judge runs it again only for the winner.
6. One review to the winner, 30 minutes for the repair. Single ideas of the others go to the keeper as a list, not as a new round.

**The score.** An entry with a loss that it did not name is out, whatever its numbers. Of the others the most points win:

- the two numbers of the stage, each as less in per cent in its group, by `judge.py measure`; none counts for more than 60
- the starts of programs, the reads and the writes of one day, each as less in per cent for the whole of SE, times 3: `TestRealCostOfADay` with `SE_REAL=1`.
  Three times, for on the owner's machines they cost the most
- the seconds of the full run, as less in per cent for the whole of SE, times 2

Under 3 points apart, the one that a new reader understands sooner wins.

## The keeper

One session joins all winners into `provisional/contest-wins`, and nobody else pushes there. Up to five groups of a wave go in together, then
one full run. Red: take the groups out one by one. Then it names the commit for stage 2 of each group. No push to `provisional/dev` or main.

## When a contest stops early

1. **All entries under 10 % after the hour:** take the best one, and play no second round. The group is lean already, or too tied up.
2. **No entry follows the rule:** the group stays as it was. Say so in the report.
3. **The first review finds something that the owner would lose, and it was not named:** the entry is out, no matter its score.
4. **The keeper needs more than 45 minutes to join a winner:** leave it out. A cut that nobody can join is not finished.
5. **Three groups wait for the judge:** start nothing new until one is left.
6. **The full run of `contest-wins` is red for an hour:** all starts stop. Go back to the last green commit.
7. **Two waves in a row bring less than 15 % together:** stop the waves. Go to the tests and to the end.
8. **More than 3 in 10 of the faults that were found at the start are unseen on `contest-wins`:** stop, and win them back first.
9. **30 hours after the start** nothing new begins, whatever is open. Part 4 needs the rest of the time.
10. **The owner says a word that changes the goal:** finish the running hour, then ask what is still wanted.

No contest goes on because it has cost much already.

## What the owner gets at the end

- `provisional/contest-wins`, green, with the seven numbers before and after.
- One list of the cuts that somebody would notice, the biggest first, each with how it comes back. The cuts that nobody would notice are one number.
- The paragraphs for cards from the sweep, and the four looks to choose from.
- The list of the old faults that no test found, as findings.

## Left out

- **obs and obs-html** play no part. The size of obs-html is done: 8.6 MB in place of 55.7.
- **The history of SE** stays as it is.
- **What is still being built** on 23 December: a branch that joins after the start commit meets a changed program. So join all that is ready
  before the start.
