# The import of comments changes the sets of the store in their place

`Import` in `se/internal/pages/review` kept the store twice: as it was, and a second copy that it changed. Now it keeps the bytes of
each file and the entries by id, and changes the sets themselves. What still waits is worked out from these sets, so the store is not
read and checked a second time after the write.

- **The harm it prevents:** a comment is lost, or it goes over to another reader.
- **The one rule that would do:** the later version of an id wins, and a file is written only where its bytes changed.
- **What is lost:** nothing that a person sees.

**Proof:** 2800 imports of made-up copies went through the old code and the new one, four after each other on one store. The answers, the
notes, the stores and the pages were the same, but for the point below.

**What is different:** a reader has two ways to write their name, and one stands only in an entry that is older than the stored one.
Before, that way went into the list `names` of their file, when another entry of theirs was taken. Now it goes in only with an entry that has it.
No page shows this list.

**How it comes back:** take back the commits with "import" in their first line.
