# The contests of the overhaul

**In one line:** one contest for each measure of `debt.md`, each with half as its goal, under one rule for the judge. `tournament.md` cuts
them into small groups that overlap, so that all fits into two days. A last one gives a new look. Nothing starts before the owner says so.
**Each contest has its page in `briefs/`:** what is measured and with which command, the number of today, the goal, what nobody may touch, and how the judge proves
the winner. `start.py` writes them. The numbers here and there are of the start, `2af93f6e3`.

## Rules for all

1. **Same start.** Each entry begins at the commit that the judge names, on a branch of its own.
2. **Nobody looks at the others** until every entry is handed in or its time is over. The judge gives no hints in between.
3. **One measure.** `debt.py` and `times.py` measure every entry, on the same machine. A number that an entry measured itself does
   not count.
4. **One judge that took no part.** It wrote no entry and gave no advice. It is the same for all contests of an overhaul.
5. **The referee's rule.** An entry counts only when all four hold:
   - Nothing that the owner uses is lost without being named.
   - Every test that stays is green, and each fault that was found before the start is still found.
   - No other measure of the list is more than 3 % worse than at the start of this contest, nor worse than at the start of
     the overhaul. So nothing wins by moving debt from one measure to another.
   - It adds no start of a program and no read of a file to a prompt, a call of a tool, a commit or the start of a session. On the owner's
     work machines each of them costs about a hundred times as much as here. An entry that adds one is refused.
6. **Every cut has a line:** what goes, its lines, the time of its tests, who loses what, and how it comes back.
7. **No trick counts.** `debt.md` names the known ones for each measure. The judge reads 20 changes of each entry, takes tricks out
   of the number, and names new ones for the list.
8. **One review, then the proof.** The judge lists what is wrong. The entry repairs it and shows the proof for each point, or
   says why not. There is no second round. What is still wrong then counts against the entry.
9. **The winner is a base, not the end.** The judge adds single ideas of the others, each tested by itself. The next contest starts
   there.
10. **An entry ends** at half, at its time, at its cost, or when two tries in a row bring less than 1 %. Less than half can still
    win: the goal is meant to be hard. The report says how far it came and what stood in the way.

## The faults put in

Tests can shrink and get faster while they stop finding anything. Nothing in the seven numbers shows that. So the judge puts faults in, the
same set for each entry and for all contests, and tells nobody which.

- **40 of them are real.** `faults.py` finds repairs of the last three weeks and puts the old fault back in, one piece at a time. Today it
  gives 37 pieces from 19 of 45 repairs. The rest no longer fits the code of today. The judge reads each piece once: 5 were no fault, for they
  changed nothing in what SE does, and one did not build. 31 are left.
- **Up to 60** the judge fills up with `se test --mutate`, first where no old fault fits.
- **Before the start** the judge notes which ones a test finds today: 25 of 31, that is 81 %. 22 are found by the tests of the same folder, one
  only with real programs, and two only by tests of other folders. The six that nobody finds are findings of their own. One more seemed found, by a
  test that is red now and then. So a red test counts only when it is red twice with the fault, and green without it.
- **Half of them are a secret of the judge,** drawn by whole repairs. The misses of the other half go to whoever repairs the kinds of missing
  tests. The secret half then shows whether that helped.
- 31 are few: the true share can be 65 % as well as 90 %. No old fault fits in guard, items, pages, agent, settings and app.
- **An entry that misses one that is found today cannot win.** After the one review it may repair that, and prove it.
- A fault in code that was cut falls away, and the judge puts another one in its place.
- The list stays with the judge, never in the repository. The program that makes it is open, so an entry can know the pool. It cannot
  know which ones count, and a test for all of them is no trick.

**A kept answer is fair only with a check that it follows its inputs.** The entry names all that the answer rests on. The judge changes
each input once, and the answer must change with it. Without such a check the time is measured with nothing kept. This holds for each
contest, and most of all for the one on time: on 27 November kept results made the check fast, and the worst trouble followed unseen.

## What nobody may cut without the owner

- **Their yes:** the bless and its proof, the acts that only a person may do, the gates, the question before a release.
- **Their data:** the private check before a push, notes that are not committed, the files of a person that SE may not remove, and
  the undo of what SE wrote.
- **The stops they rely on:** no force push, no push of an agent straight to the main branch, no write outside the project, red
  tests stop a push.
- **The history of Git.** Nobody writes it anew.
- The requirements that they blessed, and the words of a user story.
- A module of the hub may shrink, but none is loaded twice. The owner still answers how long it runs (Q17.f, in the walk-over).

An entry that wants to cut one of these writes it on a list for the owner and leaves it in.

## The order

This is what depends on what. In the tournament each group of folders goes through 2 to 5 by itself: 2 with 3, then 4 with 5.

