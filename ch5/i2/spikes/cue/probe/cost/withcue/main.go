// Command withcue is the cost probe: an SE command that loads a template and checks one YAML front matter.
package main

import (
	"fmt"
	"os"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/encoding/yaml"
)

func main() {
	ctx := cuecontext.New()
	t := ctx.CompileString(`#Item: {id: =~"^[A-Z]+[0-9]+$", title: string}`).LookupPath(cue.ParsePath("#Item"))
	f, err := yaml.Extract("x.yaml", []byte("id: F43\ntitle: t\n"))
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stdout, t.Unify(ctx.BuildFile(f)).Validate(cue.Concrete(true)))
}
