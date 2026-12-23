# The three contests of the overhaul

**In one line:** each contest has a number to reach, a few entries that do not see each other, one measure for all, and a list
of what nobody may cut without the owner.

## Rules for all three

1. **Same start.** Each entry begins at the commit that step 1 names, on a branch of its own: `overhaul/<contest>-<entry>`.
2. **Nobody looks at the others** until every entry is handed in or its time is over. The judge gives no hints in between.
3. **One measure.** The scripts beside this file measure every entry, on the same machine. A number that an entry measured itself
   does not count.
4. **One review, then the proof.** The judge lists what is wrong. The entry repairs it and shows the proof for each point, or
   says why not. There is no second round. What is still wrong then counts against the entry.
5. **Every cut has a line:** what goes, its lines, the time of its tests, who loses what, and how it comes back.
6. **No trick counts.** Long lines, joined files, code moved into data, a library in place of code, or a test that only no
   longer looks: the judge takes such lines out of the number.
7. **Pure functions count, in contests 1 and 2.** `reach.go.txt` counts the functions outside the I/O modules that are not pure by
   themselves. At the start there are 652, with 17,479 lines.
   - An entry that ends with more of them cannot win.
   - Of two entries that are close, less than 3 % apart, the one with fewer wins.
   - A door that moves into a caller helps only when one place asks it and the rest computes. The same work spread over more
     functions is a trick by rule 6.
8. **The winner is a base, not the end.** The judge takes the best entry and adds single ideas of the others, each tested by itself.
9. **An entry ends** at its number, at its time, at its cost, or when two tries in a row bring less than 1 %.

## What nobody may cut without the owner

- **Their yes:** the bless and its proof, the acts that only a person may do, the gates, the question before a release.
- **Their data:** the private check before a push, notes that are not committed, the files of a person that SE may not remove, and
  the undo of what SE wrote.
- **The stops they rely on:** no force push, no push of an agent straight to the main branch, no write outside the project, red
  tests stop a push.
- The requirements that they blessed, and the words of a user story.
- A module of the hub may shrink, but none is loaded twice. The owner still answers how long it runs (Q17.f, in the walk-over).

An entry that wants to cut one of these writes it on a list for the owner and leaves it in.

## 1. Half the lines

- **Number:** `lines` of program, tests, process and settings together, by `count.py`. Generated files and texts count apart.
  At the start: 289,529 lines
  in SE and 49,456 in the flow tool.
- **Entries:** three, each for both repositories. Each goes through the same steps and hands in after each one:

| Step | Goal | What is allowed |
|---|---|---|
| A | -10 % | Nothing that a user could notice: copies, dead code, old plans, tests that prove the same again |
| B | -25 % | One way in place of several: one table for many small rules, one page maker, one kit for tests |
| C | -40 % | Features of level 1 and 2 in `features.yaml` go, each with its cost and its loss. They are 15 % |
| D | -50 % and more | Features of level 3 go too, another 15 %; for each one the owner decides later |

- **Features alone do not reach it:** more than half of the lines are tests, and 64 % belong to the core. `baseline.md` has the
  numbers.
- **Judged by:** all kept tests are green; the cases of the user stories that are left pass; the build of each step stands by
  itself, so the owner can take A and B and leave C.
- **Wins:** the most lines away at the same loss. Of two that are equal, the one that a new reader understands sooner: two
  fresh agents each get the same small task in it, and the time and the errors count.
- **Limit:** one day and a cost that the owner names.

## 2. Half the time of the tests

- **Number:** the time of one full run without kept results, here with 4 cores, and the longest job on GitHub. At the start:
  18 minutes here, and 39 on GitHub. The requirement Q11.a asks for 2.
- **Entries:** two. They start at the winner of contest 1.
- **No proof may get lost.** Before the start the judge plants 60 faults with `se test --mutate`, spread over the packages by their lines, and notes which
  the tests find today. The entries know that there are planted faults, not where. Each fault that was found must be found again.
- **Allowed:** what runs at the same time, what is started once in place of often, memory in place of a real program, one proof in
  place of three, a real run only when its door changed, and a pure function whose answer is kept, so nothing is worked out twice. **Not allowed:** a test that is switched off, a longer time limit, a
  kept result in place of a run.
- **A kept answer needs its key:** all that the function reads. The judge changes each input once and looks whether the answer
  follows. Kept answers start empty in the measured run.
- **Wins:** the shortest run with every planted fault found. A run that fails by chance in ten runs is out.
- **Limit:** one day.

## 3. A new look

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
