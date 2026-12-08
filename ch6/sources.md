---
title: "Chapter 6 method: sources"
date: 2026-12-08
---

# Chapter 6 method: sources

Online search on 8 Dec 2026, for the chapter 6 method (design). Each source with what it gave the method.

## What a design description holds (any engineering field)

| Source | What it gave | Link |
|---|---|---|
| ISO/IEC/IEEE 15288:2023, 6.4.5 Design definition | After architecture definition: design characteristics and design enablers for each system element; assess how each element is obtained (make, buy, reuse) | [INCOSE IS2015 slides](https://www.incose.org/wp-content/uploads/legacy/presentation/IS2015-pdf/5-2-2.pdf), [15288:2023 preview](https://cdn.standards.iteh.ai/samples/81702/5bd543dddf94457488c8cd8871897567/ISO-IEC-IEEE-15288-2023.pdf) |
| Pahl & Beitz, Engineering Design, 3rd ed. (2007), embodiment design | The definitive layout, checked for function, strength and spatial fit; the end of embodiment design is the last cheap point to judge viability | [lecture example](https://www.staff.city.ac.uk/~ra600/ME2105/Lectures/Example%20of%20Embodyment%20design.pdf), [Springer](https://link.springer.com/9781846283185) |
| NASA SE Handbook (SP-2016-6105 Rev 2), NPR 7123.1 | Preliminary design gives the design-to baseline, final design the build-to baseline; review criteria in NPR 7123.1 appendix G; interface control documents | [handbook](https://www.nasa.gov/sites/default/files/atoms/files/nasa_systems_engineering_handbook_0.pdf), [NPR 7123.1D](https://explorers.larc.nasa.gov/APSMEX25/SMEX/pdf_files/NASA02_NPR_7123_1D.pdf) |
| IEEE 1016-2009 Software design descriptions | Any medium; views: context, composition, information, interface, interaction, state dynamics, algorithm, resource. Status (active or inactive) differs between sources | [Wikipedia](https://en.wikipedia.org/wiki/Software_design_description), [text](https://seng.cankaya.edu.tr/wp-content/uploads/sites/53/2024/09/IEEE-SDD-1016-2009.pdf) |
| Model-based design (MathWorks) | The algorithm runs against a plant model (model in the loop) until it meets the requirements; then code for the target | [blog](https://blogs.mathworks.com/engineering/?p=91), [paper](https://au.mathworks.com/content/dam/mathworks/tag-team/Objects/s/53246-comvec-08-vvnt-with-mbd.pdf) |

## Does software do it (target Python)

| Source | What it gave | Link |
|---|---|---|
| Design docs at Google (Ubl) | Context and scope, goals and non-goals, design, alternatives considered, cross-cutting concerns; a doc that is only an implementation manual is not needed | [Industrial Empathy](https://www.industrialempathy.com/posts/design-docs-at-google/) |
| Design-first APIs | Users review the contract before the build; a mock tries it out; an API made after the build mirrors its inside. Risks: drift (contract tests), contracts made before the uses are known | [Stoplight](https://stoplight.io/openapi/design), [InfoQ](https://www.infoq.com/articles/design-first-API-development/), [Gravitee](https://www.gravitee.io/api-design-first.html) |
| Spec-driven development for agents | Kiro: requirements.md, design.md, tasks.md; GitHub Spec Kit: spec, plan, tasks. A claimed study with no defect reduction is not confirmed from a primary source | [Kiro](https://kiro.dev/blog/from-chat-to-specs-deep-dive/), [Spec Kit](https://github.github.com/spec-kit/) |
| McConnell, Code Complete 2nd ed., ch. 9 | Pseudocode first: design a routine in plain language, try approaches, review without code. Critique: in an expressive language, code is as cheap a medium | [O'Reilly](https://www.oreilly.com/library/view/code-complete-2nd/0735619670/ch09.html), [Coding Horror](https://blog.codinghorror.com/pseudocode-or-code/) |
| Up-front design against emergent design | No strong study either way; the consensus is just enough design up front | [Waletzky](https://agileconnection.com/presentation/balancing-emergent-design-big-design-front), [Edinburgh](https://opencourse.inf.ed.ac.uk/sites/default/files/https/opencourse.inf.ed.ac.uk/inf2-sepp/2024/lecture12part2designplandrivenvsagile_1.pdf), [2007 experiment](https://scitepress.org/PublishedPapers/2007/25862/pdf/index.html) |

## What follows for the method
- Chapter 6 is design definition: after architecture, before the build.
- The hard design work (an algorithm, a control loop, state and recovery) is done here, in a cheaper medium; chapter 8 builds in the target medium.
- Just enough: a full design only where a decision is expensive to change after the build; a thin design otherwise.
- With a Python target the medium saves little; the gain is the interface from the user's side, the review before the build, and one implementer per element.
