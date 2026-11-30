---
# SE's start report, the first text a session shows the person (docs/boot.md "The start report"):
# a snippet, which the se binary's start-status fills (components/start report.go) and its Go
# template engine renders. components/template's package doc owns this note's format.
name: boot-report
version: 2.0.0
kind: interface
reader: owner
says: "SE's start report: its version, then only what the start's battery found to do: a new major release with the question whether to update, a degraded capability, a fallback in use; nothing more where everything is fine."
tags: ["message", "start"]
message: "SE {version} started\n{findings}"
applies:
  actions: ["message.send"]
  marker_pattern: "SE \\S+ started"
rules:
  required: refuse
fields:
  - name: version
    kind: line
    required: true
    says: "The version of the SE that runs, as its se.toml names it."
  - name: findings
    kind: rows
    row: "- {capability}: {finding}"
    says: "One row per capability the battery found not available (docs/boot.md \"The battery\"): the capability, then what it found with its fallback, or that it has none and the fix; or a new major release and the question whether to update. None where everything is fine."
example:
  fields:
    version: "12.0.1"
    findings:
      - capability: SE release
        finding: "SE 13.0.0 is out, this session runs 12.0.1. Update now? /se:update"
      - capability: GitHub access
        finding: "degraded, no gh on PATH; fallback in use: the work model's Without gh"
---
