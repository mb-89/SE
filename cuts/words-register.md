# The register stands apart from the IDs

- **What is different:** the list of errors and rules is the package `se/internal/errid/register`. `errid` holds the IDs only.
  The generator writes two files, with the same command as before: `se test --update se/internal/errid`.
- **For whom:** a developer. `errid.Rules`, `Entries`, `Errors`, `Entry` and `Name` are now those of `register`, and so is `api.RuleID`.
  A user sees nothing.
- **The harm it prevented:** none. The two stood together because one program writes both.
- **The one rule that does:** who needs an ID imports `errid`, and who reads what an entry says imports `register`.
- **What is lost:** nothing. The entries in the new file are the old ones; only the name of the package stands before each ID.
- **How it comes back:** move the two files back into `errid`, and change the import in the 13 files of program that name `register`.
