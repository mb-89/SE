# Templates as MCP tools: research input

Research note, 2026-12-06. No design here, only facts and trade-offs.

Marks:
- **[checked]**: read in the source itself, which is named.
- **[secondary]**: from an issue tracker, a changelog, a search summary or a third-party page.
- **[unchecked]**: from memory, or inferred. Verify before relying on it.

Local refs use `repo@ref:path`. Q = `/home/user/mb-89/quackitect`, K = `/home/user/mb-89/kern`,
S = `/home/user/SE`. `S#n` = issue mb-89/SE#n, read through `gh api`. Web pages were read on 2026-12-06.

## 1. Strict / constrained tool input

**Claude API, `strict: true`.**
- `strict: true` sits on the tool definition. The API compiles `input_schema` into a grammar and constrains
  sampling, so `input` matches the schema and `name` is a valid tool. [checked: platform.claude.com
  agents-and-tools/tool-use/strict-tool-use]
- Schema rules [checked: build-with-claude/structured-outputs, "JSON Schema limitations"]:
  - Every object needs `additionalProperties: false`.
  - Supported: basic types; `enum` and `const` (primitives only); `anyOf` and `allOf` (with exceptions);
    `$ref`/`$defs`; `default`; `required`; ten string `format`s; `minItems` of 0 or 1; simple `pattern`
    regexes (no backreferences, lookaround or `\b`).
  - Not supported: recursive schemas, `oneOf`, `not`, `minimum`/`maximum`/`multipleOf`,
    `minLength`/`maxLength`, other array constraints, and external `$ref`. Using one returns a 400.
  - The Python and TS SDK helpers strip unsupported constraints, append them to the field's description, and
    validate them client-side. Raw API use does not do this.
- Complexity limits, summed over all strict schemas in one request [checked: same page]:
  - at most 20 strict tools;
  - at most 24 optional parameters;
  - at most 16 parameters with union types;
  - plus an internal grammar-size limit ("Schema is too complex for compilation") and a 180 s compile timeout.
  - The docs advise: make only critical tools strict, and prefer `required` to optional.
- Even strict does not guarantee enum casing. A value can differ from the enum only in capitalization, with no
  error. The docs say to compare enum values case-insensitively. [checked: same page, "Enum value casing"]
- A refusal or `max_tokens` stop can still give non-matching output. [checked: same page]
- With tool search, the strict grammar is built from the full tool list, so `defer_loading` does not force a
  recompile. [checked: tool-search-tool page]

**Claude Code.**
- No Claude Code page says it sends `strict: true` for MCP tools. [checked: code.claude.com/docs/en/mcp is
  silent; site search found nothing]
- The MCP page says: "Your server receives whichever arguments Claude chose, so keep validating the
  combination server-side." [checked]
- Claude Code changes MCP schemas before sending them:
  - It flattens a root-level `anyOf`/`oneOf`/`allOf` into one object and describes the branches in the
    description. [checked: mcp, "Tool input schemas with a root-level combinator"]
  - It excludes a tool whose schema breaks draft 2020-12, or whose property names break the API's rule
    (1 to 64 characters). [checked]
  - If the API refuses a schema, Claude Code resends the tool with no parameters. [checked]
