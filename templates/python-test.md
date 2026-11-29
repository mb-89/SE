---
# A Python test file: tests/test_<name>.py, which pytest collects. `se template scaffold`
# (python-test) writes one with its marker, its docstring and a test that calls its code
# in-process, and SE's hook refuses a new test file written without them; a test file that stood
# before the template carries no marker and is not claimed (applies.new). components/template's
# package doc owns this note's format.
name: python-test
version: 1.0.0
kind: code
reader: fleet
says: "A Python test file: its template marker, its docstring naming what it holds, and a test that calls its code in-process."
tags: ["code", "python", "test"]
applies:
  actions: ["file.write"]
  paths: ["tests/test_*.py", "tests/**/test_*.py"]
  new: file
  marker_pattern: "# se:template [\\w.-]+/python-test \\d+\\.\\d+\\.\\d+"
adapter:
  lines:
    - pattern: "# se:template [\\w.-]+/python-test 1\\.\\d+\\.\\d+"
      first: true
      says: "the template marker: the first line is `# se:template se/python-test <version>`, the template and version it derives from"
    - pattern: "\"\"\"\\S.*"
      says: "the docstring: the file opens with a docstring that names what its tests hold"
    - pattern: "def test_\\w+\\(.*"
      says: "a test: one function `def test_<what it holds>(...)`, which pytest collects"
---

## {{name}}.py

````python
# se:template {{template}} {{version}}
"""{{says}}

Slot: say here what the tests hold and the code they call. A test starts no process: it calls the
code under test in-process (the guidance note tests-spawn-no-processes).
"""

from __future__ import annotations


def test_it_holds_what_the_docstring_says() -> None:
    """Slot: the first test of the file's own code."""
    assert "{{name}}"
````
