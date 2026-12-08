---
title: "Chapter 7 method: sources"
date: 2026-12-08
---

# Chapter 7 method: sources

Online search on 8 Dec 2026, for the chapter 7 method (tests before the build). Each source with what it gave the method.

## Verification planned before the build (any engineering field)

| Source | What it gave | Link |
|---|---|---|
| NASA SE Handbook, appendix D: requirements verification matrix | Each "shall" requirement in a matrix with its verification method and level; one id per entry, with its source | [appendix D](https://www.nasa.gov/reference/appendix-d-requirements-verification-matrix) |
| NASA SP-2011-6128, Requirement assurance: a verification process | Verification matrix and verification compliance sheet, planned before the product exists | [NTRS](https://ntrs.nasa.gov/api/citations/20110014948/downloads/20110014948.pdf) |
| NASA SWE-028 Verification planning | Software verification is planned with the requirements, not after the code | [SWEHB](https://swehb.nasa.gov/spaces/7150/pages/16450576/SWE-028+-+Verification+Planning) |
| ISO/IEC/IEEE 29119-3 Test documentation | Test plan, test design, test cases, test procedures; usable with any life cycle. Templates not read (paid standard; preview only) | [ISO](https://www.iso.org/standard/79429.html), [preview](https://www.vde-verlag.de/iec-normen/preview-pdf/info_isoiecieee29119-3{ed2.0}en.pdf) |

## Order of integration

| Source | What it gave | Link |
|---|---|---|
| Pezzè and Young, Software Testing and Analysis, ch. 21 Integration | Top-down with stubs, bottom-up with drivers, sandwich; thread-based: integrate one user-visible feature at a time, best visibility, fewer stubs | [slides](https://opencourse.inf.ed.ac.uk/sites/default/files/https/opencourse.inf.ed.ac.uk/st/2023/pezzeyoung-updated-ch21-integration.pdf) |
| Walking skeleton (Cockburn) | First a tiny end-to-end path through every part, then grow it; integration risk found first | [Aalto](https://fitech101.aalto.fi/en/courses/designing-and-building-scalable-web-applications/part-1/7-walking-skeleton), [UNC COMP 523](https://comp523.cs.unc.edu/walking-skeleton/) |
| Outside-in, double-loop TDD (Freeman and Pryce, GOOS) | An outer acceptance test per feature, inner unit tests; start from the user's side with stand-ins for what is not built | [tddbook](https://leanpub.com/read/tddbook-en/leanpub-auto-classic-outside-in-tdd), [Codecademy](https://www.codecademy.com/articles/tdd-outside-in) |

## Red for the right reason

| Source | What it gave | Link |
|---|---|---|
| pytest `xfail(strict=True, raises=...)` (Ganssle) | An expected failure of a named kind; an unexpected pass fails the run | [blog](https://blog.ganssle.io/articles/2021/11/pytest-xfail.html) |

## What follows for the method
- Verification is planned before the build in every field; the matrix is the plan. Tests are its software form.
- Integration order is a choice: a walking skeleton first (top-down with stand-ins), then thread-based by end-to-end path.
- "Red for the right reason" is one tool check, with the expected failure recorded per test.
