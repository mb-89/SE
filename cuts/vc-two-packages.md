# The package vc is two packages

- **What is different:** `se/internal/vc` held two things. About 30 files read from it the names of the trailers and the form of an ID. Only
  the program se and the test kit used the rest. The rest is now `se/internal/vc/serve`: the answers of vc/read, vc/write and ids/take, the
  checkpoint, the gate push, the records and the resume.
- **For whom:** a developer. `vc.Take` is `serve.Take`, and so are `Serve`, `TakeAsk`, `Workspace`, `IDs`, `BranchIDs`, `Commit`,
  `Decide`, `ReadDecision`, `PushGate`, `GateFinding`, `Resume` and `Report`. `vc.Marks`, `vc.ItemID`, `vc.Taken` and the trailers stay.
  `cards/recover.md` and #2804 name the old place. `se/cmd/se/testdata/unreached.yaml` has the new one.
- **The harm that the one package prevented:** none. Its callers built and tested 1,000 lines that they never call.
- **The one rule:** what others read stands in `vc`, and what answers stands in `serve`.
- **What is lost:** nothing that a user sees. A cause that has more than one line, of a ledger or an se.yaml that SE cannot read, now gets the
  closing parenthesis that `msg.First` adds.
- **An honest limit of the number:** the old commits follow the files that moved. A few of them changed the trailers, which stay in `vc`.
- **The tests:** each went with its code, with no other change than the package names. `TestMarksOfASquash`, `TestItemIDOfAPage` and
  `TestAnItemWithWindowsLineEnds` stay in `vc`.
- **How it comes back:** move the files of `serve` one folder up.
- **A list that got longer:** `se/tests/modules/testdata/between.yaml` names the packages of other modules that a module imports, and may only shrink. The modules
  sentinel and shell imported `internal/vc` for all of it. They have two lines more each now, `internal/vc/serve` and `internal/vc/toperson`, for the same
  code. In sentinel only the test kit needs `serve`. No module imports a function that it did not import before.
- **The checks that name files:** they have the new places, and none looks at less: `se/tests/silent.md` with the packages in `silent_test.go`, which got
  `vc/serve`, `vc/toperson` and `work/state/kept`; `se/internal/checks/boundary/history_test.go` and `se/internal/app/doors_test.go`.
