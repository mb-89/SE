# How to play: the rules for one entry

**In one line:** make your part of the program much smaller in the time of your brief, lose nothing that the owner uses without saying so, and hand in a
branch. You compete with others that you never see.

All files named here lie in `prelim/overhaul-2` on `origin/provisional/overhaul-2` of mb-89/SE, not in your checkout: read them with
`git show origin/provisional/overhaul-2:prelim/overhaul-2/<file>`. Run `judge.py measure` for your numbers as often as you like. Leave
`tricks.py`, `faults.py` and the other commands of `judge.py` alone: they are the judge's.

## Before you cut

0. **Your se:** build it from the commit where you begin (`go build -o <folder outside>/se ./cmd/se` in `se/`) and put it first in PATH. Each test runs with `GH_TOKEN` and
   `GITHUB_TOKEN` empty, and never with `SE_REAL` or `SE_PAID`. No test may start a real claude. Start no check on GitHub.
1. Take the repository at the commit of your brief, on a new branch. Run the tests of your folders once: `se test <folder>` in SE,
   `node build.js && node run-tests.js test/<file>` in the flow tool. What is red now is not your fault: note it.
   Its verdict is the line with `passed` or `failed`; under it stands old text about places to look at again, which is not yours.
   **Tests are your bottleneck:** in the rehearsal cutting took 26 of 48 minutes. So note how long each folder takes, run the test that a cut
   touches and not the folder, and work on in a second clone while one run goes.
2. Read your folders, their module manifest, and who calls them. Read `RULES.md`, `PRINCIPLES.md` and `CLAUDE.md` of the repository.
3. Take the way of your letter. Be bold: the goal is half, by writing the same thing in a simpler way.

## What holds for each cut

- **Name it.** One small file for each cut that changes anything somebody can see, `cuts/<name>.md` at the root: what is different, for whom, how it comes back.
  With one file for all, no cut can be taken back alone.
  A user would not notice it? Say so. A cut that is not named counts against you.
- **How to find a cut:** ask of each mechanism three things, and write the answers into its file under `cuts/`. **The harm** that it prevents, in one sentence.
  **The one rule** that would do, in one sentence. **What is lost** with it, in one sentence. Much code against little harm is where you win. If what is lost is
  something that a person has today, it is no cut for you: it goes on the list for the owner.
- **A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing. Before you delete code that seems to do nothing, say what it was written for: read the
  commit that brought it, and try an input for that case. In the preparation a loop went because all tests stayed green. It kept the choices of a form with two wrong answers, and a
  reader found the loss.
- **No feature goes.** The features that nobody needs went before the contests (`features.md`). What a user, an agent or a later developer can do
  today, they can do after you, with the same words. You win by a simpler way to the same: what stands twice, what no program reaches, a layer that only
  hands on, three ways where one is enough, fewer starts of programs, fewer functions that touch the world, less time of tests.
- **The ten features of `gone.md` come back:** the owner said no to taking them out. A branch brings them back later. So no entry wins lines with one of them, and none
  removes what only they would use without naming it. Their lines are counted apart.
- **These stay and grow, by the owner's word:** the web server for forms (it comes back), the findings while somebody types in the editor (the language server), and a module
  that SE builds from a folder of the owner. No entry wins lines there.
- **Say what a cut takes away from the trace.** Whoever deletes code names each requirement, story and use case that loses a design or a test by it, and whether it was the
  last one. Run `lost.py <before> <after>` beside this page: it says so mechanically. And run `places.py <before> <after>`: it names each page, such as the plan, that still points to a
  place which you moved. Correct the ones that tell of today, and leave the records of the past. The owner's lesson: "If we delete something, the system should tell us what we lose mechanically."
- **Contracts that force rework.** The owner's word: a change in a module stays in it. A contract that many use and that often breaks costs most; a wide one that never changes costs
  nothing. `connections.md` has the list. Open a circle of modules where your folders hold one of its links, and part a package where different users need different halves of it.
- You found a feature that should go? One paragraph for the list of the owner. Leave it in.
- **What must follow in other folders and in the shared lists** stands in one last commit, "What follows". So only the whole branch has to be green
  everywhere, and each other commit builds and is green in your folders.
- **What judges found in the first groups,** so that nobody repeats it: a check that got weaker and was not named; old wording put back so that Git sees a file as moved; lines
  that only moved into tests; a reason of a person that no page shows any more; a table that is not read any more; a goroutine that reads what its caller writes. The race
  detector does not run through `se test`, so read each change of a lock twice. What an open issue names as planned stays.
- **An error is no "nothing there".** In one winner a release went on when Git could not read the remote. No fault of the judge found it. So for each door that you ask (Git, GitHub, a
  file, the hub), name what a failed answer stopped before, and show that it still does.
