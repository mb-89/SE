# The tests are handed in to a push, to the command line and to the sentinel

**A user notices nothing**, but for the two texts below.

- **Different:** `land` and `app` import the test runner no more. Each has an interface `Tests` with what it asks: `land` three questions, `app` four more. `testsel/part.Tests` answers
  them. The two programs, `cmd/se` and `cmd/runme`, hand it in. They hand the two questions of the sentinel in too, by its own `New`.
- **For whom:** a developer. `land.Push`, `land.PushWork` and `land.Release` are methods of `land.Land{Tests: ...}`. `app.Run` and `runme.Run` take the tests as their last value.
  A step of `land` that can end the command has its `ender` as first argument, as before. `Merged` gives an answer, and `checked` halts with it.
- **The harm that the old way prevented:** none. An import was simply there first. A change of the test runner reached 13 % of SE, and now 6 %.
- **The one rule:** who needs an answer names the question, and the program that knows both puts them together.
- **What a push and a release ask is one value each,** a `cli.Answer`, in place of 39 names of the runner. The code of `land.tested` stands in `testsel/part/tests.go` now, and the
  lines of the report on the tests too.
- **What is lost:** nothing. All that stopped a push or a release stops it, with the same words. One text moved:
  - The warnings of a green point stand after the other warnings of the tests, not between them.
- **The calls `E7.*`** come with the I/O of the program, as `toolfile.shell` does. A program that forgets one would find less and say nothing. So `cmd/se` and `cmd/runme` each have a
  test for it.
- **`E7.results_for` is gone:** no program asked it. `ResultsFor` stands. Back: one line in `part.Calls`.
- **Lists that changed:** `between.yaml` has one line less for `shell` and one more for `install`, for `cmd/runme` hands the tests in too. `pending.yaml` of `app` is two entries
  shorter.
- **Checks that got no weaker:** the fault tests of `land` fail a call below each line of `testsel/part` too, where that code is now. The rule on dropped errors looks at each new
  package, and at `testsel/part`, which it did not see before. That gave four new rows in `silent.md`.
- **How it comes back:** let `land` and `app` call the package again, and take their interfaces out.
