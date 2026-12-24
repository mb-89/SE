# A push and a release stop in one way

**What is different:** a step of `se push`, `se release` or `se pre-push` that cannot go on ends the command itself, with its answer (`halt.go`). One function, `answered`, takes that answer.
Before, each step gave its refusal to the function above it, and each function above looked at it and handed it on: three lines at well over a hundred places.

**For whom:** a developer. The answers, their IDs, their remedies and their order are the same, but for the errors of several lines below, and for the fault in `land-a-lost-join.md`.

- **The harm it prevents:** a refusal that a function between forgets to hand on. The push would then go on.
- **The one rule:** a step halts below `answered` only. The compiler holds it: `halt`, `when`, `must` and their kin are methods of an `ender`, and `answered` makes the only one and hands it on.
  `TestOnlyAnsweredMakesAnEnder` holds that nothing else makes one.
- **What is lost:** the refusal is no longer in what a function gives back. It takes an `ender` instead, so its first line still says that it can stop the command.

**Who calls `answered`:** the ways in are `PushWork`, `Release`, `PrePush` and `inTree`, which is the tree of a push and of a release, and calls it once for the work and once for each way back. Below them
five more take an answer and go on with it:

- `aside` adds the version of a raise to it.
- `pushDev` makes a branch here that cannot follow a warning.
- `checked` puts what stopped the tests beside the other causes.
- `asOne` says that a push may go when SE has no verdict on its files.
- `look` in `judge` keeps the warnings and goes on with the next look.

**The way back after a stop is the same.** `inTree` takes the answer and then puts the tree back, as before. A panic that is no such answer goes on as it is: it is a fault of SE, and
the record of the push stays for the next one. The tests that kill a push at each write (`halfway_test.go`) hold that.

**What somebody can see:** each error in a refusal goes through `gitwords.Line` now, where some went in as they were.

- An error of several lines, such as one of a YAML file, has its first line whole, with the closing bracket, and the first name of a list below it. Before, the answer cut it in the middle.
- `gitwords.Line` prefers a line that begins with `remote: ` or `! [`, and skips one that begins with `hint:`, `warning:` or `To `. Git writes such lines. An error that does not come from Git, and has one, is
  told by another of its lines. I know of none. A second function for those errors costs more lines than it saves, so there is one.

**How it comes back:** revert the commits "land: a step that cannot go on ends the command itself", "land: what a push says of its joins" and "land: an ender ends a command".
**Trace:** no requirement, story or use case loses a design or a test.
