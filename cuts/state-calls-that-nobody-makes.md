# The calls E2.step and E2.gates

**A user notices nothing.** No program made these two calls: only two tests did. No command, no request of the hub, no case and no requirement names them.

- **What they were for:** in the first design each element of SE asked the others with a named call. The process module answers for its steps over the hub now.
- **What went:** `StepCall`, `Gates`, `GatesCall`, the names that a step had in JSON for them, and `TestGates`, which tested only `Gates`.
- **What is lost:** nothing that a program reaches. Who asks for the gates looks at `Step.Gate`.
- **What follows:** a step of `place` holds the step of the queue (`work/state.Step`) and does not copy its eight fields. The state of the project holds the states of the queue
  in the same way.
- **How it comes back:** take the commit back.
- **The connections:** the fields of a step and of the states count for the queue now, not for `state`. So `app -> state` went from 79 to 55 names, and `app -> work` from 19 to 31.
  All connections between modules together went from 1713 to 1692.