- `claude mcp serve` exposes `"strict": true` on Claude Code's own built-in tools, which suggests the built-in
  tools are strict. That does not tell us anything about MCP tools. [secondary: claudeissues #10858]

**GitHub Copilot.**
- No Copilot page found mentions constrained decoding or strict mode for MCP tools, in VS Code, the CLI or the
  cloud agent. [checked: docs silent; search found nothing]
- Copilot routes to several model vendors.
- The CLI changelog shows it rewrites MCP schemas per model, for example for Gemini with nullable, enum or
  `anyOf` fields. [checked: github/copilot-cli changelog.md]
- VS Code extension tools (not MCP tools) are "validated against the JSON schema defined in `inputSchema`".
  [checked: code.visualstudio.com api/extension-guides/ai/tools]
- Nothing says the same of MCP tools. [checked: silent]
- Copilot rejects some schemas outright: an array without `items`, and (in CLI 0.0.365) an empty-object
  schema. [secondary: forum and issue reports]

**When input does not match the schema.**
- MCP spec (2026-07-28):
  - Servers **MUST** "Validate all tool inputs".
  - Clients **SHOULD** follow the `$ref` rules "when validating tool inputs and outputs".
  - Input validation errors are tool execution errors (`isError: true` in the result), not JSON-RPC protocol
    errors, so the model sees them.
  - Clients **SHOULD** pass execution errors to the model, and **MAY** pass protocol errors.
  - [checked: specification/2026-07-28/server/tools; SEP-1303, Final]
- Claude Code passes an `isError` result's text to Claude. Text over about 11,000 characters is cut to the
  first 5,000 and last 5,000 characters. [checked: mcp page]
- Copilot does not document its handling. The CLI surfaces both `content` and `structuredContent`.
  [checked: changelog]
- So, in every harness, a wrong value costs at least one round trip unless the server accepts it.
  [unchecked inference]

## 2. Deferred tool loading

**Claude Code.**
- Tool search is on by default [checked: mcp, "Scale with MCP tool search"]:
  - "Only tool names and server instructions load at session start."
  - There is no per-server tool cap.
- `ENABLE_TOOL_SEARCH` values [checked]:
  - unset or `true`: all MCP tools deferred;
  - `auto`: load upfront while the definitions are under 10% of the context window;
  - `auto:N`: a custom percentage;
  - `false`: all upfront.
- Older models and Foundry on Azure load everything upfront. [checked]
- Per-tool control:
  - The server sets `_meta["anthropic/alwaysLoad"]` on a tool.
  - The user sets `alwaysLoad` on a whole server.
  - [checked]
- Description limits: 4,096 characters for an upfront tool and for server instructions; 16,384 for a tool
  loaded through search. Search matches only within the first 4,096. [checked]
- API mechanics:
  - Deferred tools are left out of the prompt prefix.
  - A search returns up to 5 `tool_reference`s by default; the API expands them into full definitions.
  - Up to 10,000 deferred tools per request.
  - Discovered definitions count as input tokens.
  - `input_examples` expand together with the definition.
  - [checked: tool-search-tool]
- Cost per deferred tool: roughly its name. Cost once loaded: its full definition.

**Copilot CLI.**
- Tool search starts with only built-in tools, then "pulls the closest matches into context". Those tools stay
  loaded for the rest of the conversation. [checked: docs.github.com copilot/concepts/agents/copilot-cli/tool-search]
- "Below roughly 30 tools" it skips tool search and loads everything. [checked]
- Deferred tools: "the agent can see that these tools exist and roughly what they're for". [checked]
- Settings [checked]:
  - `toolSearch: false` turns it off;
  - per server, `deferTools: "auto"` (the default) or `"never"`;
  - per agent, `deferred-tool-loading: true` in an agent's front matter.
- Models: Claude (Haiku 4.5+, Sonnet/Opus 4+, Fable, Mythos) and GPT 5.4+. Others load everything. [checked]
- The CLI caches a snapshot of each local server's tool list; live discovery replaces it.
  [checked: cli-command-reference, "Tool snapshot caching"]

**Copilot in VS Code.**
- VS Code now has a **Copilot harness**, which uses the shared Copilot runtime, and a **Local** harness.
  Local is deprecated and must be left "before February 2027". [checked: agents/run/move-to-copilot,
  agent-customization/hooks]
- The 128-tool cap ("Cannot have more than 128 tools per request") and virtual tools are documented only for
  Local. [checked: agents/run/tools, "Troubleshoot Local tools"]
  - `github.copilot.chat.virtualTools.threshold` groups tools for on-demand discovery.
  - Setting it to `0` turns the grouping off.
- Tool sets are listed among the Local features to replace. [checked: move-to-copilot]
- Whether the Copilot harness in VS Code uses the CLI's tool search is not stated. [checked: silent;
  likely, since it is the same runtime: unchecked]

**Copilot cloud agent.**
- Supports MCP tools only, no resources or prompts.
- Requires a `tools` allowlist per server (`*` allowed).
- Says nothing on tool search or tool counts.
- [checked: docs.github.com …/cloud-agent/extend-cloud-agent-with-mcp]

