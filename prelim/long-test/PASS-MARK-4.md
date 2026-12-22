# Round 4: is the program needed?

This was written before the first run of round 4. "The text" is the method with the sentence on edits by hand, with no
program. "SE slim" is the text of SE with its three checks and its message. All runs use the large project.

| Case | Arms | Runs per arm |
|---|---|---|
| 1. The edit is already in the history: one commit of the owner, one merge from another person. Changes 1 to 5 | the text, SE slim | 3 |
| 2. Smaller models, all eight changes, edits in the work tree | the text, SE slim | 3 with the smallest model, 2 with the middle one |
| 3. No need file and no numbered tests at the start, against the same project with them; no edits | plain, both times | 3 with the strong model, 3 with the smallest |

**Case 1 needs the program** when the text misses an edit in at least two of three runs, and SE slim misses none or fewer than
half as many.

**Case 2 needs the program** when, for one of the models, SE slim has at least one check less per chain that fails at the
first try, and no run of SE slim is worse than the best run of the text.

**The program is not needed**, as far as these tests reach, when neither case needs it. I then say so in the first line.

**Case 3: the record is worth its keep** when the project without it has at least one check more per chain that fails at the
first try, with no overlap of the runs, or costs at least 1.2 times as much, for one of the models.

Checks that fail at the first try count here, not send-backs: a send-back can hold two faults. At most 80 dollars in all. A
case stops when it can no longer change its answer.
