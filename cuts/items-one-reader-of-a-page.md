# One reader of a page, not two

- **What is different:** the IDs that a page defines came from two readers: one for the requirements, and a second one that walked the same
  lines for tables, sections and facets. Now one reader walks the page, and `Parts` listens to it. The front matter is read once, not four times.
- **For whom:** nobody notices it. The 402 pages of this repository give the same definitions, requirements and IDs in both. So did 50,000
  pages mixed at random from their lines, but for two odd ones below.
- **Two odd pages read better:** a block of code that opens with `~~~` ends at `~~~`, and no longer at a line of three backticks. A second
  head in one table begins a new table.
- **The harm it prevents:** an ID that a removed item had, or that stands in a block of code, counts as known.
- **The one rule:** only a definition makes an ID known. `TestAMentionIsNoDefinition` holds it.
- **What is lost:** nothing. The saved index has format 10, so each machine builds it once more.
- **How it comes back:** revert `ids.go`, `facets.go`, `backlog.go` and `requirements.go`.
