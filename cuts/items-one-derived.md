# One place for what the queries make of the index

- **What is different:** the paths, the links, the findings and the trace are worked out on first use and thrown away with each change (`derived` in `index.go`). Before,
  four caches each held the number of the change that they belong to. The open function `State` went: no program outside the package used it. The texts of a search go with their entry.
- **A user would not notice it.** Measured at 50,000 items: a search 41 ms (before 38 to 57), a link query 18 ms (before 16), a field 19 ms (before 20 to 27).
- **The harm it prevents:** an answer from an old index.
- **The one rule:** a change begins a new `derived`, under the same lock as the change.
- **What is lost:** nothing. `TestStateComputesOnce`, `TestTraceFields` and `TestReportOncePerChange` now look at this one place.
- **How it comes back:** `lazy.go`, `links.go` and `trace` of the start commit.
