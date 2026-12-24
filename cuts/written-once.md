# What stood twice is written once

**Nobody notices any of these.** They change no text, no name on the wire, no file and no order. Each line can come back alone.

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
| The end of the start of a module, for which an ask waits | A flag and a channel | One context |

- **The harm** that a second copy prevents: none.
- **The one rule:** one place for each thing.
- **What is lost:** nothing. The tests of the start commit pass on this branch, but for the one case that `reach-of-the-hub.md` names.
