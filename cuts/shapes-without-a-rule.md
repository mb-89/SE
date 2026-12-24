# manifest.cue names no shape that has no rule

- **What is different:** `#Own`, `#Door`, `#Hook` and `#Outside` are gone from `se/internal/resolve/manifest.cue`. They named fields and types, and no rule.
- **For whom:** nobody notices. A module with a wrong field or a wrong type there is refused as before, with the same words: 308 manifests with such faults gave the same answers.
- **The harm** that they prevented: a field that nobody knows in a `module.yaml`.
- **The one rule:** the strict decode into the Go types refuses it before the CUE definition is asked (`decode` in `manifest.go`).
- **What is lost:** nothing. The fields and what they are for stand at the Go types `Own`, `Door`, `Hook` and `Outside`.
- **How it comes back:** put the four definitions back and name them in `#Module`.
