# Who needs one word of the sentinel or of the gate imports only that word

**What is different:** four imports of a large package for a small thing are gone.

| Who | Before | Now |
|---|---|---|
| `learn`, `learn/retro` | the shell rules of the sentinel, for the list of the endings of a script | `retro.IsScript`, beside its users |
| `checks` | the reader of shell lines, for the type `Entry` and the paths of `git add` | it gets the files that a commit takes; its type `Taken` has the three fields that it fills |
| `install`, `land`, and `app/mcp.go` | the gate of all doors, for `As` | `gate/behind`: `As`, `Call`, `May`, and nothing that knows a manifest |
| `testsel` | the gate, for `Refused` | `msg.Is` with the ID of the error |

**For whom:** a developer. A user or an agent notices nothing.

- **The harm it prevents:** a change of a shell rule, of the reader of lines or of the gate builds and tests a third of SE again. Measured: a change here reaches 13.8 % of
  the code, before 23.8 %.
- **The one rule:** a module takes the word that it needs, or the answer, and not the reader.
- **What is lost:** nothing. The sentinel works out itself which files the line of a commit takes (`Reading.Takes`), and `checks.LineTakes` and `checks.Views` judge them.
  The two halves are the same code as before, in the same order.

**In a test:** the gate of Git and that of the system have the exported method `Behind`, for `behind.As` asks from another package. So `TestEachMethodOfADoorAsksTheGate` lists
`Behind` with the methods that ask nothing. It gives the door only to who holds it already, as `behind` did.

**In a list that others share:** `tests/modules/testdata/between.yaml` loses the line that `learn` imports the shell rules.

**How it comes back:** revert the commit "sentinel: who needs one word".
