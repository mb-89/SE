# One way to a template

- **What is different:** the templates of SE, of the project, of a component and of the archive go through `Registry.Template` and one cache (`Service.latest`). Before there were four ways. The header of a
  `content.cue` is read in one place (`Template.header`).
- **For whom:** nobody notices. The `steps:` of a component's template are read now too; no program shows them.
- **The harm / the one rule:** each way had its own check of the version; now the one in `templates.Service.Template` holds for all. **What is lost:** nothing.
