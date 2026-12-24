# For the owner: what could go, and stands here still

1. **The counter of users in the hub** (`claims.go`, `claims_daemon.go`): 311 lines of code and 219 of tests. No program asks it. The last issue
   that wanted it (#2661) is closed, and #2988 says that #2863 decides. Lost: a later module could not ask who uses a thing. A yes also
   saves one connection at each start of the hub.
2. **The second way to write a module:** `module.Main` with a list of names, beside `module.MainPart` with a part. About 300 lines of code: the names
   in the install record, `Supervisor.Register` with its answers, `Supervisor.forward`, `module.Run` and `module.Serve`. The installer writes no
   name, so only the test module `endpoints` uses it. Issues #2651 and #2863 still speak of it. Lost: the answers "is starting", "is broken"
   and "is disabled" for a name, unless the other way learns them.

**Not tested on this branch:** the tests that start real programs (`SE_REAL=1`), and a run with the race detector, which `se test` cannot do here.
