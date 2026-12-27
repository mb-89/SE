All decided fixes in one: tests by what changed, no tests on GitHub

What changes:
- `se test` runs only the tests that use what changed. The full battery runs for a release only.
- Tests on the real machine cost nothing: a paid agent starts only with `SE_PAID=1`.
- An agent's test run by hand is refused, also in a shell script. `se test` is the way.
- The number of an error stays taken when the error goes. A remedy that needs one version of SE names the setup command.
- GitHub runs no test any more. Its check stays as an empty one, for the merge of the flow asks for it.

What it costs: no change is tested on Windows until a release. Until the merge itself asks for a green test, the record of `se test` for each merge is the only proof.

Tested on exactly these files (tree c1514b59, commit bcfff442f): 2412 tests chosen, 2178 passed, 0 failed, 234 not run, on Linux. Not run: Windows, and the JavaScript tests.

Way back: one revert of this commit undoes all of it.

Closes #3041
Closes #3042
