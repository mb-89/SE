# Note, provisional: what a test reaches decides whether its pass is kept

Bottom line: SE keeps the pass of a test on the real thing just like one on a stand-in, with no end. The rule "one that reaches a real outside thing always runs" is small to build, for `module.yaml` names the outside things already. What is missing is the link from a test to them.

An agent wrote this. Nothing is built, nothing is filed. Read in the code of `provisional/all` at `0dc1df30a`.

## How far SE goes today

- **When a pass is kept.** A test runs when a declaration that it uses has changed, read with types (`se/internal/testsel/reach.go:179`). Then its key counts: the bytes of all files that it builds from, its test data, the versions of the modules (`golang.go:851`). The same key and a pass: it does not run again.
- **Real tests.** By custom one suite runs twice: `TestFake` always, and `TestReal` with `SE_REAL=1` (`se/internal/io/clock/contract_test.go`). The name and the skip tell them apart, no declaration does. 93 test files ask for `SE_REAL` or use its helpers.
- **A real pass is kept too,** under its own key: the values of `SE_REAL` and `SE_PAID` go into the hash. It never ends. The version of Git, the network, the time, a file outside the repository: none is in the key. So a real test that passed with Git 2.40 counts as passed with Git 2.50.
- **Without `SE_REAL` a test is sealed:** no program on the PATH, no network by the proxy (`se/internal/io/programs/programs.go:232`). A direct socket is not blocked.
- **A rule for real modules exists and never speaks here.** chk-036 warns when code changed since its suite last passed against the real module. It needs `modules.yaml` and `.se/io-suites.yaml`. SE has no such `modules.yaml`, and no code was found that writes the other.
- **The outside things are named.** `io:` and `outside:` in `module.yaml` name what a module touches: the clock, Git, GitHub, Go, a terminal, a browser and others.

## What would change

1. A test that reaches a door on the real thing gets the word "real" with the name of the thing, such as `git`. SE sees it: the test uses the real constructor of that door, and `uses.go` reads this with types already.
2. The pass of a real test is no answer for the next run. It runs each time that real tests are asked for (`SE_REAL=1`), when its code or that of the door changed.
3. The pass is still written down, with the thing and its version: "git 2.43, 28 December". That feeds chk-036, which then works in SE.
4. A test on a stand-in keeps its pass as today, for it is sealed: nothing outside can change its result.

## What it costs, and the limits

- Nothing for the daily run: without `SE_REAL` no real test runs. With it, the ones that are kept today run again. How long that takes was not measured. A paid test must stay out: an order to run it again costs money.
- "Always" is hard for a push: then each push needs Git, a browser and GitHub. So the rule says: always, when real tests are asked for.
- A test can reach outside past the doors, by a socket or by a program that it starts. The seal finds the program. For the socket nothing does.

## Decisions, provisional

- A real test runs again each time real tests are asked for; instead of keeping its pass for a day or for one version of the thing; why: versions are not all known, and the run is asked for on purpose; if no: the version of the thing goes into the key, which is a smaller step.
- A paid test keeps its pass; instead of running again too; why: money; if no: each such run asks the person.

**Smallest trial:** list for all tests which real door each reaches, by the graph of `uses.go`, beside those that ask for `SE_REAL`. The two lists should be the same; each difference is a find.

**Issue:** the repository has the packages CK3.1 "Affected tests only" and CK3.2 "Contract shortcut" (`ch6/i2/packages.yaml:486`) and the requirement F29, with no number of an issue. The nearest with a number is #2918 (a platform leg runs only when its module changed), which asks to be closed. The dispatcher sets the link.
