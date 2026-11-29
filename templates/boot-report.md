---
# SE's start report, the first text a session shows the person (docs/boot.md "The start report"):
# a snippet, which the se binary's start-status fills (components/start report.go) and its Go
# template engine renders. scripts/templates.py's docstring owns this note's format.
name: boot-report
version: 1.2.0
kind: interface
reader: owner
says: "SE's start report: its version, what it loaded with links into the documentation, each component's loaded and newest version, the one update command, each part's version with its source and whether they agree, and the self-tests of the hooks and kern."
tags: ["message", "start"]
message: "SE {version} started\n[{skills} skills]({skills_page})\n[{rules} rules]({rules_page})\n[{subagents} sub-agents]({subagents_page})\n[Documentation]({docs})\n\n| component | loaded | newest |\n|---|---|---|\n{components}\n\n{update}\n\nVersions:\n{versions}\n{agreement}\n\nSelf-tests:\n{selftests}"
applies:
  actions: ["message.send"]
  marker_pattern: "SE \\S+ started"
rules:
  required: refuse
  choice: refuse
fields:
  - name: version
    kind: line
    required: true
    says: "The version of the SE that runs, as its se.toml names it."
  - name: skills
    kind: line
    required: true
    says: "How many skills loaded, guidance notes aside."
  - name: skills_page
    kind: line
    required: true
    says: "The documentation's page that lists the skills."
  - name: rules
    kind: line
    required: true
    says: "How many rules are in force: the rule book's and every guidance note."
  - name: rules_page
    kind: line
    required: true
    says: "The documentation's page that lists the rules."
  - name: subagents
    kind: line
    required: true
    says: "How many sub-agents loaded: every agent but SE."
  - name: subagents_page
    kind: line
    required: true
    says: "The documentation's page that lists the sub-agents."
  - name: docs
    kind: line
    required: true
    says: "The documentation's home."
  - name: components
    kind: rows
    required: true
    row: "| {name} | {loaded} | {newest} |"
    says: "SE first, then SE's required components with the version that answered at this start (none where one did not load), then every component of the project's tree, nested ones included, but one a required row shows: its name, the version loaded and the newest release."
  - name: update
    kind: case
    required: true
    cases:
      due: "To update: /se:update"
      next: "The next SE release brings {names}."
      due_next: "To update: /se:update. The next SE release brings {names}."
      stopped: "Not loaded: {names}. SE cannot start."
      current: "Everything is current."
      unknown: "Newest versions not read yet; the next start shows them."
    says: "From the table's rows alone (docs/boot.md \"The start report\"): stopped where a required row did not load; else next where a row SE locks is behind its newest release, due where another row is, due_next where both are; else unknown where a newest version is not read; else current."
  - name: names
    kind: line
    says: "What the case names: the required components that did not load, or each row SE locks that is behind, with its newest release (`kern 2.2.0 and obs 10.4.0`); empty for the other cases."
  - name: versions
    kind: rows
    required: true
    row: "- {name}: {version}, from {source}"
    says: "Each part SE runs on, with its version and where it was read (docs/boot.md \"Versions and self-tests\"): SE, the binary the start ran and the one SE pins, kern's core and the host; a path under SE's root as `<se>/…`, under the project as `<project>/…`."
  - name: agreement
    kind: case
    required: true
    cases:
      agree: "Every version agrees."
      mismatch: "Mismatch: {mismatch}."
      unread: "Not read: {unread}; whether they agree is unknown."
    says: "From the versions alone: mismatch where the binary that runs is not the one SE pins; else unread where one of SE's parts has no version; else agree."
  - name: mismatch
    kind: line
    says: "The mismatch with both versions, the pin's source and the remedy; empty for the other cases."
  - name: unread
    kind: line
    says: "The parts whose version was not read; empty for the other cases."
  - name: selftests
    kind: rows
    required: true
    row: "- {name}: {result}, {detail}"
    says: "Whether the hooks hold and whether kern runs, each `pass`, `fail` or `not run` with what it found or the remedy; then whether cloud CI runs, the session's CI probe: `cloud`, `none on <host>` with the local suite verdict, or `not run`."
example:
  fields:
    version: "12.0.1"
    skills: "3"
    skills_page: "https://example.com/se/#docs-skills"
    rules: "69"
    rules_page: "https://example.com/se/#docs-rules"
    subagents: "4"
    subagents_page: "https://example.com/se/#docs-sub-agents"
    docs: "https://example.com/se/"
    components:
      - name: SE
        loaded: "12.0.1"
        newest: "13.0.0"
      - name: kern
        loaded: "2.1.0"
        newest: "2.2.0"
      - name: obs
        loaded: "10.3.2"
        newest: "10.3.2"
      - name: obs-html
        loaded: "0.5.2"
        newest: "0.5.2"
    update: due_next
    names: "kern 2.2.0"
    versions:
      - name: SE
        version: "12.0.1"
        source: "<se>/se.toml"
      - name: "se binary, running"
        version: "2.10.0"
        source: "the file name of the binary the start ran, se-2.10.0"
      - name: "se binary, pinned"
        version: "2.11.0"
        source: "<se>/components/release.toml"
      - name: kern core
        version: "2.1.0"
        source: "<se>/se.lock"
      - name: host
        version: "Claude Code 2.1.42"
        source: "the host's CLAUDE_CODE_VERSION"
    agreement: mismatch
    mismatch: "the se binary runs 2.10.0, SE 12.0.1 pins 2.11.0 (<se>/components/release.toml); restart the session, whose start places and runs the pinned binary"
    selftests:
      - name: hooks
        result: pass
        detail: "core.hooksPath names .githooks, which holds se's 5 hook files"
      - name: kern
        result: pass
        detail: "its core answers running, kern 2.1.0"
---
