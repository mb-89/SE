# One function makes a finding

- **Different:** the checks of the boundary, the dependencies, the data language and the issue references each made a finding by hand. They call `finds.New`. The check of the
  doors reads each module.yaml in one way, not in two.
- **For whom:** nobody sees it. Each finding has the same id, rule, path, line and texts.
- **The harm** that four copies prevented: a circle of imports, which the layers took away. **The one rule** that does: `finds.New` is the shape.
- **What is lost:** nothing.
- **How it comes back:** the commit "checks: one loop runs every rule of a file" holds it, in the folders boundary, deps, datalang and issuerefs.