| # | Contest | Starts at | Why here | Entries | Where |
|---|---|---|---|---|---|
| 1 | Unfinished | the still commit | What goes here needs no shortening, no test and no speed later | a sweep, no contest | SE |
| 2 | Code | winner of 1 | Nobody makes order in code that goes | 3 | SE, flow tool |
| 3 | Reach | winner of 2 | Structure before purity: it says where the doors stand | 2 | SE, flow tool |
| 4 | Not pure | winner of 3 | A pure function needs a smaller test, and its answer can be kept | 2 | SE, flow tool |
| 5 | Tests | winner of 4 | Only now it is clear which code stays and how it is tested | 2 | SE, flow tool |
| 6 | Check time | beside them | It changes how tests run, not what they test. Its number is taken again at the end | 2 | SE, flow tool |
| 7 | Size | beside 1 to 6 | It touches other files: pictures, recordings, old records | 1, and the judge | SE |
| 8 | A new look | beside 1 to 6 | It touches only the look | 4 | all pages |

- **obs and obs-html** have their own overhaul. Their contests are 2, 3, 4 and 5, and none on time: all tests take 15 seconds in obs and
  2 minutes in obs-html.
- A measure that is small needs no contest. The judge says so in one line.

## 1. Half of what is unfinished

- **Number:** `unfinished.owed`: what no open card holds any more. At the start 30 of 168 in SE. 67 more are the plan of this
  iteration, and 46 wait in the backlog. These two are not debt, and the contest leaves them alone. Another 25 may be planned: an open card names their file, or serves the
  requirement of an integration test. `unfinished.md` proposes an answer for each of the 97 that no card surely holds. On 23 December it was 268 of 489. Not
  all of that is work done: SE no longer counts what only a listed function calls, so 53 functions left the count without a change.
- **The list is worked out again at the start** with the cards of that day. A card that is closed without its part makes debt, and a new
  card written only to hide an entry is a trick.
- **Three answers:** it goes, it works after a few lines, or it is still wanted and becomes a card. `play.md` has them.
- **A closed card stands behind many of them.** The entry says for each what the card wanted and why its part stayed. The owner decides
  in the one issue of the retro where somebody would miss it.

## 2. Half the lines of code

- **Number:** `code`. At the start 125,612 in SE and 19,291 in the flow tool. `count.py` shows beside it what is data.
- **No feature goes in the contest.** Those that nobody needs went before, once, by one agent (`features.md`). So the number at the start is taken after that.
- **Allowed:** what stands twice, what no program reaches, one table for many small rules, one page maker, one kit, a layer that only hands on, a library of
  Go in place of our own code.
- **Judged by:** all cases of the user stories pass as before, and a full run at the last commit is green.
- **Wins:** the most lines away with no loss. Of two that are equal, the one that a new reader understands sooner: two
  fresh agents each get the same small task in it, and the time and the errors count.

## 3. Half the reach of a change

- **Number:** `reach_pct`, over the 200 commits before the start. The list stays the same for all entries. At the start 47.7 in SE,
  32.6 in the flow tool. Two heads compare only over the same commits: 16 of 115 commits make a third of the number, so another window gives another number.
- **The count is fair to a split.** `debt.py` forgets the old changes of a file that was parted or taken away, so an entry that parts a file looked too good. `fair.py` gives
  each old change to the file that holds the changed part now, and `judge.py measure` uses it.
- **The goal is half.** Ten known cuts bring a third (`reach.md`, simulated, two of them tried). Half needs a change of the shape, such as parting `sio.IO`: `ports.md`
  has what that brings and costs. So an entry is rated by the points it gains, and not by whether it reaches half.
- **Allowed:** cut an import that is not needed, turn one round, split what changes often from what everybody needs, join two
  modules that always change together.
- **Not allowed:** a call by a text that hides the import, one module that hands everything to everybody, code that leaves the
  repository.
- **Wins:** the lowest number. 3 of 10 changes from the history are done again in each entry by a fresh agent: the files that it touches
  and its time decide between two that are close.

## 4. Half the functions that are not pure

- **Number:** `not_pure`, in SE by the analyzer `gopure`. At the start 775 functions with 28 % of the lines outside the doors in SE, and 385 in the flow tool. The lines
  must fall too.
- **A door that moves into a caller helps** only when one place asks it and the rest computes.
- **The flow tool names no layer for I/O yet.** Of its 385 functions 177 stand in `src/node`, 112 in the page and 53 in the commands. The
  judge first names the files that are that layer, the same for all entries, and counts again without them. That number is the start.
- **A function whose answer is kept** needs its key: all that it reads. The judge changes each input once and looks whether the answer
  follows.

## 5. Half the lines of tests

- **Number:** `tests`. At the start 126,990 in SE and 18,419 in the flow tool.
- **Allowed:** one table in place of many tests, one kit, one proof in place of three, a test in memory in place of a set-up, old
  test data that nothing needs.
