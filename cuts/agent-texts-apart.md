# The texts of the agents are a package of their own

**A changed sentence in a text of an agent runs about 950 tests and not 2,811.** Nothing in the program changes.

- **Why it was so wide:** the package `se` held the module files and the texts of the agents in one `embed.FS`. Nearly every test is built with a module file, so each text of an
  agent counted as an input of nearly every test.
- **What changed:** `se/internal/agents.go` holds the texts. Only the setup reads them there.
- **What the build does not tell:** some tests read a text from the disk. `se test` finds them now by itself, for each text that a program holds. It looks for a path in the code of
  the test that climbs to the text, or to a folder above it. It follows the names of the package: a constant, a helper, a method.
- **On the strict side:** a test that asks where it runs, or builds a program with go, always counts. So does each test of a package whose folder holds the text.
- **Other texts gain readers:** a change of the style sheet of the forms ran 125 tests, and now 315. Tests that walk the tree read it, and no run said so.
- **How we know that no test is lost:** each test program of SE ran once. A measurement told who read one of the three texts, and 43 tests did. Then each text was emptied, and
  `se test` ran for it. Every reader was among the selected tests.
- **What holds it:** `TestWhichTestsReadAText` has a row for each way to a text. `TestAChangedTextRunsItsReaders` runs the whole way.
- **A pass is for its text:** the results keep a hash of all texts that the programs hold. The pass of a reader holds for those texts alone. That is so in a run, in a dry run, in the
  runs in the background and in the verdict for a requirement.
- **What nobody sees, first:** the rule does not look into the test kits. `TestNoTestKitReadsTheTree` is red when a kit leads out of its folder. Two do, each with its reason.
- **Second:** a path that the code puts together with no `..` and no other sign. One example is a folder from a variable of the environment other than `PWD`.
- **Third:** the hint after an edit of Go code looks at no text. It can leave out a reader whose text changed too. `se test` and the push run it.
- **A dry run is on the strict side:** it names a test that walks the folder of a new file also when it passed.
- **How it comes back:** put the pattern into `se/modules.go` again, and take `readers` out.
