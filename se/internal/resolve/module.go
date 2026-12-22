package resolve

import (
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"go.yaml.in/yaml/v3"

	"se/internal/msg"
)

// The rules of a manifest are one CUE definition, #Module in manifest.cue (MSG1.5, DEC-U57). Only the manifest that a
// project brings is checked while SE runs. A test holds those built into SE to #Module, so a start of SE pays nothing.

//go:embed manifest.cue
var moduleCUE string

const (
	// IDManifest is the refusal of a manifest that breaks a rule of #Module.
	IDManifest = "resolve.manifest"
	// noRemedy is the remedy of a rule with no @remedy.
	noRemedy = "correct the field as #Module defines it"
)

// Checker checks manifests against #Module. It compiles #Module at the first one, so whoever reads many keeps one. It is
// safe for use by several goroutines.
type Checker struct {
	mu     sync.Mutex
	ctx    *cue.Context // nil before the first manifest
	module cue.Value
	params *Compiler
}

// NewChecker gives a checker that compiled nothing yet.
func NewChecker() *Checker { return &Checker{} }

// Parse reads one manifest and checks it. path is the file's path in the repository; it names the file in a refusal.
func Parse(path string, data []byte) (*Manifest, error) { return NewChecker().Parse(path, data) }

// Parse is Parse with the #Module that c compiled.
func (c *Checker) Parse(path string, data []byte) (*Manifest, error) {
	m, err := decode(path, data)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx == nil {
		ctx := cuecontext.New()
		v := ctx.CompileString(moduleCUE + "\n#MessageType: \"" + strings.Join(msg.Types(), `" | "`) + "\"\n")
		if err := v.Err(); err != nil {
			return nil, fmt.Errorf("se/internal/resolve/manifest.cue does not compile: %w", err)
		}
		c.ctx, c.module, c.params = ctx, v.LookupPath(cue.MakePath(cue.Def("#Module"))), NewCompiler()
	}
	var found []broken
	v := c.module.Unify(c.ctx.Encode(written(data, m)))
	if err := v.Validate(cue.Concrete(true)); err != nil {
		found = faults(v, err)
	}
	for i, p := range m.Parameters {
		if _, err := c.params.Compile(p.Schema); err != nil {
			field := fmt.Sprintf("parameters[%d].schema", i)
			if slices.ContainsFunc(found, func(f broken) bool { return f.field == field }) {
				continue // it is not there
			}
			id, bad := IDParamSchema, (*SchemaError)(nil)
			if errors.As(err, &bad) {
				id = bad.ID
			}
			found = append(found, broken{id: id, field: field, cause: err.Error(), remedy: remedyAt(v, []string{"parameters", strconv.Itoa(i), "schema"})})
		}
	}
	if len(found) > 0 {
		return nil, refuse(path, found)
	}
	return m, nil
}

// broken is a rule that a field of a manifest breaks. id is the ID of a rule that has its own, or "".
type broken struct{ id, field, cause, remedy string }

// refuse gives the refusal of the file at path with every fault, and each remedy once.
func refuse(path string, found []broken) error {
	id, causes, fixes := "", []string(nil), []string(nil)
	for _, f := range found {
		if id == "" {
			id = f.id
		}
		causes = append(causes, f.field+": "+f.cause)
		if !slices.Contains(fixes, f.remedy) {
			fixes = append(fixes, f.remedy)
		}
	}
	if id == "" {
		id = IDManifest
	}
	return &msg.Refusal{ID: id, Cause: path + ": " + strings.Join(causes, "; "), Expectation: expectation,
		Remedy: strings.Join(fixes, "; ") + " (see " + example + ")"}
}

// written gives the manifest for CUE: each field that the file has, with the value that m has for it. So YAML decides
// what a text, a number and a truth value is, and a field that is not there is missing.
func written(data []byte, m *Manifest) any {
	var file, bound any
	_ = yaml.Unmarshal(data, &file) // decode read it
	if b, err := yaml.Marshal(m); err == nil {
		_ = yaml.Unmarshal(b, &bound)
	}
	return only(bound, file)
}

