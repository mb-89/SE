# Two functions that no program calls

- **What is different:** `Template.Accepts` and `SetTrust` of sedoc are gone, with their tests and their two lines in `se/cmd/se/testdata/unreached.yaml`. The writer "a trust recorded" in
  `se/internal/app/keeps_test.go` tested only `SetTrust`, and went too.
- **For whom:** nobody. `se trust` gives the hash, and the person writes it into `se.yaml`, as its help says. No command ever wrote it for them.
- **The harm that they prevented:** `Accepts` was to find a new minor version of a template that refuses the examples of the last one. Nothing asked it. For the templates of SE,
  `TestAChangedTemplateHasANewVersion` and `TestSEHasEachEarlierVersion` stand.
- **The one rule that does:** a document stays on the version that it names.
- **What is lost:** nothing that runs. `unfinished.md` says that they go once #2500 is joined; it is (4703f1986).
- **Kept:** `Registry.Code`, though no program calls it. It is the check that code of a module loads only with the trust of the person. That one is for the owner.
- **How it comes back:** from the commit 8359cd970.
