# A shell rule has its texts once, in the manifest

- **What is different:** the expectation, the remedy and the reason of each shell rule and of `card.direct-write` stood in `module.yaml` and again in `shell.go` and `card.go`. The
  code reads the manifest now. `shell.FileRoute`, the remedy as a constant, is gone.
- **What somebody can see:** the field `reason` of the verdict on the bus has the words of the manifest. In nine rules it now begins with a capital and ends with a
  point. In `shell.nested` and `card.direct-write` it is a longer sentence that says the same. The cause, the expectation and the remedy are the same letter by letter. A refusal shows these three to an agent, and not the reason.
- **The harm** that the second copy prevented: none. A test held two of the rules to the manifest.
- **The one rule:** a rule has its texts in its manifest, as every other rule.
- **What is lost:** nothing.
- **In a test:** `TestTextsNameTheScratchFolder` looked at `FileRoute` beside the manifests. The manifests have that text, and the test reads them all.
- **How it comes back:** put `texts` and `cardTexts` back into `shell.go` and `card.go`.