- **A new case proves something only when it is red without your change,** or red with the fault that it is for. Run it so once.
- **How it is counted:** lines of code are all lines, comments and empty ones too, as the tab Statistics counts. A moved file keeps its old commits for the
  reach, and a deleted one drops out. You may split a package when its callers then need less.
- **Never cut these. Write them on your list for the owner:**
  - the yes of the owner and its proof, what only a person may do, the gates, the question before a release
  - the private check before a push, notes that are not committed, files of a person, the undo of what SE wrote
  - no force push, no push of an agent to the main branch, no write outside the project, red tests stop a push
  - requirements, and the words of a user story
- **No tricks:** long lines, joined files, code moved into data, into a library or into another folder, comments thrown away that explain
  why, a call by a text that hides an import, a function that only looks used, a test that is switched off.
- **Old faults come back.** The judge puts old faults into your branch. A test that finds one today must find it in yours. You are not
  told which.
- **Add no start of a program and no read of a file** to a prompt, a call of a tool, a commit or the start of a session: that is refused.
- **An answer that is kept** needs a check that it follows each of its inputs.
- **Outside your folders** change only what must follow. What must go there because of your cut costs you nothing.

**The judge's honest limit:** of three new tricks of a fresh agent it named one, pointed at one and missed one. So it does not find everything. That
is why a doubt that you name costs you little, and a loss that comes out later takes your whole entry back.

## Stage 2: pure functions and tests

- **Pure first where it pays.** A function counts as pure when what it needs is handed in, and doors stay at the edge. To pass a read function along moves the read and wins nothing: hand in the content.
- **A test goes only when another test finds the same faults.** Show it: `se test --mutate <file>::<function>` before and after, and name the pair in `cuts/`. "It is slow" is no reason. Many cases in one
  table are fine, when each still says which one is red.
- **Share the set-up.** In the push and release one hub for all tests, with a workspace for each world, took the processor time from 163 to 58 s, and no test went. Show that the worlds
  stay apart: dirt planted in one is red in its own test only.
- **Lines of tests, faults caught, seconds:** all three count. Fewer lines with fewer faults caught is out.

## Handing in

1. **A full run at your last commit is green:** `se test --all`, or `npm test` in the flow tool. Without it the entry does not count. It takes 10 to 20 minutes, so
   start it in time, in a second clone.
2. Push to `provisional/ovh-<group>-<stage>-<your letter>`, at least once in 30 minutes. Never force, and never to another branch.
3. The last commit has the numbers before and after, "What the owner sees:" in one line, and "Provisional decisions:" with one line each.
4. Send the head to the session that started you, with one line: how much less, and what the owner would miss. Then stop.

You get one review. Repair what it names and show the proof for each point, or say why not. There is no second one.

**When two tries in a row bring less than 1 %,** do not stop: take the way of another letter for the rest of the time. In the rehearsal the first
entry stopped after 26 minutes with 15 % less. The second one went on through all ways and had fast tests: 40 % after 42 minutes. But nearly all of
that were features. What went with no loss was about 100 of 4,937 lines. So the goal of half is very hard now, and a tenth that loses nothing is a good result.
**Commits** end with the lines for commits that your own session gives you. New texts say sentinel and not guard, issue and not card, in short, simple English.
**When the time is over,** hand in what is green. Ask nobody and wait for
nothing. If a guard refuses something, do not go around it: leave it out and say so.

## The sweep

For the lines of `briefs/unfinished.md`. This is no contest: one worker for each line, half an hour, and each entry gets one of three answers.

| Answer | When | What you do |
|---|---|---|
| It goes | Nobody can use it, and no open card needs it | Delete the part, its tests, and its line in the list |
| It works | A person or a program can use it with a few lines more | Connect it, or write the acceptance case so that it really runs |
| It is still wanted | It needs a real build, or only the owner can say | Leave it. Write one paragraph for a card: what, for whom, how big, and your proposal |

- **What holds for you from above:** never cut the things on the list, no tricks, and the four points of "Handing in".
- **The lists themselves** (`unreached.yaml`, `unreached.counts`, `pending.yaml`, `known.txt`): take out only your own lines. Others do the
  same beside you, so sort nothing and move nothing.
- A part that only another part of your line uses goes with it. A part that a test alone uses is not used.
- First look for open cards that name the file or the part, and not only the story: what such a card holds is planned. Leave it, and say which.
- Before you delete: was the card closed because the thing is not wanted, or because it moved into another card? Read the end of it.
- Never change the words of a user story. A case whose line no longer holds is the third answer.
- Do not write a case so weak that it proves nothing.
- Paragraphs for cards go into `cards/<your name>.md` on your branch. File no issue yourself.
- Branch: `provisional/ovh-unfinished-<your line>`, from the commit of the brief. Handing in is as above.
