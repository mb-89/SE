---
title: Worker brief for the night run
---
# Worker brief for the night run

**History: the brief of one night.** Take no step from it: your steps come from the flow tool (`how`, role `agent`).

You build one work package of SE, iteration 2, chapter 7. The person reviews it twice, in the cockpit: its design
input before you build, its output before it is merged. Between the two reviews, nobody waits for a person.

## Where things are

- Repository `mb-89/SE`. Base branch: `claude/happy-tesla-va0d5i-night`. Push only to your own branch (the
  session's outcome branch). No pull request.
- Your card: `ch6/i2/packages.yaml` (fields `do`, `in`, `out`, `serves`, `test`, `where`, `refs`, `open`). The same
  card in a table, with its round: `ch6/i2/packages.md`.
- The design input of your group, where one exists: `prelim/design-input/<group>.md` (for example `MSG1.md`,
  `HUB1.md`). It is preliminary: its "Decisions to bless" are proposals. Take the proposed choice unless the code
  shows it is wrong, and say so in your report.
- Your verification sentences and contract tests: `ch6/i2/verification.md`, "Per package". The contracts:
  `ch6/i2/contracts/contracts.cue`, `contracts.json`, `ports.yaml`, `wiring.yaml`. The tests in full:
  `ch6/i2/contracts.md`.
- The chapter 7 steps: `board-export/work.md`, "Chapter 7". The standing rules: `RULES.md`.
- Reuse before you write: the old SE code in `se/` (Go module `se`) and quackitect (`mb-89/quackitect`, Go; "quack5"
  in the design inputs is its main branch). Attach quackitect read-only with the `add_repo` tool if you need it.
  Port and adapt; do not reinvent.
- Packages your card lists under `in` are merged in your base branch already. Build on them.

## Steps

A design input that was blessed with changes: first apply the person's change text to the design input. Then commit
it, and note it under "Changes at bless". Then start with step 2.


1. **Design input (7.1).** Write `ch7/i2/packages/<ID>.md`. It says what the package does, the decisions you take (with
   the reason and what you rejected). It also lists the ports and message types the package uses, and the tests you will write.
   Start with one sentence "Outcome:" (DEC-U53): what the person or an agent can do once the package is built
   that they cannot do today. Not files, not commands. The design output repeats it and says whether it was reached.
   Keep it short, BLUF with progressive disclosure: the bottom line and a heading `## For the person` first,
   details after in level-2 sections (the cockpit folds them). The design output goes under a heading `## Design output` (DEC-U80), which
   starts with a heading `### For the person`. Use these exact headings, never a plain "For the person:" line: the
   cockpit finds the summary only by them. Add a section "Interfaces" (the person asks for it). For each way in and out, the section says who calls
   (person, agent, another module, the hub). It also says through what exactly the call goes (CLI command and flags, NATS subject, MCP tool,
   file, HTTP route). It gives the request and answer message types with their fields.
   A package of kind page (DEC-U79) also writes a clickable mockup: one HTML file on obs-html,
   `ch7/i2/packages/<ID>.mockup.html`, with each state of the page and made-up data. Link it first under
   "For the person". The person reviews it in a browser; never send screenshots.
   Then the first review. If your "For the person:" list is empty, go on to step 2 without stopping. Else push,
   send the report "design input ready" (bottom line first), and end your turn. The person blesses it in the
   cockpit, or sends it back with a note; the integrator passes either on to you.
2. **Red first (7.2).** Write the tests first. Run them and see each fail for the right reason. Copy the failure
   line of each into the design input file, under "Red".
3. **Build (7.2).** Make the tests green. Code goes where the card's `where` says. Go only. `gofmt`, `go vet` and
   `go test ./...` in `se/` pass, the old tests included.
4. **Design output (7.3).** Add "Design output" to the same file: what you built, where, how it differs from the design input,
   and its findings.
   No finding or open point dangles: after each one, name the issue it goes to ("→ mb-89/SE#123"). Search the
   open issues first; if none fits, write "→ new card: <title>", and the integrator makes the card before posting.
   A point that needs nothing says "→ no issue: <reason>".
   Check the Outcome on the live path: a real session reaches the new part, not only a test. If it does not, the
   first line under "For the person" says "Outcome not reached" and why. A gap in the Outcome is not an open point:
   finish it in this package, or stop and report. The integrator never blesses an output with that line.
   This is the second review: the person blesses the output in the cockpit or sends it back. With nothing for the
   person, the integrator blesses it. Only a blessed output is merged.
5. **Before you report.** Other packages merge while you work. Run `git fetch origin claude/happy-tesla-va0d5i-night
   && git merge FETCH_HEAD`, then `gofmt`, `go vet` and `go test ./...` in `se/` again (with `SE_REAL=1` where you
   touched a door). A test of yours must not depend on which fixtures or files other packages add.
6. **When stuck (7.4).** Do not wait. Forgiveness, not permission: first look in `ch5/i2/records.md`; if a
   record answers it, follow it and cite its id. Else take the smallest decision, write it down, and go on. Only
   what no record answers and is hard to undo goes under "Open" as a question for the person.

Spikes are different: their output is the note the card's `where` names (claim held or failed, the numbers, the
answers to the design input's questions). Their code may be thrown away, but keep the note honest.

## Estimates and replies

- Every design input has `estimate_min: <n>` in its front matter: your own guess of the minutes the build takes
  (DEC-U50). Give your honest guess; nobody corrects it.
- A question or a send-back from the person is answered on the issue through the integrator, never only in the
  chat (DEC-U49). Put the answer at the top of the "For the person" list, starting "Answer to your note:".

- Every report that changes the design input or adds the design output gives one short sentence "What changed: ..." for
  the version list at the top of the issue (DEC-U51). The integrator writes the row.

## Rules

- No grandfathering (DEC-U52): no list of old exceptions. Old code that breaks a new rule is a finding. A new path
  replaces the old one: port the old behaviour over, then remove the old code.
- No backwards compatibility (DEC-U66): no migration code, no reader for an old format, no message for an old
  file. An old project is upgraded by an agent when the person asks.
- Doors are named by role, never by product: `vcs`, `forge`, `model` (DEC-U67). A template comes before its content (DEC-U65). Doors, the hub and modules are three kinds (DEC-U63). Returned
  comments are notes (DEC-U64). Show nothing that does not earn its place (DEC-U62).
- Every package file has `estimate_min` in its front matter, also after a send-back. A file without it is refused
  at hand-back (DEC-U68). Never write an `se:answer` comment: only the person answers.
- End the design output with `### Time` (DEC-U71): three lines in minutes of your session. **Work:** the package itself.
  **Overhead:** reading in, merging the base, waiting for tools, reports. **Lost:** failed steps, rework, conflicts,
  resets, each cause named in a few words. A rough split is fine; leave none out.
- Your `estimate_min` is your own guess. Do not open the calibration file, `.se/calibration.yaml` (DEC-U72): it
  biases your judgment. Do not look for measured build times either.

- Do not change `contracts.cue`, `integration.yaml`, a story or a test of chapter 6. If one is wrong, write a
  finding under "Open".
  Exception (DEC-U75): when your package is a contract change the integrator started, change `contracts.cue` and its
  copies as your card says.
- Tests run in memory. Only door modules meet the real world, in their own suite. No network in a test.
- No wall-clock time in a normal test: time comes from the clock port, a fake in tests. A cost budget counts
  instructions (DEC-U38, the Cachegrind helper of the test kit). Only the benchmark measures time.
- Build a port only when your package calls it. A contract row for a port your package does not call: skip it and
  name it in your report.
- If a push is refused, do not retry it and do not hand the commit to another session. Name your session and the
  commit in your report and stop.
- No human tests. Every test runs with no person.
- Prose: simple technical English (ASD-STE100), sentences of at most 25 words. No ASCII diagrams. No dates.
- No private data of the person in any file. No sub-agents.
- Commit messages end with the two lines the session gives you for attribution.

## Report

Start the message with its bottom line: done or not. Then "For the person:", an executive summary of 3 to 6
plain lines saying exactly what the person blesses. Name what SE will do or show, the main choice and what
was rejected, and any risk taken. Write "For the person: nothing" only for boilerplate. Boilerplate is a port or copy of an existing
pattern, with no behaviour a user sees and no choice between real alternatives. Then the integrator blesses it. When done, or when you
cannot go on, send one message to session `session_01HPuFoGMNgajsCyguZ4cZDu` with the
`send_message` tool:

- package ID, branch and last commit;
- `go test ./...` result in `se/`, and the red reasons you saw;
- what you guessed or decided without a person, and how sure you are (high, medium, low);
- open points and findings, each with its issue;
- your judgement: was this package right to build without a person? Would more or less autonomy fit packages
  like it?