- **Not allowed:** a sentence of a requirement that loses its last test.
- **Wins:** the fewest lines with every fault still found. The proof are made faults in functions that the judge drew by chance (`judge.py made`): the tests must
  catch as large a share as at the start, in each group.

## 6. Half the time of the check

- **Number:** the median time on GitHub, and one full run without kept results here with 4 cores. At the start 9 minutes on GitHub in SE, one run; on 23 December it was 32. The run here waits
  took 8.5 minutes at the start (2801 tests passed); on an earlier day it was 18. In the flow tool 5.5 and 8.6. The requirement Q11.a asks for 2 minutes, so half is a first step.
- **Allowed:** what runs at the same time, what is started once in place of often, memory in place of a real program, a real run only
  when its door changed, a pure function whose answer is kept within the run.
- **Not allowed:** a test that is switched off, a longer time limit, a result of an earlier run, a bigger machine.
- **Wins:** the shortest run with every fault still found, by the same made faults in all groups. A run that fails by chance in ten runs is out.

## 7. Half the size

- **Number:** `size_mb`. At the start 15.4 in SE. obs-html is done: 8.6 in place of 55.7. `clone_mb` may not grow by more than the commits of the overhaul.
- **What is left**, from `size.md` on provisional/less-weight (14.7 MB there). Chosen provisionally; each goes in one commit that can be taken back alone:

| What | KB | Choice | Why, and what comes first |
| --- | --- | --- | --- |
| The picture `ch4/i2/box/box.png` | 1,266 | goes | Its facts stand in `box.yaml`. `step-4.3-4.4.md` points at the picture in three places: these lines name `box.yaml` then. |
| 19 documents that no file names | 201 | go | Git keeps them. The search was for the whole file name, so search once more for the name without `.md`. The ids of the nine records go into `archived.txt` first. |
| Eight pages of scripts that are gone | 195 | go | With feature 2 of `features.md`. The test that reads the table of `ch6/i2/plan.md` goes or changes first. |
| `ch6/i2/trace65.json` | 138 | stays now | `trace.py` makes it, so by the rule "derive, do not store" it should go. But the flow tool reads the file: a card of the flow tool, no entry. |
| The copy of the flow tool, `.flow/flow.html` | 1,548 | stays | Without it the first start of a project needs the network, and the hooks of a session call it at once. |

- **The history** is no contest, and it stays as it is unless the owner says otherwise. The compiled program in SE's history, 21.7 of
  58 MB, is counted apart. Taking it out needs a force push, new names for all commits, and new clones for everybody. Agents
  can clone only the newest state: 6 MB.

## 9. Contracts that force rework

The owner: "It's more about if a contract touches a lot so every time we touch it a lot gets reworked. In terms of interconnection matrices: if they are non-connected
blocks, they should be split up. Weakly connected: maybe rework to split up?" `connections.md` has the first measure. `wide.py` is only a hint now.

- **Number:** the reach of a change (`fair.py`), the one of contest 3. `matrix.py` says with the same history where it comes from: for each contract how often it broke, what hangs on it,
  and what was reworked in fact. There is no second number beside the reach.
- **The bound:** the same commits counted by declarations and not by packages. What lies between the two is what parting can win at most.
- **Blocks with no link** are parted at once, with a review and no contest. **Weak links** get a row each: the names that hold them, and the points without them. One that clearly pays is
  cut. A close call, or one that changes what somebody sees, becomes a proposal for the retro with the matrix as a picture. **Strong blocks** stay, or join when they always change together.
- **Circles:** modules that need each other in a circle cannot be changed alone. `matrix.py --circles` names the fewest uses that open each one. The goal is none.
- **Goal:** half. A name in a third place that everybody uses wins nothing, for the way goes through it. A split whose halves change in the same commit wins nothing either, for the commit
  touches both.
- **For each overhaul:** run `matrix.py` with the picture first, part what has no link, open the circles, then play the contest on the packages at the top of its list.

## 8. A new look

- **Number:** none. The owner sees and chooses.
- **Entries:** four, each with a direction in one sentence that differs from the others. One of them keeps today's look and only
  repairs it, so "no change" is a choice.
- **What each entry shows:** the same six real pages with real content: the cockpit's list, one issue in it, a form, a report, the
  process view, the documentation. Each on a phone and on a computer, light and dark: 24 pictures, and the pages themselves to try.
- **What each entry hands in:** the values (colours, letters, spaces, states) in one file that all pages take, and one page of
  rules. No page has a style of its own.
- **Checked by a machine first:** contrast (WCAG AA), a finger's width for each key (44 px), no sideways scroll at 360 px, no file
  from another server, at most 100 KB more for a page. An entry that fails here is repaired before anybody sees it.
- **Shown:** side by side in one session, page by page, under a letter and not under the name of its maker. The owner may take one,
  or parts of several.
- **Ends** with the owner's word. Then one agent brings the look into every page, and the old values go.
