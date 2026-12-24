# The overhaul counts with one kind of set

- **Different:** `hotspots.go` has the type `sets` for the four maps of sets, and joins two groups of copies in one way in place of four cases. `chat.go`
  reads a line of a transcript into one type in place of two.
- **For whom:** nobody notices. The hotspots of the whole SE repository, with three sets of limits, are the same 645 lines before and after.
- **The harm:** a copy that lands in two groups. **The one rule:** a file begins as a group of its own, and two groups become one. **What is lost:** nothing.
- **Back:** revert the commit.
