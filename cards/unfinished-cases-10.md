# Seven cases of Story 10 that wait

One of the eight cases runs now: an issue leaves the queue while its agent works (`S10.u5.e1`). The cockpit of
this story is the page of se-flow, for SE serves no page (DEC-U90). I opened that page in a browser, with made-up issues and a stand-in for GitHub. Four lines hold only in part. For the last three, the owner decides how a test may press a button.

One thing to look at: #2593 still waits for a yes to its design. The flow tool of this branch refuses such a change already
(`frozenChange`). So look whether anything of #2593 is left.

## The queue shows how long each issue waits (S10.u1.e1)

**Issue:** The cockpit shows the age, the checks and the test run of what waits for you (#3016)

- **What.** The line promises the plan's order, and an age for each issue. The list shows neither. The order is the value first, and the
  plan's order only after a tie. An opened row has "Last change" with a date, and the closed row has no time.
- **For whom.** The owner, who wants to see what has waited too long.
- **How big.** Small: one column in the list, and the same words in the command `waiting`.
- **Proposal.** Add the age. Keep the order: the requirement F56.a asks for the value first already. So the words "in the plan's order"
  in the story are old, and the owner may change them.

## The bottom line stands first (S10.u2.e1)

**Issue:** The cockpit shows the age, the checks and the test run of what waits for you (#3016)

- **What.** An opened issue shows its state, its versions and each send back. But the table of versions stands above the bottom line.
  An issue with many rounds pushes the bottom line down.
- **For whom.** The owner, who reads on a phone and wants the verdict first.
- **How big.** Small: the function `buildWorkItem` of the page puts the versions after the bottom line.
- **Proposal.** Do it, together with the card above. An alternative is to fold the versions.

## The page says which checks have run (S10.u3.e1)

**Issue:** The cockpit shows the age, the checks and the test run of what waits for you (#3016)

- **What.** The open points are marked red, and each one names its proposal under "When you bless it". The checks run too: an issue that
  fails one stands under "Problems", with the reason. But an issue that passes says nothing of its checks.
- **For whom.** The owner, who wants to know that a machine has looked before they read.
- **How big.** Small: one line in the bottom line, such as "All checks of the form pass".
- **Proposal.** Build the line. If a place under "Waiting for you" is proof enough for the owner, change the story instead.

## The output shows the test run (S10.u6.e1)

**Issue:** The cockpit shows the age, the checks and the test run of what waits for you (#3016)

- **What.** The output shows the checklist of the agent, and its deviations behind the count of the grey lines. It shows no test run. The
  tool reads the check of GitHub only at the merge, after the bless. The checklist holds what the agent says of its own tests.
- **For whom.** The owner, who should not have to believe the agent.
- **How big.** Small to medium: read the check of the branch, and show its result with a link. The right to read pull requests or
  commit statuses may be needed on the token.
- **Look first at #2594.** It is closed, because the merge asks for a green check. That guards `main`, but it shows the owner nothing.
- **Proposal.** Build it: green, red or still running, beside the bottom line.

## Bless freezes, bless merges, and send back reopens (S10.u4.e1, S10.u7.e1, S10.u7.e2): the owner decides

**No issue yet.** The owner decides whether a test may press the buttons on the stand-in.

- **What.** Both buttons are there. A bless of an input writes a record with the hash of the design input. A trial showed that the tool
  then refuses a changed Design (`input.frozen`) and takes the unchanged one. In the trial the stand-in held the record.
  A bless of an output writes a record and a label, and the job `flow-merge` merges later. A send back
  writes the note and a label, and the issue returns to its phase. I read this in the code of the tool, and pressed neither button.
- **What is missing.** The rules of this project keep the commands `bless` and `send-back` from agents. So I wrote no test that does
  the same on a stand-in. For the merge, the stand-in for GitHub would also only play the merge, and prove nothing.
- **For whom.** The owner, for a fault here loses their answer.
- **How big.** Small for the send back: a page test in a browser against the stand-in. Medium for the merge: it needs a real Git
  repository beside the stand-in, and the job itself.
- **Proposal.** Say yes to tests that press both buttons against the stand-in only. Write them in se-flow, where the page is built, and
  let the three cases here wait for the next version of its file.
