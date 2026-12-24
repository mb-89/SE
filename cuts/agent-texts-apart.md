# The texts of the agents are a package of their own

**A changed sentence in a text of an agent runs 811 tests of 3,151 and not 2,811.** Nothing in the program changes.

- **Why it was so wide:** the package `se` held the module files and the texts of the agents in one `embed.FS`. Nearly every test is built with a module file, so each text of an
  agent counted as an input of nearly every test.
- **What changed:** `se/internal/agents.go` holds the texts. Only the setup reads them there. The rule of the test runner is the same.
- **What the build does not tell:** some tests read a text from the disk. `.github/checks.yaml` names them at "texts of the agents".
- **How we know that no test is lost:** each test program of SE ran once. The time of the last access of the three texts said who read one, and 43 tests did. Then each text was
  emptied, and `se test` ran for it. Every reader was among the selected tests, and the tests that hold a sentence were red.
- **What holds it:** `TestTheListNamesEachReaderOfAnAgentText` is red when a new test names a text and the list does not name the test.
- **What is lost:** a new test that walks a folder with these texts must be put in the list by hand. Without that a change of a text does not run it. `se test --all` and the job do.
- **How it comes back:** put the pattern into `se/modules.go` again, and take the entry out of the list.
