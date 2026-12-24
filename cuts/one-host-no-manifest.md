# A page has one list of renderers and no manifest

- **What is different:** the two CUE manifests in `sedoc/adapters`, their schema `std/structure/adapter.cue`, their loader and check, and the ranking of their entries are gone.
  `html.go` has one map from the ID of a template to its renderer. The host takes the renderer of the template, else that of its nearest ancestor, else the field table.
- **For whom:** a developer. Each page and each line of its coverage report is the same: 948 pages, of each template with its examples and with changed ones, were compared with the start byte for byte.
- **The harm** that it prevented: a manifest could say that a drawing is native, and no renderer stood behind it. With no manifest nothing can say so.
- **The one rule:** the nearest template with a renderer draws; what has none is a table, and the report names it.
- **What is lost:** the levels `none` and `fallback` and patterns such as `se-std/structure/*`, which no manifest of SE used but for that one pattern.
  A new kind of node with no renderer is now a table with a line in the report. Before, the pattern called it native and it was left out in silence.
- **Tests:** `TestExactBeatsPattern` and `TestNoneIsNotApplicable` are now `TestTheNearestRendererDraws`. `TestManifestChecked` went with the manifests.
- **How it comes back:** revert the change in `adapter.go`, `html.go` and `part/service.go`.
