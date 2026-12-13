package main

import (
	"fmt"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// quack5 checks the same items against the CUE form of three quack5 front matter schemas.
func quack5() {
	fmt.Println("\n== quack5 schemas in CUE")
	ctx := cuecontext.New()
	m := loadDir(ctx, "quack5")
	for _, c := range []struct{ tmpl, src string }{
		{"#Failure", "---\nkind: failure\nlevel: error\nremedies: [Run it again.]\n---\n"},
		{"#Failure", "---\nkind: failure\nlevel: severe\nremedies: []\nwatch: {pattern: x, quiet: -1}\nowner: me\n---\n"},
		{"#DesignOutput", "---\nkind: design_output\nrefines: [spec/design_input/a]\n---\n"},
		{"#DesignOutput", "---\nkind: design_input\nrefines: spec/design_input/a\n---\n"},
		{"#DesignInput", "---\n---\n"},
	} {
		fs := checkItemWalk(ctx, m.LookupPath(cue.ParsePath(c.tmpl)), "q.md", []byte(c.src))
		fmt.Printf("%s: %d findings\n", c.tmpl, len(fs))
		for _, x := range fs {
			fmt.Printf("  line %d %s [%s] expected %s\n", x.Line, x.Path, x.Kind, x.Expectation)
		}
	}
	// Attributes carry quack5's x-link: SE reads them, CUE ignores them in unification.
	a := m.LookupPath(cue.MakePath(cue.Def("#DesignOutput"), cue.Str("refines").Optional())).Attribute("link")
	fmt.Println("refines has @link:", a.Err() == nil)
}
