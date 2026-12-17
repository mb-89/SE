---
id: SET1.3
title: "SE templates: modules on remotes"
group: SET1
kind: feature
serves: [R2, R10, DEC-U88]
in: [SET1.1, MOD1.2]
where: [se/internal/sedoc/, se/std/, se/internal/sedoc/testdata/company/]
estimate_min: 240
---
# SET1.3 SE templates: modules on remotes

Outcome: SE loads `se-std` and a company's module from known remotes and from `se.yaml`. A company's new template
renders, a company template that tightens an `se-std` template applies, a contradicting one fails with cause and
remedy, and code from a module the person has not trusted does not load.

Bottom line: one Git repository is one module, with a `module.yaml` that lists its data parts (templates, widgets,
styles) and its code parts (adapters). The template registry loads data parts from any known remote, and code parts
only from a trusted module, pinned by version and content hash. CUE unification gives "tighten, never contradict".
Instances pin `template@version`. Two points need a decision: the name `se-std`, and where trust is recorded.

## For the person

1. **What you get:** a company keeps one repository of its own templates. SE finds it from the remotes in
   `se.yaml`, and its templates work like SE's own.
2. **The name `se-std` (decision P1).** The report proposes it ("the standard set every project gets", like Go's
   `std`). Confirm it, or give another; modules refer to it once they exist.
3. **Trust (decision P2).** A code part runs only after you trust its module, as with an install. My proposal: you
   trust a module version with `se trust <module>@<version>`. SE records the version and the content hash in
   `se.yaml` under the module's entry (MOD1 D7: one entry per module). A changed hash makes the trust lapse.
   Rejected: trust in the machine's state folder: the project would not say what it runs.
4. **No code part in this package runs yet.** SET1.3 proves only that untrusted code does not load. Running a
   company adapter as a subprocess comes with the ALM tool adapter (step 11).
5. **Order:** this uses MOD1's `components` and module entries. It needs MOD1.2 (the resolver) for module discovery
   and MOD1.13 for the `config:` of an entry.

## What the package does

SET1.1 embeds `se-std`. This package finds modules instead. The template registry reads the `components` of
`se.yaml` (MOD1 D4) and, for each, the module's folder from its remote: a Git repository checked out at a tag, or a
local folder in development. It reads the module's `module.yaml` (MOD1 D14), which gets a `templates:` section with
the module's data and code parts. Data parts are loaded into CUE through `load.Config.FS`. Code parts are loaded
only when the module's entry in `se.yaml` carries a trust record whose version and hash match.

A template is named `<module>/<path>@<version>`. A company module may add new templates under its own name, with or
without an `se-std` ancestor. A company template that tightens an `se-std` template imports it and unifies with it;
CUE refuses any contradiction at load.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | A module is a Git repository with `module.yaml` (MOD1 D14) and a `templates:` section: `data: [<CUE package paths>]`, `code: [{name, kind: adapter, program}]`. | One repository, one module (handover decision 13); one manifest per module (MOD1). | A second manifest file for templates. |
| M2 | Discovery uses MOD1's `components` list only. A remote is the module's Git address and tag; `dev: true` takes a local folder. | MOD1 D4: `components` is the only module list. | A scan of a Git organization: a hidden list. |
| M3 | Data parts load through CUE's `load.Config.FS` over the checked-out tree. No OCI registry. | The report's first slice; CUE modules expect OCI, which SE does not run. | OCI now: a registry per remote for no deep dependency yet. |
| M4 | A template's version is its module's Git tag. An instance pins `<module>/<path>@<version>`. Loading a newer minor version checks that every example of the older version still passes. | R10; the report's minor-version check. | A version field per template: a second source. |
| M5 | Tightening: the company template imports the `se-std` template and unifies with it. A contradiction fails at load with `doc.template.conflict`. It names the two files, the field and both values, with the remedy "make the company rule a tightening, or give the template its own name". | CUE unification; the person: tighten, never contradict. | Precedence rules. |
| M6 | Trust: `se trust <module>@<version>` writes `trust: {version, hash}` into the module's entry in `se.yaml`. The hash is SHA-256 over the module tree at that tag. Code parts load only when both match. A mismatch gives `doc.code.untrusted` with the remedy `se trust <module>@<version>`. | DEC-U6: a setting the person makes; the project says what it runs. Decision P2. | Trust in the machine state; trust by module name without a hash. |
| M7 | The trust command is a person's act (PS3.5 reserved acts): an agent cannot call it. | Only the person trusts code (handover decision 14). | An agent tool for trust. |
| M8 | The test company module lives in `se/internal/sedoc/testdata/company/`, a Git repository made by the test in a temporary folder. | Tests run in memory and on local files; no network. | A real remote repository. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Modules | the person | `se.yaml` `components: {<module>: {version, dev, trust}}` | - | - |
| Module manifest | a module brings | `module.yaml` `templates: {data, code}` | - | - |
| Trust | the person only | CLI `se trust <module>@<version>` (a reserved act) | `doc/trust` {module, version} | {hash}, or a refusal |
| Use a template | an agent; a person | `doc/create` with `template: <module>/<path>@<version>` (SET1.1) | as SET1.1 | as SET1.1; `doc.template.conflict`, `doc.code.untrusted` |

## Tests

- T1 `TestCompanyNewTemplate` (card): a company module adds `acme/risk` with no `se-std` ancestor; an instance of it
  is created and rendered.
- T2 `TestCompanyTightens` (card): `acme/pugh` tightens `se-std/pugh` (weights 1 to 3 only); a weight of 4 is
  refused for `acme/pugh` and accepted for `se-std/pugh`.
- T3 `TestCompanyContradicts` (card): a company template that sets a field `se-std` fixes to another value fails at
  load with `doc.template.conflict`, its cause and remedy.
- T4 `TestUntrustedCodeNotLoaded` (card): a module with an adapter code part and no trust record: data loads, the
  adapter does not, and the answer is `doc.code.untrusted` with its remedy.
- T5 `TestTrustLapsesOnChange`: after a trusted module's tree changes at the same tag, the hash differs and the code
  does not load.
- T6 `TestMinorVersionAcceptsOld`: version 1.1.0 of a template that rejects an example of 1.0.0 fails the check.
- T7 `TestOnlyComponentsLoad`: an installed module that `components` does not name is never loaded.

## Open

- P1: the name `se-std`. → mb-89/SE#2744
- P2: trust recorded in `se.yaml` under the module's entry. → mb-89/SE#2744
- The trust command is a reserved act; PS3.5 owns reserved acts. → mb-89/SE#2512
- Depends on MOD1.2 and MOD1.13 (from MOD1-cards.md). → mb-89/SE#2678
