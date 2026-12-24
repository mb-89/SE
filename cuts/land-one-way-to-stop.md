# A push and a release stop in one way

**What is different:** a step of `se push`, `se release` or `se pre-push` that cannot go on ends the command itself, with its answer (`halt.go`). One function, `answered`, takes that answer.
Before, each step gave its refusal to the function above it, and each function above looked at it and handed it on: three lines at well over a hundred places.

**For whom:** a developer. The answers, their IDs, their remedies and their order are the same, but for the two points below.

- **The harm it prevents:** a refusal that a function between forgets to hand on. The push would then go on.
- **The one rule:** `halt`, `when`, `must` and their kin are called below `answered` only. `inTree`, `PushWork`, `Release` and `PrePush` call it.
- **What is lost:** the refusal is no longer in the type of each function. The comment of a function says that it halts.

**The way back after a stop is the same.** `inTree` takes the answer and then puts the tree back, as before. A panic that is no such answer goes on as it is: it is a fault of SE, and
the record of the push stays for the next one. The tests that kill a push at each write (`halfway_test.go`) hold that.

**Two small things that somebody can see**

- An error of several lines, such as one of a YAML file, stands in the answer as Git's errors do: its first line whole, with the closing bracket, and the first name of a list below it.
  Before, some answers cut it in the middle.
- A push by hand stops at a join that lost something at the level `block`, too. Before, only the level `error` stopped it there, and the higher level went through without a word.
  `se push` stopped at both. `TestAPushStopsAtAJoinThatLostWork` has the case, and it is red at the start commit.

**How it comes back:** revert the commits "land: a step that cannot go on ends the command itself" and "land: what a push says of its joins".
**Trace:** no requirement, story or use case loses a design or a test. No test was changed, but for the case above.
