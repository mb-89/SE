# The same with less code

Nobody notices these. Each is one way where there were more:

- **Items of a text** (`se/internal/work/state/holds.go`): `itemsIn` finds the items of an output with their text and place once. Before, one function gave the IDs, one looked for the text of
  an ID again, and a third looked for the line.
- **History** (`se/internal/work/module.go`): `history` keeps what is known and asks for the commits after it. Before, `upTo` did a part of it.
- **What nothing needs** (`se/internal/work/unneeded.go`): `se next` and the end of a gate ask the trace with one function. Before, there were two with the same rule.
- **Messages of a value**: `of` gives those of one type. Before, five loops did.
- **Foreign project** (`next.go`): the answer has none of the lines of a project there, so the text does not ask it again for each line.
- **The newest checkpoint** (`se/internal/vc/resume.go`): one function for the own branch and for that of the remote.
- **The branch cleanup** (`se/internal/vc/leftover`): the facts with one word stand in one set.
- **The examples of `work/bless`** (`se/internal/work/examples.cue`): what each of the seven repeats stands once. The generated contracts are the same.

What is lost: nothing. How it comes back: take the commit back.
