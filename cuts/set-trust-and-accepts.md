# Two functions that no program reached

- **What is different:** `sedoc.SetTrust` and `Template.Accepts` are gone, with their entries in `unreached.yaml`. No card would connect them ("none yet").
- **For whom:** nobody. `se trust` prints the record, and the person writes it into `se.yaml`, as its help says. The check of the trust (`Registry.Code`) stays.
- **The harm** that they were for: a writer of `se.yaml` that drops a line of the person; a new version of a template that refuses what the old one took. No program did either.
- **What is lost:** a later card that lets SE write the trust, or that compares two versions of a template, writes about ten lines for it. Tests `TestSetTrust`, `TestMinorVersionAcceptsOld` and
  the row "a trust recorded" of `internal/app/keeps_test.go` went along.