**Measured cost of MCP tools in the old systems (local).**
- SE's live MCP list: 10 tools, 17,625 bytes as served (about 4,400 tokens at 4 bytes per token).
  `templates` alone is 2,201 bytes and `templates_write` is 2,418. [checked:
  S@origin/main:components/cmd/se/testdata/tools.json]
- quack v3's 41 replacement tools cost about 29,300 tokens a turn. That is why v4 dropped the cage.
  [checked: Q@26c4e7be4:docs/level-0-design.md]
- SE ships 71 template notes. [checked: `ls templates/*.md`]
- Loaded upfront, 71 template-tools would be far over any per-turn budget. Deferred, they cost about their
  names. [unchecked inference]

## 3. Hooks that block or rewrite

**Claude Code `PreToolUse`.** [checked: code.claude.com/docs/en/hooks, "PreToolUse decision control"]
- `permissionDecision` takes `allow`, `deny`, `ask` or `defer`.
- `permissionDecisionReason` is shown to Claude on `deny`.
- `updatedInput` replaces the whole input before the call. In auto mode, a changed input with no decision can
  be denied.
- `additionalContext` adds text for Claude.
- Exit code 2 denies, with stderr as the reason.
- If several hooks answer, `deny` wins.
- Matchers see MCP tools as `mcp__<server>__<tool>`, or `mcp__plugin_<plugin>_<server>__<tool>` for a
  plugin's server. [checked: mcp page]

**Copilot CLI `preToolUse`.** [checked: docs.github.com copilot/reference/hooks-reference]
- `permissionDecision` takes `allow`, `deny` or `ask`.
- `permissionDecisionReason` is required on `deny`.
- `modifiedArgs` substitutes the arguments.
- Exit 2 and any other non-zero exit deny. A timeout fails open.
- The PascalCase `PreToolUse` gets Claude's payload and names. [checked via S@origin/main:docs/doors/copilot.md,
  which cites the same page]
