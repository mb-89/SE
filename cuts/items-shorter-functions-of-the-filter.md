# The functions of the filter are written shorter

- **What is different:** a function of the filter gives one answer, which can be an error, and says its type once. The code of a literal and
  of `x[k]` is in one place each.
- **For whom:** nobody notices it. 30,000 random filters, right and wrong ones, gave the same answers and the same errors in the old code and in the new one.
- **The harm it prevents:** a filter finds other items than the person asked for.
- **What is lost:** nothing.
- **How it comes back:** revert `funcs.go` and `run.go`.
