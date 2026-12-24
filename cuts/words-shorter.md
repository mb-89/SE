# The same thing in fewer lines

Nobody sees a difference in any of these. Each comes back by a revert of the place that it names.

| Where | What is shorter | Why nothing is lost |
|---|---|---|
| `msg/wiring.go` | The search for names with no writer, the reading of a port, and two texts that stood twice | The kinds, places and texts of the faults are the same |
| `log/read.go` | The filter is one switch, and the count of cut lines goes through the same filter as the lines | 10,648 filters and six files of lines gave the same answers at the start and now |
| `log/part.go`, `log/notes.go` | One test for "is this a project", one lock, and `noteKey` goes: it gave back what it got | An ask to list notes and any other ask still wait for each other |
| `msg/contract/contract.go` | The lists are read in one way, and the refusal of an unknown field is that of `msg` (`WrongField`) | The refusals have the same IDs and words. The names are read in a fixed order, values first |
| `private/private.go`, `public.go`, `send.go` | Three loops are calls of `slices`, and a refusal counts its hits after it has them all | The patterns, the hits and the refusals are the same; it still names 20 places at most |
