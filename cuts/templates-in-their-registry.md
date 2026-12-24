# Loaded templates live in the registry that they came from

- **What is different:** a registry of modules keeps the templates that it loaded. A changed `se.yaml` or a changed folder `templates/` makes a new registry, so nothing has to be taken out of a list. Before, the service
  had one list for all, and two places threw the right names out of it. An archived version of a template loads through a registry too.
- **For whom:** a user sees one text more often right: a document on a newer version of a company's template always says "update the module acme in se.yaml". Before, it said so only at the first
  use, and later "update SE".
- Two small texts change: a template that SE does not have is named in full, "no template se-std/nothing", where it was as the request gave it. An item that writes `SE-STD/item/card` with large letters
  gets its template, as the other readers of the name (`ItemName`) already gave it.
- **The harm that the old way prevented:** an old template after a change. **The one rule that does:** the templates go with the source that they were loaded from.
- **What is lost:** nothing.
- **How it comes back:** a map in `Service`, and its two loops.
