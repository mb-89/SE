# Two parts of the editor that have no issue

**Bottom line.** The editor shows findings while you type, and offers values. Two planned parts are not built, and no issue names them. This
page is the text of both, as a proposal. Nothing is filed. The owner's word: findings come while you type, "and that part grows as planned".

| Part | What you get | Needs | Serves |
|---|---|---|---|
| Dependents checked again (CK6.5) | You change a text, and the editor also shows what the change breaks in other files | The language server and the item index, both built | F44.e |
| Hover, definition and references (CK6.4) | You point at an ID and read its text, jump to it, or list what names it | The same | F44.e |

The plan (`ch6/i2/packages.yaml`) calls the first part CK6.3. An issue on another matter has that ID now, so it is CK6.5 here.

Build CK6.4 first: it only reads the index. CK6.5 also has to say when a finding in a file that is not open goes away.

## Dependents checked again

- **Today:** `se/internal/lsp/server.go` checks the open text alone. A fault in another file shows after a save.
- **Work:** a change checks the changed file, and each file that rests on it. The index names those files.
- **Where:** `se/internal/lsp/deps.go`.
- **Done when:** a wrong change of a definition shows a finding at each use before the save. Taken back, the finding goes.
- **Limit:** the check waits until the typing stops for a moment, so that no key press starts a check of many files.

## Hover, definition and references

- **Today:** the editor knows no ID. You search the file yourself.
- **Work:** show the title and the text of an ID on hover. Go to the place that defines it, and list the places that name it.
- **Where:** `se/internal/lsp/nav.go`.
- **Done when:** "go to definition" on an ID opens the line that defines it. It works for a requirement, a facet such as F44.e, and a risk.
- **Limit:** an ID that nothing defines gives no answer, for the finding of the check names it already.

## If the owner says yes

F44.e gets one sentence for each part, and each part becomes an issue of its own.
