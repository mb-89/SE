# Nine cases of Story 12 that wait

Three of the twelve cases run now: the link to the cockpit (`S12.u1.e2`), and the two about links to a backlogged item
(`S12.u6.e1`, `S12.u6.e2`). The cockpit is the page of se-flow (DEC-U90). I opened that page in a browser, with made-up
issues in place of GitHub. The progress map stands there, but four lines hold only in part. Four more need a button or a view that no page
has. All but the first three paragraphs belong to an open issue.

One thing to look at: #2526 and #2517 still wait for a yes to their design, but the branch `provisional/dev` holds most of both already.

## The map says who works, and `se cockpit` opens it (S12.u1.e1)

**Issue:** The progress map names the agents and lists the backlog (#3018)

- **What.** The map shows the streams, their issues and the green points. It shows no agents: a stream says only how many issues are in
  work. And `se cockpit` prints the link; it opens no page, as DEC-U90 decided.
- **For whom.** The owner, who wants to see where the agents are.
- **How big.** Small: one more word in the row of an issue in work, from its claim.
- **Proposal.** Add the agent to the row. Change "opens the cockpit page" in the story to "gives the link".

## The deadline, from the command to the map (S12.u2.e1): a yes for the test

**No issue yet.** The owner decides whether a test may type the command.

- **What.** All of it seems to work. `se cfg set plan.deadline` has its example "the deadline" in `se/internal/settings/examples.cue`.
  With the value in `se.yaml`, the command `streams` of the flow tool gives the deadline and the days to spare for each stream. The
  map draws both, and no time goes into the repository. This was tried by hand, against a stand-in for GitHub.
- **What is missing.** No test goes the whole way. SE keeps the setting for a person at a terminal, so the walk could not type it.
  A walk that writes `se.yaml` itself does not prove that SE writes what the flow tool reads.
- **For whom.** The owner, who plans with a date.
- **How big.** Small: about 60 lines, for two streams in the stand-in and one walk.
- **Proposal.** Say yes to a test that types this command in a terminal. The program `script` makes the terminal, as in the walk of Story 5.

## The map lists what is in the backlog (S12.u4.e1)

**Issue:** The progress map names the agents and lists the backlog (#3018)

- **What.** An issue in the backlog leaves the numbers of its stream. The Plan still lists it, with the state "backlog", between the
  others. No list has the name "backlog". A stream with nothing but backlog stays in the map, with 0 left.
- **For whom.** The owner, who took a stream out and wants to see what waits there.
- **How big.** Small: one foldable list "Backlog" below the streams, and a stream with nothing left goes out of the table.
- **Proposal.** Build it together with the card above.

## Finished issues and green points (S12.u5.e1, S12.u5.e2): #2567

**Issue:** PG7 Progress map (#2567)

- **What.** Each open issue has its state, and the streams stand side by side. A finished issue has no row: the stream says "2 finished in
  14 days". A green point takes its colour from the check of the whole on `main`, not from its own integration test. While an issue
  is open, the point says "not reached", so it is neither green nor red.
- **For whom.** The owner, who follows the build.
- **How big.** The finished issues: small. A test for each point: medium, for the file of the streams must name it, and the page must read
  its result.
- **Proposal.** The design of #2567 chose both on purpose. If the owner blesses it, change the two lines of the story.

## The button "Backlog" (S12.u3.e1): #2526, with no page for the button

**Issue:** CK2.4 Backlog clip (#2526)

- **What.** The effect is there: an item with the mark leaves the trace, with all that hangs on it alone (`TestClipRemovesBranch` in
  `se/internal/checks/clip_test.go`). The button is missing, and so is the list "backlog" with F12. The cockpit shows issues, and F12 is an item.
- **For whom.** The owner. Today they write two lines into the file, or bless an issue that does it.
- **How big.** Medium: the cockpit must read the items of a project from GitHub, and write a change of a file.
- **What is not clear.** #2526 says that the button comes with #2568. #2568 does not have it.
- **Proposal.** Say in #2526 that the bless of an issue is the way, and change the story. A button for one act needs a whole view of items.

## The process view (S12.u7.e1): #2568

**Issue:** PG8 Process view (#2568)

- **What.** No page shows the steps and the gates while the work runs. `se snapshot process` makes a file with them, and `se status`
  names the step in work. The cockpit reads only GitHub, and the states of the steps are on the machine.
- **For whom.** The owner, who wants to see where the process stands.
- **How big.** Medium; #2568 estimates 150 minutes.
- **Proposal.** #2568 still plans a page that SE serves, and DEC-U90 took the web server away. Its open point OP1 needs the owner's
  answer first. I propose the file of `se snapshot process`, with its link in the cockpit.

## The review of a gate asks for each backlogged item (S12.u7.e2, S12.u7.e3): #2517

**Issue:** PS5.3 Notes before a gate (#2517)

- **What.** The issue of a gate lists each backlogged item with its reason, and asks for an answer (`TestTheIssueOfAGate` in
  `se/internal/app/handin_test.go`). The answers read "it stays" and "into the work", not "Keep backlogged" and "Work on it". Nothing
  refuses a bless with no answer: the text proposes "it stays". In a terminal SE only says that the item stays, and asks for one yes.
- **For whom.** The owner, who could pass a gate and not see that a feature stays out.
- **How big.** The words: trivial. The refusal: small in SE's terminal, small to medium in se-flow.
- **What I did not try.** I pressed no bless, for that act is the owner's. That nothing refuses comes from the code of SE and from
  the text of the issue.
- **Proposal.** #2517 says that the verdict waits for each answer. Build that, or let the proposal count as the answer and change the
  story. I propose the second one: the item stands in the text that the owner blesses.
