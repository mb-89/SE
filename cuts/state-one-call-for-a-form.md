# One question for the form of a step, and one for the yes

**A user notices nothing.**

- **Different for a developer:** `state.MakeForm` says itself that a step takes no form now (its path is empty then), and adds what the step asks beside the form. `ToForm`
  and `Traces` are names of the package only. `state.Said` gives the `Ending` that `CommitStep` takes, not the list in it.
- **`checks.Item`:** the type of a node of the trace stands where the nodes are made. It was in `state`, which never used it; its field `State`, which nobody wrote, went.
  So 7 lines moved to `checks/traces.go`.
- **The harm** of the many parts: `app` named 8 things of `state` for two questions.
- **What is lost:** nothing. The yes is as strict as it was: a step with the person needs their words or their own terminal, and `Own` is set at the same place as before.
- **Repeated code that went:** the writer of YAML made a copy of a tree in two functions, and had the same lines for an empty file and for `{}`. The ranges of the
  steps (`4.1-4.4`) are found in one pass.
- **How it comes back:** take the commit back.
