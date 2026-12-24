# One way to keep what a query makes of the whole index

- **What is different:** three ways to keep a value until the index changes became one, the type `made`. The states by a text key
  (`Index.State`), the two hand-written checks in `lazy.go`, and the set of links that each query built are gone. The trace takes its links
  from the kept links, and it is made when a filter reads it, so `filter.Names`, which looked for that in the filter, is gone.
- **For whom:** nobody sees it. The time of a link query at 50,000 items is the same as before (35 to 50 ms, measured side by side).
- **The harm that it prevents:** a query of 50,000 items must not work out the same links twice.
- **The one rule:** a value of the whole index belongs to one generation of the index.
- **What is lost:** a value under a free text key. No program had one.
- **Back:** the commit alone.
