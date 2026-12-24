# What stood twice is written once

**Nobody notices any of these.** They change no text, no name on the wire and no file.
One order is another one: the hub publishes a new count of users just before it answers, and not just after. No program reads that count today.

| What | Before | Now |
|---|---|---|
| The ask on `hub.register` | Five places read the same JSON | `askOf` and `tokenIn` in `book.go` |
| The wait for an answer or for the end of a process | In the supervisor and in the forward | `askUntil` |
| The refusal "stopped while it answered" | Twice | `stoppedRefusal` |
| What the module host has of a workspace, and its watches and responders | Five maps | `place` and `keep` in `forward.go` |
| The programs that run parts | A map and a list of names | One list |
| The starters of a workspace | Once in the hub and once in the module host | `module.Place` |
| The listener of NATS | In the hub and in the module kit | `module.Listen` |
| The variables of a process by name | In `se-hub` and in the module kit | `module.Vars` |
| The findings of a module at the levels of the person | In the hub and in the tool files | `sdk.WriteFindings`, `sdk.FindingOf` |
| Joining a hub and going on with the next one | In `open` and in `OpenSE` | `Bus.join` |
| A bus with the hub off | In `OpenStatic` and in `OpenSE` | `OpenStatic` |
| A watch of a value and one of a set | Two loops | `port.watch` |
| JSON that may not read, and is then nothing | At 17 places | `module.From` |
| A connection to the hub with no reconnect | In the hub and in the module kit | `module.Connect` |
| A refusal | `refused` handed on to `msg.Refuse` | `msg.Refuse` |
| A change of who uses a resource | In the ask and at the end of a connection | `tally.change` |
| The end of the start of a module, for which an ask waits | A flag and a channel | One context |

- **The harm** that a second copy prevents: none.
- **The one rule:** one place for each thing.
- **What is lost:** nothing. The tests of the start commit pass on this branch, but for the one case that `reach-of-the-hub.md` names.
