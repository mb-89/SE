# The register of errors stands apart from the IDs

- **What is different:** `errid` holds the IDs alone. The list of the entries with their levels is `errid/errlist`: `Entry`, `Rules`, `Errors`, `Entries`, and `RuleID`,
  which came from `api`. `se test --update se/internal/errid` writes both generated files.
- **For whom:** nobody who uses SE sees it. A developer writes `errlist.Rules()` in place of `errid.Rules()`, and `errlist.RuleID` in place of `api.RuleID`.
- **The harm that the old way prevents:** none. The list stood there because the generator wrote one file.
- **The one rule:** who refuses something needs an ID; who reads levels needs the list.
- **What is lost:** nothing. Each entry stands in the list as before, and the test of the generator compares both files.
- **How it comes back:** revert the commit.
