package start

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"se/components/template"
)

// `se component add <name>`: scaffold an ad hoc component (docs/go-core.md "Scripts are ad hoc,
// components are long-term"), ported from scripts/se_component.py (components/ports.toml).
//
// An ad hoc component is a Python component over NATS under the ignored `.se/components/`, so it is
// never tracked. AddComponent writes its `component.toml` and `__init__.py` from SE's code template
// python-component, makes its empty `guidance/` folder, the place of its own guidance notes
// (adhocGuidance, docs/guidance.md "Notes in folders"), places it in the ad hoc wiring overlay
// `.se/wiring.toml` the core reads after `wiring.toml`, and says the one step left: restart the core, which picks it up. What keeps being
// used is promoted to a tracked component under `components/` (retro.py collect names the
// candidates).

// AdhocTemplate is the code template the scaffold renders, SE's own (templates/python-component.md).
const AdhocTemplate = "python-component"

var adhocName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// AdhocCommand is the placement command of an ad hoc component: SE's Python runner
// (se_components.py) puts kern's SDK on the path and runs its process, as the tracked components'
// wiring does for SE's own.
var AdhocCommand = []string{"uv", "run", "--no-project", "--python", ">=3.11", "python", "scripts/se_components.py", "run-adhoc"}

// adhocComponents and adhocOverlay are where ad hoc components live and the overlay wiring that
// places them, relative to the checkout; `.se/` is git-ignored.
var (
	adhocComponents = filepath.Join(".se", "components")
	adhocOverlay    = filepath.Join(".se", "wiring.toml")
)

// adhocGuidance is the component's own guidance tree, empty at first: its notes go there, never in
// a prose file.
const adhocGuidance = "guidance"

// instanceBlock is the overlay wiring's instance for the ad hoc component: placed in its own process.
func instanceBlock(name string) string {
	words := make([]string, 0, len(AdhocCommand)+1)
	for _, w := range append(append([]string(nil), AdhocCommand...), name) {
		words = append(words, fmt.Sprintf("%q", w))
	}
	return fmt.Sprintf("[instances.%q]\ncomponent = %q\ncommand = [%s]\n", name, name, strings.Join(words, ", "))
}

// AddComponent scaffolds the ad hoc component name in the checkout root from the code template of
// SE's checkout se, and answers the lines to print.
func AddComponent(ctx context.Context, se, root, name string) ([]string, error) {
	if !adhocName.MatchString(name) {
		return nil, fmt.Errorf("%q is no component name: lower-case letters, digits and dashes, a letter first", name)
	}
	folder := filepath.Join(root, adhocComponents, name)
	if _, err := os.Lstat(folder); err == nil {
		return nil, fmt.Errorf("%s already exists: an ad hoc component %s is already here", folder, name)
	}
	overlay := filepath.Join(root, adhocOverlay)
	text, err := os.ReadFile(overlay)
	exists := err == nil
	if exists && regexp.MustCompile(`(?m)^\[instances\."?`+regexp.QuoteMeta(name)+`"?\]`).Match(text) {
		return nil, fmt.Errorf("%s already places an instance %s", overlay, name)
	}
	relative := filepath.ToSlash(filepath.Join(adhocComponents, name))
	made, err := template.ScaffoldOwn(ctx, se, template.ScaffoldRequest{Template: AdhocTemplate, Path: relative,
		Says: fmt.Sprintf("An ad hoc component: say what %s does.", name), Name: name})
	if err != nil {
		return nil, err
	}
	for file, content := range made {
		target := filepath.Join(root, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Join(folder, adhocGuidance), 0o755); err != nil {
		return nil, err
	}
	block := instanceBlock(name)
	if exists {
		err = os.WriteFile(overlay, []byte(strings.TrimRight(string(text), "\n")+"\n\n"+block), 0o644)
	} else {
		header := "# Ad hoc components' wiring, read after wiring.toml (kern/index/wiring.go Merge).\n" +
			"# `se component add` writes it under the ignored .se/; it is never tracked.\n\n"
		err = os.WriteFile(overlay, []byte(header+block), 0o644)
	}
	if err != nil {
		return nil, err
	}
	return []string{
		"Scaffolded the ad hoc component " + name + ":",
		"  " + relative + "/component.toml",
		"  " + relative + "/__init__.py",
		"  " + relative + "/" + adhocGuidance + "/, empty: the component's own guidance notes go there",
		"  placed in " + filepath.ToSlash(adhocOverlay),
		"Restart the core to run it (it reads the overlay at start, about 30 ms): the next session hook does, or stop a running one with `se stop`.",
		"Edit the files, then call it through kern. What keeps being used is promoted to a tracked components/" + name + "/ (retro.py collect names the candidates).",
	}, nil
}
