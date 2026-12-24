# What a join lost, and what an edit breaks, stand in packages of their own

- **What is different:** `checks/lost.go` is the package `checks/joinlost`, and `checks/before.go` is the package `checks/atwrite`, which asks `checks.Breaks`. The first line
  of a test (`TestAt`), the files of cases (`HoldsCases`) and the name of a manifest moved to `checks/codefile`. The code is the same.
- **For whom:** only the author of a module sees it: `checks.LostInJoins` is `joinlost.LostInJoins`, `checks.NewIn` is `atwrite.NewIn`.
- **The harm that it prevents:** a change of the rule for joins, which only a push asks, counted as a change of the test runner and of each hook.
- **The one rule:** a question that one caller has stands above the checks, and not in them.
- **What is lost:** nothing.
- **How it comes back:** move the files back into `checks`.
