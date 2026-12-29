Provisional SEAMS2

What the person sees: a package is built only when its own tests pass, and those of each package before it. A package counts as merged only when main has it. When SE cannot look, it says so.

What went out: one test command for all packages, where the one of the first package could hide that the tests of the second one fail.

Theme The way through the chapters: SEAMS2

Provisional decisions:
- the file of each package names the command that runs its tests, and SE runs them all again at the end of each package; instead of one command for the whole project; why: with one command nobody sees that a package has no tests in it; if no: one command stands for all, and the reviewer of a package has to see that its tests are in it
- the code of a package that is stuck goes out of the project's code until it goes on, onto a branch of its own; instead of staying there; why: the next package would take it along, untested; if no: it stays, and its tests must pass with those of the others
- SE asks the server when main here does not have the commit of a package; instead of taking any commit that exists; why: else a package counts as merged that stands only on its own branch; if no: SE takes the word of the agent
