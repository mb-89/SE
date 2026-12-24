package contracts

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// Keeps gives the faults of changed contracts against those of the last release (MSG1 D2): an old ask still meets
// assume, and a new answer or value still meets the old guarantee or invariant. Else the type needs a new major version. A
// name that only one of the two has is no change of a contract.
func Keeps(old, now Source) ([]string, error) {
	was, is, err := roots(old, now)
	if err != nil {
		return nil, err
	}
	var out []string
	check := func(part string, root cue.Value, n, field, what string, data json.RawMessage) {
		if len(data) == 0 {
			return
		}
		rule := root.LookupPath(cue.MakePath(cue.Def(part), cue.Str(n), cue.Str(field)))
		if !rule.Exists() {
			return
		}
		if err := rule.Unify(root.Context().CompileBytes(data)).Validate(); err != nil {
			out = append(out, fmt.Sprintf("%s: %s breaks %s, so the type needs a new major version: %v", n, what, field, err))
		}
	}
	for _, n := range slices.Sorted(maps.Keys(old.Contracts)) {
		o, c := old.Contracts[n], now.Contracts[n]
		if c.Kind != o.Kind {
			continue
		}
		for _, k := range o.Examples.Keys {
			e := o.Examples.Vals[k]
			check("requests", is, n, "assume", fmt.Sprintf("the released example %q", k), e.Ask)
		}
		for _, k := range c.Examples.Keys {
			e := c.Examples.Vals[k]
			check("requests", was, n, "guarantee", fmt.Sprintf("the example %q with the released contract", k), e.Answer)
			check("values", was, n, "invariant", fmt.Sprintf("the example %q with the released contract", k), e.Then)
		}
	}
	return out, nil
}

// roots compiles the sources of the two.
func roots(old, now Source) (was, is cue.Value, err error) {
	ctx := cuecontext.New()
	was, is = ctx.CompileString(old.src), ctx.CompileString(now.src)
	if was.Err() != nil {
		return was, is, fmt.Errorf("the released contracts: %w", was.Err())
	}
	return was, is, is.Err()
}
