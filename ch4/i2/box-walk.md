# Step 4.4, iteration 2: the box walked row by row with the person

| Row | Chosen | Notes from the walk |
|---|---|---|
| 2 Person and pages | One self-contained HTML file per page (Go templates, own widgets) | The page names the server it answers to. When reachable, one small feedback server takes the answers of many pages (local now; may run hosted later, so colleagues answer through it too). SE must not rely on it: when the server is out of reach, "save as" keeps the answers and changes inline in the file, easy to read. The JSON Schema form library stays in reserve. |
| 3 Agent binding | A plugin: guidance in the shapes the agents discover, hooks, and the MCP server | MCP is the main channel; four hooks (session start, guard before an action, findings after it, session end). Packaged with APM ([microsoft/apm](https://cdn.jsdelivr.net/gh/microsoft/apm@main/README.md), MIT; one `apm.yml` targets Claude Code and Copilot, hooks and MCP servers included). The RUNME script installs APM from its official release (Q7). A Copilot target later is a manifest change, not a new design. |
