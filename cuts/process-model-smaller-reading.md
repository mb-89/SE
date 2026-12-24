# The process model: a use is decoded once, and its rows are named once

- **What is different, for a developer:** a use is decoded into its own type, and no longer into a second one with the same eleven fields. The rows of the step model come from the names in
  its type. The resolved uses are one list in place of a list of names and a table. SE's own logic of the guidance is read in one way.
  One function (`parse`) reads the files for the model and for the list of its ids.
  The outputs of a finished step are looked for in one walk over its paths. Before, one walk asked whether there is one, and another which. So SE reads those files once and not twice.
  One function says a finding of a use, each once. Before, three tables held what was said.
- **What somebody can see:** nothing. The finding "SE's guidance logic cannot be read ... install SE again" is gone. No user could get it, for the file is part of the program.
  The other reader of the same file ends SE when it is not there, as it did before.
- **Two notes of one name** are found by their names in Go alone. Before, CUE said that there are some, and Go looked for them again. The finding is the same.
- **The harm it prevents:** a process file with an error gives steps that nobody wrote. Each check stays.
- **The one rule:** the type says the fields, and nothing says them again.
- **What is lost:** nothing.
- **The trace:** no requirement, story or use case loses a design or a test.
- **How it comes back:** revert this commit.
