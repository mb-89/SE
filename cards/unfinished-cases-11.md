# Seven cases of Story 11 that wait

Three of the ten cases run now. They are the queue in the status bar (`S11.u3.e1`), and a find that goes into a later design (`S11.u5.e1`). In the third, five
blessed designs come back as outputs (`S11.u8.e1`). The cockpit of this story is the page of se-flow, for SE serves no page. I
tried the other seven on the flow tool of this branch, against a stand-in for GitHub, or read its code. Five of them belong to an open issue.

One thing to look at: #2597 waits for a yes to its design, but the flow tool of this branch has it already (`forward to #12: <fix>`).
So look whether anything of #2597 is left.

## An architecture becomes work packages (S11.u1.e1, S11.u1.e2, S11.u2.e1): #2962 decides

**Issue:** The requirements of the flow name what se-flow does (#2962)

- **What.** The first line promises that a bless on the architecture makes the packages. The second one promises the risky packages and the
  longest chain first. The third one promises that a bless on the plan fixes it and lists each acceptance test as red.
- **What is there.** Each issue has a bless of its own. An agent writes the issues, each with its inputs, files and tests. No act cuts
  an architecture, and nothing blesses a plan. The order goes by how many issues wait for one, not by risk. A test of a design must be
  red before its build starts, but no page lists the acceptance tests.
- **For whom.** The owner, and each person who builds a product with SE.
- **How big.** Large, if it is built as written: two gates, a cut, and an order with a risk for each package.
- **Issues.** #2962 asks whether F57.a and F57.b still hold. #2985 and #2568 bring the gates as issues, and #2815 checks that tests are red
  first. #2566, the page with the bless of the plan, is closed.
- **Proposal.** Answer #2962 first. If each issue keeps its own bless, the owner changes the three lines of the story to that.

## A click on Q opens the queue (S11.u3.e2)

**Issue:** A click on Q opens the queue, and the cockpit draws the acceptance tests (#3017)

- **What.** The status bar shows Q, but Q is plain text. The button `[+]` opens a list, and its line for Q names `/se:cockpit`. That
  command gives the link of the cockpit. So it takes a click, a command and a click on the link.
- **For whom.** The owner, each time an issue waits.
- **How big.** Small: one more button in `se/internal/agent/statusbar/mod/hooks/register.tsx`, and its test in `band.test.tsx`. First look
  whether a module of the harness may open a link. If not, the click puts `/se:cockpit` in the prompt box, as `[?]` does with the help.
- **Proposal.** Build it with the click for N, which Story 3.2 promises too (`S3.2.u1.e4`). No open issue has either.

## Workers start at 5 and stop above 10 (S11.u4.e1): #2962 decides

**Issue:** The requirements of the flow name what se-flow does (#2962)

- **What.** The line promises a low mark, a high mark and no fixed cap on workers. The flow tool has other rules. With 11 issues that
  wait, I saw it hold back a new design, and still start five builds. `max_workers` is a fixed cap, 10 today. The low mark `review_floor`
  is 3, and only lets a design run one step further ahead.
- **For whom.** The owner, whose queue grows while builds go on.
- **How big.** Small, if the words follow the tool. Medium, if the tool follows the words: builds must count in `src/pull.js` too.
- **Proposal.** #2962 has this already (C1.d, F57.c). Keep the tool as it is, and change the line: above 10, no new design starts.

## The acceptance tests as a burn-up (S11.u6.e1)

**Issue:** A click on Q opens the queue, and the cockpit draws the acceptance tests (#3017)

- **What.** The progress map shows how many issues each stream has left. The tab Statistics shows a burn-down of the issues. Neither shows
  the acceptance tests, green and red.
- **For whom.** The owner, who wants to see the product grow, and not only the list of issues shrink.
- **How big.** Medium. SE knows the last result of each test on the machine. The page reads only GitHub, so a run on the main branch must
  leave the counts there. The page then draws one more figure in Statistics.
- **Proposal.** Build it after #2917, which brings the runs of the main branch to the page. #2567 has the map, but no acceptance test.

## The check of the whole at a green point (S11.u7.e1): #2601

**Issue:** WQ7.2 Green points (#2601)

- **What.** The progress map has green points, and a reached one takes the colour of the check on the main branch. So the first half
  of the line holds. The check of the whole program against the architecture does not exist.
- **For whom.** The owner, who wants to know that the program is still the one that was designed.
- **How big.** The design of #2601 says two hours. It waits for #2503 and #2918.
- **Proposal.** Bless #2601 when its gates are settled (#2985). Its build then writes this case.
