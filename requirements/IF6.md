---
id: IF6
title: Version control and its host
template: requirement
status: done
statement: 'SE shall keep the project in Git on GitHub:'
kind: interface
phases: [5a, '6']
facets:
  - letter: a
    name: Git
    text: commits, branches, trailers and tags. The dev branch is `main`, the default branch; releases go to the branch `release`.
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: repeated reads of GitHub are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: b
    name: Plan and progress
    text: GitHub issues hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each issue holds the design input and output of its package, with their blesses. Agents read them there, and the person reads them as a page. A repeated read of GitHub is conditional. An issue closes only after its package's pull request is merged, and no agent closes one. A pull request names its issue without a closing keyword.
    traces: [UC15]
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: repeated reads of GitHub are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: c
    name: Repository
    text: results and permanent documentation go into the repository, which stands on its own without the issues. Issues may refer to the repository; the repository refers to an issue only with good reason. A decision taken in an issue is written down as a decision in the repository.
    traces: [UC2, Without an agent]
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: repeated reads of GitHub are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: d
    name: Host
    text: pull requests, releases, pages (F15.f). A project needs a GitHub remote; SE works neither offline nor with another host.
    traces: [UC7]
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: repeated reads of GitHub are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: e
    name: Layout
    text: |-
      the repository's layout and how a person works with it.
      As defined in chapter 6.1.
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: repeated reads of GitHub are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
why: The repository holds the results and the lasting documentation; GitHub issues hold the plan, its progress and the package work
traces: [UC1, UC2, UC7, UC9, UC12, UC14, UC15, every]
adds: What SE uses of Git and GitHub; plan, progress and package work in issues, lasting documentation in the repository
---
