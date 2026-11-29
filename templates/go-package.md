---
# A Go package of a module's components: its first file in a folder of its own, with its package
# doc, and its test. `se template scaffold` (go-package) writes both with their marker, and SE's
# hook refuses the first Go file of a new folder written without it; a folder that held Go files
# before the template is not claimed (applies.new), and the package's later files are its own.
# A module of its own is a go-module. components/template's package doc owns this note's format.
name: go-package
version: 1.0.0
kind: code
reader: fleet
says: "A Go package under components/: its file with the package doc, its test, and slots for its own content."
tags: ["code", "go"]
applies:
  actions: ["file.write"]
  paths: ["components/**/*.go"]
  new: folder
  marker_pattern: "// se:template [\\w.-]+/go-package \\d+\\.\\d+\\.\\d+"
adapter:
  lines:
    - pattern: "// se:template [\\w.-]+/go-package 1\\.\\d+\\.\\d+"
      first: true
      says: "the template marker: the first line is `// se:template se/go-package <version>`, the template and version it derives from"
    - pattern: "package \\w+"
      says: "the package clause: `package <name>`, the package the file belongs to"
---

## {{package}}.go

````go
// se:template {{template}} {{version}}

// Package {{package}}: {{says}}
//
// Slot: say here what the package offers and who calls it.
package {{package}}

// Name is the package's name. Slot: its own code.
func Name() string {
	return "{{name}}"
}
````

## {{package}}_test.go

````go
// se:template {{template}} {{version}}

package {{package}}

import "testing"

// Slot: the tests of the package's own code.
func TestNameIsThePackagesName(t *testing.T) {
	if Name() != "{{name}}" {
		t.Fatalf("Name() is %q", Name())
	}
}
````
