# Four parts of testsel that only compute stand in packages of their own

**What is different:** nothing that anybody sees. Four parts know nothing of a run, and no door but the files:

| Package | What it does |
|---|---|
| `testsel/events` | Reads what `go test -json` prints |
| `testsel/golist` | Reads what `go list` prints, and the tests in a Go file |
| `testsel/contracts` | Says whose contract a file is of, and what a change reaches behind one |
| `testsel/driver` | Holds the two files that a run with breaks adds to a package |

**Why:** a change of a run, which is the usual change here, reaches these parts no more. They are imported, and import nothing of testsel.

**What is lost:** nothing. The tests of testsel go through them, as before, and none of them changed.

**How it comes back:** revert the commits "the files that a run with breaks adds stand apart" and "three parts that only compute stand apart".
