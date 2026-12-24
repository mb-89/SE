# One function makes a finding

- **What is different:** the checks of SE's own code (`boundary`, `datalang`, `deps`) and of the issues (`issuerefs`) each made a finding by hand, with its id and its link. They call
  `shape.New` of the new package `checks/shape` now, which was `checks.New`. Each finding has the same text as before.
- **For whom:** only the author of a module: `checks.New`, `checks.ID` and `checks.HelpLink` are `shape.New`, `shape.ID` and `shape.HelpLink`.
- **The harm that it prevents:** a finding whose id or link has another form than the rest. **The one rule:** one constructor. **What is lost:** nothing.
- **How it comes back:** move the three functions back into `checks/finding.go`, and give each package its own copy.
