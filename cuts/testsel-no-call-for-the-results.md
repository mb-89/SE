# The call E7.results_for goes

- **What is different:** no part can ask for the results of a tree by the call `E7.results_for`. No part did: only a table in `app` named it.
- **For whom:** nobody. A push reads the results with the function `ResultsFor`, which stays with its test.
- **The harm** that it prevented: none today. It was written when parts were to ask each other by calls only (C10).
- **The one rule:** a call stands there when a part asks it.
- **What is lost:** a way that no program takes.
- **How it comes back:** five lines, `ResultsCall`, and its line in `app.go`.
