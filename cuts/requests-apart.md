# The requests of the documents stand apart from the templates

- **What is different:** `se/internal/sedoc/part` answers doc/create, doc/patch, doc/get, doc/render and doc/trust. `se/internal/sedoc` has only the templates
  and the gate. `create` and `patch` share one way to the file (`store`). The type of the requests is `part.Documents`; `sedoc.Service` gives the templates.
- **For whom:** a developer. A test that made a `sedoc.Service` to write a document makes a `part.Documents` now. Its cases moved to the folder `part`.
- **What a person can notice:** two texts. A document of a newer version of a company's module is told to update that module, and no longer SE, the second time too.
  And a template that is refused for its version no longer comes back beside the refusal.
- **The harm** that the old shape prevented: none. All eight packages that only ask for a template hung on the writer, its clock, its hub port and the sentinel.
- **The one rule:** who writes a document imports the part; who reads a template does not.
- **What is lost:** nothing.
- **How it comes back:** move the files of `part` back and take `sedoc.` off their names.
