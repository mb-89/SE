# One walk through a filter

- **What is different:** the two checks of a filter, "Bases has no such function" and "SE does not run it", go through the tree by one
  function (`first`), which ends at the first error.
- **For whom:** nobody sees it: the same filter gets the same words at the same column.
- **What is lost:** nothing.
- **Back:** the commit alone.
