package checks

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// The checks of the registries a port keeps true: ports, originals, scripts and scripts-standing.
// DeclaredPorts are Ports of the checkout by package, none where it declares none.

func (h *Hygiene) DeclaredPorts() (map[string]any, error) {
	data, err := os.ReadFile(h.file(Ports))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, couldNot("ports: %s: %v", Ports, err)
	}
	var registry map[string]any
	if err := toml.Unmarshal(data, &registry); err != nil {
		return nil, couldNot("ports: %s: %v", Ports, err)
	}
	ports, _ := registry["ports"].(map[string]any)
	if ports == nil {
		ports = map[string]any{}
	}
	return ports, nil
}

// GoPackages are every folder under `components/` that holds Go, relative to it, the module's
// root aside.
func (h *Hygiene) GoPackages() []string {
	folder := filepath.Join(h.Root, "components")
	found := map[string]bool{}
	_ = filepath.WalkDir(folder, func(file string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() && entry.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(file, ".go") {
			parent, _ := filepath.Rel(folder, filepath.Dir(file))
			if parent != "." {
				found[filepath.ToSlash(parent)] = true
			}
		}
		return nil
	})
	return sortedKeys(found)
}

func (h *Hygiene) ports() ([]string, error) {
	if _, err := os.Stat(h.file("components/go.mod")); err != nil {
		return nil, nil
	}
	declared, err := h.DeclaredPorts()
	if err != nil {
		return nil, err
	}
	packages := h.GoPackages()
	var found []string
	for _, name := range packages {
		if _, ok := declared[name]; !ok {
			found = append(found, fmt.Sprintf(`components/%s: a Go package %s does not declare; add [ports."%s"] with the Python originals its port retires, or original = [] and why`, name, Ports, name))
		}
	}
	for _, name := range sortedKeys(declared) {
		entry, isTable := declared[name].(map[string]any)
		originals, isList := entry["original"].([]any)
		why, _ := entry["why"].(string)
		switch {
		case !contains(packages, name):
			found = append(found, fmt.Sprintf(`%s [ports."%s"]: components/%s holds no Go package; remove it`, Ports, name, name))
		case !isTable || !isList:
			found = append(found, fmt.Sprintf(`%s [ports."%s"]: original is no list of Python originals`, Ports, name))
		case len(originals) == 0 && strings.TrimSpace(why) == "":
			found = append(found, fmt.Sprintf(`%s [ports."%s"]: names no original and says not why`, Ports, name))
		}
	}
	return found, nil
}

// standing is whether the Python original `<path>` or `<path>:<name>` still stands.
func (h *Hygiene) standing(original string) (bool, error) {
	file, name, _ := strings.Cut(original, ":")
	if info, err := os.Stat(h.file(file)); err != nil || !info.Mode().IsRegular() {
		return false, nil
	}
	if name == "" {
		return true, nil
	}
	source, err := h.Source()
	if err != nil {
		return false, err
	}
	facts, ok := source.Facts[file]
	if !ok {
		asked, unread, err := AskFacts(h.context(), h.run(), h.se(), h.Root, []string{file})
		if err != nil {
			return false, couldNot("originals: %v", err)
		}
		if why, bad := unread[file]; bad {
			return false, couldNot("originals: %s: %s", file, why)
		}
		facts = asked[file]
	}
	for _, f := range facts {
		if f.Kind == "def" && strings.HasPrefix(f.Extra, "top-") && f.Value == name {
			return true, nil
		}
	}
	return false, nil
}

func (h *Hygiene) originals() ([]string, error) {
	declared, err := h.DeclaredPorts()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range sortedKeys(declared) {
		entry, _ := declared[name].(map[string]any)
		originals, _ := entry["original"].([]any)
		for _, item := range originals {
			original, ok := item.(string)
			if !ok {
				continue
			}
			stands, err := h.standing(original)
			if err != nil {
				return nil, err
			}
			if stands {
				found = append(found, fmt.Sprintf("%s: the Python original of components/%s; route its callers through the Go port (scripts/go_door.py) and delete it, with no fallback", original, name))
			}
		}
	}
	return found, nil
}

// InventoryRows are Inventory's rows, each entry with its fate column; ok is false without one.
func (h *Hygiene) InventoryRows() (map[string]string, bool) {
	data, err := os.ReadFile(h.file(Inventory))
	if err != nil {
		return nil, false
	}
	rows, inside := map[string]string{}, false
	for _, line := range splitLines(string(data)) {
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			inside = strings.TrimSpace(heading) == InventorySection
		} else if row := inventoryRow.FindStringSubmatch(line); inside && row != nil {
			rows[row[1]] = row[2]
		}
	}
	return rows, true
}

// fate is the fate a row's last column starts with, "" for none of Fates.
func fate(column string) string {
	for _, name := range Fates {
		if column == name || strings.HasPrefix(column, name+" ") || strings.HasPrefix(column, name+":") {
			return name
		}
	}
	return ""
}

// ScriptEntries are each tracked entry directly under `scripts/`: a file, or a folder as
// `scripts/<name>/`.
func (h *Hygiene) ScriptEntries() (map[string]bool, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	entries := map[string]bool{}
	for _, name := range files {
		parts := strings.Split(name, "/")
		if parts[0] == "scripts" && len(parts) > 1 {
			if len(parts) == 2 {
				entries[name] = true
			} else {
				entries["scripts/"+parts[1]+"/"] = true
			}
		}
	}
	return entries, nil
}

func (h *Hygiene) scripts() ([]string, error) {
	rows, ok := h.InventoryRows()
	if !ok {
		return nil, nil
	}
	entries, err := h.ScriptEntries()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, entry := range sortedKeys(entries) {
		if _, ok := rows[entry]; !ok {
			found = append(found, fmt.Sprintf(`%s: a tracked script %s "%s" does not list; add its row with what it reads and writes and what it becomes (%s), or keep an ad hoc script untracked`, entry, Inventory, InventorySection, strings.Join(Fates, ", ")))
		}
	}
	for _, entry := range sortedKeys(rows) {
		if !entries[entry] {
			found = append(found, fmt.Sprintf("%s: the row of %s names no tracked entry; remove it", Inventory, entry))
		}
	}
	for _, entry := range sortedKeys(rows) {
		if entries[entry] && fate(rows[entry]) == "" {
			found = append(found, fmt.Sprintf("%s: the row of %s names no fate; start its last column with one of %s", Inventory, entry, strings.Join(Fates, ", ")))
		}
	}
	return found, nil
}

func (h *Hygiene) scriptsStanding() ([]string, error) {
	rows, _ := h.InventoryRows()
	entries, err := h.ScriptEntries()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, entry := range sortedKeys(rows) {
		if entries[entry] && StandingFates[fate(rows[entry])] {
			becomes, _, _ := strings.Cut(rows[entry], ":")
			found = append(found, fmt.Sprintf("%s: still a script; it becomes %s (%s)", entry, becomes, Inventory))
		}
	}
	return found, nil
}
