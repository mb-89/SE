# The manifest alone has the texts of a refusal

- **What is different:** the rules of the shell (`shell.*`) and `card.direct-write` give the rule and the cause. The expectation, the remedy and the
  reason come from `se/internal/process/module.yaml`, as for each other rule. They stood there and in the code.
- **For whom:** nobody sees it. Expectation and remedy were the same words. The field `reason` of the verdict now has the words of `se help`; the
  harness gets that field only with a warning, and there it is made from the cause.
- **The harm** of the second copy: the help and the refusal say two things after the next change.
- **The one rule:** a rule has its texts in its manifest.
- **What is lost:** nothing. `shell.FileRoute` stays as the remedy of a verdict that no manifest completed.
- **Tests that are red with the old text of the tests:** `TestRemedyNamesTheFileRoute` and `TestCardDirectWrite` in `sentinel/shell` asked for the
  expectation and the reason, and `TestVerdictMeetsTheType` for a whole verdict. These questions went to `TestAFormHasTheTextsOfItsManifest` in
  `sentinel/allrules_test.go`. It asks the whole sentinel, for each form, and compares with the manifest.
- **How it comes back:** `texts` and `cardTexts` in `sentinel/shell` of the start.
