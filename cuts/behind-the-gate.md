# Who asks what only the real door can do imports no gate

**A user notices nothing.**

- **What is different, for a developer:** `As`, `Call`, `May` and `Refused` stand in `se/internal/gate/behind`, a package that imports no door and no manifest. `gate.Call` and `gate.May` are still there
  as names of them. `gate.As` is `behind.As` now. Its callers are `install`, `land` and `app/mcp.go`. `testsel` asks `behind.Refused`;
  `gate.Refused` is still there for who has the gate anyway.
- **The harm it prevents:** `install` asks one thing, whether another hub holds the lock. For it, a change of any door of the gate reached 34 % of SE. The runner of the tests asks one more, whether a gate said no. Now such a change reaches 11 %.
- **The one rule:** who looks behind the gate names the package that looks, and not the gate with all its doors.
- **What is lost:** nothing. A gate embeds its `May`, and `As` finds by that which door stands behind it. As before, only Git and the operating system have such a door.
- **How strict it is:** as before. A call that the manifest does not name gets no ability, also behind the gate.
- **The trace:** no requirement, story or use case loses a design or a test. The words of one finding of `TestNoModuleOpensADoorPastTheGate` name `behind.As`.
- **How it comes back:** revert this commit.
