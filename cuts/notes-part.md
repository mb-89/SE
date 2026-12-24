# The notes ask and answer in one way

- **Different:** the part of the module keeps each answer that the hub took in one list, in place of an empty stop for each that it refused. A note's text is
  read in one place (`textIn`). The collector lets the reporter check a report, and no longer checks it itself just before.
- **For whom:** nobody notices.
- **The harm:** a report with a fault that closes notes. **The one rule:** `Reporter.File` writes and closes only what passes `Check`. **What is lost:** nothing.
- **Back:** revert the commit.
