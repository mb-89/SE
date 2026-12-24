# Small things of the test runner

- **What is different:**
  - The kept results no longer say `part` of a test whose case skipped itself. It was for passes that travelled as Git notes, and that went before (fdfe63514). No program reads the field.
  - Two findings of one path at a green point stand in the order of their texts, before in the order in which SE looked.
  - `se test --mutate` takes the name of a package from go list, and does not read it from the files a second time.
- **For whom:** nobody notices it but the order of such findings.
- **The harm** that they prevented: none that is left.
- **The one rule:** what no program reads is not written.
- **What is lost:** nothing.
- **How it comes back:** revert the commit; the field is two lines.
