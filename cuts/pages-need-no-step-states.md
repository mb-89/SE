# A page needs no step states

- **What is different:** `se/internal/sedoc` built the whole derivation of the step states (1,400 lines) for one function and one name: `FieldName` and
  `HistorySuffix`. Both stand in `se/internal/work/state/kept` now, with the reader of the documents that SE keeps. So a change of the step states does not
  reach items, help, lsp and the pages through sedoc any more.
- **For whom:** a developer. `state.FieldName` is `kept.FieldName`, `state.HistorySuffix` is `kept.HistorySuffix`.
- **The harm it prevented:** none. **The one rule:** the names of the fields stand beside the reader of the fields. **What is lost:** nothing.
- **How it comes back:** move `kept.go` to `se/internal/work/state/form.go`.
