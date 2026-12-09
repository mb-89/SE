package app

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
)

// installedRegistry holds the components of the installation (C41 registry/, component/1): one manifest each.
//
//go:embed registry/*.toml
var installedRegistry embed.FS

const (
	registryDir     = "registry" // the project's own components, next to the installed ones (E4)
	componentFormat = "component/1"
)

// component is one manifest of the registry (E4): name, kind (step or tool), group, help, inputs, outputs and
// needs. Project is true for a component of the project's registry/.
type component struct {
	Name, Kind, Group, Help string
	Inputs, Outputs, Needs  []string
	Project                 bool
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

// parseComponent reads one manifest (component/1): `key = "text"` or `key = ["text", ...]` lines, # comments.
func parseComponent(p string, b []byte) (component, error) {
	var c component
	format := ""
	for i, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		bad := api.Unreadable{Path: p, Format: componentFormat, Cause: fmt.Sprintf("line %d: %q", i+1, l)}
		if !ok {
			return c, bad
		}
		if list := map[string]*[]string{"inputs": &c.Inputs, "outputs": &c.Outputs, "needs": &c.Needs}[k]; list != nil {
			if json.Unmarshal([]byte(v), list) != nil {
				return c, bad
			}
			continue
		}
		text, err := strconv.Unquote(v)
		if err != nil {
			return c, bad
		}
		if field := map[string]*string{"format": &format, "name": &c.Name, "kind": &c.Kind, "group": &c.Group, "help": &c.Help}[k]; field != nil {
			*field = text
		}
	}
	if err := api.Format(p, format, componentFormat); err != nil {
		return c, err
	}
	if c.Name == "" || c.Kind != "tool" && c.Kind != "step" {
		return c, api.Unreadable{Path: p, Format: componentFormat, Cause: "no name, or a kind that is not tool or step"}
	}
	return c, nil
}
