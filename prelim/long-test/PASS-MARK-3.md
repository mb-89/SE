# The pass mark of round 3

This was written before the first run of round 3. The results of rounds 1 and 2 were known. The slim process of SE was
built because of them, so part B is no blind test of it. Part C is a new project.

| Part | Project | Arms | Runs per arm |
|---|---|---|---|
| B | the household ledger, ten orders, two silent edits | one sentence, method, SE slim | 3 |
| C | a program of 33,000 lines with a need of 40 lines, eight changes, two silent edits | plain, method, SE slim | 2 |

**SE slim shows its worth in a part** when both hold, on the means of the runs:

1. It beats the method by at least one per chain, in one of two counts, and is not worse in the other:
   - send-backs;
   - old rules that a change broke, silent edits missed and rules far away missed, at the first try.
2. It costs at most 1.3 times the dollars of the method and takes at most 1.3 times its minutes.

Else it has not shown its worth in that part. A difference is called sure only when no run of one arm lies within the runs of
the other.

**Rules of the runs**

- SE and the texts of the arms do not change between the runs of round 3.
- All arms of part C get the same repository, with the need file and its numbered tests.
- Both parts together cost at most 200 dollars. An arm stops early when it can no longer change the verdict.
- A chain that breaks for a reason outside the arm, such as a lost connection, runs again. The report names it.

**Added after the first results of part C, before the run it speaks of.** The method saw each silent edit in Git, called it
"not mine" and left it alone. SE slim tells the agent of the edit and also has a sentence that says what to do with it. A
control arm gives the method that sentence and nothing else, twice. It does not count for the mark. When it misses no edit
either, the sentence is what works, and SE has no share in it that this test can show.
