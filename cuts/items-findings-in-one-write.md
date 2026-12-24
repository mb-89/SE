# The findings of the items go out in one write

- **What is different:** one report wrote `findings/items` up to three times: the links, the versions, the fields. Now it writes once, with all.
- **The names of the rules** come from the register `errid` straight. The second names for them were a layer that only the tests used.
- **For whom:** a page or an editor sees the end state only, and not two states on the way. The findings are the same, in the same order.
- **The harm it prevented:** none. The parts came from the time when two callers each wrote one part.
- **The one rule:** a report is whole, and it is written when it changed.
- **What is lost:** nothing.
- **How it comes back:** revert the type `Reporter` in `findings.go`.
