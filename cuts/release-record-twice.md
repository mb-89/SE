# A record of a release that names a field twice

**What is different.** The rule of a release record (chk-106) reads the YAML with the reader of the library. A file that names one field twice is "no YAML
with fields" now. Before, the second one won without a word.

**For whom.** A person who edits a record by hand, which is a break of the rule anyway.

- **The harm** that the own reader prevented: the version 1.0 read as a number. The new way keeps each text as it stands.
- **The one rule** that does: read each value as a text.
- **What is lost:** nothing; a doubled field is told.

**How it comes back:** give `ReleaseProblems` its own reader again.
