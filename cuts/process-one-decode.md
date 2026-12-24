# A use of the process is decoded once, into its own type

- **What is different:** `resolve` decodes into `Use` and no more into a copy of its twelve fields. `Rows` reads the rows of a step model from its JSON names. The findings of a use, and those of an output, are made at one place each.
  `set` reads a setting of the process from `se.yaml` for the size and for the last chapter with the person.
- **For whom:** nobody notices. The findings have the same words, and the hashes of the uses are the same.
- **The harm** that the copies prevented: none.
- **Not refused any more:** nothing. That SE's own schema cannot be read had a finding of its own. It is built into the program, so a build without it does not start: `mustRead` said so already for the same file.
- **What is lost:** nothing.
- **How it comes back:** revert `process/model.go`, `process/steps.go`, `process/outputs.go` and `process/guidance.go`.
