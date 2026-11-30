---
# The comment `work_tickets.py release` posts on each open pull request whose field report states a
# major release kind and whose head's docs/upgrading.md lacks the section of the next major, once
# the release it cuts moves that section (`## SE 24` to `## SE 25`): the major-guide gate refuses
# the pull request at landing until its steps move there (docs/upgrading.md "How the guide is
# kept"). Its schema is generated into scripts/interfaces/, which release writes it through.
# components/template's package doc owns this note's format.
name: section-moved
version: 1.0.0
kind: interface
reader: fleet
says: "A release's notice on an open major pull request: the release moved the next major's upgrade section, which the pull request's head lacks."
tags: ["message", "release"]
message: "Release {tag} moved the next major's upgrade section to `{section}`: this pull request states a major release kind and its head's docs/upgrading.md holds no such section, so the landing refuses it. Move its steps there and deliver again (docs/upgrading.md \"How the guide is kept\")."
applies:
  actions: ["message.send"]
  marker_pattern: "Release v.+ moved the next major's upgrade section to `## .+`: .+"
rules:
  required: refuse
fields:
  - name: tag
    kind: line
    required: true
    says: "The release's tag, such as v24.0.0."
  - name: section
    kind: line
    required: true
    says: "The heading of the next major's upgrade section, `## <repository> <version>`."
example:
  fields:
    tag: v24.0.0
    section: "## SE 25"
---
