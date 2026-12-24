# One way to keep what a query makes of the whole index

- **What is different:** three ways to keep a value until the index changes became one, the type `made`: the states by a text key
  (`Index.State`), and the two hand-written checks in `lazy.go`. The lower-case text of an item goes with the item, not at the next search.
  The trace takes its links from the kept links, and it is made when a filter reads it, so `filter.Names`, which looked for that in the
  filter, is gone. A filter keeps its compiled patterns only, and reads a number or a text again.
- **For whom:** nobody sees it. A search, a field query and a link query at 50,000 items take the same time as before, measured
  side by side (43 and 41 ms, 25 and 24 ms, 21 and 19 ms).
- **The harm that it prevents:** a query of 50,000 items must not work out the same links twice.
- **The one rule:** a value of the whole index belongs to one generation of the index.
- **What is lost:** a value under a free text key. No program had one.
- **Back:** the commit alone.
