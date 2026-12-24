# One way to keep what a query made of the whole index

- **What is different:** the paths, the links to an item, the trace and the findings of the links each had their own field, number and lock,
  or stood in a second store. Now `derived` keeps them all, once for each change of the index. The text for a search goes with its item.
  The trace has no maps of its own: it walks the links that the index has.
- **For whom:** nobody notices it.
- **The harm it prevents:** a query makes the same thing twice.
- **The one rule:** a value is of one generation of the index, and a change makes a new generation.
- **What is lost:** nothing. `TestStateComputesOnce`, `TestTraceFields`, `TestReportOncePerChange` and `TestChangesEqualAFreshIndex` hold it.
- **How it comes back:** revert `derived.go`, and the parts of `query.go` that call it.
