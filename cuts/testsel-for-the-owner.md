# For the owner: the test runner

1. **`testsel/breaks` and `se test --mutate`** are 1,250 lines, a sixth of the runner. Is it used? Lost without it: nobody hears which code no test looks at. The rest of the runner
   does not need it.
2. **Two ways to keep the list of packages of go.** One is in the memory of the daemon, with the marks of the index. One is in a file, with hashes. Both save a start of go, which takes
   seconds on some machines. One way would save about 100 lines, and the first edit after a start would wait for go.
3. **The code did not get smaller.** What went inside the runner came back with the code that `land` had for the tests. The win is that a change stays in the runner.

**Not tested on this branch:** the tests that start real programs (`SE_REAL=1`), and a run with the race detector.
