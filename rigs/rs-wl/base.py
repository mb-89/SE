B={
"stories/s1.md":"---\nkind: story\nid: Story 1\ntitle: ask a colleague\ntraces: [Trust]\n---\n\nThe person types `se share`.\n",
"use-cases/uc1.md":"---\nkind: use-case\nid: UC1\ntitle: Share a form\ntraces: [Story 1]\n---\n\nSend it.\n",
"requirements/F1.md":"---\nid: F1\ntitle: Colleagues\ntemplate: requirement\nstatus: done\nkind: requirement\nstatement: 'The tool shall:'\nfacets:\n  - letter: a\n    name: Fill in\n    text: a colleague fills in a form.\n  - letter: b\n    name: Read\n    text: a colleague reads the work.\ntraces: [UC1]\n---\n",
"plan/packages.yaml":"groups:\n  G1:\n    packages:\n      G1.1: {title: Save in place, do: Save the answers., serves: [F1.a], where: [src/save/]}\n",
"src/save/save.go":"// Package save keeps the answers.\npackage save\n\n// Keep writes the answers of the form.\nfunc Keep() { write(theAnswers, intoTheForm) }\n",
"src/save/s_test.go":"package save\n\n// serves: F1.a\nfunc TestKeep(t *testing.T) {}\n",
"src/read_test.go":"package src\n\n// serves: F1.b\nfunc TestRead(t *testing.T) {}\n",
"src/read.go":"package src\n\nfunc Read() { readTheWork(ofTheColleague) }\n",
"mod/a/module.yaml":"element: a\ntitle: Pages\ncommands:\n  - {name: share, purpose: send a form to a colleague}\n",
}
