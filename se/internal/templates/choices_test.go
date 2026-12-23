package templates

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

// F44.e: a template lists the values of a field, also of one in a list, of one below another, and of one that a child narrows.
func TestChoicesOfAField(t *testing.T) {
	set, found := Load(fstest.MapFS{"a.cue": {Data: []byte(`package templates

#Base: {
	// Where it is.
	state: "draft" | "review" | *"draft"
	kind!: "a" | "b" | "c"
	open?: bool
	text!: string & !=""
	n?: int
	tags?: [...string]
	guides?: [...("go" | "work agent")]
	at?: {side!: "left" | "right"}
}

#Child: {
	@extends(Base)
	kind: "b" | "c"
	open: true
}
`)}})
	if len(found) > 0 {
		t.Fatal(found)
	}
	for ask, want := range map[string]string{
		"Base state":   "[draft review] bool=false list=false Where it is.",
		"Base kind":    "[a b c] bool=false list=false ",
		"Child kind":   "[b c] bool=false list=false ",
		"Base open":    "[true false] bool=true list=false ",
		"Base guides":  "[go work agent] bool=false list=true ",
		"Base at.side": "[left right] bool=false list=false ",
		"Base text":    "", "Base n": "", "Base tags": "", "Base at": "", "Base ghost": "", "Base ghost.x": "", "Base ": "",
	} {
		name, p, _ := strings.Cut(ask, " ")
		var path []string
		if p != "" {
			path = strings.Split(p, ".")
		}
		got := ""
		if c, ok := ChoicesOf(set.Get(name).Value, path); ok {
			got = fmt.Sprintf("%v bool=%v list=%v %s", c.Values, c.Bool, c.List, c.Doc)
		}
		if got != want {
			t.Errorf("%s: %q; want %q", ask, got, want)
		}
	}
}
