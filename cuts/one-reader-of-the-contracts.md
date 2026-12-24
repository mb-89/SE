# One reader of contracts.json

**What is different.** The rules chk-029 and chk-035 each read `contracts.json` with a form of their own. They share one now, which counts the entries and does not look into them.

**For whom.** The author of such a file. An entry that is no text counts as an entry now. Before, it made the rule silent for the whole file.

- **The harm** that the second reader prevented: none.
- **The one rule** that does: `contractsIn`.
- **What is lost:** one case. `uses` or `errors` that is no list makes chk-029 silent for the file too; before, only chk-035 was.

**How it comes back:** give each rule its own form again.
