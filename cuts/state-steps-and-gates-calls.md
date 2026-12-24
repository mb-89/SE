# The calls E2.step and E2.gates go

- **Different:** nothing that anybody can see. `state.StepCall`, `state.GatesCall` and `state.Gates` are gone, and the names of the fields of a step in JSON.
- **The harm that they prevent:** none today. They were to give another element the steps with no import (C42). No program calls the two names: a search for each
  name in the code, the manifests and the cases finds only their entry in the table of `app.go` and one test. The others read `state.Model`.
- **The one rule:** who needs the steps asks `state.Model`.
- **Tests:** `TestGates` went with `Gates`, and three lines of `TestProjectProcessCUE` with `StepCall`. `app.WithCalls` now knows its own table by `E5.delegate`.
- **What is lost:** nothing.
- **Back:** revert "State: what a session does stands in state/session".
