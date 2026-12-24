# The parts of the test runner that stand alone are packages

**A user notices nothing.** The code moved, and got shorter where it was written anew.

| Package | What it has | Who needs it |
|---|---|---|
| `testsel/words` | A command in the shell, the last line, three of a list | The runner, `land` |
| `testsel/breaks` | The small faults of `se test --mutate`, and the driver | The runner |
| `testsel/goreport` | What `go test -json` says of the tests | The runner |
| `testsel/elements` | Who may use whom, and which file belongs to which element | `testsel/green` |
| `testsel/green` | The green point of a push | `testsel/part` |
| `testsel/byhand` | Whether se test can do a test command by hand, and the line that does it | `testsel/part` |

- **`goreport` is new code:** one record for each test in place of nine maps by the same key. The rules are the same: a fail stays a fail, and a package that failed fails its tests.
- **`byhand` is shorter:** the type `NoRunner` had a remedy that nobody read. `testsel.Starts` asks the tool, and gives an error with the reason.
- **The harm** of one package: each change of one part could break all of them, and all that imports them.
- **The one rule:** a part that asks nothing of the rest does not stand in it.
- **What is lost:** nothing. The tests moved with their code. Those of `byhand` and `green` have a small project of their own.
- **How it comes back:** move the files up.