- Which name an MCP tool has in the hook payload is not documented. [checked: silent; S#1511 planned a probe]

**Copilot cloud agent.** [checked: hooks-reference]
- Runs only the repository's hook files, and only their `bash` entries.
- `preToolUse` fires.
- `ask` is treated as `deny`.

**VS Code.**
- The Copilot harness uses the GitHub Copilot hooks reference, so the same fields as the CLI. [checked:
  agents/reference/hooks-reference]
- Local `PreToolUse` takes `deny`/`ask`/`allow`, `updatedInput` and `additionalContext`.
- Local ignores an `updatedInput` that does not match the tool's schema. [checked]

**Without hooks.**
- The Copilot CLI and cloud agent take a per-server `tools` allowlist. [checked]
- No path-based write block exists without a hook. kern's door accepts that gap: "So a host without hooks …
  still writes past it. Yeah, that's acceptable." [checked: K@main:docs/mcp.md, "Which hosts have such a
  hook"]
- kern already denies writes to managed files in Claude Code, the Copilot CLI (both payload styles) and the VS
  Code Copilot harness.
- SE's Copilot hook files register only `SessionStart` and `Stop`. [checked: same section]

## 4. MCP itself

- **`inputSchema`** [checked: spec 2026-07-28 server/tools]
  - Must be a JSON Schema object; the default dialect is 2020-12.
  - `{ "type": "object", "additionalProperties": false }` is the recommended form for no parameters.
  - MCP has no `strict` flag, and no field for examples. JSON Schema's own `examples` keyword is allowed;
    whether harnesses pass it to the model is unchecked.
- **`outputSchema` / `structuredContent`** [checked: same page]
  - If a tool has an `outputSchema`, the server MUST return conforming `structuredContent`, and the client
    SHOULD validate it.
  - Servers SHOULD also return the JSON as text.
  - This lets a fill tool return the rendered file, the corrections and the findings as data.
- **Validation**
  - Servers MUST validate inputs.
  - Clients SHOULD validate tool results, and follow the `$ref` rules when they validate inputs and outputs.
  - Nothing says a client MUST validate input before a call. [checked]
- **Errors that fix in one retry**
  - Return validation failures as `isError: true` results with actionable text.
  - Clients SHOULD show these errors to the model.
  - [checked: spec; SEP-1303]
  - SE's own rule is a good model [checked: S@origin/main:docs/templates.md "Fill"; S#1852]: each finding
    names the field, what fails, the fix, and why the rule holds, and the agent can find a nested part by its
    path (`work > Requirements > requirement 2`).
- **Elicitation**
  - Elicitation asks the *person*, not the model.
  - Form-mode schemas are flat objects of strings, numbers, booleans and enums.
  - [checked: spec 2026-07-28 client/elicitation]
  - 2026-07-28 replaces server-initiated requests with `InputRequiredResult` (MRTR). [checked: changelog]
  - Claude Code declares form and URL modes. [checked: mcp page]
  - VS Code/Copilot: "form and URL … during an active turn", cancelled in Autopilot, declined with no active
    turn. [checked: api/extension-guides/ai/mcp]
  - The cloud agent does not say. [checked: silent]
  - So elicitation suits a missing *fact*, not a format error.
- **Tool list changes**
  - Servers with `listChanged` SHOULD send `notifications/tools/list_changed`. In 2026-07-28 they go over a
    `subscriptions/listen` stream.
  - New in 2026-07-28: the tool list "**MUST NOT** vary per-connection or as a side effect of other requests
    on the connection".
  - `tools/list` results now carry `ttlMs`/`cacheScope`.
  - [checked: spec tools page + changelog; the 2025-11-25 page has no such sentence]
- Sampling is deprecated in 2026-07-28. [checked: changelog] So a server cannot count on borrowing the
  client's model to repair input.

## 5. Prior art for "fill a schema right the first time"

"Behind MCP?" asks whether the method can run inside an MCP server that only receives the arguments. A server
never controls the model's decoding, so constrained-decoding tools can only help the server's own model calls.

| Tool | Mechanism | Behind MCP? | Languages | Mark |
|---|---|---|---|---|
| Claude strict tool use | grammar-constrained sampling against the input schema | no: the harness must set it | API | checked (sec. 1) |
| OpenAI Structured Outputs / strict functions | constrained decoding. All fields must be `required` (optional = `["T","null"]`), `additionalProperties: false`. Limits: 5,000 properties, 10 levels, 1,000 enum values. No `allOf`/`not`/`if`; an unsupported schema errors | no | API | checked: developers.openai.com …/structured-outputs |
| Instructor | Pydantic (or Zod etc.) validation of the model's output; on failure it re-asks with the errors (`max_retries`) | the validation part, yes; the retry is the model's job | Python, TS, Go, Ruby, Elixir and others | unchecked |
| Pydantic AI | typed tool args and outputs validated by Pydantic; `ModelRetry` and retry counts send errors back | the validation part, yes | Python | unchecked |
| Pydantic (lax mode) | coerces `"2"`→`2`, `"true"`→`True`, etc. before validating | yes, as a server parser | Python (Rust core) | unchecked |
| Outlines | logits processor; JSON Schema → regex/FSM; needs the model's logits | no (local or vLLM models only) | Python (+ Rust `outlines-core`) | unchecked |
| guidance / llguidance | grammar-constrained generation; llguidance is the Rust engine used by llama.cpp, vLLM and others | no | Python, Rust | unchecked |
| BAML | prompt from typed functions plus **schema-aligned parsing** (SAP) of free output; see addendum B | **yes**: its parse API takes a string | Python, TS, Ruby, Go (parse only), Rust, REST/OpenAPI | checked (addendum B) |
| TypeChat | schema as TypeScript types; validate, then ask the model to repair | the validation part, yes | TS, Python, C# | unchecked |
| Guardrails AI | validators with on-fail actions (`fix`, `reask`, `filter`, `exception`) | yes, for validators with `fix` | Python | unchecked |
| JSON repair libraries | fix broken JSON syntax (quotes, commas, fences) | yes | Python `json_repair`, JS `jsonrepair`, Go ports | unchecked |
| Copier | `copier.yml` questions with `type`, `choices`, Jinja `validator`; non-interactive `--data`/`--data-file`; renders a tree and can update it later | yes: the answers file is a schema-like input; render on the server | Python | unchecked |
| Cookiecutter | `cookiecutter.json` (a list = choice); `--no-input` plus extra context; `pre_gen_project` hook can validate and abort | yes, weaker typing | Python | unchecked |
| JSON Schema forms (RJSF, JSON Forms) | render a UI from schema + `uiSchema`; validate with ajv | the schema+uiSchema split is the useful idea; the UI is for humans | JS/TS | unchecked |
| Kiro specs | requirements (EARS), design and tasks files; steering files; templates are prose guidance, not schemas | no enforcement to reuse | — | unchecked |
| Spec Kit | Markdown templates (spec, plan, tasks) with `[NEEDS CLARIFICATION]` markers; checklists check the output | the prose-template plus explicit-gap idea only | — | unchecked |

Close local prior art:
- SE's own engine already does most of this.
- The schema is generated from the template, using only keywords strict mode accepts.
- A filled template is a sealed type.
- A correction pass fixes meaning-preserving deviations.
- The field value "Not in input" marks a fact that is missing.
- [checked: S@origin/main:docs/templates.md; S#1505; S#1852]

## Addendum (coordinator's follow-up questions)

### A. One generic tool: `get_template(X)` + `fill_template(X, data)`

- **This is what SE runs today.**
  - `templates` (`draft` gives the fields, instructions, shape and a JSON Schema) and `templates_write`
    (`fill`) are two generic tools.
  - Their input is `{command: enum, args: string[]}`, with the fields passed as a JSON string inside `args`.
  - [checked: S@origin/main:components/cmd/se/testdata/tools.json]
  - So no harness sees any template's shape.
  - S#1505 chose this on purpose. "Not picked: one MCP tool per form …, because kern's door serves one tool
    per instance and the forms would grow the tool list with every step form." [checked]
- **For**
  - Constant tool-list cost, about two descriptions.
  - Works the same in every harness, including the cloud agent's allowlist (two names).
  - Templates can change without a tool-list change.
  - The server validates fully, including rules strict mode cannot express (word counts, first-sentence
    length, quotes, references).
- **Against**
  - The schema arrives as tool *output*, so there is no constrained decoding.
  - The model copies the shape by attention, and the schema costs context once per template per session.
  - `get` is an extra turn before every first fill.
  - The `data` parameter cannot be strict: strict needs `additionalProperties: false`, so an open object can
    only be `{}`. [checked: structured-outputs, "Objects with arbitrary keys"]
  - The template *name* can be an enum, so at least that can be constrained. [unchecked inference]
- **Evidence that it still costs rounds**
  - "On 24 Nov all five template-system drafts needed a second round" for a 120-character first-sentence
    limit. [checked: S#1833]
  - "a 163-character fixture sentence took six tries". [checked: S@origin/main:docs/retro-2026-11-13-to-24.md,
    row #1554]
  - Drafts were refused three times for sections "which the draft never stated", and a field report was
    refused by "rules its template did not state". [checked: retro S#2326, comment 7371314432; S#2357]
  - The field report was refused twice for an id format and a missing row. [checked: S#2396]
  - Most of these are *rules the schema did not carry*, not enum or shape errors.

### B. Dynamic registration: "load template X" registers a real tool

- **Claude Code** honours `list_changed` [checked: mcp, "Dynamic tool updates"]:
  - In an interactive session it re-fetches the server's tools, prompts and resources.
  - In `-p` mode and the Agent SDK it refreshes only the tool list.
  - On the v2 runtime (MCP 2026-07-28) the notification comes over a held stream. That stream is reopened at
    most three times if it keeps closing within 10 s, then stops. If it closes after a longer open, Claude
    Code waits about six hours after five reopens in an hour.
  - Older reports of stale lists exist. [secondary: claudeissues #13646, #50515, #62058, #79826]
- Under tool search, a newly listed tool is probably deferred (name only), so Claude must search for it first.
  [unchecked]
- Strict decoding for it is not documented (sec. 1).
- **Copilot CLI**: the changelog says "Keep MCP tool lists up to date when servers change" (1.0.71,
  2026-07-16) and "MCP turns continue even if tool list refresh fails after a tool change" (1.0.85).
  [checked: changelog; the behaviour itself is secondary]
- **VS Code**
  - "Verify tool-list changes in each target Copilot client. Clients can refresh their tool catalogs
    differently."
  - The Local harness's editor client "supports dynamic tool discovery".
  - [checked: api/extension-guides/ai/mcp]
- **Cloud agent**: not documented.
  - A new tool must also pass the config's `tools` allowlist, so it needs `*` or a pre-listed name.
    [checked: allowlist; the rest is inference]
- **Protocol problem**
  - On MCP 2026-07-28, a tool list that changes "as a side effect of other requests on the connection" is
    forbidden (MUST NOT). [checked]
  - A server-wide, deterministic list is allowed, for example all templates always listed and deferred.
- **Cache cost**: adding tools mid-conversation can invalidate the prompt cache; tool search instead appends
  definitions. [checked: claude-api skill, shared/agent-design.md]

### C. Lenient parsing and coercion in the server

**How BAML's schema-aligned parsing works.** [checked: Rust source in BoundaryML/baml, canary,
`engine/baml-lib/jsonish`; blog boundaryml.com/blog/schema-aligned-parsing]
- It is an edit-cost search: "What is least cost edit I need to make to get from the model's output to
  something parseable by a schema?"
- It builds candidate values, for example JSON from a Markdown fence or JSON with fixes applied.
- It coerces each candidate to the target type. Every coercion adds a `Flag`, and each flag has a penalty in
  `deserializer/score.rs`. The lowest total wins.
- Flags and penalties include:
  - `SingleToArray` (1);
  - `OptionalDefaultFromNoValue` (1) and `DefaultFromNoValue` (100);
  - `ExtraKey` (1), `ImpliedKey` (2);
  - `StringToFloat`/`StringToBool`/`FloatToInt` (1);
  - `ObjectFromMarkdown`;
  - `SubstringMatch` (2), `StrippedNonAlphaNumeric` (3);
  - `StrMatchOneFromMany`.
- Enum and literal matching (`coercer/match_string.rs`) tries, in order:
  1. exact, case-sensitive;
  2. without punctuation;
  3. then case-insensitive, as a "last hope";
  4. with substring matching allowed.
- It does **no edit-distance typo matching** (as read).
- The case-insensitive step adds no flag of its own. The source says "TODO: Consider adding a flag for case
  insensitive match".
- `@alias` lets an enum value or field be matched under another name.

**Behind an MCP server.**
- The "modular API" `b.parse.<Function>(text)` parses any string into the typed result without calling a
  model. [checked: docs.boundaryml.com guide/baml-advanced/modular-api]
- It exists in Python, TS and Ruby, and in Go as `b.Parse.<Function>`. In Go "the request api is not yet
  available … but you can use the parse api". [checked: same page]
- Rust and REST/OpenAPI are also documented. [checked: docs llms.txt]
- So a Python or Go server could serialize the tool arguments and parse them against a BAML class.
- Costs:
  - templates must be generated as `.baml` types, with BAML codegen;
  - the flags are not documented as part of the client API, so reporting what changed needs the internal
    flags [unchecked];
  - the Go client likely loads a native library (cgo) [unchecked]. SE removed its own C library and cgo in
    #2341 because of build cost. [checked: retro S#2326]

**Similar libraries.** [unchecked]
- Pydantic lax mode;
- Zod `coerce`;
- `json_repair`/`jsonrepair`;
- Guardrails `fix`;
- SE's own correction pass, the closest fit. It fixes only meaning-preserving deviations: whitespace, heading
  case or level, list and quote markers, the spellings of `None` and "Not in input". It refuses everything
  else, lists each correction (field, before, after), and records the kinds in the document's `corrected`
  front matter or a `<!-- se:corrected -->` line. [checked: S@origin/main:docs/templates.md "Fill"; S#1852]

**Risks of silent fixes.**
- A fix can change meaning:
  - Substring enum matching can pick the wrong value. BAML penalises it but accepts it.
  - A missing optional field filled from a default hides a gap. SE's "Not in input" keeps the gap visible
    instead.
- A real defect from bad coercion: a filed SE issue shows "Blocked by" rendered as `N` / `o` / `n` / `e`, one
  letter per line. A string was handled as a list. [checked: bodies of S#1833 and S#1823]
- An unflagged fix (BAML's case-insensitive match) leaves no trace for review.
- Reporting differs:
  - SE reports and records every fix.
  - BAML keeps flags internally.
  - Pydantic and JSON-repair libraries report nothing by default. [unchecked]
- Claude's own docs advise comparing enum values case-insensitively, since strict mode does not guarantee
  casing. [checked]

### D. Anything else that removes form errors without extra turns

- **Put every check rule in what the model sees.** S#2357 asks that "a template's draft carries every rule its
  checker applies"; "a refusal of something the draft did not state is a bug". [checked] Most SE refusals came
  from unstated rules (A above).
- **Give examples.**
  - Claude API tools take `input_examples`, which also expand after tool search. [checked: tool-search-tool]
  - MCP has no examples field; JSON Schema's `examples` keyword is the nearest. [unchecked whether
    harnesses pass it]
- **Keep strict-friendly shapes.**
  - Prefer required fields to optional ones, and enums to free text.
  - Keep objects flat.
  - Use a `key`/`value` array instead of open maps.
  - [checked: structured-outputs complexity tips]
- **Accept an explicit "unknown" value** in every field ("Not in input"), so a required field never forces an
  invented value or a retry. [checked: S docs/templates.md]
- **Rewrite in the harness.** Claude Code's `updatedInput` and Copilot's `modifiedArgs` can normalise
  arguments before the call. This duplicates the server's parser in hook code.
  [checked: fields exist; use is inference]
- **Return structured results.** `structuredContent` with an `outputSchema` can carry the rendered path, the
  corrections and the findings, each with path, fix and why. [checked: spec]
- **Move length limits to the server.** Strict cannot express `maxLength` or word counts (sec. 1), and they
  were SE's most repeated refusal (S#1833, #1554). Options are to drop them, auto-fix them, or warn instead of
  refusing. The owner's retro line was "Less: refusals of format details" / "fix-don't-refuse".
  [checked: S#2326 comment]
- **Guided fill, one field at a time** (S#1833) was considered and set aside: "I'm not sure if I really care
  about it … don't let a template through that isn't properly filled". [checked: S#1852] It costs one turn per
  field.

## Harness × capability

| Capability | Claude Code | Copilot in VS Code | Copilot CLI | Copilot cloud agent |
|---|---|---|---|---|
| Strict / constrained decoding of MCP tool input | not documented; the server must validate [checked] | not documented [checked] | not documented [checked] | not documented [checked] |
| Client-side schema validation of MCP input before the call | not documented; it checks and fixes the *schema* (2020-12, root combinators) [checked] | extension tools yes; MCP tools not documented [checked] | not documented; it rewrites schemas per model [checked] | not documented [checked] |
| Deferred loading | tool search on by default, names only; `ENABLE_TOOL_SEARCH`, `alwaysLoad` [checked] | Local: 128-tool cap plus virtual tools; Copilot harness: not stated, probably the CLI runtime [checked / unchecked] | tool search above about 30 tools; `deferTools`, `toolSearch` [checked] | not documented; `tools` allowlist required [checked] |
| `list_changed` honoured mid-session | yes, documented [checked] | "clients refresh differently"; Local: yes [checked] | changelog says lists kept up to date [secondary] | not documented |
| Pre-call hook can deny with a reason | `PreToolUse` deny + reason, exit 2 [checked] | Copilot harness: as CLI; Local: `PreToolUse` [checked] | `preToolUse` deny + reason, exit 2 [checked] | `preToolUse`, `bash` entries in repository files, ask = deny [checked] |
| Pre-call hook can rewrite input | `updatedInput` [checked] | Copilot harness: `modifiedArgs`; Local: `updatedInput` if it matches the schema [checked] | `modifiedArgs` [checked] | `modifiedArgs` probably applies (same reference) [unchecked] |
| Elicitation (asks the person) | form + URL [checked] | form + URL during an active turn [checked] | MCP forms with validation (changelog) [secondary] | not documented |

## Lessons from the old systems

How templates worked, by generation:
- **quack v1**: Markdown item templates (`product/quackitect/method/templates/items/*.md`) plus JSON Schemas for
  requirement and need. [secondary: content-map quack.md]
- **quack v3**: "forms" in a TypeScript engine; fields as lines of `- name | description | required|optional`.
  [checked: Q@origin/v3:deliverable/engine/forms.ts]
  - A template "IS the file it mints", with a comment per field and `TODO` markers that the conformance
    check counts as unanswered. [checked: Q@origin/v3:guidance/method/template-authoring.md]
- **SE, Nov–Dec**: forms became templates (v6), then Markdown template notes with typed fields.
  [checked: S@origin/main:docs/templates.md]
  - Fields carry kinds, choices, enums and rules.
  - A JSON Schema is generated from each template, using only strict-safe keywords.
  - Two generic MCP tools: `templates`, `templates_write`.
  - A `PreToolUse` gate refuses direct writes to claimed paths (S#1832) and GitHub writes off-template
    (kern 2).
  - A filled template is a sealed Go type (`template.Filled`) built only by `fill`.
  - Enums are notes (S#2095).

Why agents filled them wrong, with evidence:
1. **The rules were not in the template the agent saw.** Unstated sections and rules caused refusals, three in
   one day [S#2326 notes 4 and 8, S#2357]. Choices and required flags were missing from `draft --json`
   until S#1505.
2. **Limits that no schema keyword carried**: first-sentence length (120 characters), word counts. All five
   drafts needed a second round [S#1833]; one sentence took six tries [retro row #1554].
3. **Hand-written mechanical parts**: comment ids (GraphQL vs REST) and one row per acceptance item. The system
   already knew these values [S#2396].
4. **Version drift**: an installed SE drafted an older field-report template [retro 11-13..24, row #1788].
   Hence version pins and `stale` [docs/templates.md].
5. **Python and Go engines disagreeing on refusal text** broke tests [retro 11-13..24, #1790].
6. **Format refusals of trivial deviations** (case, whitespace, `none.`) each cost a round, until the
   correction pass [S#1852].
7. **Shape coercion gone wrong**: the "Blocked by" field rendered `N/o/n/e` [S#1823, S#1833 bodies].
8. **Transport, not judgment**: in quack v3, gates were 698 of 1,533 calls. 208 of 549 reads only paged a
   spilled form back [Q@origin/v3:spec/retros/2026-08-25/milestones.md].
9. **Tool-list size**: 41 replacement tools cost about 29,300 tokens a turn [Q@26c4e7be4:docs/level-0-design.md].
   SE kept two generic template tools to avoid this [S#1505].
10. **Hooks were not portable**: the form gate ran only under Claude Code. Copilot registered no `PreToolUse`
    [S#1511, open]. Without a hook, writes pass [K docs/mcp.md].
11. **Enforcement without guidance fails, and prose guidance fails too.** Only refusals and checks moved
    behaviour, but refusals that know their fix were the owner's main complaint ("Less: refusals of format
    details"; "Stop: … refusals that know their fix") [Q v2 post-mortem; S#2326].

## Sources (web)

- Claude: platform.claude.com/docs/en/agents-and-tools/tool-use/strict-tool-use;
  …/build-with-claude/structured-outputs; …/agents-and-tools/tool-use/tool-search-tool
- Claude Code: code.claude.com/docs/en/mcp; code.claude.com/docs/en/hooks
- MCP: modelcontextprotocol.io/specification/2026-07-28/server/tools, …/client/elicitation, …/changelog;
  …/specification/2025-11-25/server/tools; modelcontextprotocol.io/seps/1303-input-validation-errors-as-tool-execution-errors
- Copilot: docs.github.com/en/copilot/reference/hooks-reference; …/concepts/agents/copilot-cli/tool-search;
  …/reference/copilot-cli-reference/cli-command-reference;
  …/how-tos/use-copilot-agents/cloud-agent/extend-cloud-agent-with-mcp;
  raw.githubusercontent.com/github/copilot-cli/main/changelog.md
- VS Code: code.visualstudio.com/docs/agents/run/tools; …/agents/run/move-to-copilot;
  …/agents/reference/hooks-reference; …/api/extension-guides/ai/mcp; …/api/extension-guides/ai/tools
- OpenAI: developers.openai.com/api/docs/guides/structured-outputs
- BAML: boundaryml.com/blog/schema-aligned-parsing; docs.boundaryml.com/guide/baml-advanced/modular-api;
  github.com/BoundaryML/baml (canary) engine/baml-lib/jsonish/src/deserializer/{deserialize_flags.rs, score.rs,
  coercer/match_string.rs}
- Secondary: github.com/anthropics/claude-code/issues/10606; claudeissues.com #10858, #13646, #50515, #62058,
  #79826; Copilot CLI schema-rejection reports (Homey forum, gomcp #9, TablePro PR 1279)
