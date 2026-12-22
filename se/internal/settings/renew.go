package settings

// This file is cfg/renew (ER1.7): it writes the old keys of se.yaml as SE names them now.

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/msg"
)

// RenewName is the request that renews the old keys of the project.
const RenewName = "cfg/renew"

// useRenew is the remedy of each old key of se.yaml: one command for all of them.
const useRenew = "run se cfg renew: it writes the new key in place of each old one, with its value and its reason"

// renamed gives the entry of the register es that an old key of a level names, or a key of an entry that is fixed, and the
// key it has now; "" where the entry has none.
func renamed(es []errid.Entry, key string) (e errid.Entry, now string, ok bool) {
	old, finding := strings.CutPrefix(key, "finding.")
	part := "level"
	if !finding {
		rest, isRule := strings.CutPrefix(key, "rule.")
		i := strings.LastIndex(rest, ".")
		if !isRule || i < 0 {
			return e, "", false
		}
		old, part = rest[:i], rest[i+1:]
	}
	i := slices.IndexFunc(es, func(e errid.Entry) bool {
		return old != "" && (old == e.Was || old == e.Name) || !finding && old == e.ID.String() && e.Fixed != ""
	})
	if i < 0 {
		return e, "", false
	}
	if es[i].Fixed == "" && (part == "level" || part == "on") {
		now = "rule." + es[i].ID.String() + "." + part
	}
	return es[i], now, true
}

// renew answers cfg/renew: each old key of se.yaml gets its name and its place of now, with its value, its reason and its
// comments. A key that SE cannot name stays, and the answer names it.
func (o *Service) renew(r *msg.Request) (*msg.Answer, error) {
	if r.Actor != "person" || r.Proof == "" {
		return nil, msg.Refuse(errid.SettingsPersonOnly, "only the person changes settings (C39)", "the person renews the keys",
			"type se cfg renew in the shell")
	}
	files := o.files()
	if len(files) == 0 {
		return nil, msg.Refuse(errid.SettingsNoProject, "this folder is no SE project: SE keeps no settings here",
			ProjectFile+" at the top of the project, with the key project:", "se new makes it an SE project")
	}
	if _, probs := parse(ProjectFile, files[0].data); files[0].err != nil || len(probs) > 0 {
		return nil, msg.Refuse(errid.SettingsFileForm, ProjectFile+" does not read as settings", "a settings file in YAML",
			"fix "+ProjectFile+" first; se status W names the line")
	}
	l, err := o.layers(files[:1])
	if err != nil {
		return nil, err
	}
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	var done, left []string
	err = o.Files.Update(ProjectFile, ModuleName, func(b []byte) ([]byte, error) {
		done, left = nil, nil
		set := maps.Clone(l.project)
		doc, top := tree(b)
		for _, key := range slices.Sorted(maps.Keys(l.project)) {
			at := l.project[key].Module
			p, known := params[key]
			if known && placed(p, l.project[key], map[string]bool{at: true}) == nil {
				continue
			}
			now, module := key, p.Module
			if !known {
				_, now, _ = renamed(l.es, key)
				module = ""
			} else if p.Core {
				module = ""
			}
			switch _, twice := set[now]; {
			case now == "":
				left = append(left, key+" stays: SE has no key for it")
			case now != key && twice:
				left = append(left, key+" stays: "+now+" is set too; keep one of the two")
			default:
				set[now] = l.project[key]
				done = append(done, fmt.Sprintf("%s is %s now, with the value %s", key, where(module, now), move(top, at, key, module, now)))
			}
		}
		if len(done) == 0 {
			return b, nil
		}
		return encode(doc), nil
	})
	if err != nil {
		return nil, err
	}
	if err := o.Follow(); err != nil {
		return nil, err
	}
	return &msg.Answer{Text: fmt.Sprintf("renewed %d of %d old keys in %s", len(done), len(done)+len(left), ProjectFile), Lines: append(done, left...)}, nil
}

// where gives the place of the key of module in se.yaml.
func where(module, key string) string {
	if module == "" {
		return key
	}
	return "components.se.config." + module + ": " + key
}

// move moves the setting key of the module at to the module to under the name now, and gives its value; "" is the top of the file.
func move(top *yaml.Node, at, key, to, now string) string {
	from := top
	if at != "" {
		from = child(top, "components", "se", "config", at)
	}
	m, _, i := lookup(from, key)
	if i < 0 {
		return ""
	}
	k, v := m.Content[i], m.Content[i+1]
	if at == to { // the old key keeps its line
		if mm, rest, _ := lookup(from, now); mm == m {
			k.Value = rest
			return spell(now, v)
		}
	}
	take(from, key)
	target := top
	if to != "" {
		target = child(top, "components", "se", "config", to)
	} else if at != "" && len(from.Content) == 0 {
		take(top, "components.se.config."+at)
	}
	mm, rest, _ := lookup(target, now)
	k.Value = rest
	mm.Content = append(mm.Content, k, v)
	return spell(now, v)
}

// spell writes the value v of key as SE spells the level of a rule now, and gives it. A guard keeps its warn.
func spell(key string, v *yaml.Node) string {
	if j := index(v, "value"); j >= 0 {
		v = v.Content[j+1]
	}
	if now, old := map[string]string{"warn": "warning", "information": "info"}[v.Value]; old && strings.HasPrefix(key, "rule.") && strings.HasSuffix(key, ".level") {
		v.Value = now
	}
	return v.Value
}

// take takes key out of the map m, and each map that holds nothing more with it.
func take(m *yaml.Node, key string) bool {
	if i := index(m, key); i >= 0 {
		m.Content = slices.Delete(m.Content, i, i+2)
		return true
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		rest, ok := strings.CutPrefix(key, m.Content[i].Value+".")
		if v := m.Content[i+1]; ok && v.Kind == yaml.MappingNode && index(v, "value") < 0 && take(v, rest) {
			if len(v.Content) == 0 {
				m.Content = slices.Delete(m.Content, i, i+2)
			}
			return true
		}
	}
	return false
}
