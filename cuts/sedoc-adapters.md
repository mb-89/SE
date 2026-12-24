# The page of a document has no manifests any more

**What is different:** the HTML page and the Markdown export are two functions. They were two adapters with a manifest in CUE each, and a host that ranked the
entries of a manifest. **For whom:** nobody who uses SE. `se doc render` writes the same bytes, with the same report. A developer who adds a drawing of a widget
adds one line to the function `drawings` in `se/internal/sedoc/html.go`. They wrote an entry of a manifest and a function before.

- **The harm that it prevents:** a widget that SE cannot draw disappears from a page in silence.
- **The one rule:** a widget is drawn by the function of its template or of its nearest ancestor. Else it is a table of its fields, and the page says so.
- **What is lost:** the levels `fallback` and `none`, patterns such as `test/card/*`, and the list of tokens. Neither manifest used them for a widget, and
  no program outside SE can bring a manifest.

- **Repaired on the way:** in a draft of a context, a neighbour with no stories has an empty cell in the table. The page showed `<nil>` there before.

Gone with it: `se/std/structure/adapter.cue`, `LoadManifest`, `Adapters`, `RenderWith`.

**Where the tests went:** `TestExactBeatsPattern` and `TestNoneIsNotApplicable` stand as cases in `TestAncestorFallback`, but for the patterns and the levels, which are gone.
`TestManifestChecked` is gone with the manifests. The others of `adapter_test.go` stand in `html_test.go` and `part/service_test.go`.

**How it comes back:** take back `html.go` and `adapter.go` of 2af93f6e3.
