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
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: the dispatcher''s repeated reads are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: b
    name: Plan and progress
    text: GitHub issues hold the plan and its progress. There is one issue per work package, with links to what it waits for and a label for its state. Its design, its output and each yes stand on the issue, in a form that agents read and the cockpit shows. Agents change an issue only through se-flow, which checks each write. se-flow reads GitHub with conditional requests into a saved copy that all sessions of a machine share. An answer that the person gives without a connection waits in the cockpit and goes out later. Only se-flow closes an issue, once the dev branch has its work; a pull request names its issue without a closing keyword.
    traces: [UC15]
    verification:
      methods: [test, inspection]
      pass: 'Test: a write that the template does not allow is refused and names each gap. Test: a second read of an unchanged list costs no request of GitHub''s limit. Test: an answer given offline is sent once. Test: an issue closes only after its work is in the dev branch'
  - letter: c
    name: Repository
    text: results and permanent documentation go into the repository, which stands on its own without the issues. Issues may refer to the repository; the repository refers to an issue only with good reason. A decision taken in an issue is written down as a decision in the repository.
    traces: [UC2, Without an agent]
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: the dispatcher''s repeated reads are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: d
    name: Host
    text: pull requests, releases, pages (F15.f). A project needs a GitHub remote; SE works neither offline nor with another host.
    traces: [UC7]
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: the dispatcher''s repeated reads are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
  - letter: e
    name: Layout
    text: |-
      the repository's layout and how a person works with it.
      As defined in chapter 6.1.
    verification:
      methods: [test, inspection]
      pass: 'Test per facet against the Git and GitHub fakes. Test once against GitHub. Test: the dispatcher''s repeated reads are conditional (ETag). Inspection: the repository''s documentation reads without the issues. Test: an issue closes only after its package''s pull request is merged'
why: The repository holds the results and the lasting documentation; GitHub issues hold the plan, its progress and the package work
traces: [UC1, UC2, UC7, UC9, UC12, UC14, UC15, every]
adds: What SE uses of Git and GitHub; plan, progress and package work in issues, lasting documentation in the repository
---
