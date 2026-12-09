package app

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/state"
)

// installedRegistry holds the components of the installation (C41 registry/, component/1): one manifest each.
//
//go:embed registry/*.toml
var installedRegistry embed.FS

const (
	registryDir     = "registry" // the project's own components, next to the installed ones (E4)
	componentFormat = "component/1"
)

// component is one manifest of the registry (E4): name, kind (step or tool), group, help, inputs, outputs, needs
// and the hand commands a tool replaces (C28 use 6). Project is true for a component of the project's registry/.
type component struct {
	Name, Kind, Group, Help          string
	Inputs, Outputs, Needs, Replaces []string
	Project                          bool
}

// registry gives the tools of the registry, sorted by name: the installed components, then the project's own
// (registry/*.toml) that do not reuse an installed name. A project manifest SE cannot read is left out and named
// in skipped.
func registry(x sio.IO) (tools []component, skipped []string) {
	names, _ := fs.Glob(installedRegistry, "registry/*.toml")
	for _, n := range names {
		b, _ := installedRegistry.ReadFile(n)
		c, err := parseComponent(n, b)
		if err == nil { // TestRegistry reads every installed manifest
			tools = append(tools, c)
		}
	}
	own, err := x.Files.List(registryDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		skipped = append(skipped, registryDir+"/ ("+err.Error()+")")
	}
	for _, n := range own {
		p := registryDir + "/" + n
		if path.Ext(n) != ".toml" {
			continue
		}
		b, err := x.Files.Read(p)
		var c component
		if err == nil {
			c, err = parseComponent(p, b)
		}
		switch {
		case err != nil:
			skipped = append(skipped, p+" ("+err.Error()+")")
		case !slices.ContainsFunc(tools, func(t component) bool { return t.Name == c.Name }):
			c.Project = true
			tools = append(tools, c)
		}
	}
	tools = slices.DeleteFunc(tools, func(c component) bool { return c.Kind != "tool" })
	slices.SortFunc(tools, func(a, b component) int { return strings.Compare(a.Name, b.Name) })
	return tools, skipped
}

// parseComponent reads one manifest (component/1): TOML 1.0, read by the reader of se.toml (C28 use 5, CR-8 H5).
func parseComponent(p string, b []byte) (component, error) {
	var c component
	keys, err := state.TOML(b)
	if err != nil {
		return c, api.Unreadable{Path: p, Format: componentFormat, Cause: err.Error()}
	}
	str := func(k string) string { s, _ := keys[k].(string); return s }
	lists := []*[]string{&c.Inputs, &c.Outputs, &c.Needs, &c.Replaces}
	for i, k := range []string{"inputs", "outputs", "needs", "replaces"} {
		v, ok := keys[k]
		if !ok {
			continue
		}
		items, ok := v.([]any)
		*lists[i] = []string{}
		for _, e := range items {
			s, isText := e.(string)
			ok = ok && isText
			*lists[i] = append(*lists[i], s)
		}
		if !ok {
			return c, api.Unreadable{Path: p, Format: componentFormat, Cause: k + ": no array of strings"}
		}
	}
	c.Name, c.Kind, c.Group, c.Help = str("name"), str("kind"), str("group"), str("help")
	if err := api.Format(p, str("format"), componentFormat); err != nil {
		return c, err
	}
	if c.Name == "" || c.Kind != "tool" && c.Kind != "step" {
		return c, api.Unreadable{Path: p, Format: componentFormat, Cause: "no name, or a kind that is not tool or step"}
	}
	return c, nil
}

// replacedCall is the call E4.replaced: each hand command a tool of the registry replaces, as its words, with the
// tool's step id (its name) and the command to use instead (C28 use 6). The guard reads it (C29).
func replacedCall(x sio.IO, _ json.RawMessage) (any, error) {
	type entry struct {
		Words []string `json:"words"`
		ID    string   `json:"id"`
		Tool  string   `json:"tool"`
	}
	var out []entry
	tools, _ := registry(x)
	for _, c := range tools {
		for _, r := range c.Replaces {
			if w := strings.Fields(r); len(w) > 0 {
				out = append(out, entry{w, c.Name, "se " + c.Name})
			}
		}
	}
	return out, nil
}
