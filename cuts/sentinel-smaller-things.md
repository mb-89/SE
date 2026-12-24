# Smaller things in the reader of lines

Nobody notices any of them.

- `gitVerb` (before: `gitSub`) takes the whole command and asks itself whether it is one of git. Before, each caller asked first. It has a new name, so a join that brings a call of the old form does not compile.
- `expand` takes the variables as they are, and no function that looks into them.
- `Repository` and `GitHub` read an input of a tool with one function.
- The options of a prefix such as `env` or `timeout` are read in a function of their own, `options`, with no jump.
- `held` says first that a repository which is not SE's judges nothing.
- **What is lost:** nothing. The comparison of 34,121 lines (see the message of the last commit) found no other verdict.
- **How it comes back:** revert the file.
