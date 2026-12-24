# The person's standing rules

Every agent that works on SE follows these rules. `CLAUDE.md` loads them, with `PRINCIPLES.md`, into the prompt of each
session and each worker. To add or change a rule, edit it here: there is no second copy.

- **End every turn with the one thing.** In an interactive session, always say whether you need something from the person. If you do, name exactly one thing: the decision with the most impact. Give the point, and explain more when they ask.
- **Memory first.** Every case runs in memory. Only doors (I/O modules) meet the real world, once, through their I/O suites. Real runs are only agent runs and time measurements. No test runs twice, in two modes or to find flaky tests.
- **Test tiers.** Work tests always; time measurements only at overhauls; agent runs and judged tests only at releases. An overhaul
  also runs two small tasks with the agent. An agent plays a person's day only in an
  overhaul, not before a release and not in any other retro.
- **Gate conditions block.** Every condition of a gate is fixed before further work. A non-blocking condition needs a stated, good reason. No gate passes with tests that fail for the wrong reason.
- **The bare host.** The only thing SE can rely on is the package manager (winget, apt). RUNME installs everything else, Git included. People who use Git know Git: the setup asks for the Git name and email only when Git has none.
- **The README is the front page.** No inside baseball: no Go, no build talk. The person owns its text.
- **Agents use MCP, people use the CLI** (from iteration 2, reverses CR-13 #814). Both are generated from the one registry, never by hand. Short, speaking tool names; descriptions load on demand. A spike first: how `se mcp` learns its chat.
- **No special treatment** for single commands (such as `se push release`).
- **Derive, do not store.** What can be derived from a source is never kept by hand in a file under version control.
  A tool writes such a file, or a function works it out. The function may keep its result outside version control. It
  then keeps a cheap key of the source beside it, such as a hash or an ETag. When the key changed, it works the result out again.
- **A missing version is the latest.** Whatever wants an old version declares it.
- **No card without a trace.** Every card serves requirement facets that have a 6.5 sentence. A card that
  fails a check never leaves the box. It is written only through se-flow (`node flow.html new` or `push`, TR1). The plan places a
  card, it does not gate it. The card is blocked by the card it depends on, or a blocker of one of the next milestones.
- **obs and obs-html for documents.** Reports, field reports, retros, handovers and review documents are an obs vault.
  A vault is Markdown notes, built into one page with obs-html. Use what they provide; do not build a page by hand. obs and
  obs-html are accepted dependencies of SE's first iteration, Python and uv included, until the Go port replaces them. The
  setup of SE installs them at a fixed version (DEC-U92).
  A handover is also published as a private artifact, so that it is not lost.
- **Bottom line up front, then progressive disclosure.** A document opens with its bottom line at the very top:
  the verdict and the actions. Then it goes over the whole matter again, with more detail on each pass. A reader
  reads from the top and stops at the depth they need. They never go through details to reach the actions. In an
  obs vault each chapter has one `[!bluf]` callout, whose first paragraph goes up into the abstract. The
  chapters are ordered actions first, record last. In a retro the bottom line is what went badly and what we change.
- **Forgiveness, not permission.** Decide, record the choice and carry on. A question that `ch5/i2/records.md`
  answers is never asked again: follow the record and cite its id. Settled and not to be asked again: the proof of
  a person (DEC-U22) and the private pattern scrub (DEC-10c). An open point is only what no record answers and is
  hard to undo.
- **Merge and rerun before the report.** Every worker brief keeps this step: merge the integration branch, run all
  checks again, then report. A test must not depend on which fixtures or files other packages add.
- **A worker checks before it claims.** The newest words of the person beat an old text in an issue. Evidence is checked
  against the newest base. A message says done, green or live only after a look, and else "not checked". Lint and
  type checks run before the full run. A long text goes into a file, not into the shell. Each note goes into the field report.
- **The cockpit holds only what needs the person.** Every package's design input and output reach the cockpit,
  except boilerplate. Boilerplate is the packages the plan marks trivial (DEC-U32), which the agent blesses and merges. Each item
  opens with an executive summary of exactly what the person blesses, in their terms; the documents are
  only for when that is unclear. A
  technical choice inside SE is the agent's, and recorded. A point settled in the chat leaves the cockpit.
- **Scrutiny grows with reach.** Errors and warnings may live in our own box: local work, a draft, a buffer of
  cards being written. Whatever leaves the box must pass, and the more public it is, the more the checks block.
  Warnings are allowed on dev, nothing on the release branch. Dev is the exception. Anything else public that
  keeps an error needs its reason written down. So a card with a known defect is refused before it reaches GitHub,
  as code with an error is refused at the push (TR1).
- **One review, then the person.** A review lists what to fix. The author applies each fix and logs it, done with its proof
  or not done with the reason. No second review follows: the person's comes next.
- **A finding is no fact until it is checked.** A claim about another repository is checked in the code of that repository, and
  a sub-agent's finding in its source. What was not checked says so.
- **All input first.** Read every message that waits, the newest correction too, before you act. Finish the work in
  hand, unless the person says otherwise: a correction or a stop counts at once. A remark for the notes is kept, "noted" is
  answer enough, and nobody acts on it until they say so.
- **A rule earns its keep.** A new process rule needs a failure that happened more than once or cost much. A slip
  that happened once is accepted, not ruled against.
- **One language.** Everything SE ships or tests is Go. This iteration's Python (chapter 6 and 7 checkers, chapter 8 tools, `tools/`, `book/gen.py`) is throw-away: port or drop it in iteration 2. obs and obs-html are the one accepted exception (above).
- **Three kinds of agents run the work, each a session of its own that the person sees.** The dispatcher is the one the
  person talks to. It starts one integrator for each repository with work, and the integrator starts a worker for each
  card. Their steps are se-flow's: the MCP tool `how` of the server flow gives them. A worker starts no agent of its own.
- **A card moves only through the tools of the flow**, and nothing starts by itself. A round of the integrator starts the
  workers, the runs on API credits and the merge. A design starts, and an output goes into main, after the yes of the person.
  Either goes by the rule where its checks are green and the person would notice nothing (`by_rule` and `visible` in
  `flow.yaml`).
- **Harness-neutral.** SE and its benchmark depend on no feature of one harness. Claude is built first; Copilot is
  backlogged (Story 13), not excluded. Windows is debt D1; macOS is untested.
- **No human tests**, TDD always.
- Simple technical English (ASD-STE100), sentences of at most 25 words. Each fact once. No ASCII diagrams.
- **No dates of discussions or decisions** in documents and on the board. Git knows when a line came in. Dates of sources (prior art) stay.
- The person's private data (name, email) and the corporate cockpit's data never go into the repository. Never name
  the corporate side in anything public; describe its ideas generically.
- No markers of the author's guesses in documents (F32.f): an open matter is an open point; else we are the source.
- Permanent documents get nothing that only organizes temporary work.
- Ask the person before a push or a pull request. A worker of the flow pushes the branch of its card without asking. Gate preparation commits may go to `concept-research`.
- Prior art means a real online search, with a link and a date per option.
- Trivial fixes: make them. Real choices: ask the person. When the person says "let's discuss", do not write it down yet.
- Gate verdicts: pass; pass once the blocking points are closed; or fail. Blocking is impact H, or impact M with difficulty H.
