---
name: neutral-example-names
description: 'An example in public code, documentation or GitHub text names nothing real: placeholder names, made-up repositories and example domains. Read it before you write an example, a command line, a fixture or an issue that a public repository holds.'
tags: [work]
---

A public repository is publishable at any time
([pub-001](../src/skills/work-model/references/rules.md#pub-001-publishable-at-any-time)), and so is
everything written to it on GitHub: an issue, a comment, a pull request description. On 25 Nov a
session that worked on a public and a private repository at once wrote a private repository's name
into a public pull request, as a command example in SE's documentation. An example was the leak.

## The names

- **People:** `alice`, `bob`, `<name>`; never a real person, the owner included.
- **Repositories:** `<owner>/<repository>`, `acme/app`, `example/project`; never the name of a
  repository of the owner's or of an employer's, private or public.
- **Hosts and addresses:** `example.com`, `alice@example.com`, `git.example`; never a real host,
  an internal one least of all.
- **Paths:** `/home/<name>`, `C:\Users\<name>`, `~`; never a path of the machine the session runs
  on.
- **Products, projects and customers:** a made-up word, such as `Example-Corp`; never one the owner
  works for or with.

A fixture that must hold a leaky value, to test that it is refused, assembles it from fragments at
run time, so the file itself passes the check. A placeholder a fixture replaces at run time is
bracketed, `[SL]`, never `@SL@`: an `@` before a dotted word reads as an e-mail address.

## The check

SE's public check refuses what its lists hold in commits (AGENTS.md "Public safety"), and SE's
template gate checks every GitHub write's text against the same lists: a term of the checkout's
private list (`.public-check.local`, never checked in) is refused in a public repository and warned
about in a private one, the answer naming the target repository and whether it is public; where the
checkout keeps no private list, the gate warns that it cannot check against it. Neither knows a
name the lists do not hold, so the names above are the rule, and the check only its backstop.
