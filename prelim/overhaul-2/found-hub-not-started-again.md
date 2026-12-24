# A hub that dies while its module host still starts is never started again

**Bottom line.** After a crash of the hub in the first seconds of its life, SE judges no tool call any more, and nothing brings it back. Seen in 1 of 15 runs of
`TestRealACallWaitsForItsVerdictInManyProjects` on contest-next 8fad1a136: 90,301 of 90,303 calls passed with no verdict in 95 seconds. It is older than the contests, and nobody has repaired it.

**What to do:** the module host starts a new hub also when it lost the old one before it had said hello. This is the text for an issue; nothing is filed.

1. **Who should bring it back:** the module host (`se modules`), which the hub leaves behind. It starts a new hub (`hub.Reviver`).
2. **Why it does not:** `RunHost` in `se/internal/module/host.go` calls `orphan`, the restart, only for the exit code 0. `join` gives 0 only when all parts have started and the host has
   said hello. When the connection ends before that, a part or the hello fails, the code is 3 (`ExitNoHub`), and the host ends without a word.
3. **Proof in memory:** `RunHost` with one part. The link ends while the part starts: code 3, and the restart is not called. It ends after the hello: code 0, and it is called.
4. **How wide the gap is:** with 16 projects the host needed 0.3 to 4.06 s for its start (35 starts traced). More projects or a busier machine make it wider.
5. **The bad run:** the new hub and its two hosts stood at second 0, the kill came at second 4, and within a second all three were gone. `hub.json` still named the dead hub. There was no
   claim to start one, and no second hub. The exit code of that run was not recorded, so this path is very likely, and not seen.
6. **A second gap,** seen in 4 of 7 traced runs: after a new build the first host of the new hub finds the lock of the old one held and ends with code 4. The next one begins 1 s later. In
   that second no host is there to start a hub.
7. **What still helps:** the MCP server of a session watches the hub (`hub.Guard`) and starts one after 12 s. The test has none, and a session may have none.
8. **The test that would hold it:** point 3, wanting the restart in both cases. What a host may start when it never heard what was open is the question of the repair.

**Not looked at:** Windows, and whether the usual red of that test (three calls in a row with no verdict, where two are allowed; 9 of 15 runs) has to do with it.
