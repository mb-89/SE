# How to play: the rules for one entry

**In one line:** make your part of the program much smaller in one hour, lose nothing that the owner uses without saying so, and hand in a
branch. You compete with others that you never see.

## Before you cut

1. Take the repository at the commit of your brief, on a new branch. Run the tests of your folders once: `se test <folder>` in SE,
   `node build.js && node run-tests.js test/<file>` in the flow tool. What is red now is not your fault: note it.
2. Read your folders, their module manifest, and who calls them. Read `RULES.md`, `PRINCIPLES.md` and `CLAUDE.md` of the repository.
3. Take the way of your letter. Be bold: the goal is half, and a careful tenth does not win.

## What holds for each cut

- **Name it.** One line in `cuts.md` at the top of your branch: what goes, how many lines, who loses what, how it comes back.
  A user would not notice it? Say so. A cut that is not named counts against you.
- **Features may go.** `features.yaml` beside this file (and `features-flow.yaml`) has them with a level. From level 1 to 3 all may go, each
  named with its loss. The owner says yes or no to each one later, so give each feature a commit of its own.
- **Never cut these. Write them on your list for the owner:**
  - the yes of the owner and its proof, what only a person may do, the gates, the question before a release
  - the private check before a push, notes that are not committed, files of a person, the undo of what SE wrote
  - no force push, no push of an agent to the main branch, no write outside the project, red tests stop a push
  - requirements, and the words of a user story
- **No tricks:** long lines, joined files, code moved into data, into a library or into another folder, comments thrown away that explain
  why, a call by a text that hides an import, a function that only looks used, a test that is switched off.
- **Old faults come back.** The judge puts old faults into your branch. A test that finds one today must find it in yours. You are not
  told which.
- **An answer that is kept** needs a check that it follows each of its inputs.
- **Outside your folders** change only what must follow. Another group plays there soon, so each line there costs you.

## Handing in

1. All tests of your folders are green, and of those that use them. The full run is the judge's.
2. Push to `provisional/ovh-<group>-<stage>-<your letter>`, at least once in 30 minutes. Never force, and never to another branch.
3. The last commit has the numbers before and after, "What the owner sees:" in one line, and "Provisional decisions:" with one line each.
4. Send the head to the session that started you, with one line: how much less, and what the owner would miss. Then stop.

You get one review. Repair what it names and show the proof for each point, or say why not. There is no second one.

**Stop early** when two tries in a row bring less than 1 %, or when the hour is over: hand in what is green. Ask nobody and wait for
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
- Before you delete: was the card closed because the thing is not wanted, or because it moved into another card? Read the end of it.
- Never change the words of a user story. A case whose line no longer holds is the third answer.
- Do not write a case so weak that it proves nothing.
- Paragraphs for cards go into `cards/<your name>.md` on your branch. File no issue yourself.
- Branch: `provisional/ovh-unfinished-<your line>`. Handing in is as above.