// only gives bound without the fields that file does not have.
func only(bound, file any) any {
	switch x := bound.(type) {
	case map[string]any:
		in, ok := file.(map[string]any)
		if keyed, other := file.(map[any]any); other { // a key that is no text
			in, ok = map[string]any{}, true
			for k, v := range keyed {
				in[fmt.Sprint(k)] = v
			}
		}
		if !ok {
			return bound
		}
		out := map[string]any{}
		for k, v := range x {
			if f, there := in[k]; there {
				out[k] = only(v, f)
			}
		}
		return out
	case []any:
		in, ok := file.([]any)
		if !ok || len(in) != len(x) {
			return bound
		}
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = only(v, in[i])
		}
		return out
	case int:
		if f, ok := file.(float64); ok {
			return f // yaml writes the number 1.0 as 1
		}
	}
	return bound
}

// faults gives one fault per field that breaks a rule of #Module, in the order CUE gives them. CUE gives a value that is
// none of the alternatives of a field as one error per alternative; that is one fault.
func faults(v cue.Value, err error) []broken {
	var order []string
	paths, all := map[string][]string{}, map[string][]cueerrors.Error{}
	for _, e := range cueerrors.Errors(err) {
		p := slices.DeleteFunc(slices.Clone(e.Path()), func(s string) bool { return strings.HasPrefix(s, "#") })
		name := fieldName(p)
		if all[name] == nil {
			order, paths[name] = append(order, name), p
		}
		all[name] = append(all[name], e)
	}
	var out []broken
	for _, name := range order {
		out = append(out, broken{field: name, cause: cause(all[name]), remedy: remedyAt(v, paths[name])})
	}
	return out
}

// cause gives the cause of the errors of one field: a value that is none of the alternatives as one sentence, else each
// message once.
func cause(es []cueerrors.Error) string {
	var alts, texts []string
	given := ""
	for _, e := range es {
		format, args := e.Msg()
		if format == "conflicting values %s and %s" && len(args) == 2 {
			alts, given = append(alts, fmt.Sprint(args[0])), fmt.Sprint(args[1])
		}
		if t := fmt.Sprintf(format, args...); !strings.Contains(t, "errors in empty disjunction") && !slices.Contains(texts, t) {
			texts = append(texts, t)
		}
	}
	if len(alts) > 1 && len(alts) == len(texts) {
		return given + " is not one of " + strings.Join(alts, ", ")
	}
	return strings.Join(texts, "; ")
}

// fieldName writes a path as the field of a manifest: commands[0].purpose.
func fieldName(p []string) string {
	var b strings.Builder
	for _, s := range p {
		if _, err := strconv.Atoi(s); err == nil {
			b.WriteString("[" + s + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteString(".")
		}
		b.WriteString(strings.Trim(s, `"`))
	}
	if b.Len() == 0 {
		return "the file"
	}
	return b.String()
}

// remedyAt gives the @remedy of the nearest field on the path p that has one.
func remedyAt(v cue.Value, p []string) string {
	for n := len(p); n > 0; n-- {
		var sels []cue.Selector
		for _, s := range p[:n] {
			if i, err := strconv.Atoi(s); err == nil {
				sels = append(sels, cue.Index(i))
			} else {
				sels = append(sels, cue.Str(strings.Trim(s, `"`)))
			}
		}
		f := v.LookupPath(cue.MakePath(sels...))
		if !f.Exists() {
			f = v.LookupPath(cue.MakePath(append(sels[:len(sels)-1], sels[len(sels)-1].Optional())...))
		}
		if a := f.Attribute("remedy"); a.Err() == nil {
			if r, err := a.String(0); err == nil && r != "" {
				return r
			}
		}
	}
	return noRemedy
}
