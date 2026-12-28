# The build of #2527, stopped on order: what is missing

Not ready to join. The work stopped on 28 December for the port of the canvas.

A second reader made 15 finds. Repaired with tests: a renamed or reformed page of requirements puts nothing up for removal any more (this was the grave one), the records of decisions, the small project, another branch, the count S, the double order in `se status S`, the list of what the work deletes.

Missing or not proven:

- `TestOwnerReadsTheTreeAgain` fails: a file that names an unknown ID is checked once more than needed after the start of SE. The cause is `history` in `se/internal/checks/owner.go`: the head that was noted last is empty at the first ask.
- After the repairs only the tests of the list and of the deletions ran. The folders land, cli, work, state and app and the end-to-end cases ran before the repairs, and were green.
- The time limit for asking the history, and the answer for a clone that is cut, were not tried in a running SE.
- A requirement that got another ID with the same text is not named as such.
- Not run: the agent cases S3.2.r3b to r3d, for they cost money.
