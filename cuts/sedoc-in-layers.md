# sedoc in layers: each caller sees only what it needs

- **What is different:** `se/internal/sedoc` was one package. Now it has the templates, the gate and the pages alone. `sedoc/templates` finds a template for a project: those of SE, of the project,
  of its components, and the kept versions. `sedoc/part` answers doc/create, doc/patch, doc/get, doc/render and doc/trust; only the program imports it.
  `create` and `patch` share one way to the file (`store`).
- **For whom:** a developer. `sedoc.Service` is `templates.Service`, and a test that writes a document makes a `part.Documents`. The cases of the tests moved with their code, none is lost.
- **What a person can notice:** two texts. A document of a newer version of a company's module is told to update that module; the second time it was told to update SE.
  And a template that is refused for its version no longer comes back beside the refusal.
- **The harm** that the old shape prevented: none. Whoever read a template hung on the writer, its clock, its hub port and the sentinel. The steps of a process hung on the archive too.
- **The one rule:** who writes a document imports the part, who asks for the template of a project the templates, who checks an instance the gate.
- **What is lost:** nothing. `se/tests/modules/testdata/between.yaml`, which should only get shorter, has five lines more: it counts packages, and the parts of sedoc are packages now.
  No module imports a module that it did not import before.
- **How it comes back:** move the files back and take the package names off.
